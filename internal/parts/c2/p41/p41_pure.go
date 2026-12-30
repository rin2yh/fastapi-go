//go:build !arm64 && !amd64

package p41

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p40"
	"unsafe"
)

func Fn3545(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ct, jv, b, dG, cu, cv, dH, cw, dI, cx, dJ, jw, jx, dK, jy, dL int32
	var jz, dM, bt, jA, cy, jB, bu, dN, cz, cA, dO, cB, dP, jC, dQ, jD int32
	var dR, aR, jE, dS, dT, jF, jG, jH, S, x, c, y, jI, dU, jJ, dV int32
	var jK, jL, H, dW, dX, dY, jM, jN, aS, dZ, cC, d0, d1, d2, L, d3 int32
	var d4, jO, jP, jQ, jR, d5, d6, d7, d8, jS, jT, d9, aw, ea, eb, ec int32
	var ed, jU, jV, ee, aT, ef, eg, ax, eh, ei, ej, ek, el, em, en, bv int32
	var k, jW, eo, jX, ep, jY, jZ, z, eq, cD, j0, j1, aU, j2, j3, ay int32
	var er, es, et, eu, ev, ew, cE, j4, bw, bx, aV, j5, j6, aW, ex, ey int32
	var ez, eA, j7, j8, aX, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, j9 int32
	var N, eL, eM, ka, cF, kb, aY, eN, eO, kc, kd, ke, eP, kf, cG, kg int32
	var ai, kh, ki, kj, eQ, eR, kk, d, eS, eT, eU, eV, kl, cH, km, aZ int32
	var eW, eX, eY, kn, ko, kp, kq, kr, cI, ks, a0, cJ, eZ, e0, kt, ku int32
	var cK, cL, e1, e2, cM, cN, e3, e4, by, bz, a1, bA, e5, e6, e7, e8 int32
	var e9, fa, kv, fb, fc, g, kw, kx, cO, fd, ky, l, kz, fe, kA, ff int32
	var kB, kC, I, kD, fg, kE, kF, A, fh, cP, fi, fj, fk, bB, kG, fl int32
	var fm, fn, kH, fo, kI, kJ, az, aA, fp, fq, cQ, cR, fr, fs, aj, a2 int32
	var bC, bD, bE, ft, fu, fv, kK, fw, fx, fy, fz, fA, kL, kM, aB, kN int32
	var bF, kO, kP, kQ, ae, fB, fC, fD, fE, kR, kS, aC, kT, fF, kU, kV int32
	var fG, f, fH, fI, fJ, fK, kW, ak, fL, fM, kX, kY, kZ, a3, fN, fO int32
	var fP, k0, k1, aD, a4, fQ, fR, cS, cT, fS, fT, al, bG, a5, bH, bI int32
	var fU, fV, fW, k2, fX, k3, fY, k4, k5, k6, fZ, f0, k7, k8, f1, bJ int32
	var f2, f3, k9, f4, f5, f6, f7, f8, la, lb, lc, f9, aE, ld, le, h int32
	var ga, gb, gc, gd, ge, lf, lg, aF, lh, gf, gg, cU, gh, li, gi, lj int32
	var gj, lk, ll, am, lm, gk, ln, lo, a6, a7, gl, gm, cV, cW, gn, gp int32
	var an, bK, a8, bL, cX, gq, gr, gs, gt, gu, lp, gv, gw, lq, lr, ls int32
	var aG, lt, gx, lu, lv, lw, e, gy, gz, gA, gB, gC, lx, ly, lz, a9 int32
	var gD, gE, gF, lA, lB, cY, cZ, gG, gH, c0, c1, gI, gJ, bM, bN, c2 int32
	var gK, bO, bP, gL, gM, lC, gN, lD, gO, lE, bQ, lF, lG, gP, lH, T int32
	var lI, lJ, lK, aH, c3, B, gQ, gR, gS, c4, lL, gT, gU, lM, lN, lO int32
	var lP, lQ, lR, lS, lT, lU, lV, lW, bR, lX, lY, c5, bS, gV, O, gW int32
	var lZ, l4, l5, gX, aI, gY, gZ, g0, ao, l6, l7, l8, bT, bU, g1, g2 int32
	var g3, g4, ba, c6, g5, g6, bb, g7, g8, g9, ha, c7, l9, aJ, hb, ma int32
	var hc, mb, mc, C, D, v, E, bV, hd, he, md, bc, bd, be, bW, u int32
	var bX, bY, me, mf, hf, mg, mh, hg, bZ, hh, hi, mi, hj, hk, hl, hm int32
	var hn, b0, mj, mk, b1, ml, mm, af, ap, mn, mo, ag, mp, mq, c8, c9 int32
	var ho, hp, hq, hr, hs, bf, da, ht, F, hu, hv, db, dc, mr, hw, hx int32
	var ms, mt, mu, mv, mw, mx, my, mz, mA, mB, mC, b2, mD, b3, dd, hy int32
	var ah, hz, mE, mF, aK, hA, hB, mG, mH, mI, mJ, aL, aM, hC, hD, de int32
	var df, hE, hF, aq, b4, bg, b5, bh, hG, hH, hI, hJ, dg, bi, hK, hL int32
	var hM, hN, b6, hO, dh, mK, mL, U, di, mM, mN, b7, dj, hP, hQ, hR int32
	var hS, bj, hT, dk, hU, mO, mP, bk, hV, hW, dl, bl, hX, hY, hZ, h0 int32
	var h1, mQ, h2, mR, h3, mS, mT, P, bm, mU, mV, h4, dm, h5, b8, dn int32
	var mW, mX, mY, bn, h6, h7, do, h8, h9, dp, ia, ib, ic, id, b9, mZ int32
	var m0, m1, ie, ig, ih, J, K, V, W, Q, m2, bo, m3, m4, m5, m6 int32
	var m7, ii, w, ca, cb, m8, m9, aN, ij, G, ik, il, dq, na, im, in int32
	var nb, nc, nd, ne, nf, ng, nh, ni, nj, nk, nl, cc, nm, cd, dr, io int32
	var R, ip, nn, no, np, iq, bp, ir, is, nq, nr, ce, it, iu, iv, iw int32
	var ix, iy, ns, nt, nu, cf, iz, iA, iB, iC, iD, iE, ds, dt, du, dv int32
	var cg, aO, iF, iG, nv, nw, nx, ny, nz, nA, aP, iH, nB, nC, nD, nE int32
	var bq, iI, iJ, iK, ar, as, at, au, dw, dx, dy, dz, ch, dA, iL, iM int32
	var iN, iO, dB, iP, iQ, iR, ci, iS, dC, iT, br, dD, aQ, dE, dF, av int32
	var i, n, o, p, q, j, r, s, t, cj, iU, iV, ck, iW, iX, cl int32
	var iY, iZ, i0, i1, i2, i3, i4, X, Y, Z, aa, ab, ac, ad, i5, i6 int32
	var i7, i8, i9, ja, jb, jc, jd, je, jf, jg, cm, jh, ji, cn, jj, jk int32
	var co, jl, jm, jn, cp, nF, nG, nH, cq, jo, jp, cr, jq, jr, cs, js int32
	var jt, ju, bs int32
	var nI, nJ int64
	_, _, _ = jE, jH, nH
	ct = 0
	jv = m.G0
	b = jv - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	dG = m.G1
	nI = *(*int64)(unsafe.Add(a, uint32(dG)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = nI
	nJ = *(*int64)(unsafe.Add(a, uint32(dG)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = nJ
	if l3 == ct {
		goto Q
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cu < 0 {
		goto l
	}
	if cu == 0 {
		goto Q
	}
	switch l2 {
	case 0:
		goto R
	case 1:
		goto S
	case 2:
		goto T
	case 3:
		goto bu
	default:
	}
bv:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aR + 57737
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aR + 27185
	jE = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto bw
	}
	dS = aR + 6388
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dS
	if l2 < 2 {
		goto by
	}
	dT = 3
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dT
	jF = m.G10
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	jH = m.Env.PyErr_Format(m, jG, aR+122245, b)
	a = m.M
i:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cr == 0 {
		goto m
	}
	jq = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < jq {
		goto m
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = jr
	if jr != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
m:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cs == 0 {
		goto n
	}
	js = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < js {
		goto n
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = jt
	if jt != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
n:
	ju = m.G1
	Fn3370(m, ju+57721, 562, ju+3301)
	a = m.M
	bs = 0
j:
	m.G0 = b + 160
	return bs
l:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cq == 0 {
		goto i
	}
	jo = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < jo {
		goto i
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = jp
	if jp != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
	goto i
U:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = jn
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	cp = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cp + 57737
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cp + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cp + 27185
	nF = m.G10
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	nH = m.Env.PyErr_Format(m, nG, cp+122245, b+32)
	a = m.M
	goto l
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+92))
	c = *(*int32)(unsafe.Add(a, uint32(b)+88))
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	jI = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[2])))
	jJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(jJ)+72))
	if dV == y {
		goto bA
	}
	jK = m.T0[dV].(func(*base.Module, int32, int32) int32)(m, c, dU)
	a = m.M
	H = jK
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = H
	dW = 563
	if H != 0 {
		goto bC
	}
	dE = 0
	dF = dW
V:
	av = 0
	i = dE
	n = av
	o = av
	p = av
	q = dF
	j = av
	r = av
	s = av
	t = av
a:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cj == 0 {
		goto o
	}
	iU = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < iU {
		goto o
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = iV
	if iV != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
o:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ck == 0 {
		goto p
	}
	iW = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < iW {
		goto p
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = iX
	if iX != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
p:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cl == 0 {
		goto q
	}
	iY = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < iY {
		goto q
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = iZ
	if iZ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
q:
	if j == 0 {
		goto r
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < i0 {
		goto r
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = i1
	if i1 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	if i == 0 {
		goto s
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < i2 {
		goto s
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = i3
	if i3 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	i4 = m.G1
	Fn3370(m, i4+57721, q, i4+3301)
	a = m.M
	X = 0
	Y = n
	Z = o
	aa = p
	ab = r
	ac = s
	ad = t
g:
	if aa == 0 {
		goto t
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < i5 {
		goto t
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = i6
	if i6 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
t:
	if Y == 0 {
		goto u
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < i7 {
		goto u
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = i8
	if i8 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
u:
	if Z == 0 {
		goto v
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < i9 {
		goto v
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ja
	if ja != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
v:
	if ad == 0 {
		goto w
	}
	jb = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < jb {
		goto w
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = jc
	if jc != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
w:
	if ac == 0 {
		goto x
	}
	jd = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < jd {
		goto x
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = je
	if je != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
x:
	if ab == 0 {
		goto y
	}
	jf = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < jf {
		goto y
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = jg
	if jg != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
y:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cm == 0 {
		goto z
	}
	jh = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < jh {
		goto z
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = ji
	if ji != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
z:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cn == 0 {
		goto A
	}
	jj = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < jj {
		goto A
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = jk
	if jk != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
A:
	co = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if co == 0 {
		bs = X
		goto j
	}
	jl = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < jl {
		bs = X
		goto j
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = jm
	if jm != 0 {
		bs = X
		goto j
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
	bs = X
	goto j
Q:
	switch l2 + -2 {
	case 0:
		cz = ct
		goto W
	case 1:
		goto bD
	default:
		goto bv
	}
R:
	jw = m.G1
	jx = Fn3462(m, l3, l1+l2<<2, b+64, b+88, l2, cu, jw+57737)
	a = m.M
	if jx < 0 {
		goto l
	}
	dK = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if dK != 0 {
		bt = dK
		goto bE
	}
	jy = m.G22
	dL = *(*int32)(unsafe.Add(a, uint32(jy)))
	if 1073741823 < dL {
		goto bF
	}
	jz = m.G22
	*(*int32)(unsafe.Add(a, uint32(jz))) = dL + 1
bF:
	dM = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dM
	bt = dM
bE:
	if 1 < uint32(l2) {
		S = bt
		goto f
	}
	jA = *(*int32)(unsafe.Add(a, uint32(b+88+l2<<2)))
	if jA == 0 {
		jn = l2
		goto U
	}
	cy = l2 + 1
	if cy == 2 {
		S = bt
		goto f
	}
	jB = *(*int32)(unsafe.Add(a, uint32(b+88+cy<<2)))
	if jB == 0 {
		jn = cy
		goto U
	}
	S = bt
	goto f
S:
	cx = *(*int32)(unsafe.Add(a, uint32(l1)))
	dJ = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < dJ {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = dJ + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cx
	goto R
T:
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < dI {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = dI + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cw
	goto S
bu:
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < dH {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = dH + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cv
	goto T
W:
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < dO {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = dO + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(l1)))
	dP = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < dP {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = dP + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cB
	if cz != 0 {
		S = cz
		goto f
	}
	jC = m.G22
	dQ = *(*int32)(unsafe.Add(a, uint32(jC)))
	if 1073741823 < dQ {
		goto bL
	}
	jD = m.G22
	*(*int32)(unsafe.Add(a, uint32(jD))) = dQ + 1
bL:
	dR = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dR
	S = dR
	goto f
bD:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dN {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = dN + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bu
	cz = bu
	goto W
bw:
	dS = aR + 6849
	goto bx
by:
	dT = 2
	goto bz
bA:
	jL = m.Env.PyObject_GetAttr(m, c, dU)
	a = m.M
	H = jL
	goto bB
bC:
	dX = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dX {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = dX + 1
bN:
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dY
	jM = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	aS = m.Env.PyObject_VectorcallMethod(m, jN, b+64, int32(-2147483647), dY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aS
	dZ = *(*int32)(unsafe.Add(a, uint32(H)))
	if dZ < 1073741824 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
B:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = L
	if aS == L {
		i = L
		n = L
		o = L
		p = L
		q = dW
		j = L
		r = L
		s = L
		t = L
		goto a
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < d3 {
		goto X
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = d4
	if d4 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	jO = m.G22
	if S == jO {
		goto Y
	}
	jP = m.G21
	if S == jP {
		goto Y
	}
	jQ = m.G5
	if S != jQ {
		goto bP
	}
Y:
	jR = m.G22
	d7 = base.B2i32(S == jR)
bQ:
	if d7 != 0 {
		goto bR
	}
	k = 0
bS:
	jW = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[4])))
	jX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(jX)+72))
	if ep == 0 {
		goto bT
	}
	jY = m.T0[ep].(func(*base.Module, int32, int32) int32)(m, c, eo)
	a = m.M
	z = jY
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = z
	if z != 0 {
		goto bV
	}
	dD = 0
Z:
	aQ = 0
	i = dD
	n = aQ
	o = aQ
	p = k
	q = 573
	j = aQ
	r = aQ
	s = aQ
	t = aQ
	goto a
bO:
	cC = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cC
	if cC == 0 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	d1 = cC
bX:
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = d2
	if d2 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto B
bW:
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	d0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < d0 {
		goto B
	}
	d1 = d0
	goto bX
bP:
	d5 = 0
	d6 = m.Env.PyObject_IsTrue(m, S)
	a = m.M
	if d5 <= d6 {
		d7 = d6
		goto bQ
	}
	dE = d5
	dF = 566
	goto V
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c
	d8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d8 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d8 + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	jS = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	d9 = 0
	aw = m.Env.PyObject_VectorcallMethod(m, jT, b+64, int32(-2147483646), d9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aw
	ea = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ea {
		goto aa
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eb
	if eb != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	if aw == 0 {
		dE = d9
		dF = 567
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	ec = m.G5
	if aw == ec {
		k = ec
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c
	ed = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ed {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ed + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aw
	jU = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ee = 0
	aT = m.Env.PyObject_VectorcallMethod(m, jV, b+64, int32(-2147483646), ee)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aT
	ef = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ef {
		goto ab
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eg
	if eg != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	if aT == 0 {
		ax = 0
		i = ee
		n = ax
		o = ax
		p = aw
		q = 569
		j = ax
		r = ax
		s = ax
		t = ax
		goto a
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eh {
		goto ac
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ei
	if ei != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ac:
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ej
	ek = m.G5
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < el {
		en = ek
		goto b0
	}
	em = m.G5
	*(*int32)(unsafe.Add(a, uint32(em))) = el + 1
	en = em
b0:
	bv = 0
	X = en
	Y = bv
	Z = bv
	aa = aw
	ab = ej
	ac = bv
	ad = bv
	goto g
bT:
	jZ = m.Env.PyObject_GetAttr(m, c, eo)
	a = m.M
	z = jZ
	goto bU
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = z
	eq = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eq {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = eq + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cD
	j0 = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[7])))
	aU = Fn3379(m, j1, b+68, -2147483647)
	a = m.M
	if aU == cD {
		dD = cD
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aU
	j2 = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	ay = m.Env.PyObject_VectorcallMethod(m, j3, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ay
	er = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < er {
		goto ad
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = es
	if es != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	et = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < et {
		goto ae
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eu
	if eu != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
ae:
	ev = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ev {
		goto af
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ew
	if ew != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
af:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cE
	if ay == cE {
		dD = cE
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	j4 = m.G5
	if ay == j4 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if bw < 1073741824 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c
ag:
	bx = 0
	aV = Fn3380(m, ay, bx, bx)
	a = m.M
	if aV == bx {
		iT = bx
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aV
	j5 = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aW = m.Env.PyObject_VectorcallMethod(m, j6, b+64, int32(-2147483646), int32(0))
	a = m.M
	ex = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ex {
		goto ai
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ey
	if ey != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	ez = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ez {
		goto aj
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eA
	if eA != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aj:
	if aW == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aW
	j7 = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aX = m.Env.PyObject_VectorcallMethod(m, j8, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aX
	eB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eB {
		goto al
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eC
	if eC != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	eD = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eD {
		goto am
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eE
	if eE != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
am:
	if aX == 0 {
		goto ak
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eF {
		goto an
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eG
	if eG != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
an:
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eH
	eI = m.G5
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < eJ {
		iS = eI
		goto b4
	}
	eK = m.G5
	*(*int32)(unsafe.Add(a, uint32(eK))) = eJ + 1
	iS = eK
b4:
	dC = 0
	X = iS
	Y = ay
	Z = dC
	aa = k
	ab = eH
	ac = dC
	ad = dC
	goto g
ah:
	br = 0
	i = iT
	n = ay
	o = br
	p = k
	q = 575
	j = br
	r = br
	s = br
	t = br
	goto a
ak:
	iT = 0
	goto ah
b2:
	j9 = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[10])))
	eL = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eL {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = eL + 1
b5:
	eM = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[11])))
	cF = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[12])))
	kb = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, ka, cF, kb)
	a = m.M
	if aY == 0 {
		goto b6
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eN {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = eN + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aY
	ai = aY
b8:
	kh = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[13])))
	kj = m.Env.PyObject_GetOptionalAttr(m, c, ki, b+64)
	a = m.M
	if kj != 0 {
		goto b9
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eQ {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = eQ + 1
ca:
	d = ai
cb:
	eS = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eS {
		goto ao
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eT
	if eT != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ao:
	eU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eU
	eV = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[11])))
	cH = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[12])))
	km = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	aZ = m.Env.X_PyDict_GetItem_KnownHash(m, kl, cH, km)
	a = m.M
	if aZ == eU {
		goto cc
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if eW < 1073741824 {
		goto cd
	}
	if d != aZ {
		goto C
	}
	g = N
D:
	kw = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[10])))
	if g == kx {
		goto ce
	}
	bW = d
	u = g
	bX = 0
	bY = 0
ap:
	me = *(*int32)(unsafe.Add(a, uint32(u)+4))
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(me)+87)))
	if mf&16 == 0 {
		goto cf
	}
	hf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hf {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hf + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	mg = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	hg = 0
	bZ = m.Env.PyObject_VectorcallMethod(m, mh, b+64, int32(-2147483645), hg)
	a = m.M
	hh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hh {
		goto aq
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hi
	if hi != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	mi = m.G5
	if bZ != 0 {
		goto ch
	}
	iI = hg
	iJ = mi
	iK = 616
ci:
	i = iI
	n = iJ
	o = u
	p = k
	q = iK
	j = 0
	r = bX
	s = bY
	t = bW
	goto a
b3:
	*(*int32)(unsafe.Add(a, uint32(c))) = bw + 1
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c
	if bw == 1073741823 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bw + 2
	goto ag
ar:
	ci = 0
	i = iQ
	n = iR
	o = N
	p = k
	q = 579
	j = ci
	r = ci
	s = ci
	t = ci
	goto a
as:
	iQ = 0
	iR = iP
	goto ar
b6:
	eO = m.Env.PyErr_Occurred(m)
	a = m.M
	if eO == 0 {
		goto at
	}
	kc = m.G13
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	ke = m.Env.PyErr_GivenExceptionMatches(m, eO, kd)
	a = m.M
	if ke != 0 {
		goto cj
	}
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eP
	kf = m.G5
	iQ = eP
	iR = kf
	goto ar
at:
	cG = Fn3383(m, cF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cG
	kg = m.G5
	if cG == 0 {
		iP = kg
		goto as
	}
	ai = cG
	goto b8
cj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto at
b9:
	eR = *(*int32)(unsafe.Add(a, uint32(b)+64))
	kk = m.G5
	if eR == 0 {
		iP = kk
		goto as
	}
	d = eR
	goto cb
au:
	dB = 0
	i = iM
	n = iN
	o = N
	p = k
	q = iO
	j = dB
	r = dB
	s = dB
	t = d
	goto a
av:
	iM = 0
	iN = iL
	iO = 580
	goto au
C:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	e0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e0 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e0 + 1
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d
	kt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ku = m.G27
	if kt == ku {
		goto cl
	}
	by = b + 68
	bz = -2147483647
E:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a1
	bA = *(*int32)(unsafe.Add(a, uint32(b)+152))
	e5 = Fn3379(m, bA, by, bz)
	a = m.M
	if a1 == 0 {
		goto F
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < e6 {
		goto F
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = e7
	if e7 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
F:
	e8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < e9 {
		goto aw
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = fa
	if fa != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	kv = m.G5
	if e5 != 0 {
		goto cm
	}
	iM = e8
	iN = kv
	iO = 581
	goto au
ax:
	if 1073741823 < cJ {
		goto ay
	}
	eZ = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eZ
	if eZ != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	if d != a0 {
		goto C
	}
	g = N
	goto D
cc:
	eY = m.Env.PyErr_Occurred(m)
	a = m.M
	if eY == 0 {
		goto cn
	}
	kn = m.G13
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	kp = m.G5
	kq = m.Env.PyErr_GivenExceptionMatches(m, eY, ko)
	a = m.M
	if kq == 0 {
		iL = kp
		goto av
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cn:
	kr = m.G5
	cI = Fn3383(m, cH)
	a = m.M
	if cI == 0 {
		iL = kr
		goto av
	}
	ks = *(*int32)(unsafe.Add(a, uint32(cI)))
	a0 = cI
	cJ = ks
	goto ax
cd:
	eX = eW + 1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eX
	a0 = aZ
	cJ = eX
	goto ax
ay:
	if d == a0 {
		g = N
		goto D
	}
	goto C
cl:
	cK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e1 = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < e1 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = e1 + 1
co:
	e2 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < e2 {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = e2 + 1
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cL
	cM = 2
	cN = b + 64
	e3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e3 {
		by = cN
		bz = cM
		goto E
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e4
	if e4 != 0 {
		by = cN
		bz = cM
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	by = cN
	bz = cM
	goto E
cm:
	fb = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fb {
		goto az
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fc
	if fc != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
az:
	g = e5
	goto D
aA:
	X = dA
	Y = dA
	Z = g
	aa = k
	ab = A
	ac = l
	ad = d
	goto g
G:
	i = dw
	n = ch
	o = g
	p = k
	q = dy
	j = dz
	r = ch
	s = l
	t = dx
	goto a
e:
	dw = ar
	dx = as
	dy = at
	dz = 0
	ch = au
	goto G
ce:
	cO = *(*int32)(unsafe.Add(a, uint32(x)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < fd {
		l = cO
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = fd + 1
	ky = *(*int32)(unsafe.Add(a, uint32(x)+4))
	l = ky
cq:
	kz = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[15])))
	kA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(kA)+72))
	if ff == 0 {
		goto cr
	}
	kB = m.T0[ff].(func(*base.Module, int32, int32) int32)(m, c, fe)
	a = m.M
	I = kB
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = I
	kD = m.G5
	if I != 0 {
		goto ct
	}
	fl = 0
	fm = kD
cu:
	fn = 0
	i = fl
	n = fm
	o = g
	p = k
	q = 586
	j = fn
	r = fn
	s = l
	t = d
	goto a
cr:
	kC = m.Env.PyObject_GetAttr(m, c, fe)
	a = m.M
	I = kC
	goto cs
cv:
	kH = m.G5
	if A == kH {
		goto cw
	}
	fo = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fo {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = fo + 1
cx:
	kI = *(*int32)(unsafe.Add(a, uint32(A)+4))
	kJ = m.G27
	if kI == kJ {
		goto cy
	}
	aj = A
	a2 = 0
	bC = -2147483646
	bD = b + 68
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a2
	bE = Fn3379(m, aj, bD, bC)
	a = m.M
	Fn3355(m, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	ft = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ft {
		goto aB
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fu
	if fu != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aB:
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fv
	kK = m.G5
	if bE != 0 {
		goto cz
	}
	i = fv
	n = kK
	o = g
	p = k
	q = 588
	j = 0
	r = A
	s = l
	t = d
	goto a
ct:
	fg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fg {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = fg + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	kE = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	A = m.Env.PyObject_VectorcallMethod(m, kF, b+64, int32(-2147483646), int32(0))
	a = m.M
	fh = *(*int32)(unsafe.Add(a, uint32(I)))
	if fh < 1073741824 {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
I:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bB
	kG = m.G5
	if A != 0 {
		goto cv
	}
	fl = bB
	fm = kG
	goto cu
cB:
	cP = fh + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cP
	if cP == 0 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	fj = cP
cD:
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fk
	if fk != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto I
cC:
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	fi = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fi {
		goto I
	}
	fj = fi
	goto cD
cw:
	kL = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[16])))
	aB = Fn3367(m, kM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aB
	kN = m.G5
	bF = 593
	if aB == 0 {
		ar = bB
		as = d
		at = bF
		au = kN
		goto e
	}
	kO = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[16])))
	kQ = m.G5
	ae = Fn3510(m, c, kP, aB)
	a = m.M
	if ae == 0 {
		ar = bB
		as = d
		at = bF
		au = kQ
		goto e
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fB {
		goto aC
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fC
	if fC != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aC:
	fD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fD
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ae
	fE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fE {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = fE + 1
cE:
	kR = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[12])))
	aC = Fn3367(m, kS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aC
	kT = m.G5
	if aC != 0 {
		goto cF
	}
	dw = ae
	dx = d
	dy = bF
	dz = fD
	ch = kT
	goto G
cy:
	az = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(A)+8))
	fp = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fp {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = fp + 1
cG:
	fq = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fq {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = fq + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aA
	cQ = 3
	cR = b + 64
	fr = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fr {
		aj = aA
		a2 = az
		bC = cQ
		bD = cR
		goto H
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fs
	if fs != 0 {
		aj = aA
		a2 = az
		bC = cQ
		bD = cR
		goto H
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	aj = aA
	a2 = az
	bC = cQ
	bD = cR
	goto H
cz:
	fw = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < fw {
		goto aD
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = fx
	if fx != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
aD:
	fy = m.G5
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < fz {
		dA = fy
		goto aA
	}
	fA = m.G5
	*(*int32)(unsafe.Add(a, uint32(fA))) = fz + 1
	dA = fA
	goto aA
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	fF = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fF
	kU = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	fG = 0
	f = m.Env.PyObject_VectorcallMethod(m, kV, b+64, int32(-2147483645), fG)
	a = m.M
	Fn3355(m, fF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fH {
		goto aE
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fI
	if fI != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	fJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fJ {
		goto aF
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fK
	if fK != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aF:
	kW = m.G5
	ak = 0
	if f == ak {
		ar = ak
		as = d
		at = bF
		au = kW
		goto e
	}
	fL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fL {
		goto aG
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fM
	if fM != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aG:
	kX = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[12])))
	kZ = m.G5
	a3 = Fn3367(m, kY)
	a = m.M
	if a3 != 0 {
		goto cI
	}
	C = ak
	D = 594
	v = kZ
	E = f
b:
	i = C
	n = v
	o = g
	p = k
	q = D
	j = 0
	r = v
	s = l
	t = E
	goto a
h:
	bW = be
	u = bc
	bX = bd
	bY = l
	goto ap
aH:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	md = m.G5
	bc = hd
	bd = md
	be = he
	goto h
aI:
	X = bV
	Y = bV
	Z = g
	aa = k
	ab = bV
	ac = l
	ad = f
	goto g
cI:
	fN = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fN {
		goto aJ
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fO
	if fO != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aJ:
	if f == a3 {
		goto cJ
	}
	fP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fP {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = fP + 1
cK:
	k0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	k1 = m.G27
	if k0 == k1 {
		goto cL
	}
	al = f
	bG = b + 68
	a5 = 0
	bH = -2147483647
J:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a5
	bI = Fn3379(m, al, bG, bH)
	a = m.M
	Fn3355(m, a5)
	a = m.M
	fU = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fU {
		goto aK
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fV
	if fV != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aK:
	fW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fW
	k2 = m.G5
	if bI != 0 {
		goto cM
	}
	C = fW
	D = 595
	v = k2
	E = f
	goto b
cJ:
	k5 = m.G8
	k6 = m.Env.PyObject_IsSubclass(m, l, k5)
	a = m.M
	fZ = m.G5
	switch k6 + 1 {
	case 0:
		i = ak
		n = fZ
		o = g
		p = k
		q = 599
		j = 0
		r = fZ
		s = l
		t = f
		goto a
	case 1:
		goto cN
	default:
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f0 {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f0 + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	k7 = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	f1 = 0
	bJ = m.Env.PyObject_VectorcallMethod(m, k8, b+64, int32(-2147483646), f1)
	a = m.M
	f2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f2 {
		goto aL
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = f3
	if f3 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	k9 = m.G5
	if bJ != 0 {
		goto cP
	}
	C = f1
	D = 600
	v = k9
	E = f
	goto b
cL:
	aD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	fQ = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fQ {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = fQ + 1
cQ:
	fR = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fR {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = fR + 1
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aD
	cS = 2
	cT = b + 64
	fS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fS {
		al = aD
		bG = cT
		a5 = a4
		bH = cS
		goto J
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fT
	if fT != 0 {
		al = aD
		bG = cT
		a5 = a4
		bH = cS
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	al = aD
	bG = cT
	a5 = a4
	bH = cS
	goto J
cM:
	fX = *(*int32)(unsafe.Add(a, uint32(g)))
	k3 = m.G5
	if 1073741823 < fX {
		bc = bI
		bd = k3
		be = f
		goto h
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fY
	k4 = m.G5
	if fY != 0 {
		bc = bI
		bd = k4
		be = f
		goto h
	}
	hd = bI
	he = f
	goto aH
cN:
	la = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[12])))
	lc = m.G5
	f9 = 604
	aE = Fn3367(m, lb)
	a = m.M
	if aE == 0 {
		C = ak
		D = f9
		v = lc
		E = f
		goto b
	}
	ld = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[17])))
	h = Fn3510(m, x, le, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = h
	ga = m.G5
	if h != 0 {
		goto cS
	}
	i = ak
	n = ga
	o = g
	p = k
	q = f9
	j = aE
	r = ga
	s = l
	t = f
	goto a
cP:
	f4 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < f4 {
		goto aM
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = f5
	if f5 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
aM:
	f6 = m.G5
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < f7 {
		bV = f6
		goto aI
	}
	f8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f8))) = f7 + 1
	bV = f8
	goto aI
cS:
	gb = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gb {
		goto aN
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gc
	if gc != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aN:
	gd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gd {
		goto aO
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ge
	if ge != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aO:
	lf = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[12])))
	aF = Fn3367(m, lg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aF
	lh = m.G5
	if aF == 0 {
		ar = ak
		as = h
		at = 605
		au = lh
		goto e
	}
	gf = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < gf {
		goto aP
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = gg
	if gg != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aP:
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cU
	if h == aF {
		goto cT
	}
	gh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gh {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = gh + 1
cU:
	li = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[18])))
	lj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(lj)+72))
	if gj == 0 {
		goto cV
	}
	lk = m.T0[gj].(func(*base.Module, int32, int32) int32)(m, c, gi)
	a = m.M
	am = lk
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = am
	lm = m.G5
	gk = 606
	if am != 0 {
		goto cX
	}
	dw = h
	dx = h
	dy = gk
	dz = 0
	ch = lm
	goto G
cT:
	lr = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[12])))
	aG = Fn3367(m, ls)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aG
	lt = m.G5
	gx = 608
	if aG == 0 {
		ar = cU
		as = h
		at = gx
		au = lt
		goto e
	}
	lu = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[19])))
	lw = m.G5
	e = Fn3510(m, x, lv, aG)
	a = m.M
	if e == 0 {
		ar = cU
		as = h
		at = gx
		au = lw
		goto e
	}
	gy = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gy {
		goto aQ
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = gz
	if gz != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aQ:
	gA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gB {
		goto aR
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gC
	if gC != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aR:
	lx = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[12])))
	lz = m.G5
	a9 = Fn3367(m, ly)
	a = m.M
	if a9 != 0 {
		goto cY
	}
	C = gA
	D = 609
	v = lz
	E = e
	goto b
cV:
	ll = m.Env.PyObject_GetAttr(m, c, gi)
	a = m.M
	am = ll
	goto cW
cX:
	ln = *(*int32)(unsafe.Add(a, uint32(h)+4))
	lo = m.G27
	if ln == lo {
		goto cZ
	}
	an = h
	bK = -2147483647
	a8 = 0
	bL = b + 68
K:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	cX = Fn3379(m, an, bL, bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cX
	Fn3355(m, a8)
	a = m.M
	gq = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gq {
		goto aS
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gr
	if gr != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aS:
	gs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gt {
		goto aT
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gu
	if gu != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aT:
	lp = m.G5
	if cX == 0 {
		ar = gs
		as = h
		at = gk
		au = lp
		goto e
	}
	gv = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gv {
		goto aU
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gw
	if gw != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	lq = m.G5
	bW = h
	u = cX
	bX = lq
	bY = l
	goto ap
cZ:
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	gl = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gl {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = gl + 1
c0:
	gm = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gm {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = gm + 1
c1:
	cV = 2
	cW = b + 64
	gn = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gn {
		an = a6
		bK = cV
		a8 = a7
		bL = cW
		goto K
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gp
	if gp != 0 {
		an = a6
		bK = cV
		a8 = a7
		bL = cW
		goto K
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	an = a6
	bK = cV
	a8 = a7
	bL = cW
	goto K
cY:
	gD = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gD {
		goto aV
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = gE
	if gE != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aV:
	if e == a9 {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	gF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gF {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = gF + 1
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = e
	lA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	lB = m.G27
	if lA == lB {
		goto c4
	}
	bM = b + 68
	bN = -2147483648
L:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c2
	gK = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gK
	bO = *(*int32)(unsafe.Add(a, uint32(b)+152))
	bP = Fn3379(m, bO, bM, bN)
	a = m.M
	Fn3355(m, gK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c2
	gL = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < gL {
		goto aW
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = gM
	if gM != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	lC = m.G5
	if bP != 0 {
		goto c5
	}
	C = c2
	D = 610
	v = lC
	E = e
	goto b
c2:
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bQ
	lF = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[20])))
	gP = Fn3367(m, lG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gP
	lH = m.G5
	T = 612
	if gP == bQ {
		C = bQ
		D = T
		v = lH
		E = e
		goto b
	}
	lI = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[21])))
	lK = m.G5
	aH = Fn3367(m, lJ)
	a = m.M
	if aH == 0 {
		C = bQ
		D = T
		v = lK
		E = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c3
	B = Fn3379(m, aH, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = B
	gQ = m.G5
	if B != 0 {
		goto c6
	}
	i = c3
	n = gQ
	o = g
	p = k
	q = T
	j = aH
	r = gQ
	s = l
	t = e
	goto a
c4:
	cY = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	gG = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < gG {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = gG + 1
c7:
	gH = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < gH {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = gH + 1
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cZ
	c0 = 1
	c1 = b + 64
	gI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gI {
		bM = c1
		bN = c0
		goto L
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gJ
	if gJ != 0 {
		bM = c1
		bN = c0
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	bM = c1
	bN = c0
	goto L
c5:
	gN = *(*int32)(unsafe.Add(a, uint32(g)))
	lD = m.G5
	if 1073741823 < gN {
		bc = bP
		bd = lD
		be = e
		goto h
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gO
	lE = m.G5
	if gO == 0 {
		hd = bP
		he = e
		goto aH
	}
	bc = bP
	bd = lE
	be = e
	goto h
c6:
	gR = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gR {
		goto aX
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gS
	if gS != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aX:
	c4 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	lL = m.G26
	if c4 != lL {
		goto c9
	}
	gT = *(*int32)(unsafe.Add(a, uint32(B)))
	if gT <= 1073741823 {
		goto da
	}
	O = B
M:
	gW = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = lZ
	l4 = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	l5 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	gX = *(*int32)(unsafe.Add(a, uint32(O)+16))
	aI = Fn3509(m, b+64, 3, l5+20, gX<<25>>31+int32(uint32(gX)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aI
	gY = m.G5
	if aI != 0 {
		goto db
	}
	i = c3
	n = gY
	o = g
	p = k
	q = T
	j = O
	r = gY
	s = l
	t = e
	goto a
aY:
	if 1073741823 < c5 {
		O = bS
		goto M
	}
	gV = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gV
	if gV != 0 {
		O = bS
		goto M
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	O = bS
	goto M
c9:
	lM = m.G24
	if c4 != lM {
		goto dc
	}
	lN = m.G24
	lO = *(*int32)(unsafe.Add(a, uint32(lN)+44))
	lP = m.T0[lO].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	bR = lP
aZ:
	lX = m.G5
	if bR != 0 {
		goto dd
	}
	C = 0
	D = T
	v = lX
	E = e
	goto b
da:
	gU = gT + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = gU
	c5 = gU
	bS = B
	goto aY
dc:
	lQ = m.G25
	if c4 == lQ {
		lR = m.G25
		lS = *(*int32)(unsafe.Add(a, uint32(lR)+44))
		lT = m.T0[lS].(func(*base.Module, int32) int32)(m, B)
		a = m.M
		bR = lT
		goto aZ
	}
	lU = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[24])))
	lW = m.Env.PyObject_Format(m, B, lV)
	a = m.M
	bR = lW
	goto aZ
dd:
	lY = *(*int32)(unsafe.Add(a, uint32(B)))
	c5 = lY
	bS = bR
	goto aY
db:
	gZ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gZ {
		goto a0
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = g0
	if g0 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
a0:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+156))
	l6 = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	l7 = m.G27
	if l6 == l7 {
		goto de
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	ba = ao
	c6 = l8
	g5 = b + 108
	g6 = -2147483647
df:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c6
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aI
	bb = Fn3379(m, ba, g5, g6)
	a = m.M
	Fn3355(m, c6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	g7 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < g7 {
		goto a1
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = g8
	if g8 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	g9 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < g9 {
		goto a2
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = ha
	if ha != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
a2:
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c7
	l9 = m.G5
	if bb == c7 {
		C = c7
		D = T
		v = l9
		E = e
		goto b
	}
	aJ = 0
	Fn3418(m, bb, aJ, aJ, aJ)
	a = m.M
	hb = *(*int32)(unsafe.Add(a, uint32(bb)))
	ma = m.G5
	if 1073741823 < hb {
		C = aJ
		D = T
		v = ma
		E = e
		goto b
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = hc
	mb = m.G5
	if hc != 0 {
		C = aJ
		D = T
		v = mb
		E = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
	mc = m.G5
	C = aJ
	D = T
	v = mc
	E = e
	goto b
de:
	bT = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	g1 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < g1 {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = g1 + 1
dg:
	g2 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < g2 {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = g2 + 1
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bU
	g3 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < g3 {
		goto a3
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = g4
	if g4 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
a3:
	ba = bU
	c6 = bT
	g5 = b + 104
	g6 = 2
	goto df
k:
	X = bq
	Y = bq
	Z = u
	aa = k
	ab = bX
	ac = bY
	ad = bW
	goto g
cf:
	b0 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn3366(m, b0, b+144, b+140, b+136)
	a = m.M
	mj = *(*int32)(unsafe.Add(a, uint32(u)+4))
	mk = int32(*(*uint8)(unsafe.Add(a, uint32(mj)+87)))
	if mk&4 != 0 {
		goto di
	}
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b1
	ml = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[20])))
	af = Fn3367(m, mm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = af
	ap = 622
	if af == b1 {
		J = b1
		K = ap
		goto c
	}
	mn = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[21])))
	ag = Fn3367(m, mo)
	a = m.M
	if ag == 0 {
		J = b1
		K = ap
		goto c
	}
	mp = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	mq = m.G27
	if mp == mq {
		goto dj
	}
	hs = b + 68
	bf = ag
	da = 0
	ht = -2147483647
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = da
	F = Fn3379(m, bf, hs, ht)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = F
	Fn3355(m, da)
	a = m.M
	hu = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < hu {
		goto a4
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = hv
	if hv != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
a4:
	db = 0
	if F == db {
		J = db
		K = ap
		goto c
	}
	dc = *(*int32)(unsafe.Add(a, uint32(F)+4))
	mr = m.G26
	if dc != mr {
		goto dl
	}
	hw = *(*int32)(unsafe.Add(a, uint32(F)))
	if hw <= 1073741823 {
		goto dm
	}
	ah = F
N:
	hz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = hz
	mE = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[25])))
	aK = m.Env.PyUnicode_Concat(m, mF, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aK
	if aK != 0 {
		goto dn
	}
	V = hz
	W = ah
	Q = ap
d:
	m2 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn3355(m, m2)
	a = m.M
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bo
	Fn3355(m, W)
	a = m.M
	m3 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn3355(m, m3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bo
	m4 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn3355(m, m4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bo
	Fn3355(m, V)
	a = m.M
	m5 = m.G56
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	m7 = Fn3369(m, b0, m6)
	a = m.M
	if m7 == bo {
		iH = Q
		goto do
	}
	ii = m.G1
	Fn3370(m, ii+57721, Q, ii+3301)
	a = m.M
	Fn3371(m, b0, b+156, b+148, b+152)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ca = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ca {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ca + 1
	if ca == 1073741823 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ca + 2
a5:
	cb = 633
	m8 = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[21])))
	aN = Fn3367(m, m9)
	a = m.M
	if aN != 0 {
		goto dp
	}
	iB = 0
	iC = w
	iD = cb
dq:
	ds = 0
	dt = iB
	du = iC
	dv = iD
a6:
	cg = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aO
	Fn3355(m, du)
	a = m.M
	Fn3355(m, dt)
	a = m.M
	Fn3355(m, ds)
	a = m.M
	Fn3515(m, cg, b+120, b+116, b+112)
	a = m.M
	Fn3371(m, cg, b+132, b+128, b+124)
	a = m.M
	iF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < iF {
		goto a7
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = iG
	if iG != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
a7:
	nv = *(*int32)(unsafe.Add(a, uint32(b)+120))
	nw = *(*int32)(unsafe.Add(a, uint32(b)+116))
	nx = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn3372(m, cg, nv, nw, nx)
	a = m.M
	ny = *(*int32)(unsafe.Add(a, uint32(b)+132))
	nz = *(*int32)(unsafe.Add(a, uint32(b)+128))
	nA = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn3409(m, cg, ny, nz, nA)
	a = m.M
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aP
	iH = dv
do:
	nB = *(*int32)(unsafe.Add(a, uint32(b)+144))
	nC = *(*int32)(unsafe.Add(a, uint32(b)+140))
	nD = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn3372(m, b0, nB, nC, nD)
	a = m.M
	nE = m.G5
	iI = bo
	iJ = nE
	iK = iH
	goto ci
ch:
	hj = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < hj {
		goto a8
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = hk
	if hk != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
a8:
	hl = m.G5
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	if 1073741823 < hm {
		bq = hl
		goto k
	}
	hn = m.G5
	*(*int32)(unsafe.Add(a, uint32(hn))) = hm + 1
	bq = hn
	goto k
c:
	V = 0
	W = J
	Q = K
	goto d
dr:
	mQ = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[26])))
	mR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h3 = *(*int32)(unsafe.Add(a, uint32(mR)+72))
	if h3 == 0 {
		goto ds
	}
	mS = m.T0[h3].(func(*base.Module, int32, int32) int32)(m, c, h2)
	a = m.M
	P = mS
dt:
	bm = 631
	if P == 0 {
		J = b6
		K = bm
		goto c
	}
	mU = *(*int32)(unsafe.Add(a, uint32(u)+4))
	mV = m.G29
	if mU != mV {
		goto du
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < h4 {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = h4 + 1
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = u
	h5 = u
dw:
	b8 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b8
	if b8 == 0 {
		V = P
		W = b6
		Q = bm
		goto d
	}
	dn = 0
	mW = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[27])))
	mY = m.Env.PyDict_SetItem(m, b8, mX, x)
	a = m.M
	if mY < dn {
		V = P
		W = dn
		Q = bm
		goto d
	}
	bn = Fn3419(m, P, h5, b8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bn
	if bn == 0 {
		V = P
		W = dn
		Q = bm
		goto d
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < h6 {
		goto a9
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = h7
	if h7 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
a9:
	do = *(*int32)(unsafe.Add(a, uint32(b)+152))
	h8 = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < h8 {
		goto ba
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = h9
	if h9 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	dp = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ia = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < ia {
		goto bb
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = ib
	if ib != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	ic = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ic {
		goto bc
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = id
	if id != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bc:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b9
	mZ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn3355(m, mZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b9
	m0 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn3355(m, m0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b9
	m1 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn3355(m, m1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b9
	ie = m.G5
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	if 1073741823 < ig {
		bq = ie
		goto k
	}
	ih = m.G5
	*(*int32)(unsafe.Add(a, uint32(ih))) = ig + 1
	bq = ih
	goto k
bd:
	m.Env.X_Py_Dealloc(m, h0)
	a = m.M
	J = 0
	K = h1
	goto c
di:
	b6 = 0
	hO = m.Env.PyObject_Size(m, u)
	a = m.M
	if hO != -1 {
		goto dx
	}
	V = 0
	W = b6
	Q = 625
	goto d
dj:
	c8 = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ho = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < ho {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = ho + 1
dy:
	hp = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < hp {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = hp + 1
dz:
	hq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hq {
		goto be
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hr
	if hr != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
be:
	hs = b + 64
	bf = c8
	da = c9
	ht = 2
	goto dk
bf:
	if 1073741823 < dd {
		ah = b3
		goto N
	}
	hy = dd + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hy
	if hy != 0 {
		ah = b3
		goto N
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	ah = b3
	goto N
dl:
	ms = m.G24
	if dc != ms {
		goto dA
	}
	mt = m.G24
	mu = *(*int32)(unsafe.Add(a, uint32(mt)+44))
	mv = m.T0[mu].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	b2 = mv
bg:
	if b2 == 0 {
		J = db
		K = ap
		goto c
	}
	mD = *(*int32)(unsafe.Add(a, uint32(F)))
	b3 = b2
	dd = mD
	goto bf
dm:
	hx = hw + 1
	*(*int32)(unsafe.Add(a, uint32(F))) = hx
	b3 = F
	dd = hx
	goto bf
dA:
	mw = m.G25
	if dc == mw {
		mx = m.G25
		my = *(*int32)(unsafe.Add(a, uint32(mx)+44))
		mz = m.T0[my].(func(*base.Module, int32) int32)(m, F)
		a = m.M
		b2 = mz
		goto bg
	}
	mA = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[24])))
	mC = m.Env.PyObject_Format(m, F, mB)
	a = m.M
	b2 = mC
	goto bg
dn:
	hA = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < hA {
		goto bh
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = hB
	if hB != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bh:
	mG = *(*int32)(unsafe.Add(a, uint32(af)+4))
	mH = m.G27
	if mG == mH {
		goto dB
	}
	mI = *(*int32)(unsafe.Add(a, uint32(b)+148))
	mJ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	aq = mI
	b4 = b + 68
	bg = mJ
	b5 = -2147483647
O:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aK
	bh = Fn3379(m, aq, b4, b5)
	a = m.M
	Fn3355(m, bg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	hG = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < hG {
		goto bi
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = hH
	if hH != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	hI = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hI {
		goto bj
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hJ
	if hJ != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bj:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dg
	if bh == dg {
		J = dg
		K = ap
		goto c
	}
	bi = 0
	Fn3418(m, bh, bi, bi, bi)
	a = m.M
	hK = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < hK {
		J = bi
		K = ap
		goto c
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = hL
	hM = 622
	hN = 0
	if hL == hN {
		h0 = bh
		h1 = hM
		goto bd
	}
	V = hN
	W = bi
	Q = hM
	goto d
dB:
	aL = *(*int32)(unsafe.Add(a, uint32(af)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(af)+8))
	hC = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < hC {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = hC + 1
dC:
	hD = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < hD {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = hD + 1
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aM
	de = 2
	df = b + 64
	hE = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hE {
		aq = aM
		b4 = df
		bg = aL
		b5 = de
		goto O
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hF
	if hF != 0 {
		aq = aM
		b4 = df
		bg = aL
		b5 = de
		goto O
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	aq = aM
	b4 = df
	bg = aL
	b5 = de
	goto O
dx:
	if uint32(hO+-2) < 5 {
		goto dr
	}
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dh
	mK = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[20])))
	U = Fn3367(m, mL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = U
	di = 627
	if U == dh {
		J = dh
		K = di
		goto c
	}
	mM = *(*int32)(unsafe.Add(a, uint32(U)+4))
	mN = m.G27
	if mM == mN {
		goto dE
	}
	bj = U
	hT = b + 68
	dk = 0
	hU = -2147483647
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dk
	mO = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mP
	bk = Fn3379(m, bj, hT, hU)
	a = m.M
	Fn3355(m, dk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	hV = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < hV {
		goto bk
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = hW
	if hW != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bk:
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dl
	if bk == dl {
		J = dl
		K = di
		goto c
	}
	bl = 0
	Fn3418(m, bk, bl, bl, bl)
	a = m.M
	hX = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < hX {
		J = bl
		K = di
		goto c
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = hY
	hZ = 627
	if hY != 0 {
		V = 0
		W = bl
		Q = hZ
		goto d
	}
	h0 = bk
	h1 = hZ
	goto bd
dE:
	b7 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(U)+12))
	hP = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < hP {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = hP + 1
dG:
	hQ = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < hQ {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = hQ + 1
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b7
	hR = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hR {
		goto bl
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hS
	if hS != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bl:
	bj = b7
	hT = b + 64
	dk = dj
	hU = 2
	goto dF
ds:
	mT = m.Env.PyObject_GetAttr(m, c, h2)
	a = m.M
	P = mT
	goto dt
du:
	dm = m.Env.PySequence_Tuple(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dm
	if dm == 0 {
		V = P
		W = b6
		Q = bm
		goto d
	}
	h5 = dm
	goto dw
bm:
	ds = iE
	dt = 0
	du = w
	dv = cb
	goto a6
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	ij = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ij
	G = Fn3379(m, aN, b+68, -2147483647)
	a = m.M
	if G == ij {
		iE = aN
		goto bm
	}
	ik = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ik {
		goto bn
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = il
	if il != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bn:
	dq = *(*int32)(unsafe.Add(a, uint32(G)+4))
	na = m.G26
	if dq != na {
		goto dI
	}
	im = *(*int32)(unsafe.Add(a, uint32(G)))
	if im <= 1073741823 {
		goto dJ
	}
	R = G
P:
	ip = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = nn
	no = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = no
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	np = *(*int32)(unsafe.Add(a, uint32(R)+8))
	iq = *(*int32)(unsafe.Add(a, uint32(R)+16))
	bp = Fn3509(m, b+64, 3, np+24, iq<<25>>31+int32(uint32(iq)>>2)&7)
	a = m.M
	if bp == 0 {
		iE = R
		goto bm
	}
	ir = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ir {
		goto bo
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = is
	if is != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bp
	nq = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	ce = m.Env.PyObject_VectorcallMethod(m, nr, b+104, int32(-2147483646), int32(0))
	a = m.M
	it = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < it {
		goto bp
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = iu
	if iu != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bp:
	iv = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < iv {
		goto bq
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = iw
	if iw != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
bq:
	if ce != 0 {
		goto dK
	}
	iz = 0
	iA = cb
dL:
	iB = iz
	iC = 0
	iD = iA
	goto dq
br:
	if 1073741823 < dr {
		R = cd
		goto P
	}
	io = dr + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = io
	if io != 0 {
		R = cd
		goto P
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	R = cd
	goto P
dI:
	nb = m.G24
	if dq != nb {
		goto dM
	}
	nc = m.G24
	nd = *(*int32)(unsafe.Add(a, uint32(nc)+44))
	ne = m.T0[nd].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	cc = ne
bs:
	if cc != 0 {
		goto dN
	}
	ds = 0
	dt = G
	du = w
	dv = cb
	goto a6
dJ:
	in = im + 1
	*(*int32)(unsafe.Add(a, uint32(G))) = in
	cd = G
	dr = in
	goto br
dM:
	nf = m.G25
	if dq == nf {
		ng = m.G25
		nh = *(*int32)(unsafe.Add(a, uint32(ng)+44))
		ni = m.T0[nh].(func(*base.Module, int32) int32)(m, G)
		a = m.M
		cc = ni
		goto bs
	}
	nj = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[24])))
	nl = m.Env.PyObject_Format(m, G, nk)
	a = m.M
	cc = nl
	goto bs
dN:
	nm = *(*int32)(unsafe.Add(a, uint32(G)))
	cd = cc
	dr = nm
	goto br
dK:
	ix = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ix {
		goto bt
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = iy
	if iy != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
bt:
	ns = m.Env.PyThreadState_Get(m)
	a = m.M
	nt = *(*int32)(unsafe.Add(a, uint32(b)+156))
	nu = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn3409(m, ns, nt, w, nu)
	a = m.M
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cf
	iz = cf
	iA = 634
	goto dL
}
func Fn4539(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d7, kC, b, d8, bk, d9, cv, ea, cw, eb, cx, ec, kD, kE, cy, ed int32
	var cz, ee, cA, ef, bl, kF, kG, kH, kI, kJ, eg, eh, cB, cC, kK, cD int32
	var cE, am, an, kL, kM, kN, kO, ei, e, d, c, ej, cF, ek, ao, el int32
	var kP, kQ, kR, kS, cG, kT, cH, s, bm, em, en, eo, cI, ep, eq, er int32
	var kU, aG, kV, ap, kW, cJ, kX, kY, kZ, k0, t, k1, k2, k3, k4, k5 int32
	var cK, es, et, eu, bn, ev, ew, ex, bo, ey, ez, k6, k7, aH, k8, k9 int32
	var la, cL, bp, lb, eA, eB, cM, eC, eD, eE, o, lc, aI, ld, le, cN int32
	var lf, lg, lh, li, u, lj, lk, ll, lm, ln, cO, eF, eG, eH, eI, aq int32
	var eJ, eK, eL, lo, lp, aJ, lq, lr, ls, cP, bq, eM, eN, cQ, eO, eP int32
	var eQ, lt, aK, lu, ar, lv, cR, lw, lx, ly, lz, v, lA, lB, lC, lD int32
	var lE, cS, eR, eS, eT, br, eU, eV, eW, bs, eX, eY, eZ, lF, lG, aL int32
	var lH, lI, lJ, cT, bt, e0, e1, cU, e2, e3, e4, lK, aM, lL, as, lM int32
	var cV, lN, lO, lP, lQ, w, lR, lS, lT, lU, lV, cW, e5, e6, e7, bu int32
	var e8, e9, fa, bv, fb, fc, fd, lW, lX, aN, lY, lZ, l4, cX, bw, fe int32
	var ff, fg, cY, fh, fi, fj, l5, aO, l6, at, l7, cZ, l8, l9, ma, mb int32
	var x, mc, md, me, mf, mg, c0, fk, fl, fm, bx, fn, fo, fp, by, fq int32
	var fr, fs, mh, aP, mi, mj, mk, c1, bz, ft, fu, fv, fw, ml, aQ, mm int32
	var au, mn, c2, mo, mp, mq, mr, y, ms, mt, mu, mv, mw, c3, fx, fy int32
	var fz, fA, mx, my, bA, fB, fC, fD, bB, fE, fF, fG, bC, fH, fI, mz int32
	var mA, aR, mB, mC, mD, c4, bD, fJ, fK, fL, c5, fM, fN, fO, mE, aS int32
	var mF, av, mG, Q, fP, mH, bE, mI, mJ, fQ, mK, mL, fR, mM, mN, bF int32
	var c6, fS, fT, fU, c7, mO, mP, mQ, mR, z, mS, mT, mU, mV, mW, c8 int32
	var fV, fW, fX, mX, mY, mZ, fY, m0, m1, m2, fZ, bG, f0, f1, c9, f2 int32
	var m3, da, m4, aT, f3, f4, m5, m6, m7, f5, k, db, m8, f6, m9, na int32
	var nb, nc, nd, ne, nf, ng, nh, ni, nj, bH, A, p, nk, f7, nl, f8 int32
	var nm, nn, bI, f9, ga, no, bJ, np, nq, nr, gb, H, dc, gc, gd, ge int32
	var gf, ns, nt, gg, nu, nv, gh, gi, gj, gk, gl, gm, R, gn, gp, gq int32
	var gr, nw, nx, dd, de, gs, gt, gu, gv, gw, gx, aw, ny, nz, gy, nA int32
	var S, gz, nB, bK, gA, gB, df, gC, gD, gE, gF, gG, gH, gI, gJ, q int32
	var dg, gK, gL, gM, T, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, h int32
	var gX, bL, gY, gZ, g0, nC, g1, g2, nD, nE, g3, g4, bM, g5, g6, nF int32
	var dh, di, dj, g7, dk, g8, g9, dl, nG, ha, dm, hb, hc, B, I, nH int32
	var nI, hd, he, nJ, nK, nL, i, hf, nM, hg, nN, hh, nO, nP, U, aU int32
	var nQ, bN, nR, nS, nT, hi, C, hj, hk, dn, nU, hl, nV, nW, nX, nY int32
	var nZ, n0, n1, n2, n3, n4, n5, bO, V, D, do, n6, n7, n8, hm, hn int32
	var n9, oa, ob, dp, dq, dr, ds, ho, ax, ay, hp, hq, hr, hs, ht, hu int32
	var dt, oc, od, du, dv, hv, hw, dw, dx, dy, hx, hy, bP, bQ, oe, hz int32
	var of, W, hA, og, oh, oi, hB, hC, hD, hE, dz, hF, hG, hH, hI, hJ int32
	var aV, dA, hK, hL, hM, X, hN, aW, dB, aX, dC, J, hO, hP, hQ, hR int32
	var hS, hT, hU, hV, hW, hX, dD, Y, hY, bR, hZ, h0, h1, bS, h2, h3 int32
	var h4, dE, oj, ok, h5, bT, h6, h7, ol, aY, dF, h8, h9, ia, Z, ib int32
	var bU, ic, id, ie, bV, ig, ih, ii, dG, om, on, ij, bW, ik, il, oo int32
	var aZ, dH, dI, dJ, bX, dK, im, in, dL, dM, bY, bZ, b0, f, io, b1 int32
	var ip, iq, dN, b2, ir, is, it, j, iu, iv, op, oq, iw, ix, dO, iy int32
	var or, iz, dP, b3, dQ, E, aa, K, ab, a0, os, ot, iA, ou, dR, iB int32
	var dS, iC, iD, dT, b4, dU, iE, ov, ow, ox, dV, iF, iG, iH, iI, iJ int32
	var iK, iL, l, iM, iN, iO, iP, oy, oz, dW, b5, iQ, a1, iR, iS, iT int32
	var oA, oB, iU, iV, b6, iW, iX, oC, a2, iY, iZ, i0, i1, oD, ac, i2 int32
	var i3, i4, dX, oE, i5, oF, oG, oH, dY, i6, i7, F, G, i8, i9, ja int32
	var jb, jc, jd, je, dZ, az, aA, aB, aC, aD, aE, aF, jf, jg, jh, ji int32
	var jj, jk, jl, jm, jn, jo, jp, jq, jr, js, jt, ju, jv, jw, jx, jy int32
	var jz, jA, jB, jC, jD, jE, jF, jG, b7, b8, b9, ca, cb, cc, cd, ce int32
	var cf, cg, ch, ci, a3, L, N, a4, O, a5, P, a6, a7, a8, a9, ba int32
	var bb, jH, jI, cj, jJ, jK, ck, jL, jM, cl, jN, jO, jP, jQ, jR, jS int32
	var jT, jU, jV, jW, jX, d0, d1, bc, bd, d2, d3, be, bf, bg, jY, jZ int32
	var j0, j1, j2, j3, j4, j5, j6, j7, ad, ae, af, ag, ah, j8, j9, ai int32
	var aj, ak, al, ka, kb, kc, kd, r, ke, cm, kf, kg, kh, cn, ki, kj int32
	var kk, kl, km, kn, ko, d4, d5, d6, g, n, co, kp, kq, cp, kr, ks int32
	var cq, kt, ku, bh, cr, oI, oJ, oK, cs, kv, kw, ct, kx, ky, cu, kz int32
	var kA, kB, bi, bj int32
	var oL, oM, oN int64
	_, _ = kH, oK
	d7 = 0
	kC = m.G0
	b = kC - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	d8 = m.G1
	oL = *(*int64)(unsafe.Add(a, uint32(d8)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = oL
	oM = *(*int64)(unsafe.Add(a, uint32(d8)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = oM
	if l3 == d7 {
		goto aS
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bk < 0 {
		goto i
	}
	if bk == 0 {
		goto aS
	}
	d9 = l1 + l2<<2
	switch l2 {
	case 0:
		goto ca
	case 1:
		goto aT
	case 2:
		goto aU
	case 3:
		goto cb
	default:
	}
cc:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	bl = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bl + 77248
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bl + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bl + 27185
	kF = m.G10
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	kH = m.Env.PyErr_Format(m, kG, bl+122245, b)
	a = m.M
j:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ct == 0 {
		goto z
	}
	kx = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < kx {
		goto z
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = ky
	if ky != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
z:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cu == 0 {
		goto A
	}
	kz = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < kz {
		goto A
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = kA
	if kA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
A:
	kB = m.G1
	Fn4444(m, kB+77180, 453, kB+2932)
	a = m.M
	bi = b
	bj = 0
k:
	m.G0 = bi + 128
	return bj
i:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cs == 0 {
		goto j
	}
	kv = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < kv {
		goto j
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = kw
	if kw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
	goto j
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	cr = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cr + 77248
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cr + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cr + 27185
	oI = m.G10
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	oK = m.Env.PyErr_Format(m, oJ, cr+122245, b+32)
	a = m.M
	goto i
cd:
	bh = an + 2
	goto d
ce:
	bh = an + 3
	goto d
cf:
	bh = l2 + cC
	goto d
l:
	e = *(*int32)(unsafe.Add(a, uint32(b)+64))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ej
	cF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cF {
		ao = cF
		goto cg
	}
	ek = cF + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ek
	ao = ek
cg:
	el = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = kP
	kQ = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = kQ
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 120
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b + 124
	if ao < 1073741824 {
		goto ch
	}
	kR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+84))
	s = c + 4
	bm = kS
B:
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = em
	if bm&64 == em {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	en = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < en {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = en + 1
ci:
	eo = Fn4540(m, c, b+80, 2, b+68)
	a = m.M
	if eo == -1 {
		goto D
	}
	cI = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ep = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < ep {
		goto aV
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = eq
	if eq != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
aV:
	er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = er
	if eo == er {
		goto C
	}
	kU = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[35])))
	kV = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aG != kV {
		goto cj
	}
	kW = m.G5
	if ap != kW {
		goto m
	}
E:
	r = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ke = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ke {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ke + 1
ck:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if cm == 0 {
		goto F
	}
	kf = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < kf {
		goto F
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = kg
	if kg != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
F:
	kh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = kh
	cn = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if cn == kh {
		goto G
	}
	ki = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < ki {
		goto G
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = kj
	if kj != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	kk = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < kk {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = kk + 1
cl:
	kl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < kl {
		goto aW
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = km
	if km != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aW:
	kn = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < kn {
		g = b
		n = r
		goto b
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ko
	if ko != 0 {
		g = b
		n = r
		goto b
	}
	d4 = r
	d5 = b
	d6 = r
aX:
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
	g = d5
	n = d6
b:
	co = *(*int32)(unsafe.Add(a, uint32(g)+56))
	if co == 0 {
		goto H
	}
	kp = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < kp {
		goto H
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = kq
	if kq != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
H:
	cp = *(*int32)(unsafe.Add(a, uint32(g)+60))
	if cp == 0 {
		goto I
	}
	kr = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < kr {
		goto I
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = ks
	if ks != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
I:
	cq = *(*int32)(unsafe.Add(a, uint32(g)+64))
	if cq == 0 {
		bi = g
		bj = n
		goto k
	}
	kt = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < kt {
		bi = g
		bj = n
		goto k
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = ku
	if ku != 0 {
		bi = g
		bj = n
		goto k
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
	bi = g
	bj = n
	goto k
aY:
	eg = 3
	eh = l2 & eg
	if eh == eg {
		cE = l2
		goto cm
	}
	cB = b + 56 + l2<<2
	cC = 0
cn:
	kK = *(*int32)(unsafe.Add(a, uint32(cB)))
	if kK == 0 {
		goto cf
	}
	cD = cC + 1
	if eh^cD != 3 {
		cB = cB + 4
		cC = cD
		goto cn
	}
	cE = l2 + cD
cm:
	if uint32(l2) < 3 {
		goto l
	}
	am = b + 56 + cE<<2
	an = cE
co:
	kL = *(*int32)(unsafe.Add(a, uint32(am)))
	if kL == 0 {
		bh = an
		goto d
	}
	kM = *(*int32)(unsafe.Add(a, uint32(am+4)))
	if kM != 0 {
		goto cp
	}
	bh = an + 1
	goto d
ca:
	kI = m.G1
	kJ = Fn4485(m, l3, d9, b+80, b+56, l2, bk, kI+77248)
	a = m.M
	if kJ < 0 {
		goto i
	}
	goto aY
aS:
	if l2 != 3 {
		goto cc
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l1)))
	ed = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < ed {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = ed + 1
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < ee {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = ee + 1
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ef = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < ef {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = ef + 1
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cA
	goto l
aT:
	cx = *(*int32)(unsafe.Add(a, uint32(l1)))
	ec = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < ec {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = ec + 1
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cx
	kD = m.G1
	kE = Fn4485(m, l3, d9, b+80, b+56, l2, bk, kD+77248)
	a = m.M
	if kE < 0 {
		goto i
	}
	if 2 < uint32(l2) {
		goto l
	}
	goto aY
aU:
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < eb {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = eb + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cw
	goto aT
cb:
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < ea {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = ea + 1
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cv
	goto aU
cp:
	kN = *(*int32)(unsafe.Add(a, uint32(am+8)))
	if kN == 0 {
		goto cd
	}
	kO = *(*int32)(unsafe.Add(a, uint32(am+12)))
	if kO == 0 {
		goto ce
	}
	ei = an + 4
	if ei != 3 {
		am = am + 16
		an = ei
		goto co
	}
	goto l
ch:
	*(*int32)(unsafe.Add(a, uint32(c))) = ao + 1
	cG = c + 4
	kT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(kT)+84))
	if ao == 1073741823 {
		s = cG
		bm = cH
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		s = cG
		bm = cH
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	s = cG
	bm = cH
	goto B
n:
	if ai == 0 {
		goto J
	}
	ka = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ka {
		goto J
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = kb
	if kb != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
J:
	if ak == 0 {
		g = aj
		n = al
		goto b
	}
	kc = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < kc {
		g = aj
		n = al
		goto b
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = kd
	if kd != 0 {
		g = aj
		n = al
		goto b
	}
	d4 = ak
	d5 = aj
	d6 = al
	goto aX
e:
	j8 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < j8 {
		ai = ad
		aj = ae
		ak = af
		al = ah
		goto n
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = j9
	if j9 != 0 {
		ai = ad
		aj = ae
		ak = af
		al = ah
		goto n
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	ai = ad
	aj = ae
	ak = af
	al = ah
	goto n
aZ:
	if bd == 0 {
		goto K
	}
	jY = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < jY {
		goto K
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = jZ
	if jZ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
K:
	if be == 0 {
		goto L
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < j0 {
		goto L
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = j1
	if j1 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
L:
	if bc == 0 {
		goto M
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < j2 {
		goto M
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = j3
	if j3 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
M:
	if bf == 0 {
		goto N
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < j4 {
		goto N
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = j5
	if j5 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
N:
	if bg == 0 {
		goto O
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < j6 {
		goto O
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = j7
	if j7 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
O:
	if d2 == 0 {
		ai = d0
		aj = b
		ak = d1
		al = d3
		goto n
	}
	ad = d0
	ae = b
	af = d1
	ag = d2
	ah = d3
	goto e
f:
	jH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jH {
		goto a0
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jI
	if jI != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a0:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if cj == 0 {
		goto P
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < jJ {
		goto P
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = jK
	if jK != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
P:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ck == 0 {
		goto Q
	}
	jL = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < jL {
		goto Q
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = jM
	if jM != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
Q:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cl == 0 {
		goto R
	}
	jN = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < jN {
		goto R
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = jO
	if jO != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
R:
	if O == 0 {
		goto S
	}
	jP = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < jP {
		goto S
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = jQ
	if jQ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
S:
	if P == 0 {
		goto T
	}
	jR = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < jR {
		goto T
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = jS
	if jS != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
T:
	if L == 0 {
		goto U
	}
	jT = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < jT {
		goto U
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = jU
	if jU != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
U:
	if N == 0 {
		goto V
	}
	jV = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < jV {
		goto V
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = jW
	if jW != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
V:
	jX = m.G1
	Fn4444(m, jX+77180, a6, jX+2932)
	a = m.M
	d0 = a3
	d1 = a4
	bc = a5
	bd = a7
	d2 = a8
	d3 = 0
	be = a9
	bf = ba
	bg = bb
	goto aZ
o:
	a3 = b7
	L = b8
	N = b9
	a4 = ca
	O = 0
	a5 = cb
	P = cc
	a6 = cd
	a7 = ce
	a8 = cf
	a9 = cg
	ba = ch
	bb = ci
	goto f
a1:
	jG = 0
	b7 = jw
	b8 = jG
	b9 = jx
	ca = jy
	cb = jz
	cc = jG
	cd = jA
	ce = jB
	cf = jC
	cg = jD
	ch = jE
	ci = jF
	goto o
a2:
	jw = jn
	jx = 0
	jy = jo
	jz = jp
	jA = jq
	jB = jr
	jC = js
	jD = jt
	jE = ju
	jF = jv
	goto a1
a3:
	jn = jf
	jo = 0
	jp = jg
	jq = jh
	jr = ji
	js = jj
	jt = jk
	ju = jl
	jv = jm
	goto a2
c:
	jf = 0
	jg = az
	jh = aA
	ji = aB
	jj = aC
	jk = aD
	jl = aE
	jm = aF
	goto a3
a4:
	dZ = 0
	az = jb
	aA = jc
	aB = jd
	aC = dZ
	aD = je
	aE = dZ
	aF = dZ
	goto c
a5:
	jb = 0
	jc = i8
	jd = i9
	je = ja
	goto a4
a:
	i8 = F
	i9 = G
	ja = 0
	goto a5
C:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bn == 0 {
		goto W
	}
	ev = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ev {
		goto W
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = ew
	if ew != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
W:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ex
	bo = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bo == ex {
		goto X
	}
	ey = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ey {
		goto X
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = ez
	if ez != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	k6 = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k7
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b + 120
	if aH < 1073741824 {
		goto cw
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(s)))
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)+84))
	bp = k9
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if bp&64 != 0 {
		goto cx
	}
	lb = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aq = lb
a6:
	if aq == 0 {
		goto Z
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eJ {
		goto Z
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eK
	if eK != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	eL = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = lo
	lp = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = lp
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 124
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b + 120
	if aJ < 1073741824 {
		goto cy
	}
	lq = *(*int32)(unsafe.Add(a, uint32(s)))
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+84))
	bq = lr
aa:
	if bq&64 == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	eM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eM {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eM + 1
cz:
	eN = Fn4540(m, c, b+80, 2, b+68)
	a = m.M
	if eN == -1 {
		goto ac
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	eO = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < eO {
		goto a7
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = eP
	if eP != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
a7:
	eQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eQ
	if eN == eQ {
		goto ab
	}
	lt = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[37])))
	lu = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aK != lu {
		goto cA
	}
	lv = m.G5
	if ar != lv {
		goto p
	}
ad:
	f = *(*int32)(unsafe.Add(a, uint32(b)+124))
	io = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < io {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = io + 1
cB:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if b1 == 0 {
		goto ae
	}
	ip = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ip {
		goto ae
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = iq
	if iq != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
ae:
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dN
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if b2 == dN {
		goto af
	}
	ir = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < ir {
		goto af
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = is
	if is != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
af:
	it = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = it
	j = m.Env.PyList_New(m, it)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = j
	if j != 0 {
		goto cC
	}
	i8 = 466
	i9 = f
	ja = dN
	goto a5
a8:
	if eu != 0 {
		goto E
	}
	goto C
D:
	F = 458
	G = 0
	goto a
m:
	t = m.Env.PyObject_RichCompare(m, ap, aG, int32(2))
	a = m.M
	if t == 0 {
		goto D
	}
	k1 = m.G22
	if t == k1 {
		goto a9
	}
	k2 = m.G21
	if t == k2 {
		goto a9
	}
	k3 = m.G5
	if t != k3 {
		goto cD
	}
a9:
	k4 = m.G22
	cK = base.B2i32(t == k4)
cE:
	es = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < es {
		goto ba
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = et
	if et != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ba:
	if -1 < cK {
		eu = cK
		goto a8
	}
	goto D
cj:
	cJ = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	kX = m.G25
	if cJ == kX {
		goto m
	}
	kY = m.G24
	if cJ != kY {
		goto cF
	}
	if ap == aG {
		goto E
	}
	goto m
cF:
	kZ = m.G26
	if cJ != kZ {
		goto m
	}
	if ap == aG {
		goto E
	}
	k0 = m.Env.PyUnicode_Equal(m, ap, aG)
	a = m.M
	eu = base.B2i32(k0 != 0)
	goto a8
cD:
	k5 = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	cK = k5
	goto cE
cw:
	*(*int32)(unsafe.Add(a, uint32(c))) = aH + 1
	la = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(la)+84))
	if aH == 1073741823 {
		bp = cL
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		bp = cL
		goto Y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bp = cL
	goto Y
q:
	if ac == 0 {
		goto ag
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < i2 {
		goto ag
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = i3
	if i3 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ag:
	i4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = i4
	dX = m.Env.PyList_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dX
	if dX != 0 {
		goto cG
	}
	F = 461
	G = i4
	goto a
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	eA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eA {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eA + 1
cH:
	eB = Fn4540(m, c, b+80, 1, b+68)
	a = m.M
	if eB == -1 {
		goto ah
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b)+124))
	eC = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < eC {
		goto bb
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = eD
	if eD != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
bb:
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eE
	o = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if eB == eE {
		aq = o
		goto a6
	}
	lc = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[38])))
	ld = m.G5
	if aI != ld {
		goto cI
	}
	le = m.G5
	if o != le {
		goto r
	}
	ac = o
	goto q
bc:
	eI = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if eH != 0 {
		ac = eI
		goto q
	}
	aq = eI
	goto a6
ah:
	F = 460
	G = 0
	goto a
r:
	u = m.Env.PyObject_RichCompare(m, o, aI, int32(2))
	a = m.M
	if u == 0 {
		goto ah
	}
	lj = m.G22
	if u == lj {
		goto bd
	}
	lk = m.G21
	if u == lk {
		goto bd
	}
	ll = m.G5
	if u != ll {
		goto cJ
	}
bd:
	lm = m.G22
	cO = base.B2i32(u == lm)
cK:
	eF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eF {
		goto be
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eG
	if eG != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
be:
	if -1 < cO {
		eH = cO
		goto bc
	}
	goto ah
cI:
	cN = *(*int32)(unsafe.Add(a, uint32(o)+4))
	lf = m.G25
	if cN == lf {
		goto r
	}
	lg = m.G24
	if cN != lg {
		goto cL
	}
	if o == aI {
		ac = o
		goto q
	}
	goto r
cL:
	lh = m.G26
	if cN != lh {
		goto r
	}
	if o == aI {
		ac = o
		goto q
	}
	li = m.Env.PyUnicode_Equal(m, o, aI)
	a = m.M
	eH = base.B2i32(li != 0)
	goto bc
cJ:
	ln = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	cO = ln
	goto cK
cy:
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ + 1
	ls = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(ls)+84))
	if aJ == 1073741823 {
		bq = cP
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		bq = cP
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bq = cP
	goto aa
ab:
	br = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if br == 0 {
		goto ai
	}
	eU = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < eU {
		goto ai
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = eV
	if eV != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
ai:
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eW
	bs = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bs == eW {
		goto aj
	}
	eX = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < eX {
		goto aj
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = eY
	if eY != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	eZ = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = lF
	lG = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = lG
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 120
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b + 124
	if aL < 1073741824 {
		goto cM
	}
	lH = *(*int32)(unsafe.Add(a, uint32(s)))
	lI = *(*int32)(unsafe.Add(a, uint32(lH)+84))
	bt = lI
ak:
	if bt&64 == 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	e0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e0 {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e0 + 1
cN:
	e1 = Fn4540(m, c, b+80, 2, b+68)
	a = m.M
	if e1 == -1 {
		goto am
	}
	cU = *(*int32)(unsafe.Add(a, uint32(b)+116))
	e2 = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < e2 {
		goto bf
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = e3
	if e3 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
bf:
	e4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e4
	if e1 == e4 {
		goto al
	}
	lK = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[40])))
	lL = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aM != lL {
		goto cO
	}
	lM = m.G5
	if as != lM {
		goto s
	}
an:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ib = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ib {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ib + 1
cP:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bU == 0 {
		goto ao
	}
	ic = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < ic {
		goto ao
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = id
	if id != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
ao:
	ie = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ie
	bV = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bV == ie {
		goto ap
	}
	ig = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < ig {
		goto ap
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = ih
	if ih != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
	ii = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ii {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ii + 1
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	dG = 0
	om = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[41])))
	ij = m.Env.PyObject_VectorcallMethod(m, on, b+80, int32(-2147483645), dG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ij
	bW = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bW == dG {
		aZ = ij
		goto cR
	}
	ik = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < ik {
		goto bg
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = il
	if il != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
bg:
	oo = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aZ = oo
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if aZ != 0 {
		goto cS
	}
	dH = 474
	dI = dG
	dJ = Z
bh:
	bX = 0
	az = bX
	aA = dH
	aB = dI
	aC = dJ
	aD = bX
	aE = bX
	aF = bX
	goto c
bi:
	if eT != 0 {
		goto ad
	}
	goto ab
ac:
	F = 462
	G = 0
	goto a
p:
	v = m.Env.PyObject_RichCompare(m, ar, aK, int32(2))
	a = m.M
	if v == 0 {
		goto ac
	}
	lA = m.G22
	if v == lA {
		goto bj
	}
	lB = m.G21
	if v == lB {
		goto bj
	}
	lC = m.G5
	if v != lC {
		goto cT
	}
bj:
	lD = m.G22
	cS = base.B2i32(v == lD)
cU:
	eR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eR {
		goto bk
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eS
	if eS != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bk:
	if -1 < cS {
		eT = cS
		goto bi
	}
	goto ac
cA:
	cR = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	lw = m.G25
	if cR == lw {
		goto p
	}
	lx = m.G24
	if cR != lx {
		goto cV
	}
	if ar == aK {
		goto ad
	}
	goto p
cV:
	ly = m.G26
	if cR != ly {
		goto p
	}
	if ar == aK {
		goto ad
	}
	lz = m.Env.PyUnicode_Equal(m, ar, aK)
	a = m.M
	eT = base.B2i32(lz != 0)
	goto bi
cT:
	lE = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	cS = lE
	goto cU
cM:
	*(*int32)(unsafe.Add(a, uint32(c))) = aL + 1
	lJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(lJ)+84))
	if aL == 1073741823 {
		bt = cT
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		bt = cT
		goto ak
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bt = cT
	goto ak
t:
	ad = bY
	ae = b
	af = 0
	ag = bZ
	ah = b0
	goto e
aq:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bY = 0
	bZ = dL
	b0 = dM
	goto t
cS:
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dK
	im = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < im {
		bY = dK
		bZ = Z
		b0 = aZ
		goto t
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = in
	if in != 0 {
		ad = dK
		ae = b
		af = 0
		ag = Z
		ah = aZ
		goto e
	}
	dL = Z
	dM = aZ
	goto aq
al:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bu == 0 {
		goto ar
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < e8 {
		goto ar
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = e9
	if e9 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
ar:
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fa
	bv = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bv == fa {
		goto as
	}
	fb = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fb {
		goto as
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = fc
	if fc != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	fd = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = lW
	lX = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = lX
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 124
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b + 120
	if aN < 1073741824 {
		goto cW
	}
	lY = *(*int32)(unsafe.Add(a, uint32(s)))
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)+84))
	bw = lZ
at:
	fe = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fe
	if bw&64 == fe {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	ff = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ff {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ff + 1
cX:
	fg = Fn4540(m, c, b+80, 2, b+68)
	a = m.M
	if fg == -1 {
		goto av
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b)+116))
	fh = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < fh {
		goto bl
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = fi
	if fi != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
bl:
	fj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fj
	if fg == fj {
		goto au
	}
	l5 = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[42])))
	l6 = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aO != l6 {
		goto cY
	}
	l7 = m.G5
	if at != l7 {
		goto u
	}
aw:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+124))
	hY = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hY {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = hY + 1
cZ:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bR == 0 {
		goto ax
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < hZ {
		goto ax
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = h0
	if h0 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
ax:
	h1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h1
	bS = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bS == h1 {
		goto ay
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < h2 {
		goto ay
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = h3
	if h3 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	h4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h4 {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = h4 + 1
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	dE = 0
	oj = m.G1
	ok = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[41])))
	h5 = m.Env.PyObject_VectorcallMethod(m, ok, b+80, int32(-2147483645), dE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = h5
	bT = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bT == dE {
		aY = h5
		goto c1
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < h6 {
		goto bm
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = h7
	if h7 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
bm:
	ol = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aY = ol
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if aY != 0 {
		goto c2
	}
	dH = 477
	dI = dE
	dJ = Y
	goto bh
bn:
	if e7 != 0 {
		goto an
	}
	goto al
am:
	F = 472
	G = 0
	goto a
s:
	w = m.Env.PyObject_RichCompare(m, as, aM, int32(2))
	a = m.M
	if w == 0 {
		goto am
	}
	lR = m.G22
	if w == lR {
		goto bo
	}
	lS = m.G21
	if w == lS {
		goto bo
	}
	lT = m.G5
	if w != lT {
		goto c3
	}
bo:
	lU = m.G22
	cW = base.B2i32(w == lU)
c4:
	e5 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < e5 {
		goto bp
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = e6
	if e6 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bp:
	if -1 < cW {
		e7 = cW
		goto bn
	}
	goto am
cO:
	cV = *(*int32)(unsafe.Add(a, uint32(as)+4))
	lN = m.G25
	if cV == lN {
		goto s
	}
	lO = m.G24
	if cV != lO {
		goto c5
	}
	if as == aM {
		goto an
	}
	goto s
c5:
	lP = m.G26
	if cV != lP {
		goto s
	}
	if as == aM {
		goto an
	}
	lQ = m.Env.PyUnicode_Equal(m, as, aM)
	a = m.M
	e7 = base.B2i32(lQ != 0)
	goto bn
c3:
	lV = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	cW = lV
	goto c4
cW:
	*(*int32)(unsafe.Add(a, uint32(c))) = aN + 1
	l4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(l4)+84))
	if aN == 1073741823 {
		bw = cX
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	if aN != 0 {
		bw = cX
		goto at
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bw = cX
	goto at
au:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bx == 0 {
		goto az
	}
	fn = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fn {
		goto az
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = fo
	if fo != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
az:
	fp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fp
	by = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if by == fp {
		goto aA
	}
	fq = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fq {
		goto aA
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = fr
	if fr != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	fs = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = mh
	oN = *(*int64)(unsafe.Add(a, uint32(fs)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = oN
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b + 116
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 120
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b + 124
	if aP < 1073741824 {
		goto c6
	}
	mi = *(*int32)(unsafe.Add(a, uint32(s)))
	mj = *(*int32)(unsafe.Add(a, uint32(mi)+84))
	bz = mj
aB:
	if bz&64 == 0 {
		goto aC
	}
	ft = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ft {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ft + 1
c7:
	fu = Fn4540(m, c, b+80, 3, b+68)
	a = m.M
	if fu == -1 {
		dC = c
		goto aD
	}
	fv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fv {
		goto bq
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fw
	if fw != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bq:
	if fu == 0 {
		goto aC
	}
	ml = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[44])))
	mm = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aQ != mm {
		goto c8
	}
	mn = m.G5
	if au != mn {
		goto v
	}
aE:
	mx = m.G22
	my = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if mx == my {
		goto c9
	}
aC:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bA == 0 {
		goto aF
	}
	fB = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < fB {
		goto aF
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = fC
	if fC != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
aF:
	fD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fD
	bB = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bB == fD {
		goto aG
	}
	fE = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < fE {
		goto aG
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = fF
	if fF != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
aG:
	fG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fG
	bC = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bC == fG {
		goto aH
	}
	fH = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < fH {
		goto aH
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = fI
	if fI != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	mz = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = mA
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b + 116
	if aR < 1073741824 {
		goto da
	}
	mB = *(*int32)(unsafe.Add(a, uint32(s)))
	mC = *(*int32)(unsafe.Add(a, uint32(mB)+84))
	bD = mC
aI:
	fJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fJ
	if bD&64 == fJ {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	fK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fK {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fK + 1
db:
	fL = Fn4540(m, c, b+80, 1, b+68)
	a = m.M
	if fL == -1 {
		goto g
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	fM = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < fM {
		goto br
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = fN
	if fN != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
br:
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fO
	if fL == fO {
		goto aJ
	}
	mE = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[45])))
	mF = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aS != mF {
		goto dc
	}
	mG = m.G5
	if av != mG {
		goto w
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(b)+116))
	gX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gX {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = gX + 1
	bL = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bL == 0 {
		goto x
	}
	gY = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < gY {
		goto x
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = gZ
	if gZ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h
	g0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < g0 {
		g1 = h
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = g0 + 1
	nC = *(*int32)(unsafe.Add(a, uint32(b)+120))
	g1 = nC
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g1
	g2 = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = nD
	nE = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[47])))
	g3 = 0
	g4 = m.Env.PyObject_VectorcallMethod(m, nE, b+80, int32(-2147483646), g3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g4
	bM = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bM == g3 {
		dh = g4
		goto de
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < g5 {
		goto bs
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = g6
	if g6 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
bs:
	nF = *(*int32)(unsafe.Add(a, uint32(b)+116))
	dh = nF
de:
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = di
	if dh == di {
		dB = di
		goto aK
	}
	dj = 0
	g7 = Fn4505(m, dh, 1, dj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g7
	if g7 == dj {
		dB = dj
		goto aK
	}
	dk = *(*int32)(unsafe.Add(a, uint32(b)+116))
	g8 = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < g8 {
		goto bt
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = g9
	if g9 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
bt:
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dl
	nG = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ha = m.Env.PyObject_Repr(m, nG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ha
	if ha == dl {
		dB = dl
		goto aK
	}
	dm = *(*int32)(unsafe.Add(a, uint32(b)+120))
	hb = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < hb {
		goto bu
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = hc
	if hc != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
bu:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = B
	I = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = B
	nH = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[48])))
	hd = Fn4437(m, nI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = hd
	he = 483
	if hd == B {
		hN = B
		goto bv
	}
	nJ = m.G5
	if I != nJ {
		i = I
		goto df
	}
	nK = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[49])))
	i = nL
df:
	hf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hf {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = hf + 1
dg:
	nM = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[50])))
	nN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(nN)+72))
	if hh == 0 {
		goto dh
	}
	nO = m.T0[hh].(func(*base.Module, int32, int32) int32)(m, d, hg)
	a = m.M
	U = nO
di:
	if U != 0 {
		goto dj
	}
	aU = 0
	hO = h
	hP = I
	hQ = i
	hR = aU
	hS = 485
	hT = B
	hU = aU
	hV = aU
	hW = aU
	hX = aU
dk:
	dD = 0
	a3 = hO
	L = dD
	N = dD
	a4 = hP
	O = hQ
	a5 = hR
	P = dD
	a6 = hS
	a7 = hT
	a8 = hU
	a9 = hV
	ba = hW
	bb = hX
	goto f
bw:
	if fm != 0 {
		goto aw
	}
	goto au
av:
	F = 475
	G = 0
	goto a
u:
	x = m.Env.PyObject_RichCompare(m, at, aO, int32(2))
	a = m.M
	if x == 0 {
		goto av
	}
	mc = m.G22
	if x == mc {
		goto bx
	}
	md = m.G21
	if x == md {
		goto bx
	}
	me = m.G5
	if x != me {
		goto dl
	}
bx:
	mf = m.G22
	c0 = base.B2i32(x == mf)
dm:
	fk = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fk {
		goto by
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fl
	if fl != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
by:
	if -1 < c0 {
		fm = c0
		goto bw
	}
	goto av
cY:
	cZ = *(*int32)(unsafe.Add(a, uint32(at)+4))
	l8 = m.G25
	if cZ == l8 {
		goto u
	}
	l9 = m.G24
	if cZ != l9 {
		goto dn
	}
	if at == aO {
		goto aw
	}
	goto u
dn:
	ma = m.G26
	if cZ != ma {
		goto u
	}
	if at == aO {
		goto aw
	}
	mb = m.Env.PyUnicode_Equal(m, at, aO)
	a = m.M
	fm = base.B2i32(mb != 0)
	goto bw
dl:
	mg = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	c0 = mg
	goto dm
c6:
	*(*int32)(unsafe.Add(a, uint32(c))) = aP + 1
	mk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(mk)+84))
	if aP == 1073741823 {
		bz = c1
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		bz = c1
		goto aB
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bz = c1
	goto aB
aD:
	J = 0
	hO = J
	hP = J
	hQ = dC
	hR = J
	hS = 478
	hT = J
	hU = J
	hV = J
	hW = J
	hX = J
	goto dk
aJ:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bG == 0 {
		goto aL
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < f0 {
		goto aL
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = f1
	if f1 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
aL:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c9
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c9
	f2 = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[51])))
	da = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[48])))
	m4 = *(*int32)(unsafe.Add(a, uint32(da)+12))
	aT = m.Env.X_PyDict_GetItem_KnownHash(m, m3, da, m4)
	a = m.M
	if aT == c9 {
		goto do
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < f3 {
		k = aT
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = f3 + 1
	k = aT
bz:
	db = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m8 = m.G26
	if db != m8 {
		goto dp
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < f6 {
		p = e
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = f6 + 1
	p = e
bA:
	nk = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[50])))
	nl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f8 = *(*int32)(unsafe.Add(a, uint32(nl)+72))
	if f8 == 0 {
		goto dq
	}
	nm = m.T0[f8].(func(*base.Module, int32, int32) int32)(m, d, f7)
	a = m.M
	bI = nm
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bI
	f9 = 490
	ga = 0
	if bI == ga {
		goto aM
	}
	no = m.G1
	bJ = m.Env.PyObject_Repr(m, bI)
	a = m.M
	if bJ == 0 {
		goto aM
	}
	np = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[52])))
	nq = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	nr = m.G26
	if nq == nr {
		H = bJ
		goto ds
	}
	gb = Fn4486(m, bJ, np)
	a = m.M
	if gb == 0 {
		goto aM
	}
	H = gb
ds:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+120))
	gc = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < gc {
		goto bB
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = gd
	if gd != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
bB:
	ge = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ge
	gf = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ns
	nt = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = nt
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	gg = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	nu = *(*int32)(unsafe.Add(a, uint32(p)+8))
	nv = *(*int32)(unsafe.Add(a, uint32(H)+8))
	gh = *(*int32)(unsafe.Add(a, uint32(H)+16))
	gi = 25
	gj = 31
	gk = 2
	gl = 7
	gm = Fn4523(m, b+80, 4, nu+nv+37, gh<<(uint(gi)%32)>>(uint(gj)%32)+int32(uint32(gh)>>(uint(gk)%32))&gl|(gg<<(uint(gi)%32)>>(uint(gj)%32)+int32(uint32(gg)>>(uint(gk)%32))&gl))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gm
	if gm != 0 {
		goto dt
	}
	R = 0
	b7 = R
	b8 = H
	b9 = p
	ca = R
	cb = R
	cc = k
	cd = f9
	ce = R
	cf = R
	cg = ge
	ch = R
	ci = R
	goto o
du:
	if fZ != 0 {
		goto h
	}
	goto aJ
g:
	F = 481
	G = 0
	goto a
bC:
	if fX != 0 {
		goto h
	}
	mX = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(b)+116))
	mZ = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[55])))
	fY = Fn4506(m, mY, mZ)
	a = m.M
	if fY < 0 {
		goto g
	}
	if fY != 0 {
		goto h
	}
	m0 = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	m2 = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[56])))
	fZ = Fn4506(m, m1, m2)
	a = m.M
	if -1 < fZ {
		goto du
	}
	goto g
w:
	z = m.Env.PyObject_RichCompare(m, av, aS, int32(2))
	a = m.M
	if z == 0 {
		goto g
	}
	mS = m.G22
	if z == mS {
		goto bD
	}
	mT = m.G21
	if z == mT {
		goto bD
	}
	mU = m.G5
	if z != mU {
		goto dv
	}
bD:
	mV = m.G22
	c8 = base.B2i32(z == mV)
dw:
	fV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fV {
		goto bE
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fW
	if fW != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bE:
	if c8 < 0 {
		goto g
	}
	fX = c8
	goto bC
dc:
	c7 = *(*int32)(unsafe.Add(a, uint32(av)+4))
	mO = m.G25
	if c7 == mO {
		goto w
	}
	mP = m.G24
	if c7 != mP {
		goto dx
	}
	if av == aS {
		goto h
	}
	goto w
c9:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+116))
	fP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fP {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = fP + 1
dy:
	mH = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn4428(m, mH)
	a = m.M
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bE
	mI = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn4428(m, mI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bE
	mJ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn4428(m, mJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	fQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fQ {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fQ + 1
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	mK = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[41])))
	fR = 0
	mM = m.Env.PyObject_VectorcallMethod(m, mL, b+80, int32(-2147483645), fR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = mM
	mN = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn4428(m, mN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fR
	bF = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bF != 0 {
		goto dA
	}
	dH = 480
	dI = bE
	dJ = Q
	goto bh
bF:
	if fA == 0 {
		goto aC
	}
	goto aE
v:
	y = m.Env.PyObject_RichCompare(m, au, aQ, int32(2))
	a = m.M
	if y != 0 {
		goto dB
	}
	dC = 0
	goto aD
c8:
	c2 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	mo = m.G25
	if c2 == mo {
		goto v
	}
	mp = m.G24
	if c2 != mp {
		goto dC
	}
	if au == aQ {
		goto aE
	}
	goto v
dC:
	mq = m.G26
	if c2 != mq {
		goto v
	}
	if au == aQ {
		goto aE
	}
	mr = m.Env.PyUnicode_Equal(m, au, aQ)
	a = m.M
	fA = base.B2i32(mr != 0)
	goto bF
dB:
	ms = m.G22
	if y == ms {
		goto bG
	}
	mt = m.G21
	if y == mt {
		goto bG
	}
	mu = m.G5
	if y != mu {
		goto dD
	}
bG:
	mv = m.G22
	c3 = base.B2i32(y == mv)
dE:
	fx = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fx {
		goto bH
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fy
	if fy != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bH:
	fz = 0
	if c3 < fz {
		dC = fz
		goto aD
	}
	fA = c3
	goto bF
dD:
	mw = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	c3 = mw
	goto dE
da:
	*(*int32)(unsafe.Add(a, uint32(c))) = aR + 1
	mD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(mD)+84))
	if aR == 1073741823 {
		bD = c4
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	if aR != 0 {
		bD = c4
		goto aI
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bD = c4
	goto aI
dA:
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c6
	fS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fS {
		bY = c6
		bZ = Q
		b0 = bF
		goto t
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fT
	fU = 0
	if fT == fU {
		dL = Q
		dM = bF
		goto aq
	}
	ad = c6
	ae = b
	af = fU
	ag = Q
	ah = bF
	goto e
dx:
	mQ = m.G26
	if c7 != mQ {
		goto w
	}
	if av == aS {
		goto h
	}
	mR = m.Env.PyUnicode_Equal(m, av, aS)
	a = m.M
	fX = base.B2i32(mR != 0)
	goto bC
dv:
	mW = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	c8 = mW
	goto dw
do:
	f4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f4 == 0 {
		goto dF
	}
	m5 = m.G13
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	m7 = m.Env.PyErr_GivenExceptionMatches(m, f4, m6)
	a = m.M
	if m7 == 0 {
		goto dG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dF:
	f5 = Fn4446(m, da)
	a = m.M
	if f5 != 0 {
		k = f5
		goto bz
	}
dG:
	F = 489
	G = 0
	goto a
bI:
	b7 = gN
	b8 = 0
	b9 = gO
	ca = gP
	cb = gQ
	cc = k
	cd = gR
	ce = gS
	cf = gT
	cg = gU
	ch = gV
	ci = gW
	goto o
dp:
	m9 = m.G24
	if db != m9 {
		goto dH
	}
	na = m.G24
	nb = *(*int32)(unsafe.Add(a, uint32(na)+44))
	nc = m.T0[nb].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	bH = nc
bJ:
	if bH != 0 {
		p = bH
		goto bA
	}
	A = 0
	gN = A
	gO = A
	gP = A
	gQ = A
	gR = 490
	gS = A
	gT = A
	gU = A
	gV = A
	gW = A
	goto bI
dH:
	nd = m.G25
	if db == nd {
		ne = m.G25
		nf = *(*int32)(unsafe.Add(a, uint32(ne)+44))
		ng = m.T0[nf].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		bH = ng
		goto bJ
	}
	nh = m.G1
	ni = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[52])))
	nj = m.Env.PyObject_Format(m, e, ni)
	a = m.M
	bH = nj
	goto bJ
dq:
	nn = m.Env.PyObject_GetAttr(m, d, f7)
	a = m.M
	bI = nn
	goto dr
aM:
	T = 0
	gN = T
	gO = p
	gP = T
	gQ = T
	gR = f9
	gS = ga
	gT = T
	gU = T
	gV = T
	gW = T
	goto bI
dt:
	gn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gn {
		goto bK
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gp
	if gp != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bK:
	gq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gq {
		goto bL
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gr
	if gr != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bL:
	nw = *(*int32)(unsafe.Add(a, uint32(k)+4))
	nx = m.G27
	if nw == nx {
		goto dI
	}
	gw = b + 72
	gx = -2147483647
	aw = k
dJ:
	ny = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ny
	nz = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = nz
	gy = m.G1
	nA = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = nA
	S = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[58])))
	if S != 0 {
		goto dK
	}
	gJ = aw
dL:
	q = 0
	b7 = q
	b8 = q
	b9 = q
	ca = q
	cb = q
	cc = gJ
	cd = 489
	ce = q
	cf = q
	cg = q
	ch = q
	ci = q
	goto o
dI:
	dd = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(k)+8))
	gs = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < gs {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = gs + 1
dM:
	gt = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < gt {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = gt + 1
dN:
	gu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gu {
		goto bM
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gv
	if gv != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bM:
	gw = b + 68
	gx = 2
	aw = de
	goto dJ
dO:
	Fn4495(m, gI)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, uint32(b)+116))
	gK = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < gK {
		goto bN
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = gL
	if gL != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
bN:
	gM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gM
	F = 489
	G = gM
	goto a
dK:
	gz = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gz {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = gz + 1
dP:
	nB = m.Env.PyObject_Vectorcall(m, aw, gw, gx, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = nB
	bK = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bK == 0 {
		goto aN
	}
	gA = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < gA {
		goto aN
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = gB
	if gB != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	df = *(*int32)(unsafe.Add(a, uint32(b)+120))
	gC = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < gC {
		goto bO
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = gD
	if gD != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	gE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gE {
		goto bP
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gF
	if gF != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bP:
	gG = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < gG {
		goto bQ
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = gH
	if gH != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bQ:
	gI = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if gI != 0 {
		goto dO
	}
	gJ = 0
	goto dL
aK:
	aX = 0
	jf = h
	jg = aX
	jh = 482
	ji = dB
	jj = aX
	jk = aX
	jl = aX
	jm = aX
	goto a3
bv:
	aW = 0
	jn = h
	jo = I
	jp = aW
	jq = he
	jr = hN
	js = aW
	jt = aW
	ju = aW
	jv = aW
	goto a2
dh:
	nP = m.Env.PyObject_GetAttr(m, d, hg)
	a = m.M
	U = nP
	goto di
dj:
	nQ = m.G1
	bN = m.Env.PyObject_Repr(m, U)
	a = m.M
	if bN == 0 {
		goto bR
	}
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[52])))
	nS = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	nT = m.G26
	if nS == nT {
		C = bN
		goto dQ
	}
	hi = Fn4486(m, bN, nR)
	a = m.M
	if hi == 0 {
		goto bR
	}
	C = hi
dQ:
	hj = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hj {
		goto bS
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hk
	if hk != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bS:
	dn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	nU = m.G26
	if dn != nU {
		goto dR
	}
	hl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hl {
		D = e
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = hl + 1
	D = e
bT:
	do = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = n6
	n7 = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n7
	n8 = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n8
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	hm = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	hn = *(*int32)(unsafe.Add(a, uint32(C)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	n9 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	oa = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ob = *(*int32)(unsafe.Add(a, uint32(D)+8))
	dp = 25
	dq = 31
	dr = 2
	ds = 7
	ho = *(*int32)(unsafe.Add(a, uint32(D)+16))
	ax = Fn4523(m, b+80, 6, n9+oa+ob+60, hn<<(uint(dp)%32)>>(uint(dq)%32)+int32(uint32(hn)>>(uint(dr)%32))&ds|(hm<<(uint(dp)%32)>>(uint(dq)%32)+int32(uint32(hm)>>(uint(dr)%32))&ds)|(ho<<(uint(dp)%32)>>(uint(dq)%32)+int32(uint32(ho)>>(uint(dr)%32))&ds))
	a = m.M
	if ax != 0 {
		goto dS
	}
	ay = 0
	a3 = h
	L = C
	N = ay
	a4 = I
	O = i
	a5 = ay
	P = D
	a6 = 484
	a7 = B
	a8 = ay
	a9 = ay
	ba = ay
	bb = ay
	goto f
bR:
	X = 0
	a3 = h
	L = X
	N = X
	a4 = I
	O = i
	a5 = X
	P = U
	a6 = 485
	a7 = B
	a8 = X
	a9 = X
	ba = X
	bb = X
	goto f
dR:
	nV = m.G24
	if dn != nV {
		goto dT
	}
	nW = m.G24
	nX = *(*int32)(unsafe.Add(a, uint32(nW)+44))
	nY = m.T0[nX].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	bO = nY
bU:
	if bO != 0 {
		D = bO
		goto bT
	}
	V = 0
	a3 = h
	L = C
	N = V
	a4 = I
	O = i
	a5 = V
	P = V
	a6 = 485
	a7 = B
	a8 = V
	a9 = V
	ba = V
	bb = V
	goto f
dT:
	nZ = m.G25
	if dn == nZ {
		n0 = m.G25
		n1 = *(*int32)(unsafe.Add(a, uint32(n0)+44))
		n2 = m.T0[n1].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		bO = n2
		goto bU
	}
	n3 = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[52])))
	n5 = m.Env.PyObject_Format(m, e, n4)
	a = m.M
	bO = n5
	goto bU
dS:
	hp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hp {
		goto bV
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hq
	if hq != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bV:
	hr = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hr {
		goto bW
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hs
	if hs != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bW:
	ht = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ht {
		goto bX
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hu
	if hu != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bX:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+124))
	oc = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	od = m.G27
	if oc == od {
		goto dU
	}
	bP = b + 72
	bQ = -2147483647
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ax
	oe = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = oe
	hz = m.G1
	of = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = of
	W = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[58])))
	if W == 0 {
		hJ = ax
		goto dV
	}
	hA = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hA {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = hA + 1
dW:
	og = *(*int32)(unsafe.Add(a, uint32(b)+124))
	oh = m.Env.PyObject_Vectorcall(m, og, bP, bQ, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = oh
	oi = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn4428(m, oi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	hB = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hB {
		goto bY
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hC
	if hC != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bY:
	hD = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hD {
		goto bZ
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hE
	if hE != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bZ:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+124))
	hF = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < hF {
		goto b0
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = hG
	if hG != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
b0:
	hH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if hI != 0 {
		goto dX
	}
	hJ = hH
dV:
	aV = 0
	jw = h
	jx = hJ
	jy = I
	jz = aV
	jA = he
	jB = B
	jC = aV
	jD = aV
	jE = aV
	jF = aV
	goto a1
dU:
	du = *(*int32)(unsafe.Add(a, uint32(dt)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(dt)+8))
	hv = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < hv {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = hv + 1
dY:
	hw = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < hw {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = hw + 1
dZ:
	dw = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dv
	dx = 2
	dy = b + 68
	hx = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < hx {
		bP = dy
		bQ = dx
		goto aO
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = hy
	if hy != 0 {
		bP = dy
		bQ = dx
		goto aO
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
	bP = dy
	bQ = dx
	goto aO
dX:
	Fn4495(m, hI)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, uint32(b)+116))
	hK = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < hK {
		goto b1
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = hL
	if hL != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
b1:
	hM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hM
	hN = hM
	goto bv
c2:
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dF
	h8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h8 {
		bY = dF
		bZ = Y
		b0 = aY
		goto t
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h9
	ia = 0
	if h9 == ia {
		dL = Y
		dM = aY
		goto aq
	}
	ad = dF
	ae = b
	af = ia
	ag = Y
	ah = aY
	goto e
cC:
	iu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = iu
	iv = *(*int32)(unsafe.Add(a, uint32(f)+4))
	op = m.G28
	if iv == op {
		goto d0
	}
	oq = m.G29
	if iv != oq {
		goto d1
	}
d0:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f
	iw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < iw {
		dP = 0
		b3 = iu
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = iw + 1
	ix = 0
	dP = ix
	b3 = ix
b2:
	dQ = 0
	E = dQ
	aa = dQ
	K = dQ
	ab = dP
d2:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if b3 != 0 {
		goto d3
	}
	os = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	ot = m.G28
	iA = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	if os != ot {
		goto d4
	}
	if iA <= ab {
		goto y
	}
	ou = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	dR = *(*int32)(unsafe.Add(a, uint32(ou+ab<<2)))
	iB = *(*int32)(unsafe.Add(a, uint32(dR)))
	if iB < 1073741824 {
		iD = iB
		dT = dR
		goto b3
	}
	b4 = dR
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b4
	l = b4
	iM = ab + 1
d5:
	if aa == 0 {
		goto aP
	}
	iN = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < iN {
		goto aP
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = iO
	if iO != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aP:
	iP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = iP
	oy = *(*int32)(unsafe.Add(a, uint32(l)+4))
	oz = int32(*(*uint8)(unsafe.Add(a, uint32(oy)+87)))
	if oz&4 == iP {
		goto d6
	}
	dW = 0
	b5 = Fn4505(m, l, dW, dW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b5
	if b5 != 0 {
		goto d7
	}
	az = l
	aA = 468
	aB = f
	aC = dW
	aD = j
	aE = K
	aF = E
	goto c
b5:
	jb = iy
	jc = 467
	jd = f
	je = j
	goto a4
d1:
	dO = m.Env.PyObject_GetIter(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dO
	iy = 0
	if dO == iy {
		goto b5
	}
	or = *(*int32)(unsafe.Add(a, uint32(dO)+4))
	iz = *(*int32)(unsafe.Add(a, uint32(or)+112))
	if iz == 0 {
		goto b5
	}
	dP = -1
	b3 = iz
	goto b2
d8:
	az = l
	aA = 470
	aB = f
	aC = i1
	aD = j
	aE = a1
	aF = a2
	goto c
y:
	dV = *(*int32)(unsafe.Add(a, uint32(b)+124))
	iF = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < iF {
		goto b6
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = iG
	if iG != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
b6:
	iH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = iH
	iI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < iI {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = iI + 1
d9:
	iJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iJ {
		goto b7
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = iK
	if iK != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b7:
	iL = 0
	d0 = iL
	d1 = iH
	bc = aa
	bd = f
	d2 = iL
	d3 = j
	be = j
	bf = K
	bg = E
	goto aZ
d3:
	dU = m.T0[b3].(func(*base.Module, int32) int32)(m, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dU
	if dU != 0 {
		l = dU
		iM = ab
		goto d5
	}
	iE = m.Env.PyErr_Occurred(m)
	a = m.M
	if iE == 0 {
		goto y
	}
	ov = m.G18
	ow = *(*int32)(unsafe.Add(a, uint32(ov)))
	ox = Fn4501(m, iE, ow)
	a = m.M
	if ox != 0 {
		goto ea
	}
	az = aa
	aA = 467
	aB = f
	aC = 0
	aD = j
	aE = K
	aF = E
	goto c
b3:
	*(*int32)(unsafe.Add(a, uint32(dT))) = iD + 1
	b4 = dT
	goto b4
d4:
	if iA <= ab {
		goto y
	}
	dS = *(*int32)(unsafe.Add(a, uint32(a0+ab<<2+16)))
	iC = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < iC {
		b4 = dS
		goto b4
	}
	iD = iC
	dT = dS
	goto b3
ea:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
b8:
	if K == 0 {
		goto aQ
	}
	iR = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < iR {
		goto aQ
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = iS
	if iS != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	iT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iT {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = iT + 1
eb:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	oA = m.G1
	oB = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[41])))
	iU = 0
	iV = m.Env.PyObject_VectorcallMethod(m, oB, b+80, int32(-2147483645), iU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = iV
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if b6 == iU {
		a2 = iV
		goto ec
	}
	iW = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < iW {
		goto b9
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = iX
	if iX != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
b9:
	oC = *(*int32)(unsafe.Add(a, uint32(b)+120))
	a2 = oC
ec:
	iY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = iY
	if a2 != 0 {
		goto ed
	}
	az = l
	aA = 469
	aB = f
	aC = iY
	aD = j
	aE = a1
	aF = E
	goto c
d6:
	iQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < iQ {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = iQ + 1
ee:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l
	a1 = l
	goto b8
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b5
	a1 = b5
	goto b8
ed:
	if E == 0 {
		goto aR
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < iZ {
		goto aR
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = i0
	if i0 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aR:
	i1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = i1
	oD = m.Env.PyList_Extend(m, j, a2)
	a = m.M
	if oD != -1 {
		E = a2
		aa = l
		K = a1
		ab = iM
		goto d2
	}
	goto d8
cG:
	oE = m.G5
	i5 = *(*int32)(unsafe.Add(a, uint32(oE)))
	if 1073741823 < i5 {
		goto ef
	}
	oF = m.G5
	*(*int32)(unsafe.Add(a, uint32(oF))) = i5 + 1
ef:
	oG = *(*int32)(unsafe.Add(a, uint32(dX)+12))
	oH = m.G5
	*(*int32)(unsafe.Add(a, uint32(oG))) = oH
	dY = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	i6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i6 {
		g = b
		n = dY
		goto b
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i7
	if i7 == 0 {
		d4 = c
		d5 = b
		d6 = dY
		goto aX
	}
	g = b
	n = dY
	goto b
}
func Fn5294(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	kA = *(*int64)(unsafe.Add(a, uint32(cu)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(cu)+uint32(_consts[64])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = al + 41647
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al + 27185
	hS = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto a7
	}
	cF = al + 6388
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cF
	if l2 < 2 {
		goto a9
	}
	cG = 3
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cG
	hT = m.G10
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = m.Env.PyErr_Format(m, hU, al+122245, b)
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
	Fn4944(m, hM+41596, 1144, hM+3579)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bn + 41647
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bn + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bn + 27185
	kx = m.G10
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	kz = m.Env.PyErr_Format(m, ky, bn+122245, b+32)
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
	hW = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[65])))
	bA = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[66])))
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
	cO = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[67])))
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
	h6 = m.G27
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
	A = Fn4931(m, ao, cX, cY)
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
	Fn4944(m, ht+41596, G, ht+3579)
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
	hP = Fn5146(m, l3, l1+l2<<2, b+64, b+88, l2, bs, hO+41647)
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
	cF = al + 6849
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
	hY = m.G13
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
	bB = Fn4947(m, bA)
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
	h7 = m.G22
	if A == h7 {
		goto P
	}
	h8 = m.G21
	if A == h8 {
		goto P
	}
	h9 = m.G5
	if A != h9 {
		goto bC
	}
P:
	ia = m.G22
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
	im = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[65])))
	bH = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[70])))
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
	is = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[65])))
	bK = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[69])))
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
	iy = m.G27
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
	dQ = Fn4931(m, au, dP, dO)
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
	iA = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[65])))
	bN = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[71])))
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
	iG = m.G27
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
	B = Fn4931(m, aw, d8, d7)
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
	iH = m.G22
	if B == iH {
		goto U
	}
	iI = m.G21
	if B == iI {
		goto U
	}
	iJ = m.G5
	if B != iJ {
		goto bT
	}
U:
	iK = m.G22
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
	iM = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[72])))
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
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[68])))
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
	id = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[65])))
	bF = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[69])))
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
	ik = m.G27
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
	il = Fn4931(m, aq, dp, dn)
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
	ig = m.G13
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ii = m.Env.PyErr_GivenExceptionMatches(m, dh, ih)
	a = m.M
	if ii == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b3:
	di = Fn4947(m, bF)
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
	io = m.G13
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	iq = m.Env.PyErr_GivenExceptionMatches(m, dB, ip)
	a = m.M
	if iq == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b7:
	bI = Fn4947(m, bH)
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
	iu = m.G13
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
	bL = Fn4947(m, bK)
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
	iC = m.G13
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
	bO = Fn4947(m, bN)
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
	iN = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[65])))
	bS = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[66])))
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
	et = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[73])))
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
	iX = m.G27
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
	D = Fn4931(m, ay, eC, eB)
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
	iY = m.G22
	if D == iY {
		goto an
	}
	iZ = m.G21
	if D == iZ {
		goto an
	}
	i0 = m.G5
	if D != i0 {
		goto cj
	}
an:
	i1 = m.G22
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
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[74])))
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
	iP = m.G13
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	iR = m.Env.PyErr_GivenExceptionMatches(m, er, iQ)
	a = m.M
	if iR == 0 {
		goto aq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
co:
	es = Fn4947(m, bS)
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
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[66])))
	T = Fn4925(m, i5)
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
	eU = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[75])))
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
	jb = m.G27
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
	jc = Fn4931(m, az, e4, e2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = jc
	jd = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn4894(m, jd)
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
	je = m.G22
	if K == je {
		goto av
	}
	jf = m.G21
	if K == jf {
		goto av
	}
	jg = m.G5
	if K != jg {
		goto cy
	}
av:
	jh = m.G22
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
	jj = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[76])))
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
	jq = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[77])))
	b0 = Fn4925(m, jq)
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
	jm = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[77])))
	L = Fn4925(m, jm)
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
	jo = m.G27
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
	aB = Fn4931(m, aA, fq, fp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aB
	Fn4894(m, bY)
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
	js = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[78])))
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
	jw = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[79])))
	N = Fn4925(m, jw)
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
	ju = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[80])))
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
	jy = m.G27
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
	l = Fn4931(m, aD, fM, fN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l
	Fn4894(m, b5)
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
	jA = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[81])))
	U = Fn4925(m, jA)
	a = m.M
	if U == 0 {
		w = l
		x = e
		y = c
		G = 1174
		goto c
	}
	jB = *(*int32)(unsafe.Add(a, uint32(U)+4))
	jC = m.G27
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
	E = Fn4931(m, aE, fV, fW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = E
	Fn4894(m, b9)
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
	jD = m.G22
	if E == jD {
		goto aI
	}
	jE = m.G21
	if E == jE {
		goto aI
	}
	jF = m.G5
	if E != jF {
		goto cV
	}
aI:
	jG = m.G22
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
	f7 = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[82])))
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
	kd = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[83])))
	cj = Fn4925(m, kd)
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
	jM = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[84])))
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
	jO = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[85])))
	v = Fn5264(m, aa, jO)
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
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[86])))
	O = Fn5264(m, aa, jQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = O
	if O == 0 {
		goto aM
	}
	jR = *(*int32)(unsafe.Add(a, uint32(O)+4))
	jS = m.G27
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
	aG = Fn4931(m, aF, gj, gk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aG
	Fn4894(m, cc)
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
	Fn5255(m, aH, b+112, b+108, b+104)
	a = m.M
	gt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gt {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gt + 1
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	jT = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[87])))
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
	Fn4944(m, gw+41596, 1176, gw+3579)
	a = m.M
	Fn5254(m, aH, b+124, b+116, b+120)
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
	P = Fn4980(m, v, aI)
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
	jV = m.G22
	if P == jV {
		goto aT
	}
	jW = m.G21
	if P == jW {
		goto aT
	}
	jX = m.G5
	if P != jX {
		goto c9
	}
aT:
	jY = m.G22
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
	Fn4969(m, j0, ce, cf, cg)
	a = m.M
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ci
C:
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn5258(m, aH, j1, j2, j3)
	a = m.M
	g = l
	h = e
	i = 0
	j = c
	k = V
	goto a
db:
	Fn4894(m, ce)
	a = m.M
	gK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gK
	Fn4894(m, cf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gK
	Fn4894(m, cg)
	a = m.M
	j9 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ka = *(*int32)(unsafe.Add(a, uint32(b)+108))
	kb = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn5258(m, aH, j9, ka, kb)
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
	Fn5258(m, aH, j4, j5, j6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cd
	j7 = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[88])))
	aJ = Fn4980(m, v, j8)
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
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[89])))
	W = Fn4925(m, kf)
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
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[90])))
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
	gQ = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[91])))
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
	gV = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[92])))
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
	kp = m.G27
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
	ab = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[93])))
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
	Fn4894(m, kt)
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
func Fn5327(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var kD, b, dM, kE, kF, dN, o, dO, dP, dQ, kG, cz, kH, bg, dR, dS int32
	var kI, kJ, kK, dT, N, kL, dU, kM, dV, kN, kO, O, bZ, dW, dX, kP int32
	var kQ, cA, cB, dY, dZ, d0, d1, d2, bh, a1, d3, j, d4, d5, d6, d7 int32
	var kR, kS, kT, kU, d8, d9, cC, ea, az, eb, ec, ed, kV, ee, cD, ef int32
	var c, eg, kW, cE, kX, bi, eh, ei, kY, kZ, k0, ej, P, k1, ek, k2 int32
	var el, k3, k4, Q, em, en, k5, k6, cF, cG, eo, ep, eq, er, bj, es int32
	var a2, et, w, eu, ev, ew, ex, k7, k8, k9, la, ey, ez, eA, eB, eC int32
	var eD, lb, lc, eE, eF, eG, eH, ld, cH, le, bk, eI, eJ, lf, lg, lh int32
	var eK, R, li, eL, lj, eM, lk, ll, S, eN, eO, lm, ln, cI, cJ, eP int32
	var eQ, eR, eS, a3, eT, bl, eU, x, eV, eW, eX, eY, lo, lp, lq, lr int32
	var eZ, e0, e1, e2, e3, ls, e4, lt, e5, lu, lv, T, lw, e6, e7, e8 int32
	var e9, lx, ly, lz, lA, lB, lC, lD, aA, fa, fb, lE, lF, fc, fd, fe int32
	var ff, fg, fh, lG, cK, lH, bm, fi, fj, lI, lJ, lK, fk, U, lL, fl int32
	var lM, fm, lN, lO, V, fn, fo, lP, lQ, cL, cM, fp, fq, fr, fs, bn int32
	var ft, a4, fu, y, fv, fw, fx, fy, lR, lS, lT, lU, fz, fA, fB, fC int32
	var lV, fD, lW, fE, lX, lY, s, lZ, l2, l3, l4, fF, l5, l6, z, fG int32
	var l7, l8, ac, l9, ma, cN, cO, fH, fI, fJ, fK, fL, bo, cP, fM, bp int32
	var fN, fO, mb, mc, cQ, cR, fP, fQ, fR, fS, bq, cS, fT, fU, A, fV int32
	var fW, fX, fY, md, me, mf, mg, fZ, f0, f1, f2, f3, mh, mi, f4, mj int32
	var mk, ad, ml, f5, mm, f6, mn, mo, W, f7, f8, mp, mq, cT, cU, f9 int32
	var ga, gb, gc, br, gd, cV, ge, B, gf, gg, mr, ms, mt, mu, gh, gi int32
	var gj, gk, gl, mv, mw, gm, gn, gp, g, mx, my, ae, mz, gq, mA, gr int32
	var mB, mC, X, gs, gt, mD, mE, cW, cX, gu, gv, gw, gx, bs, cY, gy int32
	var gz, C, gA, gB, mF, mG, mH, mI, gC, gD, gE, gF, mJ, mK, h, mL int32
	var gG, cZ, b0, mM, mN, mO, gH, k, a5, c0, mP, mQ, af, mR, gI, mS int32
	var gJ, mT, mU, Y, gK, gL, mV, mW, a6, gM, gN, a7, gO, gP, gQ, l int32
	var gR, gS, gT, gU, c1, mX, gV, gW, mY, mZ, m0, m1, m2, m3, m4, m5 int32
	var m6, m7, m8, b1, m9, c2, b2, gX, D, c3, na, nb, nc, gY, nd, ne int32
	var gZ, g0, g1, g2, g3, ag, c4, g4, g5, g6, g7, nf, ng, b3, bt, g8 int32
	var g9, ha, hb, nh, ni, hc, nj, c5, nk, hd, aB, bu, he, hf, hg, hh int32
	var bv, hi, hj, hk, hl, hm, hn, c6, ho, hp, hq, nl, nm, ah, nn, hr int32
	var no, hs, np, nq, Z, ht, hu, nr, ns, c7, c8, hv, hw, hx, hy, bw int32
	var c9, hz, hA, E, hB, hC, nt, nu, nv, nw, hD, hE, hF, hG, nx, ny int32
	var nz, nA, ai, nB, hH, nC, hI, nD, nE, F, nF, hJ, hK, nG, nH, nI int32
	var bx, nJ, nK, da, db, hL, hM, hN, hO, dc, hP, hQ, by, hR, hS, hT int32
	var hU, hV, hW, nL, hX, b4, nM, nN, nO, hY, a8, nP, nQ, bz, hZ, h0 int32
	var nR, nS, bA, h1, h2, h3, dd, h4, h5, h6, nT, nU, aj, nV, h7, nW int32
	var h8, nX, nY, aa, h9, ia, nZ, n0, de, df, ib, ic, id, ie, bB, dg int32
	var ig, ih, ii, ij, ik, ak, al, am, an, il, im, in, io, n1, n2, t int32
	var dh, ip, n3, n4, ab, iq, n5, ir, n6, is, n7, n8, a9, n9, oa, di int32
	var dj, it, iu, iv, iw, ix, dk, bC, iy, bD, iz, iA, iB, iC, ob, oc int32
	var dl, dm, iD, iE, iF, iG, bE, dn, iH, iI, G, iJ, iK, iL, iM, od int32
	var oe, of, og, iN, oh, iO, oi, iP, oj, ok, u, ol, om, on, oo, iQ int32
	var iR, iS, iT, op, oq, ao, or, iU, os, iV, ot, ou, H, iW, iX, bF int32
	var v, ov, iY, ow, iZ, ox, oy, n, i0, oz, oA, i1, i2, i3, b5, i4 int32
	var oB, i5, oC, b6, do, b7, b8, i6, b9, i, bG, aC, aD, oD, oE, i7 int32
	var oF, dp, i8, dq, i9, ja, dr, ds, jb, jc, oG, oH, oI, jd, je, jf int32
	var oJ, oK, dt, du, jg, jh, ji, jj, dv, jk, bH, jl, jm, jn, jo, jp int32
	var jq, jr, ap, js, jt, ju, oL, jv, jw, jx, jy, oM, oN, oO, oP, oQ int32
	var oR, oS, aE, oT, oU, aF, jz, jA, jB, jC, jD, oV, dw, oW, dx, jE int32
	var jF, ca, jG, jH, oX, oY, jI, dy, aG, aH, aI, aJ, dz, dA, dB, dC int32
	var dD, dE, dF, dG, jJ, jK, jL, jM, oZ, jN, o0, jO, o1, o2, ba, dH int32
	var o3, o4, jP, jQ, jR, o5, o6, aq, o7, jS, o8, jT, o9, pa, I, jU int32
	var jV, pb, jW, pc, jX, pd, pe, bb, jY, jZ, j0, pf, pg, dI, dJ, j1 int32
	var j2, j3, j4, dK, j5, bI, j6, j7, j8, j9, ka, kb, bJ, bK, bL, bM int32
	var bN, kc, kd, cb, aK, aL, aM, dL, aN, aO, aP, aQ, aR, aS, ke, ar int32
	var as, at, au, av, aw, ax, ay, kf, kg, bO, bP, bQ, bR, bS, bT, bU int32
	var cc, cd, ce, cf, cg, ch, ci, kh, ki, kj, kk, kl, km, kn, ko, kp int32
	var aT, aU, aV, aW, aX, aY, cj, ck, cl, cm, cn, co, cp, kq, kr, bV int32
	var bW, bX, bY, aZ, a0, ks, kt, ku, kv, bc, bd, be, bf, kw, kx, p int32
	var q, r, ky, kz, cq, cr, cs, ct, d, e, f, kA, cu, cv, cw, J int32
	var K, L, kB, kC, cx, cy int32
	kD = m.G0
	b = kD - 48
	m.G0 = b
	dM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dM {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dM + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	kE = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	dN = 0
	o = m.Env.PyObject_VectorcallMethod(m, kF, b+16, int32(-2147483646), dN)
	a = m.M
	dO = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dO {
		goto C
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = dP
	if dP != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
C:
	if o != 0 {
		goto bG
	}
	d = b
	e = dN
	f = 1861
a:
	kA = m.G1
	Fn4944(m, kA+75863, f, kA+3579)
	a = m.M
	cu = d
	cv = e
	cw = 0
D:
	if cv == 0 {
		cx = cu
		cy = cw
		goto l
	}
	J = cu
	K = cv
	L = cw
c:
	kB = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < kB {
		cx = J
		cy = L
		goto l
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = kC
	if kC != 0 {
		cx = J
		cy = L
		goto l
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	cx = J
	cy = L
l:
	m.G0 = cx + 48
	return cy
bG:
	dQ = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[65])))
	cz = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[95])))
	kH = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, kG, cz, kH)
	a = m.M
	if bg == 0 {
		goto bH
	}
	dR = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < dR {
		N = bg
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = dR + 1
	N = bg
E:
	kL = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[96])))
	kM = *(*int32)(unsafe.Add(a, uint32(N)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(kM)+72))
	if dV == 0 {
		goto bI
	}
	kN = m.T0[dV].(func(*base.Module, int32, int32) int32)(m, N, dU)
	a = m.M
	O = kN
bJ:
	if O != 0 {
		goto bK
	}
	bZ = 0
	cc = o
	cd = 1864
	ce = N
	cf = bZ
	cg = bZ
	ch = bZ
	ci = bZ
bL:
	kh = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < kh {
		aT = cc
		aU = cd
		aV = cf
		aW = cg
		aX = ch
		aY = ci
		goto i
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = ki
	if ki != 0 {
		aT = cc
		aU = cd
		aV = cf
		aW = cg
		aX = ch
		aY = ci
		goto i
	}
	kj = cg
	kk = cc
	kl = cd
	km = ce
	kn = cf
	ko = ch
	kp = ci
bM:
	m.Env.X_Py_Dealloc(m, km)
	a = m.M
	aT = kk
	aU = kl
	aV = kn
	aW = kj
	aX = ko
	aY = kp
i:
	if aY == 0 {
		bV = b
		bW = aT
		bX = aU
		bY = aV
		aZ = aW
		a0 = aX
		goto m
	}
	cj = b
	ck = aT
	cl = aU
	cm = aV
	cn = aW
	co = aX
	cp = aY
bN:
	kq = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < kq {
		bV = cj
		bW = ck
		bX = cl
		bY = cm
		aZ = cn
		a0 = co
		goto m
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = kr
	if kr != 0 {
		bV = cj
		bW = ck
		bX = cl
		bY = cm
		aZ = cn
		a0 = co
		goto m
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
	bV = cj
	bW = ck
	bX = cl
	bY = cm
	aZ = cn
	a0 = co
m:
	if a0 == 0 {
		goto n
	}
	ks = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ks {
		goto n
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = kt
	if kt != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
n:
	if aZ == 0 {
		goto o
	}
	ku = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ku {
		goto o
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = kv
	if kv != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
o:
	if bY == 0 {
		d = bV
		e = bW
		f = bX
		goto a
	}
	bc = bV
	bd = bW
	be = bX
	bf = bY
p:
	kw = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < kw {
		d = bc
		e = bd
		f = be
		goto a
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = kx
	if kx != 0 {
		d = bc
		e = bd
		f = be
		goto a
	}
	cq = bc
	cr = bd
	cs = be
	ct = bf
q:
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
	d = cq
	e = cr
	f = cs
	goto a
r:
	d = b
	e = o
	f = 1864
	goto a
bH:
	dS = m.Env.PyErr_Occurred(m)
	a = m.M
	if dS == 0 {
		goto bO
	}
	kI = m.G13
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	kK = m.Env.PyErr_GivenExceptionMatches(m, dS, kJ)
	a = m.M
	if kK == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bO:
	dT = Fn4947(m, cz)
	a = m.M
	if dT == 0 {
		goto r
	}
	N = dT
	goto E
bI:
	kO = m.Env.PyObject_GetAttr(m, N, dU)
	a = m.M
	O = kO
	goto bJ
b:
	ky = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ky {
		d = b
		e = p
		f = q
		goto a
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = kz
	if kz != 0 {
		d = b
		e = p
		f = q
		goto a
	}
	cq = b
	cr = p
	cs = q
	ct = r
	goto q
bK:
	dW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dW {
		goto F
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dX
	if dX != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
F:
	kP = *(*int32)(unsafe.Add(a, uint32(O)+4))
	kQ = m.G27
	if kP == kQ {
		goto bP
	}
	d2 = b + 20
	bh = O
	a1 = 0
	d3 = -2147483647
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a1
	j = Fn4931(m, bh, d2, d3)
	a = m.M
	if a1 == 0 {
		goto s
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < d4 {
		goto s
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = d5
	if d5 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
s:
	d6 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < d6 {
		goto G
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = d7
	if d7 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
G:
	if j == 0 {
		goto r
	}
	kR = m.G22
	if j == kR {
		goto H
	}
	kS = m.G21
	if j == kS {
		goto H
	}
	kT = m.G5
	if j != kT {
		goto bR
	}
H:
	kU = m.G22
	ea = base.B2i32(j == kU)
bS:
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if ea != 0 {
		goto bT
	}
	if 1073741823 < az {
		goto I
	}
	eb = az + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eb
	if eb != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	ec = *(*int32)(unsafe.Add(a, uint32(o)))
	if ec <= 1073741823 {
		goto bU
	}
	c = o
bV:
	eg = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[65])))
	cE = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[66])))
	kX = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	bi = m.Env.X_PyDict_GetItem_KnownHash(m, kW, cE, kX)
	a = m.M
	if bi == 0 {
		goto bW
	}
	eh = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < eh {
		P = bi
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = eh + 1
	P = bi
J:
	k1 = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[97])))
	k2 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	el = *(*int32)(unsafe.Add(a, uint32(k2)+72))
	if el == 0 {
		goto bX
	}
	k3 = m.T0[el].(func(*base.Module, int32, int32) int32)(m, P, ek)
	a = m.M
	Q = k3
bY:
	if Q != 0 {
		goto bZ
	}
	ak = c
	al = 1866
	am = 0
	an = P
d:
	il = 0
	cj = b
	ck = ak
	cl = al
	cm = il
	cn = il
	co = am
	cp = an
	goto bN
bP:
	cA = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(O)+12))
	dY = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < dY {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = dY + 1
b0:
	dZ = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < dZ {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = dZ + 1
b1:
	d0 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < d0 {
		goto K
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = d1
	if d1 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
K:
	d2 = b + 16
	bh = cA
	a1 = cB
	d3 = 2
	goto bQ
j:
	if bQ == 0 {
		aT = bO
		aU = bP
		aV = bR
		aW = bS
		aX = bT
		aY = bU
		goto i
	}
	cc = bO
	cd = bP
	ce = bQ
	cf = bR
	cg = bS
	ch = bT
	ci = bU
	goto bL
h:
	kf = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < kf {
		bO = as
		bP = at
		bQ = au
		bR = av
		bS = aw
		bT = ax
		bU = ay
		goto j
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = kg
	if kg != 0 {
		bO = as
		bP = at
		bQ = au
		bR = av
		bS = aw
		bT = ax
		bU = ay
		goto j
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	bO = as
	bP = at
	bQ = au
	bR = av
	bS = aw
	bT = ax
	bU = ay
	goto j
e:
	ke = 0
	ar = aN
	as = aO
	at = aP
	au = aQ
	av = ke
	aw = ke
	ax = aR
	ay = aS
	goto h
f:
	dL = 0
	aN = aK
	aO = aL
	aP = aM
	aQ = dL
	aR = dL
	aS = dL
	goto e
t:
	kc = *(*int32)(unsafe.Add(a, uint32(bL)))
	if kc <= 1073741823 {
		goto b2
	}
	aT = bJ
	aU = bK
	aV = 0
	aW = 0
	aX = bM
	aY = bN
	goto i
b3:
	pf = *(*int32)(unsafe.Add(a, uint32(I)+4))
	pg = m.G27
	if pf == pg {
		goto b4
	}
	dK = 0
	j5 = b + 20
	bI = I
	j6 = -2147483647
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dK
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bb
	j7 = Fn4931(m, bI, j5, j6)
	a = m.M
	Fn4894(m, dK)
	a = m.M
	j8 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < j8 {
		goto L
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = j9
	if j9 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
L:
	ka = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < ka {
		goto M
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = kb
	if kb != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
M:
	if j7 != 0 {
		J = b
		K = c
		L = j7
		goto c
	}
	d = b
	e = c
	f = 1874
	goto a
N:
	j0 = 0
	bJ = c
	bK = jY
	bL = jZ
	bM = j0
	bN = j0
	goto t
O:
	jK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < jK {
		goto P
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = jL
	if jL != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
P:
	if jJ == 0 {
		goto b6
	}
	jM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < jM {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = jM + 1
b7:
	oZ = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[98])))
	o0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jO = *(*int32)(unsafe.Add(a, uint32(o0)+72))
	if jO == 0 {
		goto b8
	}
	o1 = m.T0[jO].(func(*base.Module, int32, int32) int32)(m, c, jN)
	a = m.M
	ba = o1
b9:
	if ba != 0 {
		goto ca
	}
	dH = 0
	aN = l0
	aO = c
	aP = 1873
	aQ = dH
	aR = dH
	aS = dH
	goto e
Q:
	dG = 0
	if dz == dG {
		bO = dA
		bP = dB
		bQ = dC
		bR = dG
		bS = dD
		bT = dE
		bU = dF
		goto j
	}
	ar = dz
	as = dA
	at = dB
	au = dC
	av = dG
	aw = dD
	ax = dE
	ay = dF
	goto h
bR:
	d8 = 0
	d9 = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if d8 <= d9 {
		ea = d9
		goto bS
	}
	cC = 0
	dz = j
	dA = o
	dB = 1864
	dC = cC
	dD = d8
	dE = cC
	dF = cC
	goto Q
R:
	if 1073741823 < cD {
		goto S
	}
	ef = cD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ef
	if ef != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
S:
	c = ee
	goto bV
bT:
	if 1073741823 < az {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = az + 1
	if az == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = az
	if az != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	kV = *(*int32)(unsafe.Add(a, uint32(o)))
	ee = j
	cD = kV
	goto R
bU:
	ed = ec + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = ed
	ee = o
	cD = ed
	goto R
bW:
	ei = m.Env.PyErr_Occurred(m)
	a = m.M
	if ei == 0 {
		goto T
	}
	kY = m.G13
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	k0 = m.Env.PyErr_GivenExceptionMatches(m, ei, kZ)
	a = m.M
	if k0 != 0 {
		goto cb
	}
	d = b
	e = c
	f = 1866
	goto a
T:
	ej = Fn4947(m, cE)
	a = m.M
	if ej != 0 {
		P = ej
		goto J
	}
	d = b
	e = c
	f = 1866
	goto a
cb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
bX:
	k4 = m.Env.PyObject_GetAttr(m, P, ek)
	a = m.M
	Q = k4
	goto bY
U:
	in = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < in {
		goto V
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = io
	if io != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
V:
	if im == 0 {
		goto cc
	}
	n1 = m.G1
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[71])))
	t = Fn4925(m, n2)
	a = m.M
	if t != 0 {
		goto cd
	}
	d = b
	e = c
	f = 1872
	goto a
bZ:
	em = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < em {
		goto W
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = en
	if en != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
W:
	k5 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	k6 = m.G27
	if k5 == k6 {
		goto ce
	}
	bj = Q
	es = b + 20
	a2 = 0
	et = -2147483647
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a2
	w = Fn4931(m, bj, es, et)
	a = m.M
	if a2 == 0 {
		goto v
	}
	eu = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < eu {
		goto v
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ev
	if ev != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
v:
	ew = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < ew {
		goto X
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = ex
	if ex != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
X:
	if w != 0 {
		goto cg
	}
	d = b
	e = c
	f = 1866
	goto a
ce:
	cF = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	eo = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < eo {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = eo + 1
ch:
	ep = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < ep {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = ep + 1
ci:
	eq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eq {
		goto Y
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = er
	if er != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Y:
	bj = cF
	es = b + 16
	a2 = cG
	et = 2
	goto cf
cg:
	k7 = m.G22
	if w == k7 {
		goto Z
	}
	k8 = m.G21
	if w == k8 {
		goto Z
	}
	k9 = m.G5
	if w != k9 {
		goto cj
	}
Z:
	la = m.G22
	ez = base.B2i32(w == la)
ck:
	eA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eA {
		goto aa
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eB
	if eB != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aa:
	if ez == 0 {
		goto cl
	}
	eC = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < eC {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = eC + 1
cm:
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eD
	lb = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	eE = m.Env.PyObject_VectorcallMethod(m, lc, b+16, int32(-2147483647), eD)
	a = m.M
	eF = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < eF {
		goto ab
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = eG
	if eG != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
ab:
	if eE != 0 {
		J = b
		K = c
		L = eE
		goto c
	}
	d = b
	e = c
	f = 1867
	goto a
cj:
	ey = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if 0 <= ey {
		ez = ey
		goto ck
	}
	p = c
	q = 1866
	r = w
	goto b
cl:
	eH = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[65])))
	cH = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[66])))
	le = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	bk = m.Env.X_PyDict_GetItem_KnownHash(m, ld, cH, le)
	a = m.M
	if bk == 0 {
		goto cn
	}
	eI = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < eI {
		R = bk
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = eI + 1
	R = bk
ac:
	li = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[100])))
	lj = *(*int32)(unsafe.Add(a, uint32(R)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(lj)+72))
	if eM == 0 {
		goto co
	}
	lk = m.T0[eM].(func(*base.Module, int32, int32) int32)(m, R, eL)
	a = m.M
	S = lk
cp:
	if S != 0 {
		goto cq
	}
	aK = R
	aL = c
	aM = 1868
	goto f
cn:
	eJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eJ == 0 {
		goto ad
	}
	lf = m.G13
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	lh = m.Env.PyErr_GivenExceptionMatches(m, eJ, lg)
	a = m.M
	if lh != 0 {
		goto cr
	}
	d = b
	e = c
	f = 1868
	goto a
ad:
	eK = Fn4947(m, cH)
	a = m.M
	if eK != 0 {
		R = eK
		goto ac
	}
	d = b
	e = c
	f = 1868
	goto a
cr:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ad
co:
	ll = m.Env.PyObject_GetAttr(m, R, eL)
	a = m.M
	S = ll
	goto cp
cq:
	eN = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eN {
		goto ae
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eO
	if eO != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ae:
	lm = *(*int32)(unsafe.Add(a, uint32(S)+4))
	ln = m.G27
	if lm == ln {
		goto cs
	}
	a3 = 0
	eT = b + 20
	bl = S
	eU = -2147483647
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a3
	x = Fn4931(m, bl, eT, eU)
	a = m.M
	if a3 == 0 {
		goto w
	}
	eV = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < eV {
		goto w
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eW
	if eW != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
w:
	eX = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < eX {
		goto af
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = eY
	if eY != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
af:
	if x != 0 {
		goto cu
	}
	d = b
	e = c
	f = 1868
	goto a
cs:
	cI = *(*int32)(unsafe.Add(a, uint32(S)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(S)+12))
	eP = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < eP {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = eP + 1
cv:
	eQ = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < eQ {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = eQ + 1
cw:
	eR = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eR {
		goto ag
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eS
	if eS != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ag:
	a3 = cJ
	eT = b + 16
	bl = cI
	eU = 2
	goto ct
cu:
	lo = m.G22
	if x == lo {
		goto ah
	}
	lp = m.G21
	if x == lp {
		goto ah
	}
	lq = m.G5
	if x != lq {
		goto cx
	}
ah:
	lr = m.G22
	e0 = base.B2i32(x == lr)
cy:
	e1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < e1 {
		goto ai
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = e2
	if e2 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ai:
	if e0 == 0 {
		goto cz
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < e3 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e3 + 1
cA:
	ls = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[101])))
	lt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(lt)+72))
	if e5 == 0 {
		goto cB
	}
	lu = m.T0[e5].(func(*base.Module, int32, int32) int32)(m, c, e4)
	a = m.M
	T = lu
cC:
	if T != 0 {
		goto cD
	}
	ak = c
	al = 1869
	am = 0
	an = l0
	goto d
cx:
	eZ = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if 0 <= eZ {
		e0 = eZ
		goto cy
	}
	p = c
	q = 1868
	r = x
	goto b
cz:
	fh = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[65])))
	cK = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[66])))
	lH = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	bm = m.Env.X_PyDict_GetItem_KnownHash(m, lG, cK, lH)
	a = m.M
	if bm == 0 {
		goto cE
	}
	fi = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fi {
		U = bm
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = fi + 1
	U = bm
aj:
	lL = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[102])))
	lM = *(*int32)(unsafe.Add(a, uint32(U)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(lM)+72))
	if fm == 0 {
		goto cF
	}
	lN = m.T0[fm].(func(*base.Module, int32, int32) int32)(m, U, fl)
	a = m.M
	V = lN
cG:
	if V != 0 {
		goto cH
	}
	ak = c
	al = 1870
	am = 0
	an = U
	goto d
cB:
	lv = m.Env.PyObject_GetAttr(m, c, e4)
	a = m.M
	T = lv
	goto cC
cD:
	lw = m.G8
	e6 = *(*int32)(unsafe.Add(a, uint32(lw)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+52))
	e8 = *(*int32)(unsafe.Add(a, uint32(e6)+56))
	if e8 == 0 {
		goto ak
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+4))
	if e9 == 0 {
		goto ak
	}
	lx = m.G8
	ly = m.T0[e9].(func(*base.Module, int32, int32) int32)(m, lx, T)
	a = m.M
	aA = ly
al:
	if aA != 0 {
		goto cI
	}
	bJ = c
	bK = 1869
	bL = T
	bM = 0
	bN = l0
	goto t
ak:
	if e7 == 0 {
		goto cJ
	}
	lz = *(*int32)(unsafe.Add(a, uint32(e7)+12))
	if lz != 0 {
		lA = m.G8
		lB = Fn4948(m, lA, T)
		a = m.M
		aA = lB
		goto al
	}
cJ:
	lC = m.G8
	lD = Fn4949(m, lC, T)
	a = m.M
	aA = lD
	goto al
cI:
	fa = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fa {
		goto am
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fb
	if fb != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aA
	lE = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	fc = m.Env.PyObject_VectorcallMethod(m, lF, b+16, int32(-2147483646), int32(0))
	a = m.M
	fd = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fd {
		goto an
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = fe
	if fe != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
an:
	ff = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ff {
		goto ao
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fg
	if fg != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ao:
	if fc != 0 {
		J = b
		K = c
		L = fc
		goto c
	}
	d = b
	e = c
	f = 1869
	goto a
cE:
	fj = m.Env.PyErr_Occurred(m)
	a = m.M
	if fj == 0 {
		goto ap
	}
	lI = m.G13
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	lK = m.Env.PyErr_GivenExceptionMatches(m, fj, lJ)
	a = m.M
	if lK != 0 {
		goto cK
	}
	d = b
	e = c
	f = 1870
	goto a
ap:
	fk = Fn4947(m, cK)
	a = m.M
	if fk != 0 {
		U = fk
		goto aj
	}
	d = b
	e = c
	f = 1870
	goto a
cK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ap
cF:
	lO = m.Env.PyObject_GetAttr(m, U, fl)
	a = m.M
	V = lO
	goto cG
cH:
	fn = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fn {
		goto aq
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fo
	if fo != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aq:
	lP = *(*int32)(unsafe.Add(a, uint32(V)+4))
	lQ = m.G27
	if lP == lQ {
		goto cL
	}
	bn = V
	ft = b + 20
	a4 = 0
	fu = -2147483647
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a4
	y = Fn4931(m, bn, ft, fu)
	a = m.M
	if a4 == 0 {
		goto x
	}
	fv = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fv {
		goto x
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fw
	if fw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
x:
	fx = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fx {
		goto ar
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fy
	if fy != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
ar:
	if y != 0 {
		goto cN
	}
	d = b
	e = c
	f = 1870
	goto a
cL:
	cL = *(*int32)(unsafe.Add(a, uint32(V)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(V)+12))
	fp = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < fp {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = fp + 1
cO:
	fq = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < fq {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = fq + 1
cP:
	fr = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fr {
		goto as
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fs
	if fs != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
as:
	bn = cL
	ft = b + 16
	a4 = cM
	fu = 2
	goto cM
cN:
	lR = m.G22
	if y == lR {
		goto at
	}
	lS = m.G21
	if y == lS {
		goto at
	}
	lT = m.G5
	if y != lT {
		goto cQ
	}
at:
	lU = m.G22
	fA = base.B2i32(y == lU)
cR:
	fB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fB {
		goto au
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fC
	if fC != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
au:
	if fA == 0 {
		goto cS
	}
	lV = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[98])))
	lW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(lW)+72))
	if fE == 0 {
		goto cT
	}
	lX = m.T0[fE].(func(*base.Module, int32, int32) int32)(m, c, fD)
	a = m.M
	s = lX
cU:
	if s != 0 {
		goto cV
	}
	d = b
	e = c
	f = 1871
	goto a
cQ:
	fz = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if 0 <= fz {
		fA = fz
		goto cR
	}
	p = c
	q = 1870
	r = y
	goto b
cS:
	l5 = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[71])))
	z = Fn4925(m, l6)
	a = m.M
	if z != 0 {
		goto cW
	}
	d = b
	e = c
	f = 1879
	goto a
cT:
	lY = m.Env.PyObject_GetAttr(m, c, fD)
	a = m.M
	s = lY
	goto cU
cV:
	lZ = m.G22
	if s == lZ {
		goto av
	}
	l2 = m.G21
	if s == l2 {
		goto av
	}
	l3 = m.G5
	if s != l3 {
		goto cX
	}
av:
	l4 = m.G22
	im = base.B2i32(s == l4)
	goto U
cX:
	fF = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if 0 <= fF {
		im = fF
		goto U
	}
	p = c
	q = 1871
	r = s
	goto b
cW:
	fG = 1879
	l7 = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[69])))
	ac = Fn4925(m, l8)
	a = m.M
	if ac == 0 {
		aK = z
		aL = c
		aM = fG
		goto f
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	ma = m.G27
	if l9 == ma {
		goto cY
	}
	fL = b + 20
	bo = ac
	cP = 0
	fM = -2147483647
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cP
	bp = Fn4931(m, bo, fL, fM)
	a = m.M
	Fn4894(m, cP)
	a = m.M
	fN = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fN {
		goto aw
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = fO
	if fO != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
aw:
	if bp == 0 {
		aK = z
		aL = c
		aM = fG
		goto f
	}
	mb = *(*int32)(unsafe.Add(a, uint32(z)+4))
	mc = m.G27
	if mb == mc {
		goto c0
	}
	bq = z
	cS = 0
	fT = b + 20
	fU = -2147483647
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bp
	A = Fn4931(m, bq, fT, fU)
	a = m.M
	Fn4894(m, cS)
	a = m.M
	fV = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fV {
		goto ax
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fW
	if fW != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
ax:
	fX = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fX {
		goto ay
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = fY
	if fY != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
ay:
	if A != 0 {
		goto c2
	}
	d = b
	e = c
	f = 1879
	goto a
cY:
	cN = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	fH = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < fH {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = fH + 1
c3:
	fI = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < fI {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = fI + 1
c4:
	fJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fJ {
		goto az
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fK
	if fK != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
az:
	fL = b + 16
	bo = cN
	cP = cO
	fM = 2
	goto cZ
c0:
	cQ = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(z)+12))
	fP = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < fP {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = fP + 1
c5:
	fQ = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < fQ {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = fQ + 1
c6:
	fR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fR {
		goto aA
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fS
	if fS != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aA:
	bq = cQ
	cS = cR
	fT = b + 16
	fU = 2
	goto c1
c2:
	md = m.G22
	if A == md {
		goto aB
	}
	me = m.G21
	if A == me {
		goto aB
	}
	mf = m.G5
	if A != mf {
		goto c7
	}
aB:
	mg = m.G22
	f0 = base.B2i32(A == mg)
c8:
	f1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < f1 {
		goto aC
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = f2
	if f2 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aC:
	if f0 == 0 {
		goto c9
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < f3 {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f3 + 1
da:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	mh = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[103])))
	f4 = m.Env.PyObject_VectorcallMethod(m, mi, b+16, int32(-2147483646), int32(0))
	a = m.M
	Fn4894(m, l0)
	a = m.M
	if f4 != 0 {
		J = b
		K = c
		L = f4
		goto c
	}
	d = b
	e = c
	f = 1880
	goto a
c7:
	fZ = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if 0 <= fZ {
		f0 = fZ
		goto c8
	}
	p = c
	q = 1879
	r = A
	goto b
c9:
	mj = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[66])))
	ad = Fn4925(m, mk)
	a = m.M
	if ad == 0 {
		d = b
		e = c
		f = 1882
		goto a
	}
	ml = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[67])))
	mm = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	f6 = *(*int32)(unsafe.Add(a, uint32(mm)+72))
	if f6 == 0 {
		goto db
	}
	mn = m.T0[f6].(func(*base.Module, int32, int32) int32)(m, ad, f5)
	a = m.M
	W = mn
dc:
	if W != 0 {
		goto dd
	}
	jY = 1882
	jZ = ad
	goto N
db:
	mo = m.Env.PyObject_GetAttr(m, ad, f5)
	a = m.M
	W = mo
	goto dc
dd:
	f7 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < f7 {
		goto aD
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = f8
	if f8 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aD:
	mp = *(*int32)(unsafe.Add(a, uint32(W)+4))
	mq = m.G27
	if mp == mq {
		goto de
	}
	br = W
	gd = b + 20
	cV = 0
	ge = -2147483647
df:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cV
	B = Fn4931(m, br, gd, ge)
	a = m.M
	Fn4894(m, cV)
	a = m.M
	gf = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gf {
		goto aE
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = gg
	if gg != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aE:
	if B != 0 {
		goto dg
	}
	d = b
	e = c
	f = 1882
	goto a
de:
	cT = *(*int32)(unsafe.Add(a, uint32(W)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(W)+12))
	f9 = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < f9 {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = f9 + 1
dh:
	ga = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < ga {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = ga + 1
di:
	gb = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gb {
		goto aF
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gc
	if gc != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aF:
	br = cT
	gd = b + 16
	cV = cU
	ge = 2
	goto df
dg:
	mr = m.G22
	if B == mr {
		goto aG
	}
	ms = m.G21
	if B == ms {
		goto aG
	}
	mt = m.G5
	if B != mt {
		goto dj
	}
aG:
	mu = m.G22
	gi = base.B2i32(B == mu)
dk:
	gj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gj {
		goto aH
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gk
	if gk != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aH:
	if gi == 0 {
		g = c
		goto aI
	}
	gl = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gl {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = gl + 1
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	mv = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[68])))
	gm = m.Env.PyObject_VectorcallMethod(m, mw, b+16, int32(-2147483646), int32(0))
	a = m.M
	Fn4894(m, l0)
	a = m.M
	if gm != 0 {
		goto dm
	}
	d = b
	e = c
	f = 1883
	goto a
dj:
	gh = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if 0 <= gh {
		gi = gh
		goto dk
	}
	p = c
	q = 1882
	r = B
	goto b
aI:
	mx = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[95])))
	ae = Fn4925(m, my)
	a = m.M
	if ae != 0 {
		goto dn
	}
	d = b
	e = g
	f = 1884
	goto a
dm:
	gn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gn {
		goto aJ
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gp
	if gp != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aJ:
	g = gm
	goto aI
dn:
	mz = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[104])))
	mA = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(mA)+72))
	if gr == 0 {
		goto do
	}
	mB = m.T0[gr].(func(*base.Module, int32, int32) int32)(m, ae, gq)
	a = m.M
	X = mB
dp:
	if X != 0 {
		goto dq
	}
	aK = ae
	aL = g
	aM = 1884
	goto f
do:
	mC = m.Env.PyObject_GetAttr(m, ae, gq)
	a = m.M
	X = mC
	goto dp
dq:
	gs = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gs {
		goto aK
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gt
	if gt != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aK:
	mD = *(*int32)(unsafe.Add(a, uint32(X)+4))
	mE = m.G27
	if mD == mE {
		goto dr
	}
	bs = X
	cY = 0
	gy = -2147483647
	gz = b + 20
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cY
	C = Fn4931(m, bs, gz, gy)
	a = m.M
	Fn4894(m, cY)
	a = m.M
	gA = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gA {
		goto aL
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gB
	if gB != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
aL:
	if C != 0 {
		goto dt
	}
	d = b
	e = g
	f = 1884
	goto a
dr:
	cW = *(*int32)(unsafe.Add(a, uint32(X)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(X)+12))
	gu = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < gu {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = gu + 1
du:
	gv = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < gv {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = gv + 1
dv:
	gw = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gw {
		goto aM
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gx
	if gx != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aM:
	bs = cW
	cY = cX
	gy = 2
	gz = b + 16
	goto ds
dt:
	mF = m.G22
	if C == mF {
		goto aN
	}
	mG = m.G21
	if C == mG {
		goto aN
	}
	mH = m.G5
	if C != mH {
		goto dw
	}
aN:
	mI = m.G22
	gD = base.B2i32(C == mI)
dx:
	gE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gE {
		goto aO
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gF
	if gF != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aO:
	if gD == 0 {
		goto dy
	}
	mJ = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[105])))
	h = Fn4925(m, mK)
	a = m.M
	if h != 0 {
		goto dz
	}
	d = b
	e = g
	f = 1885
	goto a
dw:
	gC = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	if 0 <= gC {
		gD = gC
		goto dx
	}
	p = g
	q = 1884
	r = C
	goto b
aP:
	hF = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hF {
		goto aQ
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = hG
	if hG != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aQ:
	if hE != 0 {
		goto dA
	}
	nx = m.G5
	if g != nx {
		goto dB
	}
	ny = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[89])))
	nA = m.G5
	ai = Fn4925(m, nz)
	a = m.M
	if ai != 0 {
		goto dC
	}
	d = b
	e = nA
	f = 1894
	goto a
dD:
	ak = g
	al = 1885
	am = ag
	an = h
	goto d
dE:
	bJ = g
	bK = 1885
	bL = bt
	bM = ag
	bN = b3
	goto t
dy:
	nl = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[106])))
	ah = Fn4925(m, nm)
	a = m.M
	if ah != 0 {
		goto dF
	}
	d = b
	e = g
	f = 1890
	goto a
dz:
	mL = m.G1
	gG = 1887
	cZ = 0
	b0 = m.Env.PyObject_Repr(m, g)
	a = m.M
	if b0 == cZ {
		ak = g
		al = gG
		am = cZ
		an = h
		goto d
	}
	mM = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[107])))
	mN = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	mO = m.G26
	if mN == mO {
		k = b0
		goto dG
	}
	gH = Fn5267(m, b0, mM)
	a = m.M
	if gH == 0 {
		ak = g
		al = gG
		am = cZ
		an = h
		goto d
	}
	k = gH
dG:
	a5 = 1887
	c0 = 0
	mP = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[108])))
	af = Fn4925(m, mQ)
	a = m.M
	if af == 0 {
		aN = k
		aO = g
		aP = a5
		aQ = c0
		aR = 0
		aS = h
		goto e
	}
	mR = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[109])))
	mS = *(*int32)(unsafe.Add(a, uint32(af)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(mS)+72))
	if gJ == 0 {
		goto dH
	}
	mT = m.T0[gJ].(func(*base.Module, int32, int32) int32)(m, af, gI)
	a = m.M
	Y = mT
dI:
	if Y == 0 {
		aN = k
		aO = g
		aP = a5
		aQ = c0
		aR = af
		aS = h
		goto e
	}
	gK = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gK {
		goto aR
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gL
	if gL != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aR:
	mV = m.G1
	mW = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[69])))
	a6 = Fn4925(m, mW)
	a = m.M
	if a6 != 0 {
		goto dJ
	}
	gM = 0
	ar = k
	as = g
	at = a5
	au = c0
	av = gM
	aw = Y
	ax = gM
	ay = h
	goto h
dH:
	mU = m.Env.PyObject_GetAttr(m, af, gI)
	a = m.M
	Y = mU
	goto dI
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	gN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gN
	a7 = Fn4931(m, a6, b+20, -2147483647)
	a = m.M
	if a7 == 0 {
		ar = k
		as = g
		at = a5
		au = gN
		av = 0
		aw = Y
		ax = a6
		ay = h
		goto h
	}
	gO = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gO {
		goto aS
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gP
	if gP != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a7
	gQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gQ
	l = Fn4931(m, Y, b+20, -2147483647)
	a = m.M
	if l == 0 {
		ar = k
		as = g
		at = a5
		au = gQ
		av = a7
		aw = Y
		ax = 0
		ay = h
		goto h
	}
	gR = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gR {
		goto aT
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gS
	if gS != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aT:
	gT = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gT {
		goto aU
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gU
	if gU != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aU:
	c1 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	mX = m.G26
	if c1 != mX {
		goto dK
	}
	gV = *(*int32)(unsafe.Add(a, uint32(l)))
	if gV <= 1073741823 {
		goto dL
	}
	D = l
y:
	c3 = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = na
	nb = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = nb
	nc = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = nc
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	gY = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	nd = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ne = *(*int32)(unsafe.Add(a, uint32(D)+8))
	gZ = *(*int32)(unsafe.Add(a, uint32(D)+16))
	g0 = 25
	g1 = 31
	g2 = 2
	g3 = 7
	ag = Fn5155(m, b+16, 5, nd+ne+110, gZ<<(uint(g0)%32)>>(uint(g1)%32)+int32(uint32(gZ)>>(uint(g2)%32))&g3|(gY<<(uint(g0)%32)>>(uint(g1)%32)+int32(uint32(gY)>>(uint(g2)%32))&g3))
	a = m.M
	if ag != 0 {
		goto dM
	}
	c4 = 0
	ar = k
	as = g
	at = 1886
	au = c4
	av = D
	aw = c4
	ax = c4
	ay = h
	goto h
aV:
	if 1073741823 < c2 {
		D = b2
		goto y
	}
	gX = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gX
	if gX != 0 {
		D = b2
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	D = b2
	goto y
dK:
	mY = m.G24
	if c1 != mY {
		goto dN
	}
	mZ = m.G24
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)+44))
	m1 = m.T0[m0].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	b1 = m1
aW:
	if b1 != 0 {
		goto dO
	}
	aN = k
	aO = g
	aP = a5
	aQ = 0
	aR = l
	aS = h
	goto e
dL:
	gW = gV + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = gW
	c2 = gW
	b2 = l
	goto aV
dN:
	m2 = m.G25
	if c1 == m2 {
		m3 = m.G25
		m4 = *(*int32)(unsafe.Add(a, uint32(m3)+44))
		m5 = m.T0[m4].(func(*base.Module, int32) int32)(m, l)
		a = m.M
		b1 = m5
		goto aW
	}
	m6 = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[107])))
	m8 = m.Env.PyObject_Format(m, l, m7)
	a = m.M
	b1 = m8
	goto aW
dO:
	m9 = *(*int32)(unsafe.Add(a, uint32(l)))
	c2 = m9
	b2 = b1
	goto aV
dM:
	g4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < g4 {
		goto aX
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = g5
	if g5 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aX:
	g6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < g6 {
		goto aY
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = g7
	if g7 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aY:
	nf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ng = m.G27
	if nf != ng {
		goto dP
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(h)+12))
	g8 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < g8 {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = g8 + 1
dQ:
	g9 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < g9 {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = g9 + 1
dR:
	ha = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ha {
		goto aZ
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = hb
	if hb != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aZ:
	nh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = nh
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bt
	ni = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[113])))
	if hc == 0 {
		goto dE
	}
	aB = hc
	bu = b3
	he = b + 4
	hf = bt
	hg = 2
dS:
	hh = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < hh {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = hh + 1
dT:
	bv = m.Env.PyObject_Vectorcall(m, bu, he, hg, aB)
	a = m.M
	Fn4894(m, hf)
	a = m.M
	hi = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hi {
		goto a0
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hj
	if hj != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
a0:
	hk = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < hk {
		goto a1
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = hl
	if hl != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
a1:
	hm = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < hm {
		goto a2
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = hn
	if hn != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
a2:
	if bv != 0 {
		goto dU
	}
	d = b
	e = g
	f = 1885
	goto a
dP:
	nj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = nj
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ag
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c5
	nk = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[113])))
	if hd == c5 {
		goto dD
	}
	aB = hd
	bu = h
	he = b + 8
	hf = c5
	hg = -2147483647
	goto dS
dU:
	c6 = 0
	Fn4979(m, bv, c6, c6, c6)
	a = m.M
	ho = *(*int32)(unsafe.Add(a, uint32(bv)))
	if !(ho <= 1073741823) {
		d = b
		e = g
		f = 1885
		goto a
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = hp
	hq = 1885
	if hp == 0 {
		cq = b
		cr = g
		cs = hq
		ct = bv
		goto q
	}
	d = b
	e = g
	f = hq
	goto a
dF:
	nn = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[114])))
	no = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	hs = *(*int32)(unsafe.Add(a, uint32(no)+72))
	if hs == 0 {
		goto dV
	}
	np = m.T0[hs].(func(*base.Module, int32, int32) int32)(m, ah, hr)
	a = m.M
	Z = np
dW:
	if Z != 0 {
		goto dX
	}
	bc = b
	bd = g
	be = 1890
	bf = ah
	goto p
dV:
	nq = m.Env.PyObject_GetAttr(m, ah, hr)
	a = m.M
	Z = nq
	goto dW
dX:
	ht = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ht {
		goto a3
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = hu
	if hu != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
a3:
	nr = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	ns = m.G27
	if nr == ns {
		goto dY
	}
	bw = Z
	c9 = 0
	hz = -2147483647
	hA = b + 20
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c9
	E = Fn4931(m, bw, hA, hz)
	a = m.M
	Fn4894(m, c9)
	a = m.M
	hB = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < hB {
		goto a4
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = hC
	if hC != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
a4:
	if E != 0 {
		goto d0
	}
	d = b
	e = g
	f = 1890
	goto a
dY:
	c7 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	hv = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < hv {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = hv + 1
d1:
	hw = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < hw {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = hw + 1
d2:
	hx = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hx {
		goto a5
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hy
	if hy != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
a5:
	bw = c7
	c9 = c8
	hz = 2
	hA = b + 16
	goto dZ
d0:
	nt = m.G22
	if E == nt {
		goto a6
	}
	nu = m.G21
	if E == nu {
		goto a6
	}
	nv = m.G5
	if E != nv {
		goto d3
	}
a6:
	nw = m.G22
	hE = base.B2i32(E == nw)
	goto aP
d3:
	hD = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if 0 <= hD {
		hE = hD
		goto aP
	}
	p = g
	q = 1890
	r = E
	goto b
dA:
	nT = m.G1
	nU = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[89])))
	aj = Fn4925(m, nU)
	a = m.M
	if aj != 0 {
		goto d4
	}
	d = b
	e = g
	f = 1896
	goto a
dB:
	nL = m.G1
	hX = 1895
	b4 = m.Env.PyObject_Repr(m, g)
	a = m.M
	if b4 == 0 {
		d = b
		e = g
		f = hX
		goto a
	}
	nM = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[107])))
	nN = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	nO = m.G26
	if nN == nO {
		a8 = b4
		goto d5
	}
	hY = Fn5267(m, b4, nM)
	a = m.M
	if hY == 0 {
		d = b
		e = g
		f = hX
		goto a
	}
	a8 = hY
d5:
	nP = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[115])))
	bz = m.Env.PyUnicode_Concat(m, nQ, a8)
	a = m.M
	if bz != 0 {
		goto d6
	}
	ak = g
	al = 1895
	am = 0
	an = a8
	goto d
dC:
	nB = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[116])))
	nC = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	hI = *(*int32)(unsafe.Add(a, uint32(nC)+72))
	if hI == 0 {
		goto d7
	}
	nD = m.T0[hI].(func(*base.Module, int32, int32) int32)(m, ai, hH)
	a = m.M
	F = nD
d8:
	nF = m.G5
	if F != 0 {
		goto d9
	}
	ak = nF
	al = 1894
	am = 0
	an = ai
	goto d
d7:
	nE = m.Env.PyObject_GetAttr(m, ai, hH)
	a = m.M
	F = nE
	goto d8
d9:
	hJ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hJ {
		goto a7
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hK
	if hK != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
a7:
	nG = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[117])))
	nI = m.G5
	bx = Fn4925(m, nH)
	a = m.M
	if bx == 0 {
		bc = b
		bd = nI
		be = 1894
		bf = F
		goto p
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	nK = m.G27
	if nJ == nK {
		goto ea
	}
	dc = 0
	hP = b + 20
	hQ = -2147483647
	by = F
eb:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bx
	hR = Fn4931(m, by, hP, hQ)
	a = m.M
	Fn4894(m, dc)
	a = m.M
	hS = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hS {
		goto a8
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = hT
	if hT != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
a8:
	hU = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < hU {
		goto a9
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = hV
	if hV != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
a9:
	hW = m.G5
	if hR != 0 {
		J = b
		K = hW
		L = hR
		goto c
	}
	d = b
	e = hW
	f = 1894
	goto a
ea:
	da = *(*int32)(unsafe.Add(a, uint32(F)+8))
	db = *(*int32)(unsafe.Add(a, uint32(F)+12))
	hL = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < hL {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = hL + 1
ec:
	hM = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < hM {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = hM + 1
ed:
	hN = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hN {
		goto ba
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hO
	if hO != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ba:
	dc = db
	hP = b + 16
	hQ = 2
	by = da
	goto eb
d6:
	hZ = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < hZ {
		goto bb
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = h0
	if h0 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bz
	nR = m.G10
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	bA = Fn4931(m, nS, b+20, -2147483647)
	a = m.M
	h1 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < h1 {
		goto bc
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = h2
	if h2 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
bc:
	h3 = 1895
	if bA == 0 {
		d = b
		e = g
		f = h3
		goto a
	}
	dd = 0
	Fn4979(m, bA, dd, dd, dd)
	a = m.M
	h4 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < h4 {
		d = b
		e = g
		f = h3
		goto a
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = h5
	h6 = 1895
	if h5 == 0 {
		cq = b
		cr = g
		cs = h6
		ct = bA
		goto q
	}
	d = b
	e = g
	f = h6
	goto a
d4:
	nV = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[116])))
	nW = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	h8 = *(*int32)(unsafe.Add(a, uint32(nW)+72))
	if h8 == 0 {
		goto ee
	}
	nX = m.T0[h8].(func(*base.Module, int32, int32) int32)(m, aj, h7)
	a = m.M
	aa = nX
ef:
	if aa != 0 {
		goto eg
	}
	bc = b
	bd = g
	be = 1896
	bf = aj
	goto p
ee:
	nY = m.Env.PyObject_GetAttr(m, aj, h7)
	a = m.M
	aa = nY
	goto ef
eg:
	h9 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < h9 {
		goto bd
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ia
	if ia != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bd:
	nZ = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	n0 = m.G27
	if nZ == n0 {
		goto eh
	}
	bB = aa
	dg = 0
	ig = -2147483647
	ih = b + 20
ei:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dg
	ii = Fn4931(m, bB, ih, ig)
	a = m.M
	Fn4894(m, dg)
	a = m.M
	ij = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ij {
		goto be
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = ik
	if ik != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
be:
	if ii != 0 {
		cu = b
		cv = g
		cw = ii
		goto D
	}
	d = b
	e = g
	f = 1896
	goto a
eh:
	de = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	df = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ib = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < ib {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = ib + 1
ej:
	ic = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < ic {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = ic + 1
ek:
	id = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < id {
		goto bf
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ie
	if ie != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bf:
	bB = de
	dg = df
	ig = 2
	ih = b + 16
	goto ei
cc:
	oh = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[118])))
	oi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iP = *(*int32)(unsafe.Add(a, uint32(oi)+72))
	if iP == 0 {
		goto el
	}
	oj = m.T0[iP].(func(*base.Module, int32, int32) int32)(m, c, iO)
	a = m.M
	u = oj
em:
	if u != 0 {
		goto en
	}
	d = b
	e = c
	f = 1875
	goto a
cd:
	dh = 1872
	ip = 0
	n3 = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[69])))
	ab = Fn4925(m, n4)
	a = m.M
	if ab == 0 {
		iq = 0
		aN = t
		aO = c
		aP = dh
		aQ = ip
		aR = iq
		aS = iq
		goto e
	}
	n5 = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[98])))
	n6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	is = *(*int32)(unsafe.Add(a, uint32(n6)+72))
	if is == 0 {
		goto eo
	}
	n7 = m.T0[is].(func(*base.Module, int32, int32) int32)(m, c, ir)
	a = m.M
	a9 = n7
ep:
	if a9 != 0 {
		goto eq
	}
	aN = t
	aO = c
	aP = dh
	aQ = ip
	aR = ab
	aS = 0
	goto e
eo:
	n8 = m.Env.PyObject_GetAttr(m, c, ir)
	a = m.M
	a9 = n8
	goto ep
eq:
	n9 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	oa = m.G27
	if n9 == oa {
		goto er
	}
	ix = b + 20
	dk = 0
	bC = ab
	iy = -2147483647
es:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dk
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a9
	bD = Fn4931(m, bC, ix, iy)
	a = m.M
	Fn4894(m, dk)
	a = m.M
	iz = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < iz {
		goto bg
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = iA
	if iA != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bg:
	iB = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < iB {
		goto bh
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = iC
	if iC != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
bh:
	if bD == 0 {
		aK = t
		aL = c
		aM = dh
		goto f
	}
	ob = *(*int32)(unsafe.Add(a, uint32(t)+4))
	oc = m.G27
	if ob == oc {
		goto et
	}
	bE = t
	dn = 0
	iH = b + 20
	iI = -2147483647
eu:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dn
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bD
	G = Fn4931(m, bE, iH, iI)
	a = m.M
	Fn4894(m, dn)
	a = m.M
	iJ = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < iJ {
		goto bi
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = iK
	if iK != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
bi:
	iL = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < iL {
		goto bj
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = iM
	if iM != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
bj:
	if G != 0 {
		goto ev
	}
	d = b
	e = c
	f = 1872
	goto a
er:
	di = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	it = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < it {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = it + 1
ew:
	iu = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < iu {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = iu + 1
ex:
	iv = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < iv {
		goto bk
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = iw
	if iw != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bk:
	ix = b + 16
	dk = dj
	bC = di
	iy = 2
	goto es
et:
	dl = *(*int32)(unsafe.Add(a, uint32(t)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(t)+12))
	iD = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < iD {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = iD + 1
ey:
	iE = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < iE {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = iE + 1
ez:
	iF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < iF {
		goto bl
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = iG
	if iG != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bl:
	bE = dl
	dn = dm
	iH = b + 16
	iI = 2
	goto eu
ev:
	od = m.G22
	if G == od {
		goto bm
	}
	oe = m.G21
	if G == oe {
		goto bm
	}
	of = m.G5
	if G != of {
		goto eA
	}
bm:
	og = m.G22
	jJ = base.B2i32(G == og)
	goto O
eA:
	iN = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	if 0 <= iN {
		jJ = iN
		goto O
	}
	p = c
	q = 1872
	r = G
	goto b
el:
	ok = m.Env.PyObject_GetAttr(m, c, iO)
	a = m.M
	u = ok
	goto em
en:
	ol = m.G22
	if u == ol {
		goto bn
	}
	om = m.G21
	if u == om {
		goto bn
	}
	on = m.G5
	if u != on {
		goto eB
	}
bn:
	oo = m.G22
	iR = base.B2i32(u == oo)
eC:
	iS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < iS {
		goto bo
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = iT
	if iT != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bo:
	if iR == 0 {
		goto eD
	}
	op = m.G1
	oq = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[89])))
	ao = Fn4925(m, oq)
	a = m.M
	if ao != 0 {
		goto eE
	}
	d = b
	e = c
	f = 1876
	goto a
eB:
	iQ = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if 0 <= iQ {
		iR = iQ
		goto eC
	}
	p = c
	q = 1875
	r = u
	goto b
g:
	Fn4894(m, aG)
	a = m.M
	dz = v
	dA = c
	dB = 1876
	dC = aH
	dD = aI
	dE = aJ
	dF = H
	goto Q
bp:
	dy = 0
	aG = dy
	aH = bF
	aI = dy
	aJ = dy
	goto g
eD:
	jG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < jG {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = jG + 1
eF:
	jH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jH
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	oX = m.G1
	oY = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[99])))
	jI = m.Env.PyObject_VectorcallMethod(m, oY, b+16, int32(-2147483647), jH)
	a = m.M
	Fn4894(m, l0)
	a = m.M
	if jI != 0 {
		J = b
		K = c
		L = jI
		goto c
	}
	d = b
	e = c
	f = 1878
	goto a
eE:
	or = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[119])))
	os = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	iV = *(*int32)(unsafe.Add(a, uint32(os)+72))
	if iV == 0 {
		goto eG
	}
	ot = m.T0[iV].(func(*base.Module, int32, int32) int32)(m, ao, iU)
	a = m.M
	H = ot
eH:
	if H != 0 {
		goto eI
	}
	aK = ao
	aL = c
	aM = 1876
	goto f
eG:
	ou = m.Env.PyObject_GetAttr(m, ao, iU)
	a = m.M
	H = ou
	goto eH
eI:
	iW = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < iW {
		goto bq
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = iX
	if iX != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bq:
	bF = 0
	v = m.Env.PyList_New(m, bF)
	a = m.M
	if v == bF {
		goto bp
	}
	ov = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[118])))
	ow = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iZ = *(*int32)(unsafe.Add(a, uint32(ow)+72))
	if iZ == 0 {
		goto eJ
	}
	ox = m.T0[iZ].(func(*base.Module, int32, int32) int32)(m, c, iY)
	a = m.M
	n = ox
eK:
	if n == 0 {
		goto bp
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	oz = m.G28
	if i0 == oz {
		goto eL
	}
	oA = m.G29
	if i0 != oA {
		goto eM
	}
eL:
	i1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if i1 <= 1073741823 {
		goto eN
	}
	b9 = 0
	i = n
	bG = 0
z:
	aC = b9
	aD = 0
eO:
	if bG != 0 {
		goto eP
	}
	oD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	oE = m.G28
	i7 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if oD != oE {
		goto eQ
	}
	if i7 <= aC {
		goto k
	}
	oF = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(oF+aC<<2)))
	i8 = *(*int32)(unsafe.Add(a, uint32(dp)))
	if i8 < 1073741824 {
		ja = i8
		dr = dp
		goto br
	}
	ds = dp
bs:
	jr = aC + 1
	ap = ds
eR:
	if aD == 0 {
		goto A
	}
	js = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < js {
		goto A
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = jt
	if jt != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
A:
	ju = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ju {
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ju + 1
eS:
	oL = m.G8
	jv = *(*int32)(unsafe.Add(a, uint32(oL)+4))
	jw = *(*int32)(unsafe.Add(a, uint32(jv)+52))
	jx = *(*int32)(unsafe.Add(a, uint32(jv)+56))
	if jx == 0 {
		goto bt
	}
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+4))
	if jy == 0 {
		goto bt
	}
	oM = m.G8
	oN = m.T0[jy].(func(*base.Module, int32, int32) int32)(m, oM, ap)
	a = m.M
	aE = oN
bu:
	if aE != 0 {
		goto eT
	}
	aG = ap
	aH = l0
	aI = i
	aJ = 0
	goto g
eJ:
	oy = m.Env.PyObject_GetAttr(m, c, iY)
	a = m.M
	n = oy
	goto eK
bv:
	if 1073741823 < do {
		b9 = b6
		i = b7
		bG = b8
		goto z
	}
	i6 = do + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = i6
	if i6 != 0 {
		b9 = b6
		i = b7
		bG = b8
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	b9 = b6
	i = b7
	bG = b8
	goto z
eM:
	b5 = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if b5 != 0 {
		goto eU
	}
	i4 = 0
	aG = i4
	aH = bF
	aI = i4
	aJ = n
	goto g
eN:
	i2 = i1 + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = i2
	i3 = 0
	b6 = i3
	do = i2
	b7 = n
	b8 = i3
	goto bv
eU:
	oB = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	i5 = *(*int32)(unsafe.Add(a, uint32(oB)+112))
	if i5 == 0 {
		aG = 0
		aH = bF
		aI = b5
		aJ = n
		goto g
	}
	oC = *(*int32)(unsafe.Add(a, uint32(n)))
	b6 = -1
	do = oC
	b7 = b5
	b8 = i5
	goto bv
eV:
	aG = ap
	aH = jD
	aI = i
	aJ = aF
	goto g
k:
	je = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < je {
		goto bw
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = jf
	if jf != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bw:
	Fn4894(m, aD)
	a = m.M
	oJ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	oK = m.G27
	if oJ == oK {
		goto eW
	}
	dv = 0
	jk = -2147483647
	bH = H
	jl = b + 20
eX:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dv
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	jm = Fn4931(m, bH, jl, jk)
	a = m.M
	Fn4894(m, dv)
	a = m.M
	jn = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jn {
		goto bx
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = jo
	if jo != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bx:
	jp = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < jp {
		goto by
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = jq
	if jq != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
by:
	if jm != 0 {
		cu = b
		cv = c
		cw = jm
		goto D
	}
	d = b
	e = c
	f = 1876
	goto a
eP:
	jb = m.T0[bG].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if jb != 0 {
		jr = aC
		ap = jb
		goto eR
	}
	jc = m.Env.PyErr_Occurred(m)
	a = m.M
	if jc == 0 {
		goto k
	}
	oG = m.G18
	oH = *(*int32)(unsafe.Add(a, uint32(oG)))
	oI = Fn4968(m, jc, oH)
	a = m.M
	if oI != 0 {
		goto eY
	}
	jd = 0
	aG = aD
	aH = jd
	aI = i
	aJ = jd
	goto g
br:
	*(*int32)(unsafe.Add(a, uint32(dr))) = ja + 1
	ds = dr
	goto bs
eQ:
	if i7 <= aC {
		goto k
	}
	dq = *(*int32)(unsafe.Add(a, uint32(i+16+aC<<2)))
	i9 = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < i9 {
		ds = dq
		goto bs
	}
	ja = i9
	dr = dq
	goto br
eY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
eW:
	dt = *(*int32)(unsafe.Add(a, uint32(H)+8))
	du = *(*int32)(unsafe.Add(a, uint32(H)+12))
	jg = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < jg {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = jg + 1
eZ:
	jh = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < jh {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = jh + 1
e0:
	ji = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ji {
		goto bz
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = jj
	if jj != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bz:
	dv = du
	jk = 2
	bH = dt
	jl = b + 16
	goto eX
bt:
	if jw == 0 {
		goto e1
	}
	oO = *(*int32)(unsafe.Add(a, uint32(jw)+12))
	if oO != 0 {
		oP = m.G8
		oQ = Fn4948(m, oP, ap)
		a = m.M
		aE = oQ
		goto bu
	}
e1:
	oR = m.G8
	oS = Fn4949(m, oR, ap)
	a = m.M
	aE = oS
	goto bu
eT:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aE
	oT = m.G1
	oU = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	aF = m.Env.PyObject_VectorcallMethod(m, oU, b+16, int32(-2147483646), int32(0))
	a = m.M
	jz = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < jz {
		goto bA
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = jA
	if jA != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
bA:
	jB = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < jB {
		goto bB
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = jC
	if jC != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bB:
	jD = 0
	if aF == 0 {
		aG = ap
		aH = jD
		aI = i
		aJ = 0
		goto g
	}
	oV = *(*int32)(unsafe.Add(a, uint32(v)+16))
	dw = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if oV <= dw {
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = dw + 1
	oW = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(oW+dw<<2))) = aF
	ca = 0
B:
	if ca == 0 {
		aC = jr
		aD = ap
		goto eO
	}
	goto eV
e2:
	dx = m.Env.PyList_Append(m, v, aF)
	a = m.M
	jE = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < jE {
		ca = dx
		goto B
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = jF
	if jF != 0 {
		ca = dx
		goto B
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	ca = dx
	goto B
b6:
	o5 = m.G1
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[89])))
	aq = Fn4925(m, o6)
	a = m.M
	if aq != 0 {
		goto e3
	}
	d = b
	e = c
	f = 1874
	goto a
b8:
	o2 = m.Env.PyObject_GetAttr(m, c, jN)
	a = m.M
	ba = o2
	goto b9
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	o3 = m.G1
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ba
	jP = m.Env.PyObject_VectorcallMethod(m, o4, b+16, int32(-2147483646), int32(0))
	a = m.M
	Fn4894(m, l0)
	a = m.M
	jQ = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < jQ {
		goto bC
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = jR
	if jR != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bC:
	if jP != 0 {
		J = b
		K = c
		L = jP
		goto c
	}
	d = b
	e = c
	f = 1873
	goto a
e3:
	o7 = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[116])))
	o8 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	jT = *(*int32)(unsafe.Add(a, uint32(o8)+72))
	if jT == 0 {
		goto e4
	}
	o9 = m.T0[jT].(func(*base.Module, int32, int32) int32)(m, aq, jS)
	a = m.M
	I = o9
e5:
	if I != 0 {
		goto e6
	}
	aK = aq
	aL = c
	aM = 1874
	goto f
e4:
	pa = m.Env.PyObject_GetAttr(m, aq, jS)
	a = m.M
	I = pa
	goto e5
e6:
	jU = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < jU {
		goto bD
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = jV
	if jV != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bD:
	pb = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[98])))
	pc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jX = *(*int32)(unsafe.Add(a, uint32(pc)+72))
	if jX == 0 {
		goto e7
	}
	pd = m.T0[jX].(func(*base.Module, int32, int32) int32)(m, c, jW)
	a = m.M
	bb = pd
e8:
	if bb != 0 {
		goto b3
	}
	jY = 1874
	jZ = I
	goto N
e7:
	pe = m.Env.PyObject_GetAttr(m, c, jW)
	a = m.M
	bb = pe
	goto e8
b4:
	dI = *(*int32)(unsafe.Add(a, uint32(I)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(I)+12))
	j1 = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < j1 {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = j1 + 1
e9:
	j2 = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < j2 {
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = j2 + 1
fa:
	j3 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < j3 {
		goto bE
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = j4
	if j4 != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bE:
	dK = dJ
	j5 = b + 16
	bI = dI
	j6 = 2
	goto b5
b2:
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = kd
	cb = 0
	if kd != 0 {
		aT = bJ
		aU = bK
		aV = cb
		aW = cb
		aX = bM
		aY = bN
		goto i
	}
	kj = cb
	kk = bJ
	kl = bK
	km = bL
	kn = cb
	ko = bM
	kp = bN
	goto bM
}
func Fn10431(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Y, lY, b, f, lZ, fa, l2, fb, l3, l4, aJ, fc, fd, l5, fe, ff int32
	var fg, fh, l6, dt, l7, a6, fi, fj, l8, l9, ma, fk, du, Z, mb, fl int32
	var mc, fm, md, me, aK, dv, mf, mg, bL, bM, fn, fo, fp, fq, fr, fs int32
	var a7, aL, s, ft, fu, fv, fw, fx, fy, fz, aM, aN, aa, fA, dw, mh int32
	var mi, c, fB, dx, fC, fD, fE, v, fF, dy, mj, mk, w, fG, fH, ml int32
	var mm, mn, mo, fI, fJ, fK, fL, fM, fN, fO, mp, dz, mq, a8, fP, fQ int32
	var mr, ms, mt, fR, K, mu, fS, mv, fT, mw, mx, L, fU, fV, fW, dA int32
	var my, fX, mz, mA, mB, mC, mD, mE, mF, mG, mH, mI, mJ, bN, N, fY int32
	var mK, mL, mM, fZ, f0, a9, f1, f2, mN, mO, mP, mQ, aO, aP, f3, f4 int32
	var dB, dC, f5, f6, ab, bO, al, bP, bQ, f7, f8, f9, ga, gb, gc, gd int32
	var ge, gf, gg, dD, gh, gi, gj, bR, gk, dE, mR, mS, x, gl, gm, mT int32
	var mU, mV, mW, gn, gp, gq, gr, gs, bS, O, mX, mY, p, mZ, m0, P int32
	var m1, m2, bT, dF, gt, gu, gv, gw, dG, ba, gx, gy, j, gz, gA, bU int32
	var dH, m3, dI, gB, gC, m4, m5, m6, m7, m8, m9, na, nb, nc, nd, ne int32
	var bb, nf, dJ, bc, gD, dK, ng, nh, aQ, gE, gF, ni, nj, nk, bV, dL int32
	var gG, gH, gI, gJ, bd, dM, gK, gL, be, gM, gN, gO, gP, bf, dN, gQ int32
	var gR, gS, nl, gT, nm, gU, nn, no, i, bW, bX, np, gV, nq, nr, ns int32
	var nt, gW, nu, nv, gX, nw, gY, gZ, g0, g1, am, g2, g3, nx, ny, dO int32
	var dP, g4, g5, nz, bY, bZ, bg, dQ, dR, Q, g6, g7, g8, g9, ha, t int32
	var y, z, A, B, bh, nA, g, hb, hc, nB, hd, nC, he, nD, nE, R int32
	var nF, hf, nG, hg, nH, nI, S, hh, hi, hj, nJ, nK, hk, nL, nM, nN int32
	var q, hl, hm, hn, nO, nP, ho, hp, hq, b0, nQ, hr, nR, b1, dS, b2 int32
	var b3, hs, k, b4, bi, C, r, e, ac, nS, nT, ht, nU, dT, hu, dU int32
	var hv, hw, dV, b5, dW, hx, nV, nW, nX, hy, hz, dX, l, hA, hB, dY int32
	var hC, nY, dZ, nZ, bj, hD, hE, n0, n1, n2, hF, d0, ad, n3, hG, n4 int32
	var hH, n5, n6, T, d1, d2, d3, n7, hI, n8, hJ, n9, oa, aR, hK, hL int32
	var hM, ob, oc, b6, b7, hN, hO, hP, hQ, bk, aS, hR, hS, d, hT, hU int32
	var hV, hW, hX, hY, hZ, h0, h1, od, oe, of, og, h2, h3, h4, h5, h6 int32
	var oh, oi, D, h7, h8, aT, h9, oj, ok, ol, om, ia, ib, ic, id, ie int32
	var ig, ih, ii, on, oo, E, ij, ik, aU, il, im, in, op, oq, ae, io int32
	var d4, ip, iq, ir, is, it, iu, iv, or, os, F, iw, ix, iy, ot, ou int32
	var ov, ow, iz, iA, iB, iC, iD, ox, d5, oy, bl, iE, iF, oz, oA, oB int32
	var b8, d6, an, oC, iG, oD, iH, oE, oF, n, d7, iI, iJ, d8, oG, iK int32
	var oH, oI, oJ, oK, oL, oM, oN, oO, oP, oQ, oR, bm, ao, iL, oS, d9 int32
	var oT, bn, iM, iN, oU, oV, oW, iO, ap, ea, o, iP, iQ, eb, oX, iR int32
	var iS, oY, oZ, o0, o1, o2, o3, o4, o5, o6, o7, o8, b9, o9, ec, ca int32
	var iT, G, ed, pa, pb, pc, iU, pd, pe, iV, iW, iX, iY, iZ, aV, i0 int32
	var i1, i2, i3, pf, pg, ph, cb, ee, i4, i5, i6, i7, i8, i9, ja, aW int32
	var jb, pi, aq, jc, pj, cc, jd, je, jf, jg, jh, ji, jj, jk, cd, jl int32
	var ef, eg, eh, jm, jn, jo, jp, jq, ce, pk, ei, ar, pl, jr, ej, js int32
	var ek, jt, pm, aX, U, V, pn, ju, po, jv, pp, pq, h, jw, pr, jx int32
	var ps, jy, pt, pu, as, pv, pw, aY, jz, jA, jB, jC, jD, jE, jF, jG int32
	var jH, jI, jJ, jK, jL, jM, jN, jO, H, px, jP, py, jQ, pz, jR, el int32
	var jS, jT, jU, jV, cf, jW, jX, jY, jZ, pA, cg, at, af, pB, j0, pC int32
	var pD, pE, pF, pG, em, j1, j2, en, pH, j3, eo, j4, pI, pJ, ep, j5 int32
	var aZ, j6, j7, pK, eq, pL, bo, j8, j9, pM, pN, pO, ka, u, er, pP int32
	var kb, pQ, pR, pS, pT, pU, pV, pW, pX, pY, pZ, p0, ch, p1, au, kc int32
	var kd, p2, ke, kf, kg, kh, bp, ki, kj, kk, kl, W, km, p3, p4, p5 int32
	var kn, bq, ko, kp, p6, p7, es, et, kq, kr, ks, kt, a0, br, ku, kv int32
	var bs, kw, kx, ky, kz, kA, kB, bt, kC, kD, ci, a1, a2, bu, cj, kE int32
	var kF, kG, kH, kI, X, eu, p8, kJ, kK, ev, kL, bv, kM, ew, kN, kO int32
	var bw, bx, kP, kQ, kR, ck, kS, kT, kU, kV, kW, kX, a3, cl, cm, p9 int32
	var qa, cn, kY, kZ, k0, k1, k2, k3, ex, a4, k4, co, k5, k6, k7, k8 int32
	var ey, k9, la, ez, eA, eB, lb, lc, ld, le, ag, ah, ai, lf, by, bz int32
	var bA, bB, bC, cp, cq, cr, cs, ct, cu, lg, lh, li, lj, eC, eD, eE int32
	var eF, eG, eH, eI, eJ, eK, eL, eM, eN, cv, eO, eP, eQ, eR, eS, eT int32
	var eU, eV, eW, eX, eY, eZ, e0, e1, av, aw, ax, lk, ll, ay, I, J int32
	var e2, lm, ln, lo, lp, lq, cw, lr, ls, lt, aj, cx, cy, cz, cA, cB int32
	var cC, cD, cE, cF, cG, cH, cI, cJ, bD, lu, lv, cK, cL, cM, cN, cO int32
	var cP, cQ, cR, cS, cT, cU, cV, cW, lw, lx, cX, cY, cZ, c0, c1, c2 int32
	var c3, c4, c5, c6, c7, c8, az, ak, aA, a5, c9, bE, bF, bG, bH, aB int32
	var aC, bI, da, ly, lz, db, lA, lB, dc, lC, lD, lE, lF, lG, lH, lI int32
	var lJ, lK, lL, lM, qb, e3, e4, dd, de, e5, e6, e7, e8, e9, lN, df int32
	var dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, lO, lP, aD int32
	var aE, aF, aG, aH, aI, lQ, lR, lS, lT, lU, lV, lW, lX, bJ, bK int32
	_, _ = ns, qa
	Y = 0
	lY = m.G0
	b = lY - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y
	f = m.Env.PyDict_New(m)
	a = m.M
	if f != 0 {
		goto bX
	}
	aM = Y
	aN = 285
d:
	aa = 0
	az = aa
	ak = b
	aA = aM
	a5 = f
	c9 = aN
	bE = aa
	bF = aa
	bG = aa
	bH = aa
	aB = aa
	aC = aa
	bI = aa
q:
	da = *(*int32)(unsafe.Add(a, uint32(ak)+76))
	if da == 0 {
		goto r
	}
	ly = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < ly {
		goto r
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = lz
	if lz != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
r:
	db = *(*int32)(unsafe.Add(a, uint32(ak)+72))
	if db == 0 {
		goto s
	}
	lA = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < lA {
		goto s
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = lB
	if lB != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
s:
	dc = *(*int32)(unsafe.Add(a, uint32(ak)+68))
	if dc == 0 {
		goto t
	}
	lC = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < lC {
		goto t
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = lD
	if lD != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
t:
	if az == 0 {
		goto u
	}
	lE = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < lE {
		goto u
	}
	lF = lE + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = lF
	if lF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
u:
	if aC == 0 {
		goto v
	}
	lG = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < lG {
		goto v
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = lH
	if lH != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
v:
	if aB == 0 {
		goto w
	}
	lI = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < lI {
		goto w
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = lJ
	if lJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
w:
	if aA == 0 {
		goto x
	}
	lK = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < lK {
		goto x
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = lL
	if lL != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
x:
	lM = m.G1
	Fn10279(m, lM+101647, c9, lM+1946)
	a = m.M
	if a5 != 0 {
		goto bY
	}
	df = 0
	dg = ak
	dh = bE
	di = bF
	dj = bG
	dk = bH
	dl = bI
as:
	if dj == 0 {
		aD = df
		aE = dg
		aF = dh
		aG = di
		aH = dk
		aI = dl
		goto y
	}
	dm = df
	dn = dg
	do = dh
	dp = di
	dq = dj
	dr = dk
	ds = dl
bZ:
	lO = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < lO {
		aD = dm
		aE = dn
		aF = do
		aG = dp
		aH = dr
		aI = ds
		goto y
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = lP
	if lP != 0 {
		aD = dm
		aE = dn
		aF = do
		aG = dp
		aH = dr
		aI = ds
		goto y
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
	aD = dm
	aE = dn
	aF = do
	aG = dp
	aH = dr
	aI = ds
y:
	if aH == 0 {
		goto z
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < lQ {
		goto z
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = lR
	if lR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
z:
	if aF == 0 {
		goto A
	}
	lS = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < lS {
		goto A
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = lT
	if lT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
A:
	if aG == 0 {
		goto B
	}
	lU = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < lU {
		goto B
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = lV
	if lV != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
B:
	if aI == 0 {
		bJ = aD
		bK = aE
		goto i
	}
	lW = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < lW {
		bJ = aD
		bK = aE
		goto i
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = lX
	if lX != 0 {
		bJ = aD
		bK = aE
		goto i
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	bJ = aD
	bK = aE
i:
	m.G0 = bK + 80
	return bJ
C:
	if 1073741823 < dd {
		goto at
	}
	lN = dd + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = lN
	if lN != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
at:
	df = e3
	dg = e4
	dh = e6
	di = e7
	dj = e5
	dk = e8
	dl = e9
	goto as
j:
	az = cX
	ak = cY
	aA = cZ
	a5 = c0
	c9 = c1
	bE = c3
	bF = c4
	bG = c2
	bH = c5
	aB = c6
	aC = c7
	bI = c8
	goto q
au:
	lw = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < lw {
		cX = cK
		cY = cL
		cZ = cM
		c0 = cN
		c1 = cO
		c2 = cP
		c3 = cQ
		c4 = cR
		c5 = cT
		c6 = cU
		c7 = cV
		c8 = cW
		goto j
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = lx
	if lx != 0 {
		cX = cK
		cY = cL
		cZ = cM
		c0 = cN
		c1 = cO
		c2 = cP
		c3 = cQ
		c4 = cR
		c5 = cT
		c6 = cU
		c7 = cV
		c8 = cW
		goto j
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
	cX = cK
	cY = cL
	cZ = cM
	c0 = cN
	c1 = cO
	c2 = cP
	c3 = cQ
	c4 = cR
	c5 = cT
	c6 = cU
	c7 = cV
	c8 = cW
	goto j
D:
	lu = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < lu {
		goto av
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = lv
	if lv != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
av:
	if cF == 0 {
		cX = cx
		cY = cy
		cZ = cz
		c0 = cA
		c1 = cB
		c2 = cC
		c3 = cD
		c4 = cE
		c5 = cG
		c6 = cH
		c7 = cI
		c8 = cJ
		goto j
	}
	cK = cx
	cL = cy
	cM = cz
	cN = cA
	cO = cB
	cP = cC
	cQ = cD
	cR = cE
	cS = cF
	cT = cG
	cU = cH
	cV = cI
	cW = cJ
	goto au
aw:
	aj = 0
	cx = aj
	cy = b
	cz = lr
	cA = f
	cB = ls
	cC = c
	cD = aj
	cE = aj
	cF = aj
	cG = aj
	cH = aj
	cI = aj
	cJ = aj
	bD = lt
	goto D
ax:
	cw = 0
	az = lm
	ak = b
	aA = ln
	a5 = f
	c9 = lo
	bE = cw
	bF = cw
	bG = c
	bH = cw
	aB = lp
	aC = lq
	bI = cw
	goto q
a:
	e2 = 0
	lm = e2
	ln = I
	lo = J
	lp = e2
	lq = e2
	goto ax
E:
	I = 0
	J = 293
	goto a
ay:
	ay = 0
	cK = ay
	cL = b
	cM = fU
	cN = f
	cO = 293
	cP = c
	cQ = ay
	cR = ay
	cS = ll
	cT = ay
	cU = ay
	cV = ay
	cW = ay
	goto au
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	gk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gk {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gk + 1
b1:
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dE
	mR = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	x = m.Env.PyObject_VectorcallMethod(m, mS, b+32, int32(-2147483647), dE)
	a = m.M
	gl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gl {
		goto az
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gm
	if gm != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if x != 0 {
		goto b2
	}
	I = dE
	J = 296
	goto a
aA:
	bR = 0
	e3 = f
	e4 = b
	dd = gi
	de = f
	e5 = gj
	e6 = bR
	e7 = bR
	e8 = bR
	e9 = bR
	goto C
b3:
	fA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fA {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = fA + 1
b4:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dw
	mh = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	c = m.Env.PyObject_VectorcallMethod(m, mi, b+32, int32(-2147483647), dw)
	a = m.M
	fB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fB {
		goto F
	}
	dx = fB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dx
	if dx != 0 {
		fD = dx
		goto b5
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	fC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fC {
		goto F
	}
	fD = fC
b5:
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fE
	if fE != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
F:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	if c == v {
		az = v
		ak = b
		aA = dw
		a5 = f
		c9 = dv
		bE = v
		bF = v
		bG = v
		bH = v
		aB = v
		aC = v
		bI = v
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	fF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fF {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fF + 1
b6:
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dy
	mj = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	w = m.Env.PyObject_VectorcallMethod(m, mk, b+32, int32(-2147483647), dy)
	a = m.M
	fG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fG {
		goto aB
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fH
	if fH != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	if w != 0 {
		goto b7
	}
	I = dy
	J = 292
	goto a
bX:
	lZ = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[123])))
	l2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if fb == 0 {
		goto b8
	}
	l3 = m.T0[fb].(func(*base.Module, int32, int32) int32)(m, l0, fa)
	a = m.M
	aJ = l3
b9:
	if aJ != 0 {
		goto ca
	}
	aM = Y
	aN = 287
	goto d
b8:
	l4 = m.Env.PyObject_GetAttr(m, l0, fa)
	a = m.M
	aJ = l4
	goto b9
ca:
	fc = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fc {
		goto aC
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fd
	if fd != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aC:
	l5 = m.G5
	if aJ != l5 {
		goto cb
	}
	fe = *(*int32)(unsafe.Add(a, uint32(f)))
	if fe <= 1073741823 {
		goto cc
	}
	bJ = f
	bK = b
	goto i
cb:
	fg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fg
	fh = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[124])))
	dt = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[125])))
	l7 = *(*int32)(unsafe.Add(a, uint32(dt)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, l6, dt, l7)
	a = m.M
	if a6 == fg {
		goto cd
	}
	fi = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fi {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = fi + 1
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a6
	Z = a6
cf:
	mb = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[123])))
	mc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(mc)+72))
	if fm == 0 {
		goto cg
	}
	md = m.T0[fm].(func(*base.Module, int32, int32) int32)(m, l0, fl)
	a = m.M
	aK = md
ch:
	dv = 290
	if aK != 0 {
		goto ci
	}
	aM = 0
	aN = dv
	goto d
cc:
	ff = fe + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ff
	gi = ff
	gj = 0
	goto aA
cd:
	fj = m.Env.PyErr_Occurred(m)
	a = m.M
	if fj == 0 {
		goto aD
	}
	l8 = m.G13
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	ma = m.Env.PyErr_GivenExceptionMatches(m, fj, l9)
	a = m.M
	if ma != 0 {
		goto cj
	}
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fk
	aM = fk
	aN = 290
	goto d
aD:
	du = Fn10282(m, dt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = du
	if du != 0 {
		Z = du
		goto cf
	}
	aM = 0
	aN = 290
	goto d
cj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aD
cg:
	me = m.Env.PyObject_GetAttr(m, l0, fl)
	a = m.M
	aK = me
	goto ch
ci:
	mf = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	mg = m.G27
	if mf == mg {
		goto ck
	}
	fr = b + 36
	fs = -2147483647
	a7 = Z
	aL = 0
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aL
	s = Fn10267(m, a7, fr, fs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	if aL == 0 {
		goto G
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ft {
		goto G
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fu
	if fu != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	fv = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fv {
		goto aE
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fw
	if fw != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aE:
	fx = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fx {
		goto aF
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fy
	if fy != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aF:
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fz
	if s != 0 {
		goto b3
	}
	aM = fz
	aN = dv
	goto d
ck:
	bL = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	fn = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < fn {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = fn + 1
cm:
	fo = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < fo {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = fo + 1
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bM
	fp = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fp {
		goto aG
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fq
	if fq != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aG:
	fr = b + 32
	fs = 2
	a7 = bM
	aL = bL
	goto cl
b7:
	ml = m.G22
	if w == ml {
		goto aH
	}
	mm = m.G21
	if w == mm {
		goto aH
	}
	mn = m.G5
	if w != mn {
		goto co
	}
aH:
	mo = m.G22
	fK = base.B2i32(w == mo)
cp:
	fL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fL {
		goto aI
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fM
	if fM != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aI:
	if fK != 0 {
		goto b0
	}
	fN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fN
	fO = m.G1
	mp = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[124])))
	dz = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[126])))
	mq = *(*int32)(unsafe.Add(a, uint32(dz)+12))
	a8 = m.Env.X_PyDict_GetItem_KnownHash(m, mp, dz, mq)
	a = m.M
	if a8 == fN {
		goto cq
	}
	fP = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fP {
		K = a8
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = fP + 1
	K = a8
aJ:
	mu = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[127])))
	mv = *(*int32)(unsafe.Add(a, uint32(K)+4))
	fT = *(*int32)(unsafe.Add(a, uint32(mv)+72))
	if fT == 0 {
		goto cr
	}
	mw = m.T0[fT].(func(*base.Module, int32, int32) int32)(m, K, fS)
	a = m.M
	L = mw
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	fU = 0
	if L == fU {
		ll = K
		goto ay
	}
	fV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fV {
		goto aK
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fW
	if fW != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aK:
	dA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	my = m.G26
	if dA != my {
		goto ct
	}
	fX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fX {
		N = c
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fX + 1
	N = c
aL:
	fY = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = mK
	mL = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = mL
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
	mM = *(*int32)(unsafe.Add(a, uint32(N)+8))
	fZ = mM + 27
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(N)+16))
	a9 = Fn10397(m, b+16, 3, fZ, f0<<25>>31+int32(uint32(f0)>>2)&7)
	a = m.M
	if a9 == 0 {
		ll = N
		goto ay
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < f1 {
		goto aM
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = f2
	if f2 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aM:
	mN = *(*int32)(unsafe.Add(a, uint32(L)+4))
	mO = m.G27
	if mN == mO {
		goto cu
	}
	mP = *(*int32)(unsafe.Add(a, uint32(b)+68))
	mQ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ab = mQ
	bO = b + 36
	al = mP
	bP = -2147483647
H:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ab
	bQ = Fn10267(m, al, bO, bP)
	a = m.M
	if ab == 0 {
		goto I
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < f7 {
		goto I
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = f8
	if f8 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	f9 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < f9 {
		goto aN
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ga
	if ga != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aN:
	gb = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gb {
		goto aO
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gc
	if gc != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aO:
	gd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gd
	if bQ != 0 {
		goto cv
	}
	I = gd
	J = 293
	goto a
co:
	fI = 0
	fJ = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if fI <= fJ {
		fK = fJ
		goto cp
	}
	lr = fI
	ls = 292
	lt = w
	goto aw
cq:
	fQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if fQ == 0 {
		goto cw
	}
	mr = m.G13
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	mt = m.Env.PyErr_GivenExceptionMatches(m, fQ, ms)
	a = m.M
	if mt == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cw:
	fR = Fn10282(m, dz)
	a = m.M
	if fR == 0 {
		goto E
	}
	K = fR
	goto aJ
cr:
	mx = m.Env.PyObject_GetAttr(m, K, fS)
	a = m.M
	L = mx
	goto cs
ct:
	mz = m.G24
	if dA != mz {
		goto cx
	}
	mA = m.G24
	mB = *(*int32)(unsafe.Add(a, uint32(mA)+44))
	mC = m.T0[mB].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	bN = mC
aP:
	if bN == 0 {
		goto E
	}
	N = bN
	goto aL
cx:
	mD = m.G25
	if dA == mD {
		mE = m.G25
		mF = *(*int32)(unsafe.Add(a, uint32(mE)+44))
		mG = m.T0[mF].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		bN = mG
		goto aP
	}
	mH = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[130])))
	mJ = m.Env.PyObject_Format(m, c, mI)
	a = m.M
	bN = mJ
	goto aP
cu:
	aO = *(*int32)(unsafe.Add(a, uint32(L)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(L)+8))
	f3 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < f3 {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = f3 + 1
cy:
	f4 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < f4 {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = f4 + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aP
	dB = 2
	dC = b + 32
	f5 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < f5 {
		ab = aO
		bO = dC
		al = aP
		bP = dB
		goto H
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = f6
	if f6 != 0 {
		ab = aO
		bO = dC
		al = aP
		bP = dB
		goto H
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	ab = aO
	bO = dC
	al = aP
	bP = dB
	goto H
cv:
	ge = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ge {
		goto aQ
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = gf
	if gf != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
aQ:
	gg = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(gg <= 1073741823) {
		dD = 0
		dm = f
		dn = b
		do = dD
		dp = dD
		dq = c
		dr = dD
		ds = 0
		goto bZ
	}
	gh = gg + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = gh
	gi = gh
	gj = c
	goto aA
b2:
	mT = m.G22
	if x == mT {
		goto aR
	}
	mU = m.G21
	if x == mU {
		goto aR
	}
	mV = m.G5
	if x != mV {
		goto cA
	}
aR:
	mW = m.G22
	gq = base.B2i32(x == mW)
cB:
	gr = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gr {
		goto aS
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gs
	if gs != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aS:
	if gq != 0 {
		goto cC
	}
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bS
	O = 297
	mX = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[131])))
	p = Fn10268(m, mY)
	a = m.M
	if p == bS {
		I = bS
		J = O
		goto a
	}
	mZ = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[132])))
	P = Fn10268(m, m0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	if P == 0 {
		av = p
		aw = bS
		ax = O
		goto c
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	m2 = m.G27
	if m1 == m2 {
		goto cD
	}
	dG = 0
	ba = P
	gx = b + 36
	gy = -2147483647
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dG
	j = Fn10267(m, ba, gx, gy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	Fn10253(m, dG)
	a = m.M
	gz = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gz {
		goto aT
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gA
	if gA != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aT:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bU
	if j == bU {
		av = p
		aw = bU
		ax = O
		goto c
	}
	dH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m3 = m.G26
	if dH != m3 {
		goto cF
	}
	dI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dI {
		gC = dI
		goto cG
	}
	gB = dI + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = gB
	gC = gB
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	dJ = gC
	bc = j
cH:
	if 1073741823 < dJ {
		goto aU
	}
	gD = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gD
	if gD != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aU:
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dK
	ng = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[133])))
	aQ = m.Env.PyUnicode_Concat(m, nh, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aQ
	if aQ == dK {
		av = p
		aw = dK
		ax = O
		goto c
	}
	gE = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gE {
		goto aV
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gF
	if gF != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	ni = *(*int32)(unsafe.Add(a, uint32(p)+4))
	nj = m.G27
	if ni == nj {
		goto cI
	}
	nk = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bd = p
	dM = nk
	gK = b + 36
	gL = -2147483647
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dM
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aQ
	be = Fn10267(m, bd, gK, gL)
	a = m.M
	Fn10253(m, dM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	gM = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gM {
		goto aW
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gN
	if gN != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	gO = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gO {
		goto aX
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gP
	if gP != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aX:
	bf = 0
	if be == bf {
		I = bf
		J = O
		goto a
	}
	dN = 0
	Fn10314(m, be, dN, dN, dN)
	a = m.M
	gQ = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gQ {
		I = bf
		J = O
		goto a
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gR
	if gR != 0 {
		I = bf
		J = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	I = bf
	J = O
	goto a
cA:
	gn = 0
	gp = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if gn <= gp {
		gq = gp
		goto cB
	}
	lr = gn
	ls = 296
	lt = x
	goto aw
c:
	lk = 0
	lm = av
	ln = aw
	lo = ax
	lp = lk
	lq = lk
	goto ax
cC:
	gS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gS
	nl = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[134])))
	nm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(nm)+72))
	if gU == gS {
		goto cK
	}
	nn = m.T0[gU].(func(*base.Module, int32, int32) int32)(m, l1, gT)
	a = m.M
	i = nn
cL:
	bW = 0
	bX = 299
	if i == bW {
		I = bW
		J = bX
		goto a
	}
	np = m.G5
	if i != np {
		goto cM
	}
	gV = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = gV + 22721
	nq = m.G4
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	ns = m.Env.PyErr_Format(m, nr, gV+122409, b)
	a = m.M
	nt = m.G5
	av = nt
	aw = bW
	ax = bX
	goto c
cD:
	bT = *(*int32)(unsafe.Add(a, uint32(P)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(P)+12))
	gt = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < gt {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = gt + 1
cN:
	gu = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < gu {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = gu + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bT
	gv = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gv {
		goto aY
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gw
	if gw != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aY:
	dG = dF
	ba = bT
	gx = b + 32
	gy = 2
	goto cE
cF:
	m4 = m.G24
	if dH != m4 {
		goto cP
	}
	m5 = m.G24
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)+44))
	m7 = m.T0[m6].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	bb = m7
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bb
	if bb == 0 {
		av = p
		aw = bU
		ax = O
		goto c
	}
	nf = *(*int32)(unsafe.Add(a, uint32(j)))
	dJ = nf
	bc = bb
	goto cH
cP:
	m8 = m.G25
	if dH == m8 {
		m9 = m.G25
		na = *(*int32)(unsafe.Add(a, uint32(m9)+44))
		nb = m.T0[na].(func(*base.Module, int32) int32)(m, j)
		a = m.M
		bb = nb
		goto aZ
	}
	nc = m.G1
	nd = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[130])))
	ne = m.Env.PyObject_Format(m, j, nd)
	a = m.M
	bb = ne
	goto aZ
cI:
	bV = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bV
	dL = *(*int32)(unsafe.Add(a, uint32(p)+8))
	gG = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < gG {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = gG + 1
cQ:
	gH = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < gH {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(dL))) = gH + 1
cR:
	gI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gI {
		goto a0
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gJ
	if gJ != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
a0:
	bd = dL
	dM = bV
	gK = b + 32
	gL = 2
	goto cJ
cK:
	no = m.Env.PyObject_GetAttr(m, l1, gT)
	a = m.M
	i = no
	goto cL
cM:
	gW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	nu = m.G9
	nv = m.G1
	if gW == nu {
		goto cS
	}
	gX = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[135])))
	nw = m.G33
	if gW != nw {
		goto cT
	}
cS:
	gY = m.Env.PyDict_Size(m, i)
	a = m.M
	gZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if gZ <= 1073741823 {
		goto cU
	}
	bg = i
	dQ = gY
	dR = 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bg
	if bg == 0 {
		av = i
		aw = bW
		ax = bX
		goto c
	}
	Q = bg
	g6 = dQ
	g7 = dR
cV:
	g8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < g8 {
		goto a2
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = g9
	if g9 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a2:
	ha = b + 20
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	y = t
	z = t
	A = t
	B = t
J:
	bh = 0
	nA = Fn10410(m, Q, g6, b+64, bh, b+76, g7)
	a = m.M
	switch nA + 1 {
	case 0:
		cx = bh
		cy = b
		cz = t
		cA = f
		cB = 299
		cC = c
		cD = y
		cE = z
		cF = bh
		cG = A
		cH = bh
		cI = bh
		cJ = B
		bD = Q
		goto D
	case 1:
		goto cW
	default:
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		goto K
	}
	hb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < hb {
		goto K
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = hc
	if hc != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
K:
	nB = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[136])))
	nC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	he = *(*int32)(unsafe.Add(a, uint32(nC)+72))
	if he == 0 {
		goto cX
	}
	nD = m.T0[he].(func(*base.Module, int32, int32) int32)(m, g, hd)
	a = m.M
	R = nD
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	if R == 0 {
		goto L
	}
	nF = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[137])))
	nG = *(*int32)(unsafe.Add(a, uint32(R)+4))
	hg = *(*int32)(unsafe.Add(a, uint32(nG)+72))
	if hg == 0 {
		goto cZ
	}
	nH = m.T0[hg].(func(*base.Module, int32, int32) int32)(m, R, hf)
	a = m.M
	S = nH
c0:
	if S == 0 {
		goto L
	}
	hh = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hh {
		goto a3
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hi
	if hi != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
a3:
	hj = *(*int32)(unsafe.Add(a, uint32(S)+4))
	nJ = m.G9
	nK = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[138])))
	if hj == nJ {
		goto c1
	}
	nL = m.G33
	if hj != nL {
		goto c2
	}
c1:
	nM = Fn10411(m, S, hk)
	a = m.M
	q = nM
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	if q == 0 {
		eJ = S
		eK = y
		eL = z
		eM = B
		goto M
	}
	hl = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hl {
		goto a4
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hm
	if hm != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
a4:
	hn = *(*int32)(unsafe.Add(a, uint32(q)+4))
	nO = m.G28
	if hn == nO {
		goto c4
	}
	nP = m.G29
	if hn != nP {
		goto c5
	}
c4:
	ho = *(*int32)(unsafe.Add(a, uint32(q)))
	if ho <= 1073741823 {
		goto c6
	}
	k = q
	b4 = 0
	bi = 0
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	C = y
	r = z
	e = B
	ac = b4
a5:
	if bi != 0 {
		goto c7
	}
	nS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	nT = m.G28
	ht = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if nS != nT {
		goto c8
	}
	if ht <= ac {
		goto k
	}
	nU = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dT = *(*int32)(unsafe.Add(a, uint32(nU+ac<<2)))
	hu = *(*int32)(unsafe.Add(a, uint32(dT)))
	if hu < 1073741824 {
		hw = hu
		dV = dT
		goto a6
	}
	b5 = dT
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b5
	dX = ac + 1
	l = b5
c9:
	if C == 0 {
		goto O
	}
	hA = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hA {
		goto O
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hB
	if hB != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
O:
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dY
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dY
	hC = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[124])))
	dZ = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[139])))
	nZ = *(*int32)(unsafe.Add(a, uint32(dZ)+12))
	bj = m.Env.X_PyDict_GetItem_KnownHash(m, nY, dZ, nZ)
	a = m.M
	if bj == dY {
		goto da
	}
	hD = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < hD {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = hD + 1
db:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bj
	ad = bj
dc:
	n3 = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[140])))
	n4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hH = *(*int32)(unsafe.Add(a, uint32(n4)+72))
	if hH == 0 {
		goto dd
	}
	n5 = m.T0[hH].(func(*base.Module, int32, int32) int32)(m, l1, hG)
	a = m.M
	T = n5
de:
	d1 = 301
	if T != 0 {
		goto df
	}
	d2 = t
	d3 = d1
a8:
	lg = d2
	lh = d3
	li = 0
dg:
	lj = 0
	eC = lg
	eD = lh
	eE = r
	eF = lj
	eG = li
	eH = lj
	eI = e
a9:
	eO = k
	eP = b
	eQ = eC
	eR = f
	eS = eD
	eT = c
	eU = l
	eV = eE
	eW = eF
	eX = eG
	eY = eH
	eZ = eI
	e0 = Q
	e1 = g
ba:
	cx = eO
	cy = eP
	cz = eQ
	cA = eR
	cB = eS
	cC = eT
	cD = eU
	cE = eV
	cF = eW
	cG = e1
	cH = eX
	cI = eY
	cJ = eZ
	bD = e0
	goto D
bb:
	Q = am
	g6 = g1
	g7 = 0
	goto cV
cT:
	if gX == 0 {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	g1 = 0
	am = m.Env.PyObject_VectorcallMethod(m, gX, b+32, int32(-2147483647), g1)
	a = m.M
	if am != 0 {
		goto di
	}
	g2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g2
	av = i
	aw = g2
	ax = bX
	goto c
cU:
	g0 = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = gZ + g0
	bg = i
	dQ = gY
	dR = g0
	goto a1
l:
	bg = bY
	dQ = 0
	dR = bZ
	goto a1
dh:
	nz = m.Env.PyObject_GetIter(m, i)
	a = m.M
	bY = nz
	bZ = 0
	goto l
di:
	g3 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	nx = m.G29
	if g3 == nx {
		goto bb
	}
	ny = m.G28
	if g3 == ny {
		goto bb
	}
	dO = m.Env.PyObject_GetIter(m, am)
	a = m.M
	dP = 0
	g4 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < g4 {
		bY = dO
		bZ = dP
		goto l
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = g5
	if g5 != 0 {
		bY = dO
		bZ = dP
		goto l
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	bY = dO
	bZ = dP
	goto l
L:
	cv = 0
	eO = cv
	eP = b
	eQ = t
	eR = f
	eS = 300
	eT = c
	eU = y
	eV = z
	eW = cv
	eX = cv
	eY = cv
	eZ = B
	e0 = Q
	e1 = g
	goto ba
M:
	eN = 0
	eO = eJ
	eP = b
	eQ = t
	eR = f
	eS = 300
	eT = c
	eU = eK
	eV = eL
	eW = eN
	eX = eN
	eY = eN
	eZ = eM
	e0 = Q
	e1 = g
	goto ba
m:
	eC = cp
	eD = cq
	eE = d
	eF = cr
	eG = cs
	eH = ct
	eI = cu
	goto a9
e:
	cp = by
	cq = bz
	cr = 0
	cs = bA
	ct = bB
	cu = bC
	goto m
b:
	lf = 0
	by = lf
	bz = ag
	bA = ah
	bB = lf
	bC = ai
	goto e
bc:
	cp = lb
	cq = lc
	cr = 0
	cs = ld
	ct = le
	cu = ae
	goto m
P:
	lb = ez
	lc = eA
	ld = eB
	le = 0
	goto bc
f:
	k4 = *(*int32)(unsafe.Add(a, uint32(ce)+92))
	co = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = aX
	if co == 0 {
		goto Q
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < k5 {
		goto Q
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = k6
	if k6 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
Q:
	if U == 0 {
		goto R
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < k7 {
		goto R
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = k8
	if k8 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
R:
	ey = 0
	if V == ey {
		goto S
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < k9 {
		goto S
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = la
	if la != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	ez = ey
	eA = a4
	eB = 0
	goto P
T:
	bu = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cj
	if a2 == cj {
		goto U
	}
	kE = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < kE {
		goto U
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = kF
	if kF != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
U:
	if a1 == 0 {
		goto V
	}
	kG = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < kG {
		goto V
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = kH
	if kH != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
V:
	kI = *(*int32)(unsafe.Add(a, uint32(bu)+92))
	X = *(*int32)(unsafe.Add(a, uint32(kI)))
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(kI))) = eu
	if X == eu {
		goto dj
	}
	p8 = m.G5
	if X != p8 {
		goto dk
	}
dj:
	if X == 0 {
		goto W
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < kJ {
		goto W
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = kK
	if kK != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
W:
	kN = 0
	kO = eu
	bw = kN
	bx = kN
dl:
	Fn10401(m, bu, b+60, b+56, b+52)
	a = m.M
	kP = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < kP {
		goto bd
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = kQ
	if kQ != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bd:
	kR = *(*int32)(unsafe.Add(a, uint32(bu)+92))
	ck = *(*int32)(unsafe.Add(a, uint32(kR)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = kO
	if ck == 0 {
		goto X
	}
	kS = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < kS {
		goto X
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = kT
	if kT != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
X:
	if bx == 0 {
		goto Y
	}
	kU = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < kU {
		goto Y
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = kV
	if kV != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
Y:
	if bw == 0 {
		goto Z
	}
	kW = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < kW {
		goto Z
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = kX
	if kX != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
Z:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cl = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cm == 0 {
		goto be
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(cm)+20))
	if p9 == a3 {
		goto be
	}
	qa = m.Env.PyException_SetTraceback(m, cm, a3)
	a = m.M
be:
	cn = *(*int32)(unsafe.Add(a, uint32(bu)+88))
	*(*int32)(unsafe.Add(a, uint32(bu)+88)) = cm
	if cn == 0 {
		goto aa
	}
	kY = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < kY {
		goto aa
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = kZ
	if kZ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
aa:
	if cl == 0 {
		goto ab
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < k0 {
		goto ab
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = k1
	if k1 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
ab:
	if a3 == 0 {
		goto ac
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < k2 {
		goto ac
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = k3
	if k3 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
ac:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ex
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ex
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ex
	a4 = 312
	goto f
n:
	a1 = ci
	a2 = 0
	goto T
ad:
	ci = 0
	goto n
ae:
	km = m.G1
	p3 = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p3
	p4 = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = W
	p5 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	kn = *(*int32)(unsafe.Add(a, uint32(W)+16))
	bq = Fn10397(m, b+16, 3, p5+24, kn<<25>>31+int32(uint32(kn)>>2)&7)
	a = m.M
	if bq == 0 {
		a1 = W
		a2 = u
		goto T
	}
	ko = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ko {
		goto bf
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = kp
	if kp != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bf:
	p6 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	p7 = m.G27
	if p6 == p7 {
		goto dm
	}
	a0 = 0
	br = u
	ku = -2147483647
	kv = b + 12
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a0
	bs = Fn10267(m, br, kv, ku)
	a = m.M
	if a0 == 0 {
		goto af
	}
	kw = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < kw {
		goto af
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = kx
	if kx != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
af:
	ky = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ky {
		goto bg
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = kz
	if kz != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
bg:
	kA = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < kA {
		goto bh
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = kB
	if kB != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
bh:
	if bs == 0 {
		goto ad
	}
	bt = 0
	Fn10314(m, bs, bt, bt, aZ)
	a = m.M
	kC = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < kC {
		ci = bt
		goto n
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = kD
	if kD != 0 {
		ci = bt
		goto n
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	ci = bt
	goto n
cW:
	ki = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ki {
		goto bi
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = kj
	if kj != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bi:
	kk = *(*int32)(unsafe.Add(a, uint32(f)))
	if kk <= 1073741823 {
		goto do
	}
	df = f
	dg = b
	dh = y
	di = z
	dj = c
	dk = A
	dl = B
	goto as
cX:
	nE = m.Env.PyObject_GetAttr(m, g, hd)
	a = m.M
	R = nE
	goto cY
cZ:
	nI = m.Env.PyObject_GetAttr(m, R, hf)
	a = m.M
	S = nI
	goto c0
c2:
	nN = m.Env.PyObject_GetItem(m, S, hk)
	a = m.M
	q = nN
	goto c3
bj:
	if 1073741823 < dS {
		k = b1
		b4 = b2
		bi = b3
		goto N
	}
	hs = dS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hs
	if hs != 0 {
		k = b1
		b4 = b2
		bi = b3
		goto N
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	k = b1
	b4 = b2
	bi = b3
	goto N
c5:
	b0 = m.Env.PyObject_GetIter(m, q)
	a = m.M
	if b0 == 0 {
		goto L
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	hr = *(*int32)(unsafe.Add(a, uint32(nQ)+112))
	if hr == 0 {
		eJ = b0
		eK = y
		eL = z
		eM = B
		goto M
	}
	nR = *(*int32)(unsafe.Add(a, uint32(q)))
	b1 = b0
	dS = nR
	b2 = -1
	b3 = hr
	goto bj
c6:
	hp = ho + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = hp
	hq = 0
	b1 = q
	dS = hp
	b2 = hq
	b3 = hq
	goto bj
k:
	hy = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hy {
		y = C
		z = r
		A = g
		B = e
		goto J
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hz
	if hz != 0 {
		y = C
		z = r
		A = g
		B = e
		goto J
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	y = C
	z = r
	A = g
	B = e
	goto J
c7:
	dW = m.T0[bi].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dW
	if dW != 0 {
		dX = ac
		l = dW
		goto c9
	}
	hx = m.Env.PyErr_Occurred(m)
	a = m.M
	if hx == 0 {
		goto k
	}
	nV = m.G18
	nW = *(*int32)(unsafe.Add(a, uint32(nV)))
	nX = Fn10303(m, hx, nW)
	a = m.M
	if nX == 0 {
		eJ = k
		eK = C
		eL = r
		eM = e
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
a6:
	*(*int32)(unsafe.Add(a, uint32(dV))) = hw + 1
	b5 = dV
	goto a7
c8:
	if ht <= ac {
		goto k
	}
	dU = *(*int32)(unsafe.Add(a, uint32(k+16+ac<<2)))
	hv = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < hv {
		b5 = dU
		goto a7
	}
	hw = hv
	dV = dU
	goto a6
df:
	n7 = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[143])))
	n8 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	hJ = *(*int32)(unsafe.Add(a, uint32(n8)+72))
	if hJ == 0 {
		goto dp
	}
	n9 = m.T0[hJ].(func(*base.Module, int32, int32) int32)(m, T, hI)
	a = m.M
	aR = n9
dq:
	if aR != 0 {
		goto dr
	}
	hK = 0
	eC = t
	eD = d1
	eE = r
	eF = T
	eG = hK
	eH = hK
	eI = e
	goto a9
da:
	hE = m.Env.PyErr_Occurred(m)
	a = m.M
	if hE == 0 {
		goto bk
	}
	n0 = m.G13
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	n2 = m.Env.PyErr_GivenExceptionMatches(m, hE, n1)
	a = m.M
	if n2 != 0 {
		goto ds
	}
	hF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hF
	d2 = hF
	d3 = 301
	goto a8
bk:
	d0 = Fn10282(m, dZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d0
	if d0 != 0 {
		ad = d0
		goto dc
	}
	d2 = t
	d3 = 301
	goto a8
ds:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bk
dd:
	n6 = m.Env.PyObject_GetAttr(m, l1, hG)
	a = m.M
	T = n6
	goto de
dp:
	oa = m.Env.PyObject_GetAttr(m, T, hI)
	a = m.M
	aR = oa
	goto dq
dr:
	hL = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < hL {
		goto bl
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = hM
	if hM != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bl:
	ob = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	oc = m.G27
	if ob == oc {
		goto dt
	}
	bk = ad
	aS = 0
	hR = -2147483645
	hS = b + 16 | 4
du:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aS
	d = Fn10267(m, bk, hS, hR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	if aS == 0 {
		goto ag
	}
	hT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hT {
		goto ag
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = hU
	if hU != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	hV = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < hV {
		goto bm
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = hW
	if hW != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bm:
	hX = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < hX {
		goto bn
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = hY
	if hY != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bn:
	hZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hZ
	if d != 0 {
		goto dv
	}
	lg = 0
	lh = d1
	li = hZ
	goto dg
dt:
	b6 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	hN = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < hN {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = hN + 1
dw:
	hO = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < hO {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = hO + 1
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b7
	hP = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hP {
		goto bo
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hQ
	if hQ != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bo:
	bk = b7
	aS = b6
	hR = 4
	hS = b + 16
	goto du
dv:
	if r == 0 {
		goto ah
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < h0 {
		goto ah
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = h1
	if h1 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	od = m.G22
	if d == od {
		goto bp
	}
	oe = m.G21
	if d == oe {
		goto bp
	}
	of = m.G5
	if d != of {
		goto dy
	}
bp:
	og = m.G22
	h4 = base.B2i32(d == og)
dz:
	if h4 == 0 {
		C = l
		r = d
		ac = dX
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	h5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h5 {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = h5 + 1
dA:
	h6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h6
	oh = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	D = m.Env.PyObject_VectorcallMethod(m, oi, b+16, int32(-2147483647), h6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	h7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h7 {
		goto bq
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = h8
	if h8 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bq:
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	h9 = 306
	if D == aT {
		ag = h9
		ah = aT
		ai = e
		goto b
	}
	oj = m.G22
	if D == oj {
		goto br
	}
	ok = m.G21
	if D == ok {
		goto br
	}
	ol = m.G5
	if D != ol {
		goto dB
	}
br:
	om = m.G22
	ic = base.B2i32(D == om)
dC:
	id = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < id {
		goto bs
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ie
	if ie != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bs:
	ig = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ig
	if ic == ig {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	ih = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ih {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ih + 1
dE:
	ii = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ii
	on = m.G1
	oo = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	E = m.Env.PyObject_VectorcallMethod(m, oo, b+16, int32(-2147483647), ii)
	a = m.M
	ij = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ij {
		goto bt
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ik
	if ik != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bt:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aU
	il = 307
	if E == aU {
		ag = il
		ah = aU
		ai = e
		goto b
	}
	im = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < im {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = im + 1
dF:
	in = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = in
	op = m.G1
	oq = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
	ae = m.Env.PyObject_VectorcallMethod(m, oq, b+16, int32(-2147483647), in)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ae
	io = *(*int32)(unsafe.Add(a, uint32(E)))
	if io < 1073741824 {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
ai:
	if ae == 0 {
		ag = il
		ah = aU
		ai = e
		goto b
	}
	if e == 0 {
		goto aj
	}
	is = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < is {
		goto aj
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = it
	if it != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aj:
	iu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < iu {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = iu + 1
dH:
	iv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iv
	or = m.G1
	os = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	F = m.Env.PyObject_VectorcallMethod(m, os, b+16, int32(-2147483647), iv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	iw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < iw {
		goto bu
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ix
	if ix != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bu:
	iy = 308
	if F != 0 {
		goto dI
	}
	ez = 0
	eA = iy
	eB = aU
	goto P
dy:
	h2 = 0
	h3 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if h2 <= h3 {
		h4 = h3
		goto dz
	}
	ag = 302
	ah = h2
	ai = e
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	C = l
	r = d
	e = bp
	ac = dX
	goto a5
bv:
	m.Env.X_Py_Dealloc(m, kg)
	a = m.M
	bp = kh
	goto g
bw:
	jp = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < jp {
		goto bx
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = jq
	if jq != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	if jo != 0 {
		goto dJ
	}
	H = ae
o:
	px = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[148])))
	py = *(*int32)(unsafe.Add(a, uint32(g)+4))
	jQ = *(*int32)(unsafe.Add(a, uint32(py)+72))
	if jQ == 0 {
		goto dK
	}
	pz = m.T0[jQ].(func(*base.Module, int32, int32) int32)(m, g, jP)
	a = m.M
	au = pz
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = au
	kc = 314
	if au == 0 {
		ag = kc
		ah = aU
		ai = H
		goto b
	}
	kd = 0
	p2 = m.Env.PyDict_SetItem(m, f, au, H)
	a = m.M
	if p2 < kd {
		ag = kc
		ah = kd
		ai = H
		goto b
	}
	ke = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ke {
		bp = H
		goto g
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = kf
	if kf != 0 {
		bp = H
		goto g
	}
	kg = au
	kh = H
	goto bv
ak:
	by = 0
	bz = 317
	bA = aT
	bB = n
	bC = e
	goto e
dM:
	jm = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < jm {
		bp = e
		goto g
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = jn
	if jn != 0 {
		bp = e
		goto g
	}
	kg = cd
	kh = e
	goto bv
al:
	by = ef
	bz = eg
	bA = 0
	bB = eh
	bC = e
	goto e
dB:
	ia = 0
	ib = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if ia <= ib {
		ic = ib
		goto dC
	}
	ef = 0
	eg = h9
	eh = ia
	goto al
dD:
	iC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = iC
	iD = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[124])))
	d5 = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[126])))
	oy = *(*int32)(unsafe.Add(a, uint32(d5)+12))
	bl = m.Env.X_PyDict_GetItem_KnownHash(m, ox, d5, oy)
	a = m.M
	if bl == iC {
		goto dN
	}
	iE = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < iE {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = iE + 1
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bl
	an = bl
dP:
	oC = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[127])))
	oD = *(*int32)(unsafe.Add(a, uint32(an)+4))
	iH = *(*int32)(unsafe.Add(a, uint32(oD)+72))
	if iH == 0 {
		goto dQ
	}
	oE = m.T0[iH].(func(*base.Module, int32, int32) int32)(m, an, iG)
	a = m.M
	n = oE
dR:
	d7 = 316
	if n == 0 {
		ag = d7
		ah = aT
		ai = e
		goto b
	}
	iI = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < iI {
		goto by
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = iJ
	if iJ != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
by:
	d8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	oG = m.G26
	if d8 != oG {
		goto dS
	}
	iK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iK {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = iK + 1
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	ao = d
dU:
	iL = m.G1
	oS = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[124])))
	d9 = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[132])))
	oT = *(*int32)(unsafe.Add(a, uint32(d9)+12))
	bn = m.Env.X_PyDict_GetItem_KnownHash(m, oS, d9, oT)
	a = m.M
	if bn == 0 {
		goto dV
	}
	iM = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < iM {
		ap = bn
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = iM + 1
	ap = bn
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ea
	o = Fn10267(m, ap, ha, -2147483647)
	a = m.M
	if o != 0 {
		goto dW
	}
	cp = 0
	cq = 317
	cr = ea
	cs = ap
	ct = n
	cu = e
	goto m
dG:
	d4 = io + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = d4
	if d4 == 0 {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	iq = d4
dY:
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ir
	if ir != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto ai
dX:
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	ip = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ip {
		goto ai
	}
	iq = ip
	goto dY
dI:
	ot = m.G22
	if F == ot {
		goto bA
	}
	ou = m.G21
	if F == ou {
		goto bA
	}
	ov = m.G5
	if F != ov {
		goto dZ
	}
bA:
	ow = m.G22
	jo = base.B2i32(F == ow)
	goto bw
dZ:
	iz = 0
	iA = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if iz <= iA {
		jo = iA
		goto bw
	}
	iB = 0
	lb = iB
	lc = iy
	ld = iB
	le = iz
	goto bc
dN:
	iF = m.Env.PyErr_Occurred(m)
	a = m.M
	if iF == 0 {
		goto bB
	}
	oz = m.G13
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	oB = m.Env.PyErr_GivenExceptionMatches(m, iF, oA)
	a = m.M
	if oB != 0 {
		goto d0
	}
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b8
	by = b8
	bz = 316
	bA = b8
	bB = b8
	bC = e
	goto e
bB:
	d6 = Fn10282(m, d5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d6
	if d6 != 0 {
		an = d6
		goto dP
	}
	ag = 316
	ah = aT
	ai = e
	goto b
d0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bB
dQ:
	oF = m.Env.PyObject_GetAttr(m, an, iG)
	a = m.M
	n = oF
	goto dR
dS:
	oH = m.G24
	if d8 != oH {
		goto d1
	}
	oI = m.G24
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)+44))
	oK = m.T0[oJ].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	bm = oK
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bm
	if bm == 0 {
		goto ak
	}
	ao = bm
	goto dU
d1:
	oL = m.G25
	if d8 == oL {
		oM = m.G25
		oN = *(*int32)(unsafe.Add(a, uint32(oM)+44))
		oO = m.T0[oN].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		bm = oO
		goto bC
	}
	oP = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[130])))
	oR = m.Env.PyObject_Format(m, d, oQ)
	a = m.M
	bm = oR
	goto bC
dV:
	iN = m.Env.PyErr_Occurred(m)
	a = m.M
	if iN == 0 {
		goto d2
	}
	oU = m.G13
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	oW = m.Env.PyErr_GivenExceptionMatches(m, iN, oV)
	a = m.M
	if oW == 0 {
		goto ak
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d2:
	iO = Fn10282(m, d9)
	a = m.M
	if iO == 0 {
		goto ak
	}
	ap = iO
	goto bz
dW:
	iP = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < iP {
		goto bD
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = iQ
	if iQ != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bD:
	eb = *(*int32)(unsafe.Add(a, uint32(o)+4))
	oX = m.G26
	if eb != oX {
		goto d3
	}
	iR = *(*int32)(unsafe.Add(a, uint32(o)))
	if iR <= 1073741823 {
		goto d4
	}
	G = o
am:
	ed = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pa
	pb = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = pb
	pc = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = pc
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao
	iU = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G
	pd = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	pe = *(*int32)(unsafe.Add(a, uint32(G)+8))
	iV = *(*int32)(unsafe.Add(a, uint32(G)+16))
	iW = 25
	iX = 31
	iY = 2
	iZ = 7
	aV = Fn10397(m, b+32, 5, pd+pe+54, iV<<(uint(iW)%32)>>(uint(iX)%32)+int32(uint32(iV)>>(uint(iY)%32))&iZ|(iU<<(uint(iW)%32)>>(uint(iX)%32)+int32(uint32(iU)>>(uint(iY)%32))&iZ))
	a = m.M
	if aV != 0 {
		goto d5
	}
	cp = 0
	cq = 317
	cr = ea
	cs = G
	ct = n
	cu = e
	goto m
bE:
	if 1073741823 < ec {
		G = ca
		goto am
	}
	iT = ec + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = iT
	if iT != 0 {
		G = ca
		goto am
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	G = ca
	goto am
d3:
	oY = m.G24
	if eb != oY {
		goto d6
	}
	oZ = m.G24
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)+44))
	o1 = m.T0[o0].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	b9 = o1
bF:
	if b9 != 0 {
		goto d7
	}
	by = o
	bz = 317
	bA = 0
	bB = n
	bC = e
	goto e
d4:
	iS = iR + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = iS
	ec = iS
	ca = o
	goto bE
d6:
	o2 = m.G25
	if eb == o2 {
		o3 = m.G25
		o4 = *(*int32)(unsafe.Add(a, uint32(o3)+44))
		o5 = m.T0[o4].(func(*base.Module, int32) int32)(m, o)
		a = m.M
		b9 = o5
		goto bF
	}
	o6 = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[130])))
	o8 = m.Env.PyObject_Format(m, o, o7)
	a = m.M
	b9 = o8
	goto bF
d7:
	o9 = *(*int32)(unsafe.Add(a, uint32(o)))
	ec = o9
	ca = b9
	goto bE
d5:
	i0 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < i0 {
		goto bG
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = i1
	if i1 != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	i2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < i2 {
		goto bH
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = i3
	if i3 != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bH:
	pf = *(*int32)(unsafe.Add(a, uint32(n)+4))
	pg = m.G27
	if pf == pg {
		goto d8
	}
	ph = *(*int32)(unsafe.Add(a, uint32(b)+72))
	i8 = ph
	i9 = -2147483647
	ja = ha
	aW = n
d9:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i8
	jb = m.G1
	pi = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = pi
	aq = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[153])))
	if aq != 0 {
		goto ea
	}
	ef = aV
	eg = d7
	eh = aW
	goto al
d8:
	cb = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cb
	ee = *(*int32)(unsafe.Add(a, uint32(n)+8))
	i4 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < i4 {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = i4 + 1
eb:
	i5 = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < i5 {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(ee))) = i5 + 1
ec:
	i6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < i6 {
		goto bI
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = i7
	if i7 != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bI:
	i8 = cb
	i9 = 2
	ja = b + 16
	aW = ee
	goto d9
ea:
	jc = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < jc {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = jc + 1
ed:
	pj = m.Env.PyObject_Vectorcall(m, aW, ja, i9, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pj
	cc = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cc == 0 {
		goto an
	}
	jd = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < jd {
		goto an
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = je
	if je != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	jf = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < jf {
		goto bJ
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = jg
	if jg != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bJ:
	jh = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < jh {
		goto bK
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ji
	if ji != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bK:
	jj = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < jj {
		goto bL
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = jk
	if jk != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bL:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cd != 0 {
		goto dM
	}
	jl = 0
	ef = jl
	eg = d7
	eh = jl
	goto al
dK:
	p1 = m.Env.PyObject_GetAttr(m, g, jP)
	a = m.M
	au = p1
	goto dL
h:
	jV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jV
	cf = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cf == jV {
		goto ao
	}
	jW = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < jW {
		goto ao
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = jX
	if jX != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
ao:
	jY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jY
	jZ = *(*int32)(unsafe.Add(a, uint32(ce)+88))
	pA = m.G17
	cg = 310
	if jZ == jY {
		a4 = cg
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(jZ)+4))
	af = *(*int32)(unsafe.Add(a, uint32(pA)))
	if at == af {
		goto ap
	}
	pB = *(*int32)(unsafe.Add(a, uint32(af)+4))
	j0 = *(*int32)(unsafe.Add(a, uint32(pB)+84))
	if j0&67108864 == 0 {
		goto ee
	}
	pC = Fn10414(m, at, af)
	a = m.M
	ep = pC
bM:
	if ep == 0 {
		a4 = cg
		goto f
	}
ap:
	j5 = m.G1
	Fn10279(m, j5+101647, 310, j5+1946)
	a = m.M
	Fn10401(m, ce, b+76, b+72, b+68)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	j6 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < j6 {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = j6 + 1
ef:
	j7 = m.G1
	pK = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[124])))
	eq = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[131])))
	pL = *(*int32)(unsafe.Add(a, uint32(eq)+12))
	bo = m.Env.X_PyDict_GetItem_KnownHash(m, pK, eq, pL)
	a = m.M
	if bo == 0 {
		goto eg
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < j8 {
		u = bo
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = j8 + 1
	u = bo
bN:
	er = *(*int32)(unsafe.Add(a, uint32(l)+4))
	pP = m.G26
	if er != pP {
		goto eh
	}
	kb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < kb {
		W = l
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = kb + 1
	W = l
	goto ae
bO:
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = jU
	if jU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto h
ei:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	jS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < jS {
		goto h
	}
	jT = jS
	goto bO
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	goto h
ej:
	jR = *(*int32)(unsafe.Add(a, uint32(h)))
	if jR < 1073741824 {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	goto h
dJ:
	ce = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	pk = *(*int32)(unsafe.Add(a, uint32(ce)+92))
	ei = pk
el:
	ar = *(*int32)(unsafe.Add(a, uint32(ei)))
	if ar == 0 {
		goto em
	}
	pl = m.G5
	if ar != pl {
		goto en
	}
em:
	jr = *(*int32)(unsafe.Add(a, uint32(ei)+4))
	if jr != 0 {
		ei = jr
		goto el
	}
	ej = 0
	aX = ej
	U = ej
	V = ej
eo:
	pn = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[140])))
	po = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jv = *(*int32)(unsafe.Add(a, uint32(po)+72))
	if jv == 0 {
		goto ep
	}
	pp = m.T0[jv].(func(*base.Module, int32, int32) int32)(m, l1, ju)
	a = m.M
	h = pp
eq:
	if h == 0 {
		goto bP
	}
	jw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < jw {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = jw + 1
er:
	pr = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[154])))
	ps = *(*int32)(unsafe.Add(a, uint32(g)+4))
	jy = *(*int32)(unsafe.Add(a, uint32(ps)+72))
	if jy == 0 {
		goto es
	}
	pt = m.T0[jy].(func(*base.Module, int32, int32) int32)(m, g, jx)
	a = m.M
	as = pt
et:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = as
	if as == 0 {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = as
	pv = m.G1
	pw = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	aY = m.Env.PyObject_VectorcallMethod(m, pw, b+16, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aY
	jz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < jz {
		goto bQ
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = jA
	if jA != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bQ:
	jB = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < jB {
		goto bR
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = jC
	if jC != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	jD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < jD {
		goto bS
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = jE
	if jE != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bS:
	jF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jF
	if aY == jF {
		goto bP
	}
	jG = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < jG {
		goto bT
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = jH
	if jH != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bT:
	jI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = jI
	if U == jI {
		goto aq
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < jJ {
		goto aq
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = jK
	if jK != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aq:
	if aX == 0 {
		goto ar
	}
	jL = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < jL {
		goto ar
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = jM
	if jM != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ar:
	if V == 0 {
		H = aY
		goto o
	}
	jN = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < jN {
		H = aY
		goto o
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = jO
	if jO != 0 {
		H = aY
		goto o
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	H = aY
	goto o
en:
	js = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < js {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = js + 1
eu:
	ek = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	jt = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < jt {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(ek))) = jt + 1
ev:
	pm = m.Env.PyException_GetTraceback(m, ar)
	a = m.M
	aX = ar
	U = ek
	V = pm
	goto eo
ep:
	pq = m.Env.PyObject_GetAttr(m, l1, ju)
	a = m.M
	h = pq
	goto eq
es:
	pu = m.Env.PyObject_GetAttr(m, g, jx)
	a = m.M
	as = pu
	goto et
ek:
	el = jR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = el
	if el == 0 {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	jT = el
	goto bO
ee:
	pD = *(*int32)(unsafe.Add(a, uint32(at)+4))
	pE = *(*int32)(unsafe.Add(a, uint32(pD)+84))
	if -1 < pE {
		goto p
	}
	if -1 < j0 {
		goto p
	}
	pF = *(*int32)(unsafe.Add(a, uint32(at)+84))
	if pF&1073741824 == 0 {
		goto p
	}
	pG = int32(*(*uint8)(unsafe.Add(a, uint32(af)+87)))
	if pG&64 == 0 {
		goto p
	}
	em = *(*int32)(unsafe.Add(a, uint32(at)+172))
	if em == 0 {
		goto ew
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(em)+8))
	if j1 < 1 {
		a4 = cg
		goto f
	}
	j2 = j1
	en = em + 16
ex:
	pH = *(*int32)(unsafe.Add(a, uint32(en)))
	if pH == af {
		goto ap
	}
	j3 = j2 + -1
	if j3 == 0 {
		a4 = cg
		goto f
	}
	j2 = j3
	en = en + 4
	goto ex
p:
	pJ = m.Env.PyErr_GivenExceptionMatches(m, at, af)
	a = m.M
	ep = pJ
	goto bM
ew:
	eo = at
ey:
	if eo == 0 {
		goto ez
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(eo)+128))
	if j4 != af {
		eo = j4
		goto ey
	}
	goto ap
ez:
	pI = m.G15
	ep = base.B2i32(af == pI)
	goto bM
eg:
	j9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j9 == 0 {
		goto eA
	}
	pM = m.G13
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	pO = m.Env.PyErr_GivenExceptionMatches(m, j9, pN)
	a = m.M
	if pO == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eA:
	ka = Fn10282(m, eq)
	a = m.M
	if ka == 0 {
		goto ad
	}
	u = ka
	goto bN
eh:
	pQ = m.G24
	if er != pQ {
		goto eB
	}
	pR = m.G24
	pS = *(*int32)(unsafe.Add(a, uint32(pR)+44))
	pT = m.T0[pS].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	ch = pT
bU:
	if ch != 0 {
		W = ch
		goto ae
	}
	a1 = 0
	a2 = u
	goto T
eB:
	pU = m.G25
	if er == pU {
		pV = m.G25
		pW = *(*int32)(unsafe.Add(a, uint32(pV)+44))
		pX = m.T0[pW].(func(*base.Module, int32) int32)(m, l)
		a = m.M
		ch = pX
		goto bU
	}
	pY = m.G1
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[130])))
	p0 = m.Env.PyObject_Format(m, l, pZ)
	a = m.M
	ch = p0
	goto bU
do:
	kl = kk + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = kl
	e3 = f
	e4 = b
	dd = kl
	de = f
	e5 = c
	e6 = y
	e7 = z
	e8 = A
	e9 = B
	goto C
dm:
	es = *(*int32)(unsafe.Add(a, uint32(u)+8))
	et = *(*int32)(unsafe.Add(a, uint32(u)+12))
	kq = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < kq {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(et))) = kq + 1
eC:
	kr = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < kr {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = kr + 1
eD:
	ks = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ks {
		goto bV
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = kt
	if kt != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bV:
	a0 = et
	br = es
	ku = 2
	kv = b + 8
	goto dn
dk:
	ev = *(*int32)(unsafe.Add(a, uint32(X)+4))
	kL = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < kL {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(ev))) = kL + 1
eE:
	bv = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if bv != 0 {
		goto eF
	}
	ew = 0
bW:
	kO = X
	bw = ew
	bx = ev
	goto dl
eF:
	kM = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < kM {
		ew = bv
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = kM + 1
	ew = bv
	goto bW
S:
	ez = ey
	eA = a4
	eB = 0
	goto P
bY:
	qb = *(*int32)(unsafe.Add(a, uint32(a5)))
	e3 = 0
	e4 = ak
	dd = qb
	de = a5
	e5 = bG
	e6 = bE
	e7 = bF
	e8 = bH
	e9 = bI
	goto C
}
