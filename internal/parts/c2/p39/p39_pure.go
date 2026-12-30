//go:build !arm64 && !amd64

package p39

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p38"
	"unsafe"
)

func Fn1061(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aR + 46340
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aR + 21106
	jE = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto bw
	}
	dS = aR + 4536
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dS
	if l2 < 2 {
		goto by
	}
	dT = 3
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dT
	jF = m.G13
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	jH = m.Env.PyErr_Format(m, jG, aR+104387, b)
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
	Fn886(m, ju+46324, 562, ju+2447)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cp + 46340
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cp + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cp + 21106
	nF = m.G13
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	nH = m.Env.PyErr_Format(m, nG, cp+104387, b+32)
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
	Fn886(m, i4+46324, q, i4+2447)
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
	jx = Fn978(m, l3, l1+l2<<2, b+64, b+88, l2, cu, jw+46340)
	a = m.M
	if jx < 0 {
		goto l
	}
	dK = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if dK != 0 {
		bt = dK
		goto bE
	}
	jy = m.G12
	dL = *(*int32)(unsafe.Add(a, uint32(jy)))
	if 1073741823 < dL {
		goto bF
	}
	jz = m.G12
	*(*int32)(unsafe.Add(a, uint32(jz))) = dL + 1
bF:
	dM = m.G12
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
	jC = m.G12
	dQ = *(*int32)(unsafe.Add(a, uint32(jC)))
	if 1073741823 < dQ {
		goto bL
	}
	jD = m.G12
	*(*int32)(unsafe.Add(a, uint32(jD))) = dQ + 1
bL:
	dR = m.G12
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
	dS = aR + 5039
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
	jO = m.G12
	if S == jO {
		goto Y
	}
	jP = m.G11
	if S == jP {
		goto Y
	}
	jQ = m.G5
	if S != jQ {
		goto bP
	}
Y:
	jR = m.G12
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
	aU = Fn895(m, j1, b+68, -2147483647)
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
	aV = Fn896(m, ay, bx, bx)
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
	kc = m.G17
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
	cG = Fn899(m, cF)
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
	ku = m.G22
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
	e5 = Fn895(m, bA, by, bz)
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
	kn = m.G17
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
	cI = Fn899(m, cH)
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
	kJ = m.G22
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
	bE = Fn895(m, aj, bD, bC)
	a = m.M
	Fn871(m, a2)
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
	aB = Fn883(m, kM)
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
	ae = Fn1026(m, c, kP, aB)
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
	aC = Fn883(m, kS)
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
	Fn871(m, fF)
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
	a3 = Fn883(m, kY)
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
	k1 = m.G22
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
	bI = Fn895(m, al, bG, bH)
	a = m.M
	Fn871(m, a5)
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
	aE = Fn883(m, lb)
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
	h = Fn1026(m, x, le, aE)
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
	aF = Fn883(m, lg)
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
	aG = Fn883(m, ls)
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
	e = Fn1026(m, x, lv, aG)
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
	a9 = Fn883(m, ly)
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
	lo = m.G22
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
	cX = Fn895(m, an, bL, bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cX
	Fn871(m, a8)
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
	lB = m.G22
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
	bP = Fn895(m, bO, bM, bN)
	a = m.M
	Fn871(m, gK)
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
	gP = Fn883(m, lG)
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
	aH = Fn883(m, lJ)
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
	B = Fn895(m, aH, b+68, -2147483647)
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
	lL = m.G25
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
	aI = Fn1025(m, b+64, 3, l5+20, gX<<25>>31+int32(uint32(gX)>>2)&7)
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
	lQ = m.G23
	if c4 == lQ {
		lR = m.G23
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
	l7 = m.G22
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
	bb = Fn895(m, ba, g5, g6)
	a = m.M
	Fn871(m, c6)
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
	Fn934(m, bb, aJ, aJ, aJ)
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
	Fn882(m, b0, b+144, b+140, b+136)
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
	af = Fn883(m, mm)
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
	ag = Fn883(m, mo)
	a = m.M
	if ag == 0 {
		J = b1
		K = ap
		goto c
	}
	mp = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	mq = m.G22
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
	F = Fn895(m, bf, hs, ht)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = F
	Fn871(m, da)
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
	mr = m.G25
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
	Fn871(m, m2)
	a = m.M
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bo
	Fn871(m, W)
	a = m.M
	m3 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn871(m, m3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bo
	m4 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn871(m, m4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bo
	Fn871(m, V)
	a = m.M
	m5 = m.G53
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	m7 = Fn885(m, b0, m6)
	a = m.M
	if m7 == bo {
		iH = Q
		goto do
	}
	ii = m.G1
	Fn886(m, ii+46324, Q, ii+2447)
	a = m.M
	Fn887(m, b0, b+156, b+148, b+152)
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
	aN = Fn883(m, m9)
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
	Fn871(m, du)
	a = m.M
	Fn871(m, dt)
	a = m.M
	Fn871(m, ds)
	a = m.M
	Fn1031(m, cg, b+120, b+116, b+112)
	a = m.M
	Fn887(m, cg, b+132, b+128, b+124)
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
	Fn888(m, cg, nv, nw, nx)
	a = m.M
	ny = *(*int32)(unsafe.Add(a, uint32(b)+132))
	nz = *(*int32)(unsafe.Add(a, uint32(b)+128))
	nA = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn925(m, cg, ny, nz, nA)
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
	Fn888(m, b0, nB, nC, nD)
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
	mV = m.G32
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
	bn = Fn935(m, P, h5, b8)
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
	Fn871(m, mZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b9
	m0 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn871(m, m0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b9
	m1 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn871(m, m1)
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
	mw = m.G23
	if dc == mw {
		mx = m.G23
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
	mH = m.G22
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
	bh = Fn895(m, aq, b4, b5)
	a = m.M
	Fn871(m, bg)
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
	Fn934(m, bh, bi, bi, bi)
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
	U = Fn883(m, mL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = U
	di = 627
	if U == dh {
		J = dh
		K = di
		goto c
	}
	mM = *(*int32)(unsafe.Add(a, uint32(U)+4))
	mN = m.G22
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
	bk = Fn895(m, bj, hT, hU)
	a = m.M
	Fn871(m, dk)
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
	Fn934(m, bk, bl, bl, bl)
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
	G = Fn895(m, aN, b+68, -2147483647)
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
	na = m.G25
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
	bp = Fn1025(m, b+64, 3, np+24, iq<<25>>31+int32(uint32(iq)>>2)&7)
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
	nf = m.G23
	if dq == nf {
		ng = m.G23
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
	Fn925(m, ns, nt, w, nu)
	a = m.M
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cf
	iz = cf
	iA = 634
	goto dL
}
func Fn1093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var df, iL, b, dg, bn, dh, cd, di, ce, dj, cf, dk, iM, iN, cg, dl int32
	var ch, dm, ci, dn, bo, iO, iP, iQ, iR, iS, do, dp, cj, ck, iT, cl int32
	var cm, aJ, aK, iU, iV, iW, iX, dq, g, c, d, bp, dr, ds, iY, dt int32
	var iZ, du, i0, i1, ag, bq, i2, i3, dv, dw, dx, dy, dz, cn, dA, i4 int32
	var dB, i5, dC, i6, i7, u, i8, i9, ja, jb, dD, dE, aX, dF, dG, dH int32
	var dI, dJ, jc, co, jd, aY, dK, dL, je, jf, jg, dM, E, jh, dN, ji int32
	var dO, jj, jk, e, dP, dQ, dR, jl, cp, jm, aZ, dS, dT, jn, jo, jp int32
	var cq, cr, ah, jq, dU, jr, dV, js, jt, f, dW, dX, dY, R, dZ, d0 int32
	var d1, d2, d3, d4, z, d5, d6, d7, d8, d9, ea, ju, jv, jw, jx, h int32
	var eb, ec, ed, jy, jz, ee, ef, cs, eg, jA, eh, br, ei, ej, a0, jB int32
	var jC, jD, jE, ct, ek, el, em, jF, jG, jH, bs, en, a1, eo, a2, a3 int32
	var ep, q, eq, er, cu, jI, cv, ai, a4, es, et, eu, cw, jJ, ev, jK int32
	var jL, ew, ex, ey, ez, eA, jM, jN, jO, eB, eC, eD, eE, eF, eG, aj int32
	var ak, a5, eH, eI, eJ, eK, cx, eL, eM, eN, eO, eP, jP, jQ, jR, jS int32
	var a6, eQ, eR, al, am, an, ao, eS, cy, eT, eU, eV, eW, eX, eY, eZ int32
	var e0, jT, i, j, k, r, s, e1, bt, jU, cz, ap, jV, e2, cA, e3 int32
	var cB, e4, jW, aL, F, G, e5, e6, jX, cC, jY, a7, e7, e8, jZ, j0 int32
	var j1, e9, H, fa, j2, j3, j4, cD, j5, j6, fb, j7, fc, j8, j9, ka int32
	var kb, aq, S, fd, fe, ff, fg, kc, kd, aM, bu, fh, fi, ke, kf, a8 int32
	var fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, bv, kg int32
	var cE, ar, kh, fx, cF, fy, fz, fA, fB, fC, bw, fD, fE, fF, bx, fG int32
	var fH, a9, by, fI, fJ, fK, fL, ki, as, T, kj, fM, kk, kl, km, kn int32
	var ko, cG, fN, cH, fO, kp, fP, cI, fQ, kq, kr, cJ, bz, ks, cK, kt int32
	var ba, fR, fS, ku, kv, kw, fT, l, kx, cL, bA, ky, kz, kA, fU, A int32
	var kB, fV, kC, fW, kD, kE, n, cM, kF, fX, fY, kG, kH, kI, kJ, kK int32
	var kL, kM, kN, kO, kP, kQ, bB, kR, bC, cN, fZ, B, f0, kS, kT, f1 int32
	var kU, kV, f2, f3, f4, f5, f6, bb, f7, f8, f9, ga, kW, kX, cO, cP int32
	var gb, gc, gd, ge, aN, gf, bc, gg, kY, gh, gi, gj, gk, gl, gm, gn int32
	var bd, cQ, gp, gq, cR, gr, cS, gs, kZ, aO, I, J, gt, gu, k0, k1 int32
	var k2, cT, k3, k4, gv, k5, gw, k6, k7, k8, k9, K, la, lb, be, gx int32
	var gy, gz, lc, ld, bD, gA, gB, gC, gD, cU, gE, gF, gG, gH, gI, gJ int32
	var gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, aP, gV, le, bE, at int32
	var U, lf, gW, lg, lh, li, lj, lk, cV, gX, cW, gY, ll, gZ, cX, g0 int32
	var lm, ln, cY, bF, lo, cZ, lp, bf, g1, g2, lq, lr, ls, g3, p, lt int32
	var g4, bG, lu, lv, lw, g5, C, lx, g6, ly, g7, lz, lA, o, c0, lB int32
	var g8, g9, lC, lD, lE, lF, lG, lH, lI, lJ, lK, lL, lM, bH, lN, bI int32
	var c1, ha, D, hb, lO, lP, hc, lQ, lR, hd, he, hf, hg, hh, bg, hi int32
	var hj, hk, hl, lS, lT, c2, c3, hm, hn, ho, hp, aQ, hq, bh, hr, lU int32
	var hs, ht, hu, hv, hw, hx, hy, bi, c4, hz, hA, hB, bj, hC, c5, c6 int32
	var c7, c8, au, av, aw, ax, ay, hD, bJ, hE, hF, hG, hH, hI, hJ, bK int32
	var bL, hK, V, W, X, Y, Z, hL, bM, hM, hN, hO, hP, hQ, hR, c9 int32
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, hS, hT, hU, da, bN, bO int32
	var bP, bQ, bR, db, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, hV, hW int32
	var dc, dd, L, N, O, P, de, hX, hY, hZ, h0, h1, h2, h3, h4, h5 int32
	var t, v, aa, ab, ac, ad, w, ae, af, x, y, b2, h6, h7, b3, h8 int32
	var h9, b4, ia, ib, b5, ic, id, ie, ig, ih, ii, ij, ik, il, im, in int32
	var aR, Q, aS, aT, aU, aV, aW, io, ip, iq, ir, is, it, iu, iv, iw int32
	var ix, b6, iy, iz, b7, iA, iB, b8, iC, iD, bk, b9, lV, lW, lX, ca int32
	var iE, iF, cb, iG, iH, cc, iI, iJ, iK, bl, bm int32
	var lY, lZ int64
	_, _, _, _, _ = iQ, jE, jH, jO, lX
	df = 0
	iL = m.G0
	b = iL - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	dg = m.G1
	lY = *(*int64)(unsafe.Add(a, uint32(dg)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(dg)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = lZ
	if l3 == df {
		goto ah
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bn < 0 {
		goto i
	}
	if bn == 0 {
		goto ah
	}
	dh = l1 + l2<<2
	switch l2 {
	case 0:
		goto bo
	case 1:
		goto ai
	case 2:
		goto aj
	case 3:
		goto bp
	default:
	}
bq:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	bo = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bo + 50856
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bo + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bo + 21106
	iO = m.G13
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	iQ = m.Env.PyErr_Format(m, iP, bo+104387, b+48)
	a = m.M
j:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cb == 0 {
		goto s
	}
	iG = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < iG {
		goto s
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = iH
	if iH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
s:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cc == 0 {
		goto t
	}
	iI = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < iI {
		goto t
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = iJ
	if iJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
t:
	iK = m.G1
	Fn886(m, iK+50840, 1229, iK+2447)
	a = m.M
	bl = 0
	bm = b
k:
	m.G0 = bm + 160
	return bl
i:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ca == 0 {
		goto j
	}
	iE = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < iE {
		goto j
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = iF
	if iF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
	goto j
d:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	b9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b9 + 50856
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b9 + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b9 + 21106
	lV = m.G13
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	lX = m.Env.PyErr_Format(m, lW, b9+104387, b+80)
	a = m.M
	goto i
br:
	bk = aK + 2
	goto d
bs:
	bk = aK + 3
	goto d
bt:
	bk = l2 + ck
	goto d
l:
	g = *(*int32)(unsafe.Add(a, uint32(b)+112))
	c = *(*int32)(unsafe.Add(a, uint32(b)+104))
	d = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bp
	dr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dr {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dr + 1
bu:
	ds = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ds {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ds + 1
bv:
	iY = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[18])))
	iZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	du = *(*int32)(unsafe.Add(a, uint32(iZ)+72))
	if du == 0 {
		goto bw
	}
	i0 = m.T0[du].(func(*base.Module, int32, int32) int32)(m, c, dt)
	a = m.M
	ag = i0
bx:
	if ag != 0 {
		goto by
	}
	dc = 1230
ak:
	dd = 0
	L = dd
	N = dc
	O = dd
	P = dd
a:
	de = 0
	hX = de
	hY = d
	hZ = g
	h0 = L
	h1 = N
	h2 = O
	h3 = P
	h4 = de
	h5 = de
bz:
	t = b
	v = hX
	aa = hY
	ab = hZ
	ac = h0
	ad = h1
	w = 0
	ae = h2
	af = h3
	x = h4
	y = h5
c:
	b2 = *(*int32)(unsafe.Add(a, uint32(t)+156))
	if b2 == 0 {
		goto u
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < h6 {
		goto u
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = h7
	if h7 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
u:
	b3 = *(*int32)(unsafe.Add(a, uint32(t)+152))
	if b3 == 0 {
		goto v
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < h8 {
		goto v
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = h9
	if h9 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
v:
	b4 = *(*int32)(unsafe.Add(a, uint32(t)+148))
	if b4 == 0 {
		goto w
	}
	ia = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < ia {
		goto w
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = ib
	if ib != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
w:
	b5 = *(*int32)(unsafe.Add(a, uint32(t)+144))
	if b5 == 0 {
		goto x
	}
	ic = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < ic {
		goto x
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = id
	if id != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
x:
	if w == 0 {
		goto y
	}
	ie = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ie {
		goto y
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ig
	if ig != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
y:
	if v == 0 {
		goto z
	}
	ih = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ih {
		goto z
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ii
	if ii != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
z:
	if x == 0 {
		goto A
	}
	ij = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ij {
		goto A
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ik
	if ik != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
A:
	if y == 0 {
		goto B
	}
	il = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < il {
		goto B
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = im
	if im != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
B:
	in = m.G1
	Fn886(m, in+50840, ad, in+2447)
	a = m.M
	aR = 0
	Q = t
	aS = aa
	aT = ab
	aU = ac
	aV = ae
	aW = af
al:
	if aU == 0 {
		goto C
	}
	io = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < io {
		goto C
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ip
	if ip != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
C:
	if aW == 0 {
		goto D
	}
	iq = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < iq {
		goto D
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ir
	if ir != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
D:
	if aV == 0 {
		goto E
	}
	is = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < is {
		goto E
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = it
	if it != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
E:
	if aS == 0 {
		goto F
	}
	iu = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < iu {
		goto F
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = iv
	if iv != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
F:
	if aT == 0 {
		goto G
	}
	iw = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < iw {
		goto G
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ix
	if ix != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
G:
	b6 = *(*int32)(unsafe.Add(a, uint32(Q)+104))
	if b6 == 0 {
		goto H
	}
	iy = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < iy {
		goto H
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = iz
	if iz != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
H:
	b7 = *(*int32)(unsafe.Add(a, uint32(Q)+108))
	if b7 == 0 {
		goto I
	}
	iA = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < iA {
		goto I
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = iB
	if iB != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
I:
	b8 = *(*int32)(unsafe.Add(a, uint32(Q)+112))
	if b8 == 0 {
		bl = aR
		bm = Q
		goto k
	}
	iC = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < iC {
		bl = aR
		bm = Q
		goto k
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = iD
	if iD != 0 {
		bl = aR
		bm = Q
		goto k
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
	bl = aR
	bm = Q
	goto k
am:
	do = 3
	dp = l2 & do
	if dp == do {
		cm = l2
		goto bA
	}
	cj = b + 104 + l2<<2
	ck = 0
bB:
	iT = *(*int32)(unsafe.Add(a, uint32(cj)))
	if iT == 0 {
		goto bt
	}
	cl = ck + 1
	if dp^cl != 3 {
		cj = cj + 4
		ck = cl
		goto bB
	}
	cm = l2 + cl
bA:
	if uint32(l2) < 3 {
		goto l
	}
	aJ = b + 104 + cm<<2
	aK = cm
bC:
	iU = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if iU == 0 {
		bk = aK
		goto d
	}
	iV = *(*int32)(unsafe.Add(a, uint32(aJ+4)))
	if iV != 0 {
		goto bD
	}
	bk = aK + 1
	goto d
bo:
	iR = m.G1
	iS = Fn978(m, l3, dh, b+128, b+104, l2, bn, iR+50856)
	a = m.M
	if iS < 0 {
		goto i
	}
	goto am
ah:
	if l2 != 3 {
		goto bq
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l1)))
	dl = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < dl {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = dl + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < dm {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = dm + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < dn {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = dn + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ci
	goto l
ai:
	cf = *(*int32)(unsafe.Add(a, uint32(l1)))
	dk = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < dk {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = dk + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cf
	iM = m.G1
	iN = Fn978(m, l3, dh, b+128, b+104, l2, bn, iM+50856)
	a = m.M
	if iN < 0 {
		goto i
	}
	if 2 < uint32(l2) {
		goto l
	}
	goto am
aj:
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < dj {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = dj + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ce
	goto ai
bp:
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	di = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < di {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = di + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cd
	goto aj
bD:
	iW = *(*int32)(unsafe.Add(a, uint32(aJ+8)))
	if iW == 0 {
		goto br
	}
	iX = *(*int32)(unsafe.Add(a, uint32(aJ+12)))
	if iX == 0 {
		goto bs
	}
	dq = aK + 4
	if dq != 3 {
		aJ = aJ + 16
		aK = dq
		goto bC
	}
	goto l
bw:
	i1 = m.Env.PyObject_GetAttr(m, c, dt)
	a = m.M
	ag = i1
	goto bx
by:
	bq = 0
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[33])))
	dv = Fn1057(m, ag, i3)
	a = m.M
	if bq <= dv {
		goto bK
	}
	hT = ag
	hU = 1230
bL:
	da = 0
	bN = hT
	bO = da
	bP = hU
	bQ = da
	bR = da
J:
	db = 0
	bS = bN
	bT = db
	bU = d
	bV = g
	bW = bO
	bX = bP
	bY = bQ
	bZ = bR
	b0 = db
	b1 = db
bM:
	hV = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < hV {
		t = b
		v = bT
		aa = bU
		ab = bV
		ac = bW
		ad = bX
		w = bq
		ae = bY
		af = bZ
		x = b0
		y = b1
		goto c
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = hW
	if hW != 0 {
		t = b
		v = bT
		aa = bU
		ab = bV
		ac = bW
		ad = bX
		w = bq
		ae = bY
		af = bZ
		x = b0
		y = b1
		goto c
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	t = b
	v = bT
	aa = bU
	ab = bV
	ac = bW
	ad = bX
	w = bq
	ae = bY
	af = bZ
	x = b0
	y = b1
	goto c
bK:
	dw = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dw {
		goto an
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dx
	if dx != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
an:
	if dv == 0 {
		goto bN
	}
	dy = 0
	dz = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[34])))
	dA = *(*int32)(unsafe.Add(a, uint32(cn)))
	if dA < 1073741824 {
		goto bO
	}
	i = d
	j = g
	k = cn
	r = dy
	s = 0
ao:
	e1 = b + 124
	bt = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jU = *(*int32)(unsafe.Add(a, uint32(bt)+92))
	cz = jU
bP:
	ap = *(*int32)(unsafe.Add(a, uint32(cz)))
	if ap == 0 {
		goto bQ
	}
	jV = m.G5
	if ap != jV {
		goto bR
	}
bQ:
	e2 = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	if e2 != 0 {
		cz = e2
		goto bP
	}
	cA = 0
	aL = cA
	F = cA
	G = cA
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c
	e5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e5 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e5 + 1
bT:
	e6 = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[11])))
	cC = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[35])))
	jY = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	a7 = m.Env.X_PyDict_GetItem_KnownHash(m, jX, cC, jY)
	a = m.M
	if a7 == 0 {
		goto bU
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < e7 {
		H = a7
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = e7 + 1
	H = a7
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	fa = b + 132
	j2 = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[36])))
	j4 = m.G39
	cD = *(*int32)(unsafe.Add(a, uint32(j4)+4))
	if j3 != cD {
		goto bV
	}
	fb = 24
bW:
	j7 = m.G39
	fc = *(*int32)(unsafe.Add(a, uint32(j7+fb)))
	if fc == 0 {
		goto aq
	}
	j8 = m.G39
	j9 = m.T0[fc].(func(*base.Module, int32, int32, int32, int32) int32)(m, j8, fa, -2147483646, 0)
	a = m.M
	aq = j9
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aq
	if aq == 0 {
		goto ar
	}
	S = m.Env.PyNumber_Add(m, H, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = S
	if S == 0 {
		goto ar
	}
	fd = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fd {
		goto as
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fe
	if fe != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
as:
	ff = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ff {
		goto at
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fg
	if fg != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
at:
	kc = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[37])))
	aM = m.Env.PyNumber_Add(m, S, kd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aM
	bu = *(*int32)(unsafe.Add(a, uint32(S)))
	if aM == 0 {
		goto bY
	}
	if 1073741823 < bu {
		goto au
	}
	fh = bu + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fh
	if fh != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
au:
	fi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = fi
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aM
	ke = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	a8 = m.Env.PyObject_VectorcallMethod(m, kf, b+128, int32(-2147483646), fi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a8
	fj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fj {
		goto av
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fk
	if fk != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	fl = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fl {
		goto aw
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fm
	if fm != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aw:
	fn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fn
	if a8 == fn {
		goto b
	}
	fo = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fo {
		goto ax
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fp
	if fp != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
ax:
	fq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fq
	if F == fq {
		goto K
	}
	fr = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fr {
		goto K
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fs
	if fs != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
K:
	if aL == 0 {
		goto L
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ft {
		goto L
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fu
	if fu != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
L:
	if G == 0 {
		goto M
	}
	fv = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fv {
		goto M
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fw
	if fw != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
M:
	bv = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	kg = *(*int32)(unsafe.Add(a, uint32(bv)+92))
	cE = kg
bZ:
	ar = *(*int32)(unsafe.Add(a, uint32(cE)))
	if ar == 0 {
		goto b0
	}
	kh = m.G5
	if ar != kh {
		goto b1
	}
b0:
	fx = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	if fx != 0 {
		cE = fx
		goto bZ
	}
	cF = 0
	aO = cF
	I = cF
	J = cF
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c
	gt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gt {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gt + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	gu = b + 132
	k0 = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[36])))
	k2 = m.G39
	cT = *(*int32)(unsafe.Add(a, uint32(k2)+4))
	if k1 != cT {
		goto b4
	}
	gv = 24
b5:
	k5 = m.G39
	gw = *(*int32)(unsafe.Add(a, uint32(k5+gv)))
	if gw == 0 {
		goto ay
	}
	k6 = m.G39
	k7 = m.T0[gw].(func(*base.Module, int32, int32, int32, int32) int32)(m, k6, gu, -2147483646, 0)
	a = m.M
	K = k7
b6:
	if K == 0 {
		goto b7
	}
	la = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[37])))
	be = m.Env.PyNumber_Add(m, K, lb)
	a = m.M
	if be == 0 {
		goto b8
	}
	gx = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gx {
		goto az
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gy
	if gy != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
az:
	gz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gz
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = be
	lc = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	bD = m.Env.PyObject_VectorcallMethod(m, ld, b+128, int32(-2147483646), gz)
	a = m.M
	gA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gA {
		goto aA
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gB
	if gB != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	gC = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gC {
		goto aB
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gD
	if gD != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	if bD != 0 {
		goto b9
	}
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cU
N:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aP
	gV = *(*int32)(unsafe.Add(a, uint32(bv)+88))
	le = m.G54
	bE = 1249
	if gV == aP {
		bj = bE
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(gV)+4))
	U = *(*int32)(unsafe.Add(a, uint32(le)))
	if at == U {
		goto O
	}
	lf = *(*int32)(unsafe.Add(a, uint32(U)+4))
	gW = *(*int32)(unsafe.Add(a, uint32(lf)+84))
	if gW&67108864 == 0 {
		goto ca
	}
	lg = Fn900(m, at, U)
	a = m.M
	cY = lg
aC:
	if cY == 0 {
		bj = bE
		goto e
	}
O:
	bF = m.G1
	Fn886(m, bF+50840, 1249, bF+2447)
	a = m.M
	Fn887(m, bv, b+152, b+144, b+148)
	a = m.M
	lo = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[11])))
	cZ = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[20])))
	lp = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
	bf = m.Env.X_PyDict_GetItem_KnownHash(m, lo, cZ, lp)
	a = m.M
	if bf == 0 {
		goto cb
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < g1 {
		p = bf
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = g1 + 1
	p = bf
aD:
	lt = m.G1
	g4 = 1252
	bG = m.Env.PyObject_Repr(m, j)
	a = m.M
	if bG == 0 {
		goto aE
	}
	lu = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[24])))
	lv = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	lw = m.G25
	if lv == lw {
		C = bG
		goto cc
	}
	g5 = Fn1021(m, bG, lu)
	a = m.M
	if g5 == 0 {
		goto aE
	}
	C = g5
cc:
	lx = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[18])))
	ly = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g7 = *(*int32)(unsafe.Add(a, uint32(ly)+72))
	if g7 == 0 {
		goto cd
	}
	lz = m.T0[g7].(func(*base.Module, int32, int32) int32)(m, c, g6)
	a = m.M
	o = lz
ce:
	if o != 0 {
		goto cf
	}
	au = C
	av = 0
	aw = 1253
	ax = p
	ay = aP
P:
	hD = *(*int32)(unsafe.Add(a, uint32(bv)+92))
	bJ = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = aO
	if bJ == 0 {
		goto Q
	}
	hE = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < hE {
		goto Q
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = hF
	if hF != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
Q:
	if I == 0 {
		goto R
	}
	hG = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hG {
		goto R
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hH
	if hH != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
R:
	if J == 0 {
		az = au
		aA = av
		aB = i
		aC = j
		aD = k
		aE = aw
		aF = r
		aG = s
		aH = ax
		aI = ay
		goto f
	}
	hI = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hI {
		az = au
		aA = av
		aB = i
		aC = j
		aD = k
		aE = aw
		aF = r
		aG = s
		aH = ax
		aI = ay
		goto f
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hJ
	if hJ != 0 {
		az = au
		aA = av
		aB = i
		aC = j
		aD = k
		aE = aw
		aF = r
		aG = s
		aH = ax
		aI = ay
		goto f
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	az = au
	aA = av
	aB = i
	aC = j
	aD = k
	aE = aw
	aF = r
	aG = s
	aH = ax
	aI = ay
f:
	if az != 0 {
		bS = az
		bT = aA
		bU = aB
		bV = aC
		bW = aD
		bX = aE
		bY = aF
		bZ = aG
		b0 = aH
		b1 = aI
		goto bM
	}
	hX = aA
	hY = aB
	hZ = aC
	h0 = aD
	h1 = aE
	h2 = aF
	h3 = aG
	h4 = aH
	h5 = aI
	goto bz
aF:
	dc = 1235
	goto ak
aG:
	hS = 0
	L = hS
	N = 1236
	O = hS
	P = e
	goto a
S:
	L = 0
	N = 1238
	O = f
	P = e
	goto a
aH:
	c9 = 0
	az = ai
	aA = cw
	aB = d
	aC = g
	aD = c9
	aE = 1238
	aF = f
	aG = e
	aH = c9
	aI = c9
	goto f
aI:
	*(*int32)(unsafe.Add(a, uint32(eY))) = eU + 1
	jT = *(*int32)(unsafe.Add(a, uint32(eV)))
	i = eW
	j = eX
	k = jT
	r = eZ
	s = e0
	goto ao
bN:
	i4 = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[38])))
	i5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(i5)+72))
	if dC == 0 {
		goto cg
	}
	i6 = m.T0[dC].(func(*base.Module, int32, int32) int32)(m, c, dB)
	a = m.M
	u = i6
ch:
	if u != 0 {
		goto ci
	}
	dc = 1234
	goto ak
bO:
	eU = dA
	eV = dz + 790804
	eW = d
	eX = g
	eY = cn
	eZ = dy
	e0 = 0
	goto aI
cg:
	i7 = m.Env.PyObject_GetAttr(m, c, dB)
	a = m.M
	u = i7
	goto ch
ci:
	i8 = m.G12
	if u == i8 {
		goto aJ
	}
	i9 = m.G11
	if u == i9 {
		goto aJ
	}
	ja = m.G5
	if u != ja {
		goto cj
	}
aJ:
	jb = m.G12
	dF = base.B2i32(u == jb)
ck:
	dG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dG {
		goto aK
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dH
	if dH != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aK:
	if dF != 0 {
		goto cl
	}
	dI = 0
	al = d
	am = g
	an = dI
	ao = dI
g:
	eS = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[39])))
	eT = *(*int32)(unsafe.Add(a, uint32(cy)))
	if eT <= 1073741823 {
		goto cm
	}
	i = al
	j = am
	k = cy
	r = an
	s = ao
	goto ao
cj:
	dD = 0
	dE = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if dD <= dE {
		dF = dE
		goto ck
	}
	aX = 0
	az = u
	aA = dD
	aB = d
	aC = g
	aD = aX
	aE = 1234
	aF = aX
	aG = aX
	aH = aX
	aI = aX
	goto f
cl:
	dJ = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[11])))
	co = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[40])))
	jd = *(*int32)(unsafe.Add(a, uint32(co)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, jc, co, jd)
	a = m.M
	if aY == 0 {
		goto cn
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < dK {
		E = aY
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = dK + 1
	E = aY
aL:
	jh = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[41])))
	ji = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(ji)+72))
	if dO == 0 {
		goto co
	}
	jj = m.T0[dO].(func(*base.Module, int32, int32) int32)(m, E, dN)
	a = m.M
	e = jj
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e
	if e != 0 {
		goto cq
	}
	hT = E
	hU = 1235
	goto bL
cn:
	dL = m.Env.PyErr_Occurred(m)
	a = m.M
	if dL == 0 {
		goto cr
	}
	je = m.G17
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	jg = m.Env.PyErr_GivenExceptionMatches(m, dL, jf)
	a = m.M
	if jg == 0 {
		goto aF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cr:
	dM = Fn899(m, co)
	a = m.M
	if dM == 0 {
		goto aF
	}
	E = dM
	goto aL
co:
	jk = m.Env.PyObject_GetAttr(m, E, dN)
	a = m.M
	e = jk
	goto cp
cq:
	dP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dP {
		goto aM
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dQ
	if dQ != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aM:
	dR = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[11])))
	cp = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[40])))
	jm = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	aZ = m.Env.X_PyDict_GetItem_KnownHash(m, jl, cp, jm)
	a = m.M
	if aZ == 0 {
		goto cs
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < dS {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = dS + 1
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aZ
	ah = aZ
cu:
	jq = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[42])))
	jr = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(jr)+72))
	if dV == 0 {
		goto cv
	}
	js = m.T0[dV].(func(*base.Module, int32, int32) int32)(m, ah, dU)
	a = m.M
	f = js
cw:
	if f == 0 {
		goto aG
	}
	dW = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dW {
		goto aN
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dX
	if dX != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aN:
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dY
	R = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if R != 0 {
		goto cx
	}
	L = dY
	N = 1237
	O = f
	P = e
	goto a
cs:
	dT = m.Env.PyErr_Occurred(m)
	a = m.M
	if dT == 0 {
		goto aO
	}
	jn = m.G17
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	jp = m.Env.PyErr_GivenExceptionMatches(m, dT, jo)
	a = m.M
	if jp != 0 {
		goto cy
	}
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cq
	L = cq
	N = 1236
	O = cq
	P = e
	goto a
aO:
	cr = Fn899(m, cp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cr
	if cr == 0 {
		goto aG
	}
	ah = cr
	goto cu
cy:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aO
cv:
	jt = m.Env.PyObject_GetAttr(m, ah, dU)
	a = m.M
	f = jt
	goto cw
cx:
	dZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dZ {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dZ + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = d
	d0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d0 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = d0 + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = g
	d1 = 0
	d2 = m.Env.PySequence_Contains(m, e, R)
	a = m.M
	if !(d1 <= d2) {
		bN = R
		bO = d1
		bP = 1237
		bQ = f
		bR = e
		goto J
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < d3 {
		goto aP
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = d4
	if d4 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aP:
	if d2 != 1 {
		goto cB
	}
	z = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if z == 0 {
		goto S
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d5 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = d5 + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = d
	d6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d6 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = d6 + 1
cD:
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = g
	d7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+52))
	d9 = *(*int32)(unsafe.Add(a, uint32(d7)+56))
	if d9 == 0 {
		goto aQ
	}
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+4))
	if ea == 0 {
		goto aQ
	}
	ju = m.T0[ea].(func(*base.Module, int32, int32) int32)(m, e, z)
	a = m.M
	h = ju
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = h
	if h != 0 {
		goto cE
	}
	bN = z
	bO = 0
	bP = 1238
	bQ = f
	bR = e
	goto J
cB:
	cx = 0
	eL = m.Env.PySequence_Contains(m, f, d)
	a = m.M
	if cx <= eL {
		goto cF
	}
	L = cx
	N = 1239
	O = f
	P = e
	goto a
aQ:
	if d8 == 0 {
		goto cG
	}
	jv = *(*int32)(unsafe.Add(a, uint32(d8)+12))
	if jv != 0 {
		jw = Fn1023(m, e, z)
		a = m.M
		h = jw
		goto aR
	}
cG:
	jx = Fn1024(m, e, z)
	a = m.M
	h = jx
	goto aR
cE:
	eb = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eb {
		goto aS
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ec
	if ec != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aS:
	ed = *(*int32)(unsafe.Add(a, uint32(h)+4))
	jy = m.G32
	if ed == jy {
		goto cH
	}
	jz = m.G37
	if ed != jz {
		goto cI
	}
	ee = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ee != 2 {
		a0 = ee
		goto aT
	}
	ef = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(ef)))
	eg = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < eg {
		eh = ef
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = eg + 1
	jA = *(*int32)(unsafe.Add(a, uint32(h)+12))
	eh = jA
cJ:
	br = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ei {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = ei + 1
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = br
	a2 = cs
	a3 = br
aU:
	ep = *(*int32)(unsafe.Add(a, uint32(h)))
	if ep <= 1073741823 {
		goto cL
	}
	aj = a2
	ak = a3
	a5 = b + 156
m:
	*(*int32)(unsafe.Add(a, uint32(a5))) = 0
	eH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eH {
		goto aV
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eI
	if eI != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aV:
	eJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if eJ <= 1073741823 {
		goto cM
	}
	al = aj
	am = ak
	an = f
	ao = e
	goto g
aW:
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
	aj = eD
	ak = eF
	a5 = eG
	goto m
cL:
	eB = ep + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eB
	eC = b + 156
	if eB != 0 {
		aj = a2
		ak = a3
		a5 = eC
		goto m
	}
	eD = a2
	eE = h
	eF = a3
	eG = eC
	goto aW
cI:
	q = m.Env.PyObject_GetIter(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = q
	if q == 0 {
		goto S
	}
	eq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eq {
		goto aX
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = er
	if er != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aX:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cu
	jI = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(jI)+112))
	ai = m.T0[cv].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if ai == cu {
		es = cu
		goto cN
	}
	a4 = m.T0[cv].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a4
	if a4 != 0 {
		goto cO
	}
	es = 1
cN:
	et = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < et {
		goto aY
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eu
	if eu != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aY:
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cw
	jJ = Fn1027(m)
	a = m.M
	if jJ == cw {
		goto cP
	}
	goto aH
cQ:
	bs = *(*int32)(unsafe.Add(a, uint32(h)+16))
	en = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < en {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = en + 1
cR:
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a1
	eo = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < eo {
		a2 = bs
		a3 = a1
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = eo + 1
	a2 = bs
	a3 = a1
	goto aU
aT:
	if a0 < 3 {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	jB = m.G1
	jC = m.G26
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	jE = m.Env.PyErr_Format(m, jD, jB+104471, b)
	a = m.M
	goto S
cH:
	ej = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ej == 2 {
		goto cQ
	}
	a0 = ej
	goto aT
cS:
	ct = 0
	ek = 1238
	if a0 < ct {
		L = ct
		N = ek
		O = f
		P = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a0
	el = m.G1
	if a0 == 1 {
		goto cT
	}
	em = 21106
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = el + em
	jF = m.G26
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	jH = m.Env.PyErr_Format(m, jG, el+41674, b+16)
	a = m.M
	L = ct
	N = ek
	O = f
	P = e
	goto a
cT:
	em = 104795
	goto cU
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = es
	ez = m.G1
	if ai != 0 {
		goto cV
	}
	eA = 21106
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ez + eA
	jM = m.G26
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	jO = m.Env.PyErr_Format(m, jN, ez+41674, b+32)
	a = m.M
	goto aH
cO:
	ev = 0
	jK = m.T0[cv].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	jL = Fn1032(m, jK, 2)
	a = m.M
	if !(ev <= jL) {
		bN = ai
		bO = ev
		bP = 1238
		bQ = f
		bR = e
		goto J
	}
	ew = *(*int32)(unsafe.Add(a, uint32(q)))
	if !(ew <= 1073741823) {
		aj = ai
		ak = a4
		a5 = b + 148
		goto m
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ex
	ey = b + 148
	if ex == 0 {
		eD = ai
		eE = q
		eF = a4
		eG = ey
		goto aW
	}
	aj = ai
	ak = a4
	a5 = ey
	goto m
cV:
	eA = 104795
	goto cW
cM:
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eK
	if eK != 0 {
		al = aj
		am = ak
		an = f
		ao = e
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	al = aj
	am = ak
	an = f
	ao = e
	goto g
cF:
	if eL != 1 {
		al = d
		am = g
		an = f
		ao = e
		goto g
	}
	eM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+52))
	eO = *(*int32)(unsafe.Add(a, uint32(eM)+56))
	if eO == 0 {
		goto aZ
	}
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+4))
	if eP == 0 {
		goto aZ
	}
	jP = m.T0[eP].(func(*base.Module, int32, int32) int32)(m, f, d)
	a = m.M
	a6 = jP
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a6
	if a6 != 0 {
		goto cX
	}
	L = cx
	N = 1240
	O = f
	P = e
	goto a
aZ:
	if eN == 0 {
		goto cY
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(eN)+12))
	if jQ != 0 {
		jR = Fn1023(m, f, d)
		a = m.M
		a6 = jR
		goto a0
	}
cY:
	jS = Fn1024(m, f, d)
	a = m.M
	a6 = jS
	goto a0
cX:
	eQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eQ {
		goto a1
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eR
	if eR != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	al = a6
	am = g
	an = f
	ao = e
	goto g
cm:
	eU = eT
	eV = eS + 791944
	eW = al
	eX = am
	eY = cy
	eZ = an
	e0 = ao
	goto aI
bR:
	e3 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < e3 {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = e3 + 1
cZ:
	cB = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < e4 {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = e4 + 1
c0:
	jW = m.Env.PyException_GetTraceback(m, ap)
	a = m.M
	aL = ap
	F = cB
	G = jW
	goto bS
h:
	hL = *(*int32)(unsafe.Add(a, uint32(bt)+92))
	bM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = aL
	if bM == 0 {
		goto T
	}
	hM = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hM {
		goto T
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hN
	if hN != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
T:
	if F == 0 {
		goto U
	}
	hO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hO {
		goto U
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hP
	if hP != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
U:
	if G == 0 {
		t = b
		v = V
		aa = i
		ab = j
		ac = k
		ad = W
		w = X
		ae = r
		af = s
		x = Y
		y = Z
		goto c
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hQ {
		t = b
		v = V
		aa = i
		ab = j
		ac = k
		ad = W
		w = X
		ae = r
		af = s
		x = Y
		y = Z
		goto c
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hR
	if hR != 0 {
		t = b
		v = V
		aa = i
		ab = j
		ac = k
		ad = W
		w = X
		ae = r
		af = s
		x = Y
		y = Z
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	t = b
	v = V
	aa = i
	ab = j
	ac = k
	ad = W
	w = X
	ae = r
	af = s
	x = Y
	y = Z
	goto c
n:
	hK = 0
	V = hK
	W = bK
	X = bL
	Y = hK
	Z = a9
	goto h
o:
	bK = 1243
	bL = 0
	goto n
a2:
	bK = 1245
	bL = 0
	goto n
b1:
	gr = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gr {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = gr + 1
c1:
	cS = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	gs = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < gs {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = gs + 1
c2:
	kZ = m.Env.PyException_GetTraceback(m, ar)
	a = m.M
	aO = ar
	I = cS
	J = kZ
	goto b2
b:
	fC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = fC
	bw = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bw == fC {
		goto V
	}
	fD = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fD {
		goto V
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = fE
	if fE != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
V:
	fF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fF
	bx = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bx == fF {
		goto W
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fG {
		goto W
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = fH
	if fH != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
W:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a9
	by = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if by == a9 {
		goto X
	}
	fI = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fI {
		goto X
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = fJ
	if fJ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
X:
	fK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(bt)+88))
	ki = m.G54
	if fL == fK {
		goto o
	}
	as = *(*int32)(unsafe.Add(a, uint32(fL)+4))
	T = *(*int32)(unsafe.Add(a, uint32(ki)))
	if as == T {
		goto Y
	}
	kj = *(*int32)(unsafe.Add(a, uint32(T)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(kj)+84))
	if fM&67108864 == 0 {
		goto c3
	}
	kk = Fn900(m, as, T)
	a = m.M
	cJ = kk
a3:
	if cJ == 0 {
		goto o
	}
Y:
	bz = m.G1
	Fn886(m, bz+50840, 1243, bz+2447)
	a = m.M
	Fn887(m, bt, b+156, b+148, b+152)
	a = m.M
	ks = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[11])))
	cK = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[20])))
	kt = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	ba = m.Env.X_PyDict_GetItem_KnownHash(m, ks, cK, kt)
	a = m.M
	if ba == 0 {
		goto c4
	}
	fR = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fR {
		l = ba
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = fR + 1
	l = ba
a4:
	kx = m.G1
	cL = 1246
	bA = m.Env.PyObject_Repr(m, i)
	a = m.M
	if bA == 0 {
		bK = cL
		bL = l
		goto n
	}
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[24])))
	kz = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	kA = m.G25
	if kz == kA {
		A = bA
		goto c5
	}
	fU = Fn1021(m, bA, ky)
	a = m.M
	if fU == 0 {
		bK = cL
		bL = l
		goto n
	}
	A = fU
c5:
	kB = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[18])))
	kC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(kC)+72))
	if fW == 0 {
		goto c6
	}
	kD = m.T0[fW].(func(*base.Module, int32, int32) int32)(m, c, fV)
	a = m.M
	n = kD
c7:
	if n != 0 {
		goto c8
	}
	V = A
	W = 1247
	X = l
	Y = 0
	Z = a9
	goto h
bU:
	e8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e8 == 0 {
		goto c9
	}
	jZ = m.G17
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	j1 = m.Env.PyErr_GivenExceptionMatches(m, e8, j0)
	a = m.M
	if j1 == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c9:
	e9 = Fn899(m, cC)
	a = m.M
	if e9 == 0 {
		goto b
	}
	H = e9
	goto ap
aq:
	ka = m.G39
	kb = m.Env.PyObject_VectorcallDict(m, ka, fa, int32(-2147483646), int32(0))
	a = m.M
	aq = kb
	goto bX
bV:
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(cD)+85)))
	if j5&8 == 0 {
		goto aq
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(cD)+28))
	fb = j6
	goto bW
a5:
	m.Env.X_Py_Dealloc(m, fB)
	a = m.M
	goto b
bY:
	if 1073741823 < bu {
		goto b
	}
	fA = bu + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fA
	if fA != 0 {
		goto b
	}
	fB = S
	goto a5
ar:
	fy = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fy {
		goto b
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fz
	if fz == 0 {
		fB = H
		goto a5
	}
	goto b
c3:
	kl = *(*int32)(unsafe.Add(a, uint32(as)+4))
	km = *(*int32)(unsafe.Add(a, uint32(kl)+84))
	if -1 < km {
		goto p
	}
	if -1 < fM {
		goto p
	}
	kn = *(*int32)(unsafe.Add(a, uint32(as)+84))
	if kn&1073741824 == 0 {
		goto p
	}
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(T)+87)))
	if ko&64 == 0 {
		goto p
	}
	cG = *(*int32)(unsafe.Add(a, uint32(as)+172))
	if cG == 0 {
		goto da
	}
	fN = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	if fN < 1 {
		goto o
	}
	cH = cG + 16
	fO = fN
db:
	kp = *(*int32)(unsafe.Add(a, uint32(cH)))
	if kp == T {
		goto Y
	}
	fP = fO + -1
	if fP == 0 {
		goto o
	}
	cH = cH + 4
	fO = fP
	goto db
p:
	kr = m.Env.PyErr_GivenExceptionMatches(m, as, T)
	a = m.M
	cJ = kr
	goto a3
da:
	cI = as
dc:
	if cI == 0 {
		goto dd
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(cI)+128))
	if fQ != T {
		cI = fQ
		goto dc
	}
	goto Y
dd:
	kq = m.G19
	cJ = base.B2i32(T == kq)
	goto a3
c4:
	fS = m.Env.PyErr_Occurred(m)
	a = m.M
	if fS == 0 {
		goto de
	}
	ku = m.G17
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	kw = m.Env.PyErr_GivenExceptionMatches(m, fS, kv)
	a = m.M
	if kw == 0 {
		goto a2
	}
	m.Env.PyErr_Clear(m)
	a = m.M
de:
	fT = Fn899(m, cK)
	a = m.M
	if fT == 0 {
		goto a2
	}
	l = fT
	goto a4
c6:
	kE = m.Env.PyObject_GetAttr(m, c, fV)
	a = m.M
	n = kE
	goto c7
c8:
	cM = *(*int32)(unsafe.Add(a, uint32(n)+4))
	kF = m.G25
	if cM != kF {
		goto df
	}
	fX = *(*int32)(unsafe.Add(a, uint32(n)))
	if fX <= 1073741823 {
		goto dg
	}
	B = n
Z:
	f0 = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = kS
	kT = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = kT
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = A
	f1 = *(*int32)(unsafe.Add(a, uint32(A)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = B
	kU = *(*int32)(unsafe.Add(a, uint32(A)+8))
	kV = *(*int32)(unsafe.Add(a, uint32(B)+8))
	f2 = *(*int32)(unsafe.Add(a, uint32(B)+16))
	f3 = 25
	f4 = 31
	f5 = 2
	f6 = 7
	bb = Fn1025(m, b+128, 4, kU+kV+54, f2<<(uint(f3)%32)>>(uint(f4)%32)+int32(uint32(f2)>>(uint(f5)%32))&f6|(f1<<(uint(f3)%32)>>(uint(f4)%32)+int32(uint32(f1)>>(uint(f5)%32))&f6))
	a = m.M
	if bb != 0 {
		goto dh
	}
	V = A
	W = cL
	X = l
	Y = 0
	Z = B
	goto h
a6:
	if 1073741823 < cN {
		B = bC
		goto Z
	}
	fZ = cN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fZ
	if fZ != 0 {
		B = bC
		goto Z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	B = bC
	goto Z
df:
	kG = m.G24
	if cM != kG {
		goto di
	}
	kH = m.G24
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+44))
	kJ = m.T0[kI].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	bB = kJ
a7:
	if bB != 0 {
		goto dj
	}
	V = A
	W = 1247
	X = l
	Y = n
	Z = a9
	goto h
dg:
	fY = fX + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = fY
	bC = n
	cN = fY
	goto a6
di:
	kK = m.G23
	if cM == kK {
		kL = m.G23
		kM = *(*int32)(unsafe.Add(a, uint32(kL)+44))
		kN = m.T0[kM].(func(*base.Module, int32) int32)(m, n)
		a = m.M
		bB = kN
		goto a7
	}
	kO = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[24])))
	kQ = m.Env.PyObject_Format(m, n, kP)
	a = m.M
	bB = kQ
	goto a7
dj:
	kR = *(*int32)(unsafe.Add(a, uint32(n)))
	bC = bB
	cN = kR
	goto a6
dh:
	f7 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < f7 {
		goto a8
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = f8
	if f8 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
a8:
	f9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < f9 {
		goto a9
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ga
	if ga != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
a9:
	kW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	kX = m.G22
	if kW == kX {
		goto dk
	}
	aN = 0
	gf = -2147483647
	bc = l
	gg = e1
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aN
	kY = Fn895(m, bc, gg, gf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = kY
	if aN == 0 {
		goto aa
	}
	gh = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gh {
		goto aa
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gi
	if gi != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aa:
	gj = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gj {
		goto ba
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gk
	if gk != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
ba:
	gl = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gl {
		goto bb
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gm
	if gm != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bb:
	gn = 0
	bd = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bd == gn {
		goto dm
	}
	cQ = 0
	Fn934(m, bd, cQ, cQ, cQ)
	a = m.M
	gp = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gp {
		goto bc
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gq
	if gq != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
dm:
	cR = 0
	V = cR
	W = 1245
	X = gn
	Y = cR
	Z = cR
	goto h
dk:
	cO = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(l)+12))
	gb = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < gb {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = gb + 1
dn:
	gc = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < gc {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = gc + 1
do:
	gd = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gd {
		goto bd
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ge
	if ge != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bd:
	aN = cP
	gf = 2
	bc = cO
	gg = b + 120
	goto dl
ay:
	k8 = m.G39
	k9 = m.Env.PyObject_VectorcallDict(m, k8, gu, int32(-2147483646), int32(0))
	a = m.M
	K = k9
	goto b6
b4:
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(cT)+85)))
	if k3&8 == 0 {
		goto ay
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(cT)+28))
	gv = k4
	goto b5
q:
	gS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = gS
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gT {
		goto N
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gU
	if gU != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto N
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	goto q
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	gQ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gQ {
		goto q
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gR
	if gR != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto q
b9:
	gE = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gE {
		goto be
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gF
	if gF != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
be:
	gG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = gG
	if I == gG {
		goto ab
	}
	gH = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gH {
		goto ab
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gI
	if gI != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ab:
	if aO == 0 {
		goto ac
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gJ {
		goto ac
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gK
	if gK != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ac:
	if J == 0 {
		goto ad
	}
	gL = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gL {
		goto ad
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gM
	if gM != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ad:
	gN = m.G5
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	if 1073741823 < gO {
		aR = gN
		Q = b
		aS = i
		aT = j
		aU = k
		aV = r
		aW = s
		goto al
	}
	gP = m.G5
	*(*int32)(unsafe.Add(a, uint32(gP))) = gO + 1
	aR = gP
	Q = b
	aS = i
	aT = j
	aU = k
	aV = r
	aW = s
	goto al
ae:
	au = 0
	av = c5
	aw = c6
	ax = c7
	ay = c8
	goto P
e:
	hC = 0
	c5 = hC
	c6 = bj
	c7 = hC
	c8 = aP
	goto ae
ca:
	lh = *(*int32)(unsafe.Add(a, uint32(at)+4))
	li = *(*int32)(unsafe.Add(a, uint32(lh)+84))
	if -1 < li {
		goto r
	}
	if -1 < gW {
		goto r
	}
	lj = *(*int32)(unsafe.Add(a, uint32(at)+84))
	if lj&1073741824 == 0 {
		goto r
	}
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(U)+87)))
	if lk&64 == 0 {
		goto r
	}
	cV = *(*int32)(unsafe.Add(a, uint32(at)+172))
	if cV == 0 {
		goto dp
	}
	gX = *(*int32)(unsafe.Add(a, uint32(cV)+8))
	if gX < 1 {
		bj = bE
		goto e
	}
	cW = cV + 16
	gY = gX
dq:
	ll = *(*int32)(unsafe.Add(a, uint32(cW)))
	if ll == U {
		goto O
	}
	gZ = gY + -1
	if gZ == 0 {
		bj = bE
		goto e
	}
	cW = cW + 4
	gY = gZ
	goto dq
r:
	ln = m.Env.PyErr_GivenExceptionMatches(m, at, U)
	a = m.M
	cY = ln
	goto aC
dp:
	cX = at
dr:
	if cX == 0 {
		goto ds
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(cX)+128))
	if g0 != U {
		cX = g0
		goto dr
	}
	goto O
ds:
	lm = m.G19
	cY = base.B2i32(U == lm)
	goto aC
bf:
	bj = 1251
	goto e
cb:
	g2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g2 == 0 {
		goto dt
	}
	lq = m.G17
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	ls = m.Env.PyErr_GivenExceptionMatches(m, g2, lr)
	a = m.M
	if ls == 0 {
		goto bf
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dt:
	g3 = Fn899(m, cZ)
	a = m.M
	if g3 == 0 {
		goto bf
	}
	p = g3
	goto aD
aE:
	c5 = 0
	c6 = g4
	c7 = p
	c8 = aP
	goto ae
cd:
	lA = m.Env.PyObject_GetAttr(m, c, g6)
	a = m.M
	o = lA
	goto ce
cf:
	c0 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	lB = m.G25
	if c0 != lB {
		goto du
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if g8 <= 1073741823 {
		goto dv
	}
	D = o
af:
	hb = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = lO
	lP = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = lP
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = C
	hc = *(*int32)(unsafe.Add(a, uint32(C)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = D
	lQ = *(*int32)(unsafe.Add(a, uint32(C)+8))
	lR = *(*int32)(unsafe.Add(a, uint32(D)+8))
	hd = *(*int32)(unsafe.Add(a, uint32(D)+16))
	he = 25
	hf = 31
	hg = 2
	hh = 7
	bg = Fn1025(m, b+128, 4, lQ+lR+54, hd<<(uint(he)%32)>>(uint(hf)%32)+int32(uint32(hd)>>(uint(hg)%32))&hh|(hc<<(uint(he)%32)>>(uint(hf)%32)+int32(uint32(hc)>>(uint(hg)%32))&hh))
	a = m.M
	if bg == 0 {
		au = C
		av = D
		aw = g4
		ax = p
		ay = aP
		goto P
	}
	hi = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hi {
		goto bg
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hj
	if hj != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bg:
	hk = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hk {
		goto bh
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hl
	if hl != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bh:
	lS = *(*int32)(unsafe.Add(a, uint32(p)+4))
	lT = m.G22
	if lS == lT {
		goto dw
	}
	aQ = 0
	hq = -2147483647
	bh = p
	hr = e1
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aQ
	lU = Fn895(m, bh, hr, hq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = lU
	if aQ == 0 {
		goto ag
	}
	hs = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < hs {
		goto ag
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ht
	if ht != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ag:
	hu = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < hu {
		goto bi
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = hv
	if hv != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bi:
	hw = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < hw {
		goto bj
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = hx
	if hx != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
bj:
	hy = 0
	bi = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bi == hy {
		goto dy
	}
	c4 = 0
	Fn934(m, bi, c4, c4, c4)
	a = m.M
	hz = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < hz {
		goto bk
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = hA
	if hA != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
dy:
	hB = 0
	c5 = hy
	c6 = 1251
	c7 = hB
	c8 = hB
	goto ae
bl:
	if 1073741823 < c1 {
		D = bI
		goto af
	}
	ha = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ha
	if ha != 0 {
		D = bI
		goto af
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	D = bI
	goto af
du:
	lC = m.G24
	if c0 != lC {
		goto dz
	}
	lD = m.G24
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+44))
	lF = m.T0[lE].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	bH = lF
bm:
	if bH != 0 {
		goto dA
	}
	au = C
	av = 0
	aw = 1253
	ax = p
	ay = o
	goto P
dv:
	g9 = g8 + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = g9
	bI = o
	c1 = g9
	goto bl
dz:
	lG = m.G23
	if c0 == lG {
		lH = m.G23
		lI = *(*int32)(unsafe.Add(a, uint32(lH)+44))
		lJ = m.T0[lI].(func(*base.Module, int32) int32)(m, o)
		a = m.M
		bH = lJ
		goto bm
	}
	lK = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[24])))
	lM = m.Env.PyObject_Format(m, o, lL)
	a = m.M
	bH = lM
	goto bm
dA:
	lN = *(*int32)(unsafe.Add(a, uint32(o)))
	bI = bH
	c1 = lN
	goto bl
dw:
	c2 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	hm = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < hm {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = hm + 1
dB:
	hn = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < hn {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = hn + 1
dC:
	ho = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ho {
		goto bn
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hp
	if hp != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bn:
	aQ = c3
	hq = 2
	bh = c2
	hr = b + 120
	goto dx
}
func Fn1636(m *base.Module, l0 int32) int32 {
	a := m.M
	var jW, b, jX, dh, jY, jZ, j0, di, dj, bZ, b0, dk, dl, dm, dn, do int32
	var dp, cl, j1, j2, j3, j4, cm, dq, cn, dr, j5, ds, co, j6, cp, j7 int32
	var dt, cq, du, dv, cr, dw, dx, cs, x, by, dy, dz, ct, j8, j9, aU int32
	var b1, at, ka, kb, dA, dB, kc, dC, dD, cu, bz, kd, ke, cv, b2, cw int32
	var cx, b3, b4, cy, b5, cz, cA, kf, kg, dE, dF, b6, kh, b7, dG, dH int32
	var ki, dI, dJ, kj, au, dK, kk, dL, kl, dM, km, dN, kn, dO, ko, dP int32
	var kp, dQ, dR, dS, cB, b8, kq, kr, ks, dT, b9, kt, dU, ku, dV, kv int32
	var dW, kw, dX, bA, dY, dZ, d0, d1, kx, ky, d2, kz, kA, kB, cC, kC int32
	var d3, kD, kE, kF, cD, kG, kH, kI, kJ, cE, kK, kL, d4, kM, kN, ad int32
	var cF, kO, kP, kQ, kR, am, bB, kS, kT, aV, d5, kU, kV, kW, d6, d7 int32
	var bC, kX, kY, aW, d8, kZ, k0, k1, d9, ea, bD, k2, k3, aX, eb, k4 int32
	var k5, k6, ec, ed, bE, k7, k8, aY, ee, k9, la, lb, ef, eg, eh, lc int32
	var cG, ld, av, ei, le, ej, aZ, ek, lf, lg, lh, el, em, en, eo, ep int32
	var li, cH, lj, aw, eq, lk, er, a0, es, ll, lm, ln, et, eu, ev, ew int32
	var ax, lo, lp, lq, lr, ls, lt, lu, ex, a1, a2, lv, lw, lx, ly, lz int32
	var lA, cI, ey, a3, lB, lC, lD, ez, eA, eB, eC, eD, ca, lE, lF, cJ int32
	var lG, r, cb, eE, eF, eG, an, eH, a4, eI, lH, lI, lJ, eJ, eK, a5 int32
	var eL, lK, lL, lM, eM, eN, a6, eO, lN, lO, lP, eP, eQ, a7, eR, lQ int32
	var lR, lS, eS, eT, eU, eV, eW, lT, cK, lU, ay, eX, lV, eY, a8, eZ int32
	var lW, lX, lY, e0, e1, e2, e3, cL, lZ, l1, l2, az, e4, l3, e5, a9 int32
	var e6, l4, l5, l6, e7, e8, e9, fa, cM, l7, l8, l9, aA, fb, ma, fc int32
	var ba, fd, mb, mc, md, fe, ff, fg, fh, cc, me, mf, mg, fi, mh, K int32
	var fj, fk, cd, fl, bb, fm, mi, mj, mk, fn, fo, bc, fp, ml, mm, mn int32
	var fq, fr, fs, ft, cN, mo, mp, mq, aB, fu, mr, fv, bd, fw, ms, mt int32
	var mu, fx, fy, fz, fA, ce, mv, mw, mx, my, L, fB, fC, cf, fD, be int32
	var fE, mz, mA, mB, fF, fG, bf, fH, mC, mD, mE, fI, fJ, fK, fL, cO int32
	var mF, mG, fM, mH, aC, fN, mI, fO, bg, fP, mJ, mK, mL, fQ, fR, fS int32
	var fT, cP, mM, mN, fU, mO, aD, fV, mP, fW, bh, fX, mQ, mR, mS, fY int32
	var fZ, f0, f1, cg, mT, mU, mV, mW, N, f2, f3, ch, f4, bi, f5, mX int32
	var mY, mZ, f6, f7, bj, f8, m0, m1, m2, f9, ga, gb, gc, cQ, m3, m4 int32
	var gd, m5, aE, ge, m6, gf, bk, gg, m7, m8, m9, gh, gi, gj, gk, cR int32
	var na, nb, gl, nc, aF, gm, nd, gn, bl, gp, ne, nf, ng, gq, gr, gs int32
	var gt, cS, nh, ni, gu, nj, aG, gv, nk, gw, bm, gx, nl, nm, nn, gy int32
	var gz, gA, gB, cT, no, np, gC, nq, aH, gD, nr, gE, bn, gF, ns, nt int32
	var nu, gG, gH, gI, gJ, cU, nv, nw, gK, nx, aI, gL, ny, gM, bo, gN int32
	var nz, nA, nB, gO, gP, gQ, gR, nC, nD, O, nE, nF, nG, nH, gS, gT int32
	var gU, gV, gW, gX, nI, cV, nJ, aJ, gY, nK, nL, bp, gZ, g0, nM, nN int32
	var nO, g1, g2, g3, g4, cW, nP, nQ, nR, aK, g5, nS, g6, bq, g7, nT int32
	var nU, nV, g8, g9, ha, hb, nW, nX, aL, cX, hc, nY, nZ, br, q, hd int32
	var he, hf, hg, hh, hi, P, hj, hk, hl, hm, y, aM, hn, cY, ho, n0 int32
	var n1, f, hp, n2, n3, hq, hr, g, hs, ht, n4, n5, n6, hu, hv, n7 int32
	var n8, n9, hw, hx, oa, ob, oc, hy, hz, od, oe, of, hA, hB, og, oh int32
	var oi, hC, hD, oj, ok, ol, hE, hF, om, on, oo, op, oq, or, hG, os int32
	var ot, hH, hI, hJ, hK, ae, hL, hM, ou, ov, ow, bF, ox, oy, oz, oA int32
	var ao, oB, bG, aN, hN, hO, oC, oD, oE, hP, oF, oG, hQ, hR, hS, oH int32
	var oI, aO, oJ, hT, oK, oL, oM, hU, hV, hW, hX, hY, hZ, h0, h1, s int32
	var h2, bH, h3, oN, oO, oP, h4, h5, oQ, oR, oS, h6, h7, oT, oU, oV int32
	var h8, h9, oW, oX, oY, ia, bI, oZ, o0, o1, o2, af, o3, o4, cZ, ib int32
	var bJ, ic, id, o5, o6, o7, ie, ig, h, ih, ci, o8, o9, pa, pb, ii int32
	var pc, pd, pe, pf, c0, pg, ph, pi, pj, k, ij, aP, ik, pk, pl, pm int32
	var il, im, pn, po, pp, in, io, pq, pr, ps, ip, iq, pt, pu, pv, ir int32
	var is, pw, px, py, it, iu, pz, pA, pB, iv, bK, pC, pD, pE, pF, ag int32
	var iw, pG, ix, iy, iz, iA, iB, iC, iD, iE, pH, pI, pJ, iF, iG, G int32
	var c1, iH, pK, pL, pM, iI, pN, pO, pP, bL, pQ, pR, pS, pT, ap, pU int32
	var bM, iJ, iK, pV, pW, pX, iL, iM, H, iN, c2, iO, pY, pZ, p0, iP int32
	var iQ, p1, p2, p3, iR, bN, p4, p5, p6, p7, aq, p8, bO, c3, iS, p9 int32
	var qa, qb, iT, iU, qc, qd, ar, qe, iV, qf, iW, qg, qh, as, iX, iY int32
	var c4, iZ, qi, qj, bs, bt, i0, i1, i2, i3, qk, bu, i4, i5, ql, bv int32
	var i6, i7, i8, i9, qm, qn, qo, ja, jb, qp, qq, ah, cj, I, jc, jd int32
	var qr, qs, qt, je, jf, qu, qv, qw, jg, bP, qx, qy, qz, qA, aQ, jh int32
	var qB, bQ, bw, ji, jj, jk, jl, jm, jn, qC, qD, qE, jo, jp, bx, jq int32
	var jr, qF, qG, qH, js, jt, c5, c6, c7, c8, ju, ai, aj, ak, jv, c9 int32
	var jw, t, u, v, w, z, A, B, C, jx, i, j, jy, l, n, o int32
	var p, jz, D, E, F, Q, R, S, T, jA, U, J, V, W, X, Y int32
	var jB, jC, bR, bS, bT, bU, bV, jD, jE, bW, bX, bY, aR, jF, jG, Z int32
	var aa, ab, jH, jI, aS, aT, jJ, jK, ac, da, db, jL, jM, qI, qJ, qK int32
	var dc, dd, jN, jO, jP, jQ, d, c, e, qL, jR, qM, qN, de, jS, ck int32
	var qO, jT, jU, qP, qQ, qR, qS, al, qT, qU, jV, df, dg int32
	var qV int64
	_, _, _, _, _, _, _, _ = j5, oB, oJ, o3, pG, pU, p8, qB
	jW = m.G0
	b = jW - 256
	m.G0 = b
	jX = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[46])))
	if dh == 0 {
		goto ba
	}
	if dh != l0 {
		goto bb
	}
	df = 0
	dg = b
y:
	m.G0 = dg + 256
	return df
ba:
	di = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < di {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = di + 1
bc:
	dj = m.G1
	*(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[46]))) = l0
	bZ = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[47]))) = bZ
	b0 = 0
	if bZ == b0 {
		ac = b0
		goto h
	}
	dk = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < dk {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = dk + 1
bd:
	dl = m.G1
	dm = m.Env.PyImport_AddModuleRef(m, dl+14628)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[48]))) = dm
	if dm == 0 {
		ac = b0
		goto h
	}
	dn = m.G1
	do = m.Env.PyImport_AddModuleRef(m, dn+50455)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[49]))) = do
	if do == 0 {
		ac = b0
		goto h
	}
	dp = 0
	cl = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[46])))
	j2 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[48])))
	j3 = m.Env.PyObject_SetAttrString(m, j1, cl+79008, j2)
	a = m.M
	if j3 < dp {
		ac = dp
		goto h
	}
	j4 = m.G7
	cm = *(*int32)(unsafe.Add(a, uint32(j4)))
	if cm&-65536 == 51314688 {
		goto be
	}
	dq = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(cm) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(cm)>>(uint(dq)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	cn = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cn + 18454
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cn + 43003
	dr = b + 48
	j5 = m.Env.PyOS_snprintf(m, dr, int32(200), cn+57353, b+dq)
	a = m.M
	ds = 1
	co = 0
	j6 = m.Env.PyErr_WarnEx(m, co, dr, ds)
	a = m.M
	if j6 < co {
		d = ds
		c = b
		e = co
		goto a
	}
be:
	cp = 0
	j7 = m.G1
	dt = m.Env.PyTuple_New(m, cp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[50]))) = dt
	if dt == cp {
		ac = cp
		goto h
	}
	cq = 0
	du = m.G1
	dv = m.Env.PyBytes_FromStringAndSize(m, du+104795, cq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[51]))) = dv
	if dv == cq {
		ac = cq
		goto h
	}
	cr = 0
	dw = m.G1
	dx = m.Env.PyUnicode_FromStringAndSize(m, dw+104795, cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[52]))) = dx
	if dx == cr {
		ac = cr
		goto h
	}
	cs = 0
	x = m.Env.PyBytes_FromStringAndSize(m, cs, int32(4430))
	a = m.M
	if x == cs {
		d = 1
		c = b
		e = cs
		goto a
	}
	by = x + 16
	dy = 0
	dz = dy
	ct = dy
bf:
	j8 = m.G1
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(j8+179856+ct))))
	aU = dz
	b1 = j9 | 65280
	at = ct + 1
bg:
	if b1&1 == 0 {
		goto bh
	}
	ka = m.G1
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(ka+179856+at))))
	*(*uint8)(unsafe.Add(a, uint32(by+aU))) = uint8(kb)
	dA = 1
	b3 = aU + dA
	b4 = at + dA
bi:
	if 4430 <= uint32(b3) {
		goto bj
	}
	if b1&512 == 0 {
		dz = b3
		ct = b4
		goto bf
	}
	aU = b3
	b1 = int32(uint32(b1) >> 1)
	at = b4
	goto bg
bb:
	jY = m.G1
	jZ = m.G6
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	m.Env.PyErr_SetString(m, j0, jY+101167)
	a = m.M
	df = -1
	dg = b
	goto y
i:
	qT = m.G1
	qU = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[46])))
	if qU != 0 {
		goto bk
	}
	jV = -1
bl:
	df = jV
	dg = al
	goto y
a:
	qL = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(qL)+uint32(_consts[46])))
	if jR == 0 {
		goto bm
	}
	qM = m.G1
	qN = *(*int32)(unsafe.Add(a, uint32(qM)+uint32(_consts[47])))
	if e^1|base.B2i32(qN == 0) != 0 {
		ck = jR
		goto bn
	}
	de = m.G1
	Fn1653(m, de+18449, d, de+1412)
	a = m.M
	jS = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[46])))
	if jS == 0 {
		al = c
		goto i
	}
	ck = jS
bn:
	qO = m.G1
	*(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[46]))) = 0
	jT = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < jT {
		al = c
		goto i
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = jU
	if jU != 0 {
		al = c
		goto i
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
	al = c
	goto i
z:
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	d = jP
	c = b
	e = jQ
	goto a
bo:
	qI = m.G1
	qJ = m.G6
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)))
	m.Env.PyErr_SetString(m, qK, qI+56996)
	a = m.M
	dc = 1
	dd = 0
	jN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jN {
		d = dc
		c = b
		e = dd
		goto a
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = jO
	if jO != 0 {
		d = dc
		c = b
		e = dd
		goto a
	}
	jP = dc
	jQ = dd
	goto z
m:
	da = 1
	db = 0
	jL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jL {
		d = da
		c = b
		e = db
		goto a
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = jM
	if jM == 0 {
		jP = da
		jQ = db
		goto z
	}
	d = da
	c = b
	e = db
	goto a
h:
	d = 1
	c = b
	e = ac
	goto a
bj:
	if b4 != 2561 {
		goto bo
	}
	cy = 0
	b5 = cy
	cz = cy
	cA = cy
bp:
	kf = m.G1
	kg = int32(*(*uint16)(unsafe.Add(a, uint32(kf+179056+b5))))
	dE = kg & 1023
	dF = 0
	b6 = m.Env.PyUnicode_DecodeUTF8(m, by+cz, dE, dF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b6
	if b6 == dF {
		b7 = b6
		goto A
	}
	if uint32(cA) < 40 {
		b7 = b6
		goto A
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	kh = *(*int32)(unsafe.Add(a, uint32(b)+48))
	b7 = kh
A:
	if b7 != 0 {
		goto bq
	}
	dG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dG {
		goto B
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dH
	if dH != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
B:
	d = 1
	c = b
	e = 0
	goto a
bh:
	dB = at + 2
	kc = m.G1
	dC = kc + 179856 + at
	dD = int32(*(*int8)(unsafe.Add(a, uint32(dC))))
	cu = dD & 255
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(dC+1))))
	if dD <= -1 {
		goto br
	}
	cv = dB
	b2 = bz
	cw = cu
C:
	cx = b2 + 3
	if cx == 0 {
		goto bs
	}
	base.MemoryCopy(m, by+aU, by+(aU-(cw+b2))+-3, cx)
bs:
	b3 = cx + aU
	b4 = cv
	goto bi
br:
	if !(base.I32_extend8_s(bz) < 0) {
		cv = dB
		b2 = bz & 31
		cw = bz<<2&384 + cu
		goto C
	}
	kd = m.G1
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(kd+179856+at+2))))
	cv = at + 3
	b2 = ke
	cw = bz<<7&16256 + cu
	goto C
bt:
	kj = m.G1
	au = by + dI
	dK = m.Env.PyBytes_FromStringAndSize(m, au, int32(62))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[53]))) = dK
	if dK == 0 {
		goto m
	}
	kk = m.G1
	dL = m.Env.PyBytes_FromStringAndSize(m, au+62, int32(435))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[54]))) = dL
	if dL == 0 {
		goto m
	}
	kl = m.G1
	dM = m.Env.PyBytes_FromStringAndSize(m, au+497, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[55]))) = dM
	if dM == 0 {
		goto m
	}
	km = m.G1
	dN = m.Env.PyBytes_FromStringAndSize(m, au+504, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[56]))) = dN
	if dN == 0 {
		goto m
	}
	kn = m.G1
	dO = m.Env.PyBytes_FromStringAndSize(m, au+509, int32(34))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[57]))) = dO
	if dO == 0 {
		goto m
	}
	ko = m.G1
	dP = m.Env.PyBytes_FromStringAndSize(m, au+543, int32(131))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[58]))) = dP
	if dP == 0 {
		goto m
	}
	kp = m.G1
	dQ = m.Env.PyBytes_FromStringAndSize(m, au+674, int32(43))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[59]))) = dQ
	if dQ == 0 {
		goto m
	}
	dR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dR {
		goto D
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dS
	if dS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
D:
	cB = 156
bu:
	b8 = 0
	kq = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(kq+798372+cB)))
	ks = m.Env.PyObject_Hash(m, kr)
	a = m.M
	if ks == -1 {
		ac = b8
		goto h
	}
	dT = cB + 4
	if dT != 976 {
		cB = dT
		goto bu
	}
	b9 = 1
	kt = m.G1
	dU = m.Env.PyLong_FromLong(m, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[60]))) = dU
	if dU == 0 {
		d = b9
		c = b
		e = b8
		goto a
	}
	ku = m.G1
	dV = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[61]))) = dV
	if dV == 0 {
		d = b9
		c = b
		e = b8
		goto a
	}
	kv = m.G1
	dW = m.Env.PyLong_FromLong(m, int32(14))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[62]))) = dW
	if dW == 0 {
		d = b9
		c = b
		e = b8
		goto a
	}
	kw = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = kw
	dX = 1
	bA = m.Env.PyTuple_Pack(m, dX, b)
	a = m.M
	if bA == 0 {
		goto bv
	}
	dY = m.G1
	dZ = Fn1637(m, 0, dY+662976, bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[63]))) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < d0 {
		d2 = dZ
		goto bw
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = d1
	if d1 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
bx:
	kx = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[63])))
	d2 = ky
bw:
	if d2 != 0 {
		goto by
	}
bv:
	kz = m.Env.PyErr_Occurred(m)
	a = m.M
	if kz != 0 {
		ac = dX
		goto h
	}
by:
	kA = m.Env.PyErr_Occurred(m)
	a = m.M
	if kA != 0 {
		goto g
	}
	kB = m.Env.PyErr_Occurred(m)
	a = m.M
	if kB != 0 {
		goto g
	}
	cC = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[63])))
	d3 = Fn1637(m, kC, cC+663064, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[64]))) = d3
	if d3 != 0 {
		goto bz
	}
	kD = m.Env.PyErr_Occurred(m)
	a = m.M
	if kD != 0 {
		goto g
	}
bz:
	kE = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[65])))
	if kF == 0 {
		goto bA
	}
	cD = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[46])))
	kH = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[66])))
	kI = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[67])))
	kJ = m.Env.PyObject_SetAttr(m, kG, kH, kI)
	a = m.M
	if kJ < 0 {
		goto g
	}
bA:
	cE = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cE == 0 {
		goto g
	}
	kK = m.G1
	kL = m.Env.PyDict_GetItemString(m, cE, kK+18454)
	a = m.M
	if kL != 0 {
		goto bB
	}
	d4 = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[46])))
	kN = m.Env.PyDict_SetItemString(m, cE, d4+18454, kM)
	a = m.M
	if kN < 0 {
		goto g
	}
bB:
	ad = m.G1
	cF = m.G10
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[68]))) = cF
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[69]))) = cF
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[70]))) = cF
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[71]))) = ad + 799304
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[72]))) = ad + 799212
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[73]))) = ad + 799152
	kO = Fn1638(m)
	a = m.M
	if kO < 0 {
		goto g
	}
	kP = Fn1639(m)
	a = m.M
	if kP < 0 {
		goto g
	}
	kQ = Fn1640(m)
	a = m.M
	if kQ < 0 {
		goto g
	}
	kR = Fn1641(m)
	a = m.M
	if kR < 0 {
		goto g
	}
	am = 1
	bB = 0
	kS = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[74])))
	aV = Fn1642(m, kT, bB, bB, bB, bB)
	a = m.M
	if aV != 0 {
		goto bC
	}
	d = 5
	c = b
	e = am
	goto a
bq:
	ki = m.G1
	*(*int32)(unsafe.Add(a, uint32(ki+798372+b5+156))) = b7
	dI = cz + dE
	dJ = cA + 1
	if dJ != 198 {
		b5 = b5 + 4
		cz = dI
		cA = dJ
		goto bp
	}
	goto bt
g:
	ac = 1
	goto h
bC:
	d5 = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[47])))
	kV = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[74])))
	kW = m.Env.PyDict_SetItem(m, kU, kV, aV)
	a = m.M
	if 0 <= kW {
		goto bD
	}
	Q = 5
	R = aV
	S = bB
	T = 0
j:
	jA = 0
	U = Q
	J = R
	V = jA
	W = S
	X = T
	Y = jA
k:
	jB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < jB {
		goto E
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = jC
	if jC != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
E:
	if V == 0 {
		bW = U
		bX = W
		bY = X
		aR = Y
		goto p
	}
	bR = U
	bS = V
	bT = W
	bU = X
	bV = Y
F:
	jD = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < jD {
		bW = bR
		bX = bT
		bY = bU
		aR = bV
		goto p
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = jE
	if jE != 0 {
		bW = bR
		bX = bT
		bY = bU
		aR = bV
		goto p
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	bW = bR
	bX = bT
	bY = bU
	aR = bV
p:
	if aR == 0 {
		goto q
	}
	jF = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < jF {
		goto q
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = jG
	if jG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
q:
	if bY == 0 {
		aS = bW
		aT = bX
		goto r
	}
	Z = bW
	aa = bX
	ab = bY
n:
	jH = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < jH {
		aS = Z
		aT = aa
		goto r
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = jI
	if jI != 0 {
		aS = Z
		aT = aa
		goto r
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	aS = Z
	aT = aa
r:
	if aT == 0 {
		d = aS
		c = b
		e = am
		goto a
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < jJ {
		d = aS
		c = b
		e = am
		goto a
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = jK
	if jK != 0 {
		d = aS
		c = b
		e = am
		goto a
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	d = aS
	c = b
	e = am
	goto a
bD:
	d6 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < d6 {
		goto G
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = d7
	if d7 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
G:
	bC = 0
	kX = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[75])))
	aW = Fn1642(m, kY, bC, bC, bC, bC)
	a = m.M
	if aW == 0 {
		d = 6
		c = b
		e = am
		goto a
	}
	d8 = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[47])))
	k0 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[75])))
	k1 = m.Env.PyDict_SetItem(m, kZ, k0, aW)
	a = m.M
	if !(0 <= k1) {
		Q = 6
		R = aW
		S = bC
		T = 0
		goto j
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < d9 {
		goto H
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ea
	if ea != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
H:
	bD = 0
	k2 = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[76])))
	aX = Fn1642(m, k3, bD, bD, bD, bD)
	a = m.M
	if aX == 0 {
		d = 7
		c = b
		e = am
		goto a
	}
	eb = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[47])))
	k5 = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[76])))
	k6 = m.Env.PyDict_SetItem(m, k4, k5, aX)
	a = m.M
	if !(0 <= k6) {
		Q = 7
		R = aX
		S = bD
		T = 0
		goto j
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ec {
		goto I
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ed
	if ed != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
I:
	bE = 0
	k7 = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[77])))
	aY = Fn1642(m, k8, bE, bE, bE, bE)
	a = m.M
	if aY == 0 {
		d = 8
		c = b
		e = am
		goto a
	}
	ee = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[47])))
	la = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[77])))
	lb = m.Env.PyDict_SetItem(m, k9, la, aY)
	a = m.M
	if !(0 <= lb) {
		Q = 8
		R = aY
		S = bE
		T = 0
		goto j
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ef {
		goto J
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eg
	if eg != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
J:
	eh = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lc
	cG = 0
	ld = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[79])))
	av = Fn1642(m, ld, b+48, 1, cG, cG)
	a = m.M
	if av == 0 {
		d = 9
		c = b
		e = 1
		goto a
	}
	ei = 9
	le = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[78])))
	aZ = Fn1643(m, av, ej)
	a = m.M
	if aZ == 0 {
		D = ei
		E = av
		F = cG
		goto e
	}
	ek = 0
	lf = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[47])))
	lh = m.Env.PyDict_SetItem(m, lg, ej, aZ)
	a = m.M
	if lh < ek {
		l = ei
		n = av
		o = aZ
		p = ek
		goto c
	}
	el = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < el {
		goto K
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = em
	if em != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
K:
	en = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < en {
		goto L
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eo
	if eo != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
L:
	ep = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = li
	cH = 0
	lj = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[81])))
	aw = Fn1642(m, lj, b+48, 1, cH, cH)
	a = m.M
	if aw != 0 {
		goto bE
	}
	d = 10
	c = b
	e = 1
	goto a
e:
	Q = D
	R = E
	S = F
	T = 0
	goto j
c:
	jz = 0
	U = l
	J = n
	V = o
	W = p
	X = jz
	Y = jz
	goto k
bE:
	eq = 10
	lk = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[80])))
	a0 = Fn1643(m, aw, er)
	a = m.M
	if a0 == 0 {
		D = eq
		E = aw
		F = cH
		goto e
	}
	es = 0
	ll = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[47])))
	ln = m.Env.PyDict_SetItem(m, lm, er, a0)
	a = m.M
	if ln < es {
		l = eq
		n = aw
		o = a0
		p = es
		goto c
	}
	et = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < et {
		goto M
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eu
	if eu != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
M:
	ev = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ev {
		goto N
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ew
	if ew != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
N:
	ax = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lo
	lp = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lp
	lq = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lq
	lr = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = lr
	ls = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ls
	lt = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lt
	lu = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[88])))
	ex = 0
	a1 = Fn1642(m, lu, b+48, 6, ex, ex)
	a = m.M
	if a1 == 0 {
		d = 11
		c = b
		e = 1
		goto a
	}
	a2 = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lv
	lw = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lw
	lx = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lx
	ly = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ly
	lz = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = lz
	lA = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lA
	cI = 0
bF:
	ey = *(*int32)(unsafe.Add(a, uint32(b+48+cI)))
	a3 = Fn1643(m, a1, ey)
	a = m.M
	if a3 == 0 {
		goto O
	}
	lB = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[47])))
	lD = m.Env.PyDict_SetItem(m, lC, ey, a3)
	a = m.M
	if lD < 0 {
		goto O
	}
	ez = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ez {
		goto P
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eA
	if eA != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
P:
	eB = cI + 4
	if eB != 24 {
		cI = eB
		goto bF
	}
	eC = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < eC {
		goto Q
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = eD
	if eD != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
Q:
	ca = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lE
	qV = *(*int64)(unsafe.Add(a, uint32(ca)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = qV
	lF = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = lF
	cJ = 0
	lG = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[92])))
	r = Fn1642(m, lG, b+48, 4, cJ, cJ)
	a = m.M
	if r != 0 {
		goto bG
	}
	d = 13
	c = b
	e = 1
	goto a
b:
	jy = 0
	Q = i
	R = j
	S = jy
	T = jy
	goto j
f:
	jx = 0
	U = z
	J = A
	V = B
	W = jx
	X = C
	Y = jx
	goto k
R:
	gV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gV {
		goto S
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gW
	if gW != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
S:
	if gU == 0 {
		goto o
	}
	gX = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nI
	cV = 0
	nJ = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[94])))
	aJ = Fn1642(m, nJ, b+48, 1, cV, cV)
	a = m.M
	if aJ != 0 {
		goto bH
	}
	d = 36
	c = b
	e = 1
	goto a
O:
	l = 11
	n = a1
	o = a3
	p = 0
	goto c
bG:
	cb = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[91])))
	eF = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[95])))
	eG = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[90])))
	an = 13
	eH = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[89])))
	a4 = Fn1643(m, r, eH)
	a = m.M
	if a4 == 0 {
		D = an
		E = r
		F = cJ
		goto e
	}
	eI = 0
	lH = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[47])))
	lJ = m.Env.PyDict_SetItem(m, lI, eH, a4)
	a = m.M
	if lJ < eI {
		l = an
		n = r
		o = a4
		p = eI
		goto c
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eJ {
		goto T
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eK
	if eK != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
T:
	a5 = Fn1643(m, r, eG)
	a = m.M
	if a5 == 0 {
		i = an
		j = r
		goto b
	}
	eL = 0
	lK = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[47])))
	lM = m.Env.PyDict_SetItem(m, lL, eG, a5)
	a = m.M
	if lM < eL {
		l = an
		n = r
		o = a5
		p = eL
		goto c
	}
	eM = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eM {
		goto U
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eN
	if eN != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
U:
	a6 = Fn1643(m, r, eF)
	a = m.M
	if a6 == 0 {
		i = an
		j = r
		goto b
	}
	eO = 0
	lN = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[47])))
	lP = m.Env.PyDict_SetItem(m, lO, eF, a6)
	a = m.M
	if lP < eO {
		l = an
		n = r
		o = a6
		p = eO
		goto c
	}
	eP = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eP {
		goto V
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = eQ
	if eQ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
V:
	a7 = Fn1643(m, r, eE)
	a = m.M
	if a7 == 0 {
		i = an
		j = r
		goto b
	}
	eR = 0
	lQ = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[47])))
	lS = m.Env.PyDict_SetItem(m, lR, eE, a7)
	a = m.M
	if lS < eR {
		l = an
		n = r
		o = a7
		p = eR
		goto c
	}
	eS = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eS {
		goto W
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = eT
	if eT != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
W:
	eU = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eU {
		goto X
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eV
	if eV != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
X:
	eW = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lT
	cK = 0
	lU = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[97])))
	ay = Fn1642(m, lU, b+48, 1, cK, cK)
	a = m.M
	if ay == 0 {
		d = 19
		c = b
		e = 1
		goto a
	}
	eX = 19
	lV = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[96])))
	a8 = Fn1643(m, ay, eY)
	a = m.M
	if a8 == 0 {
		D = eX
		E = ay
		F = cK
		goto e
	}
	eZ = 0
	lW = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[47])))
	lY = m.Env.PyDict_SetItem(m, lX, eY, a8)
	a = m.M
	if lY < eZ {
		l = eX
		n = ay
		o = a8
		p = eZ
		goto c
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < e0 {
		goto Y
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = e1
	if e1 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
Y:
	e2 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < e2 {
		goto Z
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = e3
	if e3 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
Z:
	cL = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lZ
	l1 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[99])))
	l2 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[100])))
	az = Fn1642(m, l1, b+48, 1, l2, 2)
	a = m.M
	if az == 0 {
		d = 21
		c = b
		e = 1
		goto a
	}
	e4 = 21
	l3 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[98])))
	a9 = Fn1643(m, az, e5)
	a = m.M
	if a9 == 0 {
		i = e4
		j = az
		goto b
	}
	e6 = 0
	l4 = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[47])))
	l6 = m.Env.PyDict_SetItem(m, l5, e5, a9)
	a = m.M
	if l6 < e6 {
		l = e4
		n = az
		o = a9
		p = e6
		goto c
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < e7 {
		goto aa
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = e8
	if e8 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aa:
	e9 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < e9 {
		goto ab
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fa
	if fa != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ab:
	cM = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l7
	l8 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[102])))
	l9 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[103])))
	aA = Fn1642(m, l8, b+48, 1, l9, 2)
	a = m.M
	if aA == 0 {
		d = 22
		c = b
		e = 1
		goto a
	}
	fb = 22
	ma = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[101])))
	ba = Fn1643(m, aA, fc)
	a = m.M
	if ba == 0 {
		i = fb
		j = aA
		goto b
	}
	fd = 0
	mb = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[47])))
	md = m.Env.PyDict_SetItem(m, mc, fc, ba)
	a = m.M
	if md < fd {
		l = fb
		n = aA
		o = ba
		p = fd
		goto c
	}
	fe = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fe {
		goto ac
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = ff
	if ff != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
ac:
	fg = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fg {
		goto ad
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fh
	if fh != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ad:
	cc = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = me
	mf = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mf
	mg = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[106])))
	fi = 2
	mh = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[107])))
	K = Fn1642(m, mg, b+48, fi, mh, fi)
	a = m.M
	if K == 0 {
		d = 23
		c = b
		e = 1
		goto a
	}
	fj = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[105])))
	cd = 23
	fl = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[104])))
	bb = Fn1643(m, K, fl)
	a = m.M
	if bb == 0 {
		i = cd
		j = K
		goto b
	}
	fm = 0
	mi = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[47])))
	mk = m.Env.PyDict_SetItem(m, mj, fl, bb)
	a = m.M
	if mk < fm {
		l = cd
		n = K
		o = bb
		p = fm
		goto c
	}
	fn = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fn {
		goto ae
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fo
	if fo != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
ae:
	bc = Fn1643(m, K, fk)
	a = m.M
	if bc == 0 {
		i = cd
		j = K
		goto b
	}
	fp = 0
	ml = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[47])))
	mn = m.Env.PyDict_SetItem(m, mm, fk, bc)
	a = m.M
	if mn < fp {
		z = cd
		A = K
		B = bc
		C = fp
		goto f
	}
	fq = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fq {
		goto af
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fr
	if fr != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
af:
	fs = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fs {
		goto ag
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ft
	if ft != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ag:
	cN = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mo
	mp = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[77])))
	mq = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[109])))
	aB = Fn1642(m, mp, b+48, 1, mq, 2)
	a = m.M
	if aB == 0 {
		d = 24
		c = b
		e = 1
		goto a
	}
	fu = 24
	mr = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[108])))
	bd = Fn1643(m, aB, fv)
	a = m.M
	if bd == 0 {
		i = fu
		j = aB
		goto b
	}
	fw = 0
	ms = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[47])))
	mu = m.Env.PyDict_SetItem(m, mt, fv, bd)
	a = m.M
	if mu < fw {
		z = fu
		A = aB
		B = bd
		C = fw
		goto f
	}
	fx = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fx {
		goto ah
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fy
	if fy != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
ah:
	fz = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fz {
		goto ai
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fA
	if fA != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ai:
	ce = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mv
	mw = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mw
	mx = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[112])))
	my = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[113])))
	L = Fn1642(m, mx, b+48, 2, my, 1)
	a = m.M
	if L == 0 {
		d = 25
		c = b
		e = 1
		goto a
	}
	fB = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[111])))
	cf = 25
	fD = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[110])))
	be = Fn1643(m, L, fD)
	a = m.M
	if be == 0 {
		i = cf
		j = L
		goto b
	}
	fE = 0
	mz = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[47])))
	mB = m.Env.PyDict_SetItem(m, mA, fD, be)
	a = m.M
	if mB < fE {
		l = cf
		n = L
		o = be
		p = fE
		goto c
	}
	fF = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fF {
		goto aj
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fG
	if fG != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aj:
	bf = Fn1643(m, L, fC)
	a = m.M
	if bf == 0 {
		i = cf
		j = L
		goto b
	}
	fH = 0
	mC = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[47])))
	mE = m.Env.PyDict_SetItem(m, mD, fC, bf)
	a = m.M
	if mE < fH {
		z = cf
		A = L
		B = bf
		C = fH
		goto f
	}
	fI = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fI {
		goto ak
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fJ
	if fJ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
ak:
	fK = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fK {
		goto al
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fL
	if fL != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
al:
	cO = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mF
	mG = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[115])))
	fM = 1
	mH = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[116])))
	aC = Fn1642(m, mG, b+48, fM, mH, fM)
	a = m.M
	if aC == 0 {
		d = 26
		c = b
		e = 1
		goto a
	}
	fN = 26
	mI = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[114])))
	bg = Fn1643(m, aC, fO)
	a = m.M
	if bg == 0 {
		i = fN
		j = aC
		goto b
	}
	fP = 0
	mJ = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[47])))
	mL = m.Env.PyDict_SetItem(m, mK, fO, bg)
	a = m.M
	if mL < fP {
		z = fN
		A = aC
		B = bg
		C = fP
		goto f
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fQ {
		goto am
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fR
	if fR != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
am:
	fS = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fS {
		goto an
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fT
	if fT != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
an:
	cP = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mM
	mN = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[118])))
	fU = 1
	mO = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[119])))
	aD = Fn1642(m, mN, b+48, fU, mO, fU)
	a = m.M
	if aD == 0 {
		d = 27
		c = b
		e = 1
		goto a
	}
	fV = 27
	mP = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[117])))
	bh = Fn1643(m, aD, fW)
	a = m.M
	if bh == 0 {
		i = fV
		j = aD
		goto b
	}
	fX = 0
	mQ = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[47])))
	mS = m.Env.PyDict_SetItem(m, mR, fW, bh)
	a = m.M
	if mS < fX {
		z = fV
		A = aD
		B = bh
		C = fX
		goto f
	}
	fY = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fY {
		goto ao
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fZ
	if fZ != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
ao:
	f0 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < f0 {
		goto ap
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = f1
	if f1 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ap:
	cg = m.G1
	mT = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mT
	mU = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mU
	mV = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[122])))
	mW = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[123])))
	N = Fn1642(m, mV, b+48, 2, mW, 1)
	a = m.M
	if N == 0 {
		d = 28
		c = b
		e = 1
		goto a
	}
	f2 = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[121])))
	ch = 28
	f4 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[120])))
	bi = Fn1643(m, N, f4)
	a = m.M
	if bi == 0 {
		i = ch
		j = N
		goto b
	}
	f5 = 0
	mX = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[47])))
	mZ = m.Env.PyDict_SetItem(m, mY, f4, bi)
	a = m.M
	if mZ < f5 {
		l = ch
		n = N
		o = bi
		p = f5
		goto c
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < f6 {
		goto aq
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = f7
	if f7 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
aq:
	bj = Fn1643(m, N, f3)
	a = m.M
	if bj == 0 {
		i = ch
		j = N
		goto b
	}
	f8 = 0
	m0 = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[47])))
	m2 = m.Env.PyDict_SetItem(m, m1, f3, bj)
	a = m.M
	if m2 < f8 {
		z = ch
		A = N
		B = bj
		C = f8
		goto f
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < f9 {
		goto ar
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = ga
	if ga != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
ar:
	gb = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gb {
		goto as
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gc
	if gc != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
as:
	cQ = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = m3
	m4 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[125])))
	gd = 1
	m5 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[126])))
	aE = Fn1642(m, m4, b+48, gd, m5, gd)
	a = m.M
	if aE == 0 {
		d = 29
		c = b
		e = 1
		goto a
	}
	ge = 29
	m6 = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[124])))
	bk = Fn1643(m, aE, gf)
	a = m.M
	if bk == 0 {
		i = ge
		j = aE
		goto b
	}
	gg = 0
	m7 = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[47])))
	m9 = m.Env.PyDict_SetItem(m, m8, gf, bk)
	a = m.M
	if m9 < gg {
		z = ge
		A = aE
		B = bk
		C = gg
		goto f
	}
	gh = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gh {
		goto at
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gi
	if gi != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
at:
	gj = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gj {
		goto au
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gk
	if gk != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
au:
	cR = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = na
	nb = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[128])))
	gl = 1
	nc = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[129])))
	aF = Fn1642(m, nb, b+48, gl, nc, gl)
	a = m.M
	if aF == 0 {
		d = 30
		c = b
		e = 1
		goto a
	}
	gm = 30
	nd = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[127])))
	bl = Fn1643(m, aF, gn)
	a = m.M
	if bl == 0 {
		i = gm
		j = aF
		goto b
	}
	gp = 0
	ne = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[47])))
	ng = m.Env.PyDict_SetItem(m, nf, gn, bl)
	a = m.M
	if ng < gp {
		z = gm
		A = aF
		B = bl
		C = gp
		goto f
	}
	gq = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gq {
		goto av
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gr
	if gr != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
av:
	gs = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < gs {
		goto aw
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = gt
	if gt != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aw:
	cS = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nh
	ni = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[131])))
	gu = 1
	nj = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[132])))
	aG = Fn1642(m, ni, b+48, gu, nj, gu)
	a = m.M
	if aG == 0 {
		d = 31
		c = b
		e = 1
		goto a
	}
	gv = 31
	nk = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[130])))
	bm = Fn1643(m, aG, gw)
	a = m.M
	if bm == 0 {
		i = gv
		j = aG
		goto b
	}
	gx = 0
	nl = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[47])))
	nn = m.Env.PyDict_SetItem(m, nm, gw, bm)
	a = m.M
	if nn < gx {
		z = gv
		A = aG
		B = bm
		C = gx
		goto f
	}
	gy = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gy {
		goto ax
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = gz
	if gz != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
ax:
	gA = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gA {
		goto ay
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = gB
	if gB != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ay:
	cT = m.G1
	no = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = no
	np = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[134])))
	gC = 1
	nq = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[135])))
	aH = Fn1642(m, np, b+48, gC, nq, gC)
	a = m.M
	if aH == 0 {
		d = 32
		c = b
		e = 1
		goto a
	}
	gD = 32
	nr = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[133])))
	bn = Fn1643(m, aH, gE)
	a = m.M
	if bn == 0 {
		i = gD
		j = aH
		goto b
	}
	gF = 0
	ns = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[47])))
	nu = m.Env.PyDict_SetItem(m, nt, gE, bn)
	a = m.M
	if nu < gF {
		z = gD
		A = aH
		B = bn
		C = gF
		goto f
	}
	gG = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gG {
		goto az
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = gH
	if gH != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
az:
	gI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gI {
		goto aA
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gJ
	if gJ != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aA:
	cU = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nv
	nw = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[137])))
	gK = 1
	nx = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[138])))
	aI = Fn1642(m, nw, b+48, gK, nx, gK)
	a = m.M
	if aI == 0 {
		d = 33
		c = b
		e = 1
		goto a
	}
	gL = 33
	ny = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[136])))
	bo = Fn1643(m, aI, gM)
	a = m.M
	if bo == 0 {
		i = gL
		j = aI
		goto b
	}
	gN = 0
	nz = m.G1
	nA = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[47])))
	nB = m.Env.PyDict_SetItem(m, nA, gM, bo)
	a = m.M
	if nB < gN {
		z = gL
		A = aI
		B = bo
		C = gN
		goto f
	}
	gO = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gO {
		goto aB
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gP
	if gP != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
aB:
	gQ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gQ {
		goto aC
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = gR
	if gR != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aC:
	nC = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[82])))
	O = Fn1644(m, nD)
	a = m.M
	if O == 0 {
		d = 35
		c = b
		e = 1
		goto a
	}
	nE = m.G12
	if O == nE {
		goto aD
	}
	nF = m.G11
	if O == nF {
		goto aD
	}
	nG = m.G5
	if O != nG {
		goto bI
	}
aD:
	nH = m.G12
	gU = base.B2i32(O == nH)
	goto R
bI:
	gS = 0
	gT = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	if gS <= gT {
		gU = gT
		goto R
	}
	Q = 35
	R = O
	S = gS
	T = 0
	goto j
d:
	U = t
	J = P
	V = aM
	W = u
	X = v
	Y = w
	goto k
aE:
	jw = 0
	t = y
	u = jw
	v = f
	w = jw
	goto d
s:
	t = 61
	u = 0
	v = f
	w = c9
	goto d
o:
	s = m.Env.PyDict_New(m)
	a = m.M
	if s != 0 {
		goto bJ
	}
	d = 65
	c = b
	e = 1
	goto a
bH:
	gY = 36
	nK = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[93])))
	bp = Fn1643(m, aJ, nL)
	a = m.M
	if bp == 0 {
		D = gY
		E = aJ
		F = cV
		goto e
	}
	gZ = 0
	g0 = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[47])))
	nN = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[139])))
	nO = m.Env.PyDict_SetItem(m, nM, nN, bp)
	a = m.M
	if nO < gZ {
		z = gY
		A = aJ
		B = bp
		C = gZ
		goto f
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < g1 {
		goto aF
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = g2
	if g2 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
aF:
	g3 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < g3 {
		goto aG
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = g4
	if g4 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aG:
	cW = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nP
	nQ = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[141])))
	nR = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[142])))
	aK = Fn1642(m, nQ, b+48, 1, nR, 2)
	a = m.M
	if aK == 0 {
		d = 38
		c = b
		e = 1
		goto a
	}
	g5 = 38
	nS = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[140])))
	bq = Fn1643(m, aK, g6)
	a = m.M
	if bq == 0 {
		i = g5
		j = aK
		goto b
	}
	g7 = 0
	nT = m.G1
	nU = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[47])))
	nV = m.Env.PyDict_SetItem(m, nU, g6, bq)
	a = m.M
	if nV < g7 {
		z = g5
		A = aK
		B = bq
		C = g7
		goto f
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < g8 {
		goto aH
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = g9
	if g9 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
aH:
	ha = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ha {
		goto aI
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = hb
	if hb != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aI:
	nW = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[139])))
	aL = Fn1644(m, nX)
	a = m.M
	if aL == 0 {
		d = 40
		c = b
		e = 1
		goto a
	}
	cX = 0
	hc = 40
	nY = m.G1
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[85])))
	br = Fn1644(m, nZ)
	a = m.M
	if br == cX {
		D = hc
		E = aL
		F = cX
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aL
	q = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if q == 0 {
		hd = 0
		U = hc
		J = aL
		V = br
		W = cX
		X = hd
		Y = hd
		goto k
	}
	he = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < he {
		goto aJ
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = hf
	if hf != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aJ:
	hg = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hg {
		goto aK
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = hh
	if hh != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aK:
	hi = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hi {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = hi + 1
bK:
	P = Fn1645(m, q)
	a = m.M
	if P == 0 {
		hj = 0
		bR = 40
		bS = q
		bT = hj
		bU = hj
		bV = q
		goto F
	}
	hk = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hk {
		goto aL
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hl
	if hl != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aL:
	hm = 0
	y = 40
	aM = Fn1646(m, P)
	a = m.M
	if aM == 0 {
		hn = 0
		U = y
		J = P
		V = hn
		W = hm
		X = hn
		Y = q
		goto k
	}
	cY = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[143])))
	n0 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[144])))
	n1 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[145])))
	f = Fn1647(m, aM, P, ho, ho, n0, n1)
	a = m.M
	if f == 0 {
		t = y
		u = hm
		v = 0
		w = q
		goto d
	}
	if P == q {
		goto bL
	}
	hp = 0
	n2 = m.G1
	n3 = m.Env.PyDict_SetItemString(m, f, n2+79956, q)
	a = m.M
	if !(hp <= n3) {
		t = y
		u = hp
		v = f
		w = q
		goto d
	}
bL:
	hq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hq {
		goto aM
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hr
	if hr != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aM:
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == 0 {
		goto aE
	}
	hs = 0
	ht = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[146])))
	n5 = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[147])))
	n6 = m.Env.PyDict_SetItem(m, g, n4, n5)
	a = m.M
	if n6 < hs {
		t = y
		u = hs
		v = f
		w = g
		goto d
	}
	hu = 0
	hv = m.G1
	n7 = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[148])))
	n8 = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[149])))
	n9 = m.Env.PyDict_SetItem(m, g, n7, n8)
	a = m.M
	if n9 < hu {
		t = y
		u = hu
		v = f
		w = g
		goto d
	}
	hw = 0
	hx = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[150])))
	ob = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[151])))
	oc = m.Env.PyDict_SetItem(m, g, oa, ob)
	a = m.M
	if oc < hw {
		t = y
		u = hw
		v = f
		w = g
		goto d
	}
	hy = 0
	hz = m.G1
	od = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[152])))
	oe = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[153])))
	of = m.Env.PyDict_SetItem(m, g, od, oe)
	a = m.M
	if of < hy {
		t = y
		u = hy
		v = f
		w = g
		goto d
	}
	hA = 0
	hB = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[154])))
	oh = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[155])))
	oi = m.Env.PyDict_SetItem(m, g, og, oh)
	a = m.M
	if oi < hA {
		t = y
		u = hA
		v = f
		w = g
		goto d
	}
	hC = 0
	hD = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[156])))
	ok = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[157])))
	ol = m.Env.PyDict_SetItem(m, g, oj, ok)
	a = m.M
	if ol < hC {
		t = y
		u = hC
		v = f
		w = g
		goto d
	}
	hE = 0
	hF = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[158])))
	on = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[159])))
	oo = m.Env.PyDict_SetItem(m, g, om, on)
	a = m.M
	if oo < hE {
		t = y
		u = hE
		v = f
		w = g
		goto d
	}
	op = *(*int32)(unsafe.Add(a, uint32(f)+4))
	oq = m.G10
	or = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[160])))
	if op != oq {
		goto bM
	}
	os = m.Env.PyDict_SetItem(m, f, hG, g)
	a = m.M
	hH = os
bN:
	hI = 0
	if hH < hI {
		t = y
		u = hI
		v = f
		w = g
		goto d
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hJ {
		goto aN
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hK
	if hK != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aN:
	ae = m.Env.PyDict_New(m)
	a = m.M
	if ae != 0 {
		goto bO
	}
	hL = 0
	t = 61
	u = hL
	v = f
	w = hL
	goto d
bM:
	ot = m.Env.PyObject_SetItem(m, f, hG, g)
	a = m.M
	hH = ot
	goto bN
bO:
	hM = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[161])))
	ov = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[162])))
	ow = m.Env.PyDict_SetItem(m, ae, ou, ov)
	a = m.M
	if ow < 0 {
		c9 = ae
		goto s
	}
	bF = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[163])))
	oy = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[144])))
	oz = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[47])))
	oA = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[164])))
	ao = Fn1648(m, bF+662880, 2, ox, oy, oz, oA)
	a = m.M
	if ao == 0 {
		c9 = ae
		goto s
	}
	oB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+76)) = ae
	bG = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bG {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bG + 1
	if bG == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bG
	if bG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
t:
	aN = Fn1649(m, ao)
	a = m.M
	if aN == 0 {
		t = 61
		u = ao
		v = f
		w = 0
		goto d
	}
	hN = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < hN {
		goto aO
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = hO
	if hO != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aO:
	oC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	oD = m.G10
	oE = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[165])))
	if oC != oD {
		goto bP
	}
	oF = m.Env.PyDict_SetItem(m, f, hP, aN)
	a = m.M
	hQ = oF
bQ:
	if hQ < 0 {
		c9 = aN
		goto s
	}
	hR = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < hR {
		goto aP
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = hS
	if hS != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aP:
	oH = m.G1
	oI = *(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[143])))
	aO = Fn1650(m, aM, oI, P, f)
	a = m.M
	if aO == 0 {
		goto aE
	}
	oJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aO)
	a = m.M
	hT = m.G1
	oK = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[47])))
	oL = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[143])))
	oM = m.Env.PyDict_SetItem(m, oK, oL, aO)
	a = m.M
	if 0 <= oM {
		goto bR
	}
	t = y
	u = 0
	v = f
	w = aO
	goto d
bP:
	oG = m.Env.PyObject_SetItem(m, f, hP, aN)
	a = m.M
	hQ = oG
	goto bQ
bR:
	hU = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < hU {
		goto aQ
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = hV
	if hV != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aQ:
	hW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hW {
		goto aR
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hX
	if hX != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aR:
	hY = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < hY {
		goto aS
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = hZ
	if hZ != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aS:
	h0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < h0 {
		goto o
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = h1
	if h1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto o
bJ:
	h2 = 0
	bH = 65
	h3 = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[166])))
	oO = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[167])))
	oP = m.Env.PyDict_SetItem(m, s, oN, oO)
	a = m.M
	if oP < h2 {
		D = bH
		E = s
		F = h2
		goto e
	}
	h4 = 0
	h5 = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[168])))
	oR = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[169])))
	oS = m.Env.PyDict_SetItem(m, s, oQ, oR)
	a = m.M
	if oS < h4 {
		D = bH
		E = s
		F = h4
		goto e
	}
	h6 = 0
	h7 = m.G1
	oT = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[170])))
	oU = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[171])))
	oV = m.Env.PyDict_SetItem(m, s, oT, oU)
	a = m.M
	if oV < h6 {
		D = bH
		E = s
		F = h6
		goto e
	}
	h8 = 0
	h9 = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[161])))
	oX = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[172])))
	oY = m.Env.PyDict_SetItem(m, s, oW, oX)
	a = m.M
	if oY < h8 {
		D = bH
		E = s
		F = h8
		goto e
	}
	ia = 0
	bI = m.G1
	oZ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[173])))
	o0 = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[144])))
	o1 = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[47])))
	o2 = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[174])))
	af = Fn1648(m, bI+662896, ia, oZ, o0, o1, o2)
	a = m.M
	if af == 0 {
		Q = bH
		R = s
		S = 0
		T = ia
		goto j
	}
	o3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	o4 = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(af)+64)) = cZ
	ib = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < ib {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = ib + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(af)+76)) = s
	bJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bJ {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bJ + 1
	if bJ == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bJ
	if bJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
u:
	ic = 0
	id = m.G1
	o5 = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[47])))
	o6 = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[173])))
	o7 = m.Env.PyDict_SetItem(m, o5, o6, af)
	a = m.M
	if ic <= o7 {
		goto bT
	}
	ai = 65
	aj = af
	ak = ic
l:
	jv = 0
	bR = ai
	bS = aj
	bT = jv
	bU = jv
	bV = ak
	goto F
bT:
	ie = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ie {
		goto aT
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ig
	if ig != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aT:
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == 0 {
		d = 85
		c = b
		e = 1
		goto a
	}
	ih = 0
	ci = 85
	o8 = m.G1
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[176])))
	pa = m.G12
	pb = m.Env.PyDict_SetItem(m, h, o9, pa)
	a = m.M
	if pb < ih {
		ai = ci
		aj = h
		ak = ih
		goto l
	}
	ii = 0
	pc = m.G1
	pd = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[170])))
	pe = m.G5
	pf = m.Env.PyDict_SetItem(m, h, pd, pe)
	a = m.M
	if pf < ii {
		ai = ci
		aj = h
		ak = ii
		goto l
	}
	c0 = 0
	pg = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[177])))
	pi = m.G11
	pj = m.Env.PyDict_SetItem(m, h, ph, pi)
	a = m.M
	if pj < c0 {
		ai = ci
		aj = h
		ak = c0
		goto l
	}
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		ai = ci
		aj = h
		ak = c0
		goto l
	}
	ij = 0
	aP = 85
	ik = m.G1
	pk = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[166])))
	pl = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[178])))
	pm = m.Env.PyDict_SetItem(m, k, pk, pl)
	a = m.M
	if pm < ij {
		l = aP
		n = k
		o = h
		p = ij
		goto c
	}
	il = 0
	im = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[168])))
	po = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[169])))
	pp = m.Env.PyDict_SetItem(m, k, pn, po)
	a = m.M
	if pp < il {
		l = aP
		n = k
		o = h
		p = il
		goto c
	}
	in = 0
	io = m.G1
	pq = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[176])))
	pr = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[162])))
	ps = m.Env.PyDict_SetItem(m, k, pq, pr)
	a = m.M
	if ps < in {
		l = aP
		n = k
		o = h
		p = in
		goto c
	}
	ip = 0
	iq = m.G1
	pt = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[170])))
	pu = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[171])))
	pv = m.Env.PyDict_SetItem(m, k, pt, pu)
	a = m.M
	if pv < ip {
		l = aP
		n = k
		o = h
		p = ip
		goto c
	}
	ir = 0
	is = m.G1
	pw = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[177])))
	px = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[162])))
	py = m.Env.PyDict_SetItem(m, k, pw, px)
	a = m.M
	if py < ir {
		l = aP
		n = k
		o = h
		p = ir
		goto c
	}
	it = 0
	iu = m.G1
	pz = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[161])))
	pA = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[162])))
	pB = m.Env.PyDict_SetItem(m, k, pz, pA)
	a = m.M
	if pB < it {
		l = aP
		n = k
		o = h
		p = it
		goto c
	}
	iv = 0
	bK = m.G1
	pC = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[179])))
	pD = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[144])))
	pE = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[47])))
	pF = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[180])))
	ag = Fn1648(m, bK+662912, iv, pC, pD, pE, pF)
	a = m.M
	if ag == 0 {
		iw = 0
		U = aP
		J = k
		V = h
		W = iw
		X = iw
		Y = iv
		goto k
	}
	pG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+68)) = h
	ix = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ix {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ix + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(ag)+76)) = k
	iy = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < iy {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = iy + 1
bV:
	iz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < iz {
		goto aU
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = iA
	if iA != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aU:
	iB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < iB {
		goto aV
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = iC
	if iC != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aV:
	iD = 0
	iE = m.G1
	pH = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[47])))
	pI = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[179])))
	pJ = m.Env.PyDict_SetItem(m, pH, pI, ag)
	a = m.M
	if !(iD <= pJ) {
		Z = 85
		aa = iD
		ab = ag
		goto n
	}
	iF = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < iF {
		goto aW
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = iG
	if iG != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aW:
	G = m.Env.PyDict_New(m)
	a = m.M
	if G == 0 {
		d = 193
		c = b
		e = 1
		goto a
	}
	c1 = 193
	iH = m.G1
	pK = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[166])))
	pL = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[178])))
	pM = m.Env.PyDict_SetItem(m, G, pK, pL)
	a = m.M
	if !(0 <= pM) {
		Z = c1
		aa = 0
		ab = G
		goto n
	}
	iI = m.G1
	pN = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[161])))
	pO = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[181])))
	pP = m.Env.PyDict_SetItem(m, G, pN, pO)
	a = m.M
	if !(0 <= pP) {
		Z = c1
		aa = 0
		ab = G
		goto n
	}
	bL = m.G1
	pQ = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[182])))
	pR = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[144])))
	pS = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[47])))
	pT = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[183])))
	ap = Fn1648(m, bL+662928, 0, pQ, pR, pS, pT)
	a = m.M
	if ap == 0 {
		Z = c1
		aa = 0
		ab = G
		goto n
	}
	pU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+76)) = G
	bM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bM {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bM + 1
	if bM == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bM
	if bM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
v:
	iJ = 0
	iK = m.G1
	pV = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[47])))
	pW = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[182])))
	pX = m.Env.PyDict_SetItem(m, pV, pW, ap)
	a = m.M
	if !(iJ <= pX) {
		Q = 193
		R = ap
		S = iJ
		T = 0
		goto j
	}
	iL = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < iL {
		goto aX
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = iM
	if iM != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aX:
	H = m.Env.PyDict_New(m)
	a = m.M
	if H == 0 {
		d = 208
		c = b
		e = 1
		goto a
	}
	iN = 0
	c2 = 208
	iO = m.G1
	pY = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[184])))
	pZ = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[101])))
	p0 = m.Env.PyDict_SetItem(m, H, pY, pZ)
	a = m.M
	if p0 < iN {
		D = c2
		E = H
		F = iN
		goto e
	}
	iP = 0
	iQ = m.G1
	p1 = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[161])))
	p2 = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[185])))
	p3 = m.Env.PyDict_SetItem(m, H, p1, p2)
	a = m.M
	if p3 < iP {
		D = c2
		E = H
		F = iP
		goto e
	}
	iR = 0
	bN = m.G1
	p4 = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[186])))
	p5 = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[144])))
	p6 = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[47])))
	p7 = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[187])))
	aq = Fn1648(m, bN+662944, iR, p4, p5, p6, p7)
	a = m.M
	if aq != 0 {
		goto bW
	}
	c5 = c2
	c6 = H
	c7 = 0
	c8 = iR
aY:
	ju = 0
	U = c5
	J = c6
	V = ju
	W = c7
	X = ju
	Y = c8
	goto k
aZ:
	d = 234
	c = b
	e = 1
	goto a
bW:
	p8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+76)) = H
	bO = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bO {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bO + 1
	if bO == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bO
	if bO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
w:
	c3 = 0
	iS = m.G1
	p9 = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[47])))
	qa = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[186])))
	qb = m.Env.PyDict_SetItem(m, p9, qa, aq)
	a = m.M
	if !(c3 <= qb) {
		Z = 208
		aa = c3
		ab = aq
		goto n
	}
	iT = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < iT {
		goto a0
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = iU
	if iU != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
a0:
	qc = m.G1
	qd = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[75])))
	ar = Fn1644(m, qd)
	a = m.M
	if ar == 0 {
		d = 231
		c = b
		e = 1
		goto a
	}
	qe = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[188])))
	qf = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	iW = *(*int32)(unsafe.Add(a, uint32(qf)+72))
	if iW == 0 {
		goto bX
	}
	qg = m.T0[iW].(func(*base.Module, int32, int32) int32)(m, ar, iV)
	a = m.M
	as = qg
bY:
	if as != 0 {
		goto bZ
	}
	Z = 231
	aa = c3
	ab = ar
	goto n
bX:
	qh = m.Env.PyObject_GetAttr(m, ar, iV)
	a = m.M
	as = qh
	goto bY
bZ:
	iX = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < iX {
		goto a1
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = iY
	if iY != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
a1:
	c4 = 0
	iZ = 231
	qi = m.G1
	qj = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[83])))
	bs = Fn1644(m, qj)
	a = m.M
	if bs == c4 {
		D = iZ
		E = as
		F = c4
		goto e
	}
	bt = Fn1651(m, as, bs)
	a = m.M
	if bt == 0 {
		Q = iZ
		R = as
		S = c4
		T = bs
		goto j
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < i0 {
		goto a2
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = i1
	if i1 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
a2:
	i2 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < i2 {
		goto a3
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = i3
	if i3 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bt
	qk = m.G25
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = qk
	bu = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if bu == 0 {
		ai = 231
		aj = bt
		ak = 0
		goto l
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < i4 {
		goto a4
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = i5
	if i5 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
a4:
	ql = m.G10
	bv = Fn1651(m, ql, bu)
	a = m.M
	if bv == 0 {
		Z = 231
		aa = 0
		ab = bu
		goto n
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < i6 {
		goto a5
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = i7
	if i7 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
a5:
	i8 = 0
	i9 = m.G1
	qm = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[47])))
	qn = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[189])))
	qo = m.Env.PyDict_SetItem(m, qm, qn, bv)
	a = m.M
	if !(i8 <= qo) {
		ai = 231
		aj = bv
		ak = i8
		goto l
	}
	ja = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ja {
		goto a6
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = jb
	if jb != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
a6:
	qp = m.G1
	qq = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[114])))
	ah = Fn1644(m, qq)
	a = m.M
	if ah == 0 {
		goto aZ
	}
	cj = 234
	I = m.Env.PyDict_New(m)
	a = m.M
	if I == 0 {
		i = cj
		j = ah
		goto b
	}
	jc = 0
	jd = m.G1
	qr = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[166])))
	qs = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[178])))
	qt = m.Env.PyDict_SetItem(m, I, qr, qs)
	a = m.M
	if qt < jc {
		c5 = cj
		c6 = ah
		c7 = jc
		c8 = I
		goto aY
	}
	je = 0
	jf = m.G1
	qu = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[161])))
	qv = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[190])))
	qw = m.Env.PyDict_SetItem(m, I, qu, qv)
	a = m.M
	if qw < je {
		c5 = cj
		c6 = ah
		c7 = je
		c8 = I
		goto aY
	}
	jg = 0
	bP = m.G1
	qx = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[191])))
	qy = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[144])))
	qz = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[47])))
	qA = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[192])))
	aQ = Fn1648(m, bP+662960, jg, qx, qy, qz, qA)
	a = m.M
	if aQ == 0 {
		jh = 0
		U = cj
		J = ah
		V = jh
		W = jh
		X = jg
		Y = I
		goto k
	}
	qB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+76)) = I
	bQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bQ {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bQ + 1
	if bQ == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bQ
	if bQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aQ
	bw = Fn1652(m, ah, b+52, -2147483647)
	a = m.M
	ji = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ji {
		goto a7
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = jj
	if jj != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
a7:
	jk = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < jk {
		goto a8
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = jl
	if jl != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
a8:
	if bw == 0 {
		goto aZ
	}
	jm = 0
	jn = m.G1
	qC = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[47])))
	qD = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[191])))
	qE = m.Env.PyDict_SetItem(m, qC, qD, bw)
	a = m.M
	if !(jm <= qE) {
		ai = 234
		aj = bw
		ak = jm
		goto l
	}
	jo = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < jo {
		goto a9
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = jp
	if jp != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
a9:
	bx = m.Env.PyDict_New(m)
	a = m.M
	if bx == 0 {
		goto g
	}
	jq = 0
	jr = m.G1
	qF = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[47])))
	qG = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[193])))
	qH = m.Env.PyDict_SetItem(m, qF, qG, bx)
	a = m.M
	if !(jq <= qH) {
		ai = 1
		aj = bx
		ak = jq
		goto l
	}
	js = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < js {
		al = b
		goto i
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = jt
	if jt != 0 {
		al = b
		goto i
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
	al = b
	goto i
bm:
	qP = m.Env.PyErr_Occurred(m)
	a = m.M
	if qP != 0 {
		al = c
		goto i
	}
	qQ = m.G1
	qR = m.G3
	qS = *(*int32)(unsafe.Add(a, uint32(qR)))
	m.Env.PyErr_SetString(m, qS, qQ+18449)
	a = m.M
	al = c
	goto i
bk:
	jV = 0
	goto bl
}
func Fn1738(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, jM, b, dz, jN, dA, jO, dB, jP, jQ, U, dC, I, aH, dD, dE int32
	var jR, jS, jT, dF, dG, jU, jV, jW, dH, dI, jX, jY, jZ, dJ, dK, j0 int32
	var j1, j2, cm, a1, j3, j4, j5, j6, f, dL, cn, dM, dN, dO, j7, dP int32
	var j8, dQ, j9, ka, n, bB, a2, co, kb, dR, kc, kd, ke, kf, kg, kh int32
	var ki, kj, kk, kl, km, bC, dS, dT, kn, J, x, bD, dU, bE, dV, dW int32
	var cp, ko, kp, kq, kr, ks, kt, ku, cq, kv, kw, dX, dY, dZ, kx, ky int32
	var d0, kz, cr, d1, d2, kA, bF, d3, d4, a3, kB, aI, bG, d5, d6, d7 int32
	var kC, d8, kD, d9, kE, kF, ea, eb, ec, ed, ee, kG, ef, kH, eg, kI int32
	var kJ, eh, cs, kK, ei, kL, ej, kM, kN, V, ek, kO, el, kP, em, kQ int32
	var kR, en, eo, ep, eq, ct, er, kS, cu, kT, a4, es, et, kU, kV, kW int32
	var eu, cv, W, kX, kY, cw, bH, ev, ew, ex, ey, a5, ez, eA, kZ, k0 int32
	var X, eB, eC, bI, eD, eE, eF, eG, eH, eI, eJ, cx, eK, eL, k1, k2 int32
	var k3, k4, eM, eN, eO, k5, eP, k6, eQ, k7, k8, y, eR, k9, la, lb int32
	var lc, eS, eT, eU, eV, eW, cy, eX, ld, le, K, eY, lf, lg, bJ, cz int32
	var eZ, e0, e1, e2, e3, cA, a6, e4, a7, e5, e6, cB, e7, e8, e9, fa int32
	var fb, fc, fd, cC, z, lh, li, lj, a8, lk, ll, Y, cD, lm, fe, ln int32
	var ff, lo, lp, cE, fg, fh, lq, lr, aJ, cF, ls, lt, aK, cG, fi, fj int32
	var cH, cI, fk, fl, bK, a9, bL, lu, lv, lw, ba, fm, fn, fo, cJ, fp int32
	var fq, fr, fs, ft, cK, lx, ly, L, fu, lz, lA, cL, bM, fv, fw, fx int32
	var fy, fz, fA, bb, lB, o, lC, fB, fC, fD, fE, bN, lD, lE, bc, lF int32
	var lG, aL, cM, fF, fG, cN, cO, fH, fI, bd, bO, bP, lH, Z, fJ, lI int32
	var g, fK, fL, cP, fM, fN, ah, cQ, lJ, lK, N, cR, lL, lM, p, lN int32
	var lO, O, cS, lP, fO, lQ, fP, lR, lS, P, fQ, lT, fR, lU, fS, lV int32
	var lW, aa, lX, fT, lY, fU, lZ, l5, ai, l6, l7, cT, cU, fV, fW, fX int32
	var fY, fZ, aM, bQ, f0, l8, l9, aj, f1, aN, f2, f3, f4, f5, f6, f7 int32
	var f8, f9, ga, gb, gc, gd, ma, mb, cV, bR, ge, gf, gg, gh, gi, gj int32
	var be, mc, md, me, ak, mf, gk, gl, gm, gn, cW, mg, gp, mh, gq, mi int32
	var mj, gr, gs, gt, gu, al, gv, mk, ml, ab, mm, j, bf, gw, aO, gx int32
	var aP, gy, bg, bS, mn, mo, cX, mp, cY, gz, gA, bT, gB, h, gC, mq int32
	var mr, ms, mt, gD, gE, bU, mu, mv, mw, gF, mx, gG, my, gH, mz, mA int32
	var am, gI, mB, bh, gJ, mC, gK, mD, mE, Q, gL, gM, cZ, gN, gO, aQ int32
	var an, gP, mF, gQ, mG, mH, c0, ac, mI, gR, gS, aR, mJ, mK, mL, mM int32
	var mN, R, i, bV, gT, aS, gU, aT, gV, bi, bW, mO, mP, aU, mQ, gW int32
	var gX, bX, mR, c1, gY, mS, ad, mT, mU, c2, c3, gZ, g0, g1, g2, g3 int32
	var bj, c4, g4, bk, g5, g6, g7, g8, mV, g9, mW, c5, ha, hb, c6, hc int32
	var hd, c7, he, hf, mX, mY, mZ, m0, m1, m2, c8, bY, hg, hh, hi, hj int32
	var hk, hl, bl, m3, m4, m5, c, m6, hm, hn, ho, hp, hq, hr, hs, m7 int32
	var ht, m8, hu, m9, na, hv, hw, bZ, nb, nc, hx, c9, nd, hy, ne, hz int32
	var nf, ng, ao, nh, hA, ni, hB, nj, nk, ap, nl, hC, nm, hD, nn, no int32
	var aV, da, np, nq, aW, db, hE, hF, dc, dd, hG, hH, b0, bm, b1, nr int32
	var ns, nt, aq, hI, hJ, hK, hL, hM, hN, de, hO, hP, df, nu, hQ, nv int32
	var hR, nw, nx, hS, hT, hU, hV, b2, dg, ny, nz, ae, nA, nB, dh, di int32
	var hW, hX, hY, hZ, bn, h0, h1, nC, ar, nD, h2, h3, h4, nE, h5, nF int32
	var h6, nG, nH, h7, h8, h9, ia, ib, nI, ic, nJ, id, nK, nL, nM, nN int32
	var ie, ig, nO, ih, nP, nQ, bo, bp, ii, bq, br, bs, b3, b4, nR, nS int32
	var nT, aX, ij, bt, ik, nU, nV, nW, b5, il, b6, nX, nY, q, nZ, im int32
	var n0, in, n1, n2, aY, io, ip, n3, n4, iq, n5, ir, n6, n7, k, dj int32
	var n8, is, it, n9, oa, ob, oc, od, oe, of, og, oh, oi, oj, b7, ok int32
	var b8, dk, iu, A, ol, iv, om, iw, ix, b9, iy, iz, iA, iB, iC, af int32
	var on, oo, dl, dm, iD, iE, iF, iG, bu, dn, iH, iI, op, iJ, iK, iL int32
	var iM, ca, iN, iO, oq, iP, or, do, iQ, iR, dp, iS, iT, dq, iU, iV int32
	var iW, iX, iY, iZ, os, ot, ou, ov, dr, ds, dt, i0, cb, cc, cd, ce int32
	var cf, as, ow, i1, i2, ox, oy, oz, oA, oB, oC, aZ, du, oD, oE, oF int32
	var i3, dv, dw, dx, cg, bv, bw, bx, by, bz, bA, i4, i5, i6, i7, i8 int32
	var i9, ja, jb, jc, ag, d, e, S, at, au, B, C, r, s, T, t int32
	var D, u, E, F, v, w, G, H, ch, jd, je, ci, jf, jg, cj, jh int32
	var ji, ck, jj, jk, jl, jm, jn, jo, jp, jq, jr, js, jt, ju, jv, jw int32
	var jx, dy, av, aw, ax, ay, az, aA, aB, jy, jz, a0, cl, aC, aD, aE int32
	var aF, aG, jA, jB, jC, jD, jE, jF, jG, jH, jI, jJ, jK, jL int32
	l = 0
	jM = m.G0
	b = jM - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	dz = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dz {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dz + 1
bh:
	jN = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[194])))
	jO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(jO)+72))
	if dB == 0 {
		goto bi
	}
	jP = m.T0[dB].(func(*base.Module, int32, int32) int32)(m, l0, dA)
	a = m.M
	U = jP
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = U
	dC = 0
	if U != 0 {
		goto bk
	}
	at = dC
	au = 114
d:
	B = 0
	C = l0
	r = B
	s = at
	T = au
	t = B
	D = B
	u = B
	E = B
	F = B
	v = B
	w = B
	G = B
	H = B
b:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ch == 0 {
		goto l
	}
	jd = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < jd {
		goto l
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = je
	if je != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
l:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ci == 0 {
		goto m
	}
	jf = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < jf {
		goto m
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = jg
	if jg != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
m:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cj == 0 {
		goto n
	}
	jh = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < jh {
		goto n
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = ji
	if ji != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
n:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ck == 0 {
		goto o
	}
	jj = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < jj {
		goto o
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = jk
	if jk != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
o:
	if w == 0 {
		goto p
	}
	jl = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < jl {
		goto p
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = jm
	if jm != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	if r == 0 {
		goto q
	}
	jn = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < jn {
		goto q
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = jo
	if jo != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	if v == 0 {
		goto r
	}
	jp = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jp {
		goto r
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = jq
	if jq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
r:
	if u == 0 {
		goto s
	}
	jr = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < jr {
		goto s
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = js
	if js != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	if t == 0 {
		goto t
	}
	jt = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < jt {
		goto t
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ju
	if ju != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	if s == 0 {
		goto u
	}
	jv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < jv {
		goto u
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = jw
	if jw != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
u:
	jx = m.G1
	Fn1653(m, jx+11559, T, jx+1412)
	a = m.M
	dy = 0
	if U == dy {
		a0 = C
		cl = dy
		aC = D
		aD = E
		aE = F
		aF = G
		aG = H
		goto v
	}
	av = C
	aw = dy
	ax = D
	ay = E
	az = F
	aA = G
	aB = H
g:
	jy = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < jy {
		a0 = av
		cl = aw
		aC = ax
		aD = ay
		aE = az
		aF = aA
		aG = aB
		goto v
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = jz
	if jz != 0 {
		a0 = av
		cl = aw
		aC = ax
		aD = ay
		aE = az
		aF = aA
		aG = aB
		goto v
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	a0 = av
	cl = aw
	aC = ax
	aD = ay
	aE = az
	aF = aA
	aG = aB
v:
	if aC == 0 {
		goto w
	}
	jA = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < jA {
		goto w
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = jB
	if jB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
w:
	if aE == 0 {
		goto x
	}
	jC = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < jC {
		goto x
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = jD
	if jD != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
x:
	if aD == 0 {
		goto y
	}
	jE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < jE {
		goto y
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = jF
	if jF != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
y:
	if aF == 0 {
		goto z
	}
	jG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < jG {
		goto z
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = jH
	if jH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
z:
	if aG == 0 {
		goto A
	}
	jI = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < jI {
		goto A
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = jJ
	if jJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
A:
	jK = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < jK {
		goto O
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = jL
	if jL != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
O:
	m.G0 = b + 96
	return cl
bi:
	jQ = m.Env.PyObject_GetAttr(m, l0, dA)
	a = m.M
	U = jQ
	goto bj
bk:
	I = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = I
	aH = 118
	if I == 0 {
		at = dC
		au = aH
		goto d
	}
	dD = 0
	dE = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[195])))
	jS = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[143])))
	jT = m.Env.PyDict_SetItem(m, I, jR, jS)
	a = m.M
	if jT < dD {
		at = dD
		au = aH
		goto d
	}
	dF = 0
	dG = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[196])))
	jV = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[83])))
	jW = m.Env.PyDict_SetItem(m, I, jU, jV)
	a = m.M
	if jW < dF {
		at = dF
		au = aH
		goto d
	}
	dH = 0
	dI = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[197])))
	jY = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[83])))
	jZ = m.Env.PyDict_SetItem(m, I, jX, jY)
	a = m.M
	if jZ < dH {
		at = dH
		au = aH
		goto d
	}
	dJ = 0
	dK = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[161])))
	j1 = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[172])))
	j2 = m.Env.PyDict_SetItem(m, I, j0, j1)
	a = m.M
	if j2 < dJ {
		at = dJ
		au = aH
		goto d
	}
	cm = 0
	a1 = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[198])))
	j4 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[144])))
	j5 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[47])))
	j6 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[199])))
	f = Fn1648(m, a1+664328, cm, j3, j4, j5, j6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	if f == cm {
		at = cm
		au = aH
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = I
	dL = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dL {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = dL + 1
	cn = *(*int32)(unsafe.Add(a, uint32(b)+92))
	dM = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < dM {
		goto B
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = dN
	if dN != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
B:
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dO
	j7 = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[200])))
	j8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(j8)+72))
	if dQ == dO {
		goto bl
	}
	j9 = m.T0[dQ].(func(*base.Module, int32, int32) int32)(m, l0, dP)
	a = m.M
	n = j9
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	bB = 0
	a2 = 123
	if n == bB {
		d = bB
		e = a2
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(n)+4))
	kb = m.G25
	if co != kb {
		goto bn
	}
	dR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dR {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = dR + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
bp:
	dS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dS {
		goto P
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dT
	if dT != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
P:
	kn = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[201])))
	x = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bD = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if bD != 0 {
		goto bq
	}
	dU = *(*int32)(unsafe.Add(a, uint32(J)))
	if dU < 1073741824 {
		dW = dU
		cp = J
		goto Q
	}
	a3 = J
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a3
	kB = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aI = a3
	bG = kB
br:
	d5 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < d5 {
		goto R
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = d6
	if d6 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
R:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d7
	kC = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[200])))
	kD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(kD)+76))
	if d9 == d7 {
		goto bs
	}
	kE = m.T0[d9].(func(*base.Module, int32, int32, int32) int32)(m, f, d8, aI)
	a = m.M
	ea = kE
bt:
	eb = 0
	if ea < eb {
		d = eb
		e = a2
		goto a
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ec {
		goto S
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ed
	if ed != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
S:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ee
	kG = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[194])))
	kH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(kH)+76))
	if eg == ee {
		goto bu
	}
	kI = m.T0[eg].(func(*base.Module, int32, int32, int32) int32)(m, l0, ef, f)
	a = m.M
	eh = kI
bv:
	cs = 0
	if cs <= eh {
		goto bw
	}
	d = cs
	e = 125
a:
	S = 0
	C = l0
	r = S
	s = d
	T = e
	t = S
	D = f
	u = S
	E = S
	F = S
	v = S
	w = S
	G = S
	H = S
	goto b
bl:
	ka = m.Env.PyObject_GetAttr(m, l0, dP)
	a = m.M
	n = ka
	goto bm
bn:
	kc = m.G24
	if co != kc {
		goto bx
	}
	kd = m.G24
	ke = *(*int32)(unsafe.Add(a, uint32(kd)+44))
	kf = m.T0[ke].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	bC = kf
T:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bC
	if bC == 0 {
		d = bB
		e = a2
		goto a
	}
	goto bp
bx:
	kg = m.G23
	if co == kg {
		kh = m.G23
		ki = *(*int32)(unsafe.Add(a, uint32(kh)+44))
		kj = m.T0[ki].(func(*base.Module, int32) int32)(m, n)
		a = m.M
		bC = kj
		goto T
	}
	kk = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[52])))
	km = m.Env.PyObject_Format(m, n, kl)
	a = m.M
	bC = km
	goto T
by:
	if bD <= bE^2147483647 {
		goto bz
	}
	ko = m.G1
	kp = m.G36
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	m.Env.PyErr_SetString(m, kq, ko+9180)
	a = m.M
U:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d4
	d = d4
	e = a2
	goto a
Q:
	*(*int32)(unsafe.Add(a, uint32(cp))) = dW + 1
	a3 = cp
	goto C
bq:
	bE = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if bE != 0 {
		goto by
	}
	dV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741824 <= dV {
		a3 = x
		goto C
	}
	dW = dV
	cp = x
	goto Q
bz:
	if x == J {
		goto c
	}
	kr = *(*int32)(unsafe.Add(a, uint32(x)))
	if kr != 1 {
		goto c
	}
	ks = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if ks != -1 {
		goto c
	}
	kt = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ku = m.G25
	if kt != ku {
		goto c
	}
	cq = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if cq&3 != 0 {
		goto c
	}
	kv = *(*int32)(unsafe.Add(a, uint32(J)+4))
	kw = m.G25
	if kv != kw {
		goto c
	}
	dX = *(*int32)(unsafe.Add(a, uint32(J)+16))
	dY = 2
	dZ = 7
	if uint32(int32(uint32(cq)>>(uint(dY)%32))&dZ) < uint32(int32(uint32(dX)>>(uint(dY)%32))&dZ) {
		goto c
	}
	if cq&64 == 0 {
		goto bA
	}
	if dX&64 == 0 {
		goto c
	}
bA:
	kx = m.Env.PyUnicode_Resize(m, b+92, bE+bD)
	a = m.M
	if kx != 0 {
		goto U
	}
	ky = *(*int32)(unsafe.Add(a, uint32(b)+92))
	d0 = 0
	kz = m.Env.PyUnicode_CopyCharacters(m, ky, bD, J, d0, bE)
	a = m.M
	if kz < d0 {
		goto U
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b)+92))
	d1 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < d1 {
		a3 = cr
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = d1 + 1
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bF = d2
	d3 = d2
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bF
	if bF == 0 {
		d = bB
		e = a2
		goto a
	}
	aI = bF
	bG = d3
	goto br
c:
	kA = m.Env.PyUnicode_Concat(m, x, J)
	a = m.M
	bF = kA
	d3 = x
	goto bB
bs:
	kF = m.Env.PyObject_SetAttr(m, f, d8, aI)
	a = m.M
	ea = kF
	goto bt
bu:
	kJ = m.Env.PyObject_SetAttr(m, l0, ef, f)
	a = m.M
	eh = kJ
	goto bv
bw:
	kK = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[202])))
	kL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(kL)+72))
	if ej == 0 {
		goto bC
	}
	kM = m.T0[ej].(func(*base.Module, int32, int32) int32)(m, l1, ei)
	a = m.M
	V = kM
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	ek = 126
	if V == 0 {
		d = cs
		e = ek
		goto a
	}
	kO = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[146])))
	kP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	em = *(*int32)(unsafe.Add(a, uint32(kP)+76))
	if em == 0 {
		goto bE
	}
	kQ = m.T0[em].(func(*base.Module, int32, int32, int32) int32)(m, l0, el, V)
	a = m.M
	en = kQ
bF:
	eo = 0
	if en < eo {
		d = eo
		e = ek
		goto a
	}
	ep = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ep {
		goto V
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eq
	if eq != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
V:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ct
	er = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[47])))
	cu = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[173])))
	kT = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	a4 = m.Env.X_PyDict_GetItem_KnownHash(m, kS, cu, kT)
	a = m.M
	if a4 == ct {
		goto bG
	}
	es = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < es {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = es + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a4
	W = a4
bI:
	kX = *(*int32)(unsafe.Add(a, uint32(W)+4))
	kY = m.G22
	if kX == kY {
		goto bJ
	}
	a5 = W
	ez = b | 4
	eA = -2147483647
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	kZ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b))) = kZ
	k0 = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X
	if X == 0 {
		goto D
	}
	eB = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eB {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = eB + 1
bL:
	eC = m.Env.PyObject_Vectorcall(m, a5, ez, eA, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eC
	bI = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bI == 0 {
		goto E
	}
	eD = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < eD {
		goto E
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = eE
	if eE != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	eF = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eF {
		goto W
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eG
	if eG != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	eH = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eH {
		goto X
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eI
	if eI != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
X:
	eJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eJ
	if eC == eJ {
		goto D
	}
	cx = *(*int32)(unsafe.Add(a, uint32(b)+88))
	eK = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < eK {
		goto Y
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = eL
	if eL != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	k1 = m.G12
	if l4 == k1 {
		goto Z
	}
	k2 = m.G11
	if l4 == k2 {
		goto Z
	}
	k3 = m.G5
	if l4 != k3 {
		goto bM
	}
Z:
	k4 = m.G12
	eO = base.B2i32(l4 == k4)
bN:
	if eO != 0 {
		goto aa
	}
	k5 = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[204])))
	k6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(k6)+72))
	if eQ == 0 {
		goto bO
	}
	k7 = m.T0[eQ].(func(*base.Module, int32, int32) int32)(m, l1, eP)
	a = m.M
	y = k7
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	eR = 130
	if y != 0 {
		goto bQ
	}
	d = 0
	e = eR
	goto a
bC:
	kN = m.Env.PyObject_GetAttr(m, l1, ei)
	a = m.M
	V = kN
	goto bD
bE:
	kR = m.Env.PyObject_SetAttr(m, l0, el, V)
	a = m.M
	en = kR
	goto bF
D:
	d = 0
	e = 128
	goto a
bG:
	et = m.Env.PyErr_Occurred(m)
	a = m.M
	if et == 0 {
		goto ab
	}
	kU = m.G17
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	kW = m.Env.PyErr_GivenExceptionMatches(m, et, kV)
	a = m.M
	if kW != 0 {
		goto bR
	}
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eu
	d = eu
	e = 128
	goto a
ab:
	cv = Fn1655(m, cu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cv
	if cv == 0 {
		goto D
	}
	W = cv
	goto bI
bR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ab
bJ:
	cw = *(*int32)(unsafe.Add(a, uint32(W)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cw
	bH = *(*int32)(unsafe.Add(a, uint32(W)+8))
	ev = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < ev {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = ev + 1
bS:
	ew = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < ew {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = ew + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bH
	ex = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ex {
		goto ac
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ey
	if ey != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ac:
	a5 = bH
	ez = b
	eA = 2
	goto bK
bM:
	eM = 0
	eN = m.Env.PyObject_IsTrue(m, l4)
	a = m.M
	if eM <= eN {
		eO = eN
		goto bN
	}
	d = eM
	e = 130
	goto a
aa:
	z = 0
	lh = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[205])))
	lj = m.Env.PyObject_HasAttrWithError(m, l0, li)
	a = m.M
	switch lj + 1 {
	case 0:
		C = l0
		r = z
		s = z
		T = 134
		t = z
		D = f
		u = z
		E = z
		F = z
		v = z
		w = z
		G = z
		H = z
		goto b
	case 1:
		goto ad
	default:
	}
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a8
	lk = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[77])))
	Y = Fn1644(m, ll)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y
	cD = 135
	if Y == a8 {
		d = a8
		e = cD
		goto a
	}
	lm = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[206])))
	ln = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(ln)+72))
	if ff == 0 {
		goto bU
	}
	lo = m.T0[ff].(func(*base.Module, int32, int32) int32)(m, Y, fe)
	a = m.M
	cE = lo
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cE
	if cE == 0 {
		d = a8
		e = cD
		goto a
	}
	fg = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fg {
		goto ae
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fh
	if fh != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ae:
	lq = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[108])))
	aJ = Fn1644(m, lr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aJ
	if aJ != 0 {
		goto bW
	}
	d = a8
	e = 137
	goto a
bO:
	k8 = m.Env.PyObject_GetAttr(m, l1, eP)
	a = m.M
	y = k8
	goto bP
bQ:
	k9 = m.G12
	if y == k9 {
		goto af
	}
	la = m.G11
	if y == la {
		goto af
	}
	lb = m.G5
	if y != lb {
		goto bX
	}
af:
	lc = m.G12
	eU = base.B2i32(y == lc)
bY:
	eV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eV {
		goto ag
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eW
	if eW != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ag:
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cy
	if eU == cy {
		goto aa
	}
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eX
	ld = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[127])))
	K = Fn1644(m, le)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K
	eY = 131
	if K == eX {
		d = cy
		e = eY
		goto a
	}
	lf = *(*int32)(unsafe.Add(a, uint32(K)+4))
	lg = m.G22
	if lf == lg {
		goto bZ
	}
	e3 = b + 4
	cA = 0
	a6 = K
	e4 = -2147483647
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = cA
	a7 = Fn1652(m, a6, e3, e4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a7
	Fn1635(m, cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	e5 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < e5 {
		goto ah
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = e6
	if e6 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
ah:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cB
	if a7 == cB {
		d = cB
		e = eY
		goto a
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < e7 {
		goto ai
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = e8
	if e8 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
ai:
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e9
	fa = m.G11
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < fb {
		fd = fa
		goto b1
	}
	fc = m.G11
	*(*int32)(unsafe.Add(a, uint32(fc))) = fb + 1
	fd = fc
b1:
	cC = 0
	av = l0
	aw = fd
	ax = f
	ay = cC
	az = e9
	aA = cC
	aB = cC
	goto g
bX:
	eS = 0
	eT = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if eT < eS {
		d = eS
		e = eR
		goto a
	}
	eU = eT
	goto bY
bZ:
	bJ = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(K)+12))
	eZ = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < eZ {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = eZ + 1
b2:
	e0 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < e0 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = e0 + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bJ
	e1 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < e1 {
		goto aj
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = e2
	if e2 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aj:
	e3 = b
	cA = cz
	a6 = bJ
	e4 = 2
	goto b0
ad:
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cK
	lx = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[124])))
	L = Fn1644(m, ly)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	fu = 140
	if L == cK {
		d = cK
		e = fu
		goto a
	}
	lz = *(*int32)(unsafe.Add(a, uint32(L)+4))
	lA = m.G22
	if lz == lA {
		goto b4
	}
	fz = -2147483647
	fA = b + 4
	bb = L
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	lB = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b))) = lB
	o = Fn1652(m, bb, fA, fz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	lC = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn1635(m, lC)
	a = m.M
	fB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fC {
		goto ak
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fD
	if fD != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
ak:
	fE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fE
	if o == fE {
		d = fB
		e = fu
		goto a
	}
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bN
	lD = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[120])))
	bc = Fn1644(m, lE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bc
	if bc == bN {
		jc = bN
		goto b6
	}
	lF = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	lG = m.G22
	if lF == lG {
		goto b7
	}
	bd = 0
	bO = b | 4
	bP = -2147483647
F:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = bd
	lH = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Z
	if Z == 0 {
		goto b8
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fJ {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = fJ + 1
b9:
	lI = *(*int32)(unsafe.Add(a, uint32(b)+92))
	g = m.Env.PyObject_Vectorcall(m, lI, bO, bP, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	Fn1635(m, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	fK = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fK {
		goto al
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fL
	if fL != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	cP = *(*int32)(unsafe.Add(a, uint32(b)+92))
	fM = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < fM {
		goto am
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = fN
	if fN != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
am:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ah
	if g != 0 {
		goto ca
	}
b8:
	jc = 0
b6:
	ag = 0
	C = l0
	r = ag
	s = jc
	T = 141
	t = ag
	D = f
	u = ag
	E = ag
	F = o
	v = ag
	w = ag
	G = ag
	H = ag
	goto b
bU:
	lp = m.Env.PyObject_GetAttr(m, Y, fe)
	a = m.M
	cE = lp
	goto bV
bW:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ls = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	lt = m.G22
	if ls == lt {
		goto cb
	}
	bK = b + 4
	a9 = 0
	bL = -2147483646
G:
	*(*int32)(unsafe.Add(a, uint32(b))) = a9
	lu = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = lv
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aJ
	lw = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ba = Fn1652(m, lw, bK, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ba
	Fn1635(m, a9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	fm = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fm {
		goto an
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fn
	if fn != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
an:
	fo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fo
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	fp = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < fp {
		goto ao
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = fq
	if fq != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
ao:
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fr
	if ba == fr {
		d = fo
		e = cD
		goto a
	}
	fs = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fs {
		goto ap
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = ft
	if ft != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	goto ad
cb:
	aK = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aK
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	fi = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fi {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = fi + 1
cc:
	fj = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < fj {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = fj + 1
cd:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cG
	cI = 3
	fk = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < fk {
		bK = b
		a9 = aK
		bL = cI
		goto G
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = fl
	if fl != 0 {
		bK = b
		a9 = aK
		bL = cI
		goto G
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
	bK = b
	a9 = aK
	bL = cI
	goto G
b4:
	cL = *(*int32)(unsafe.Add(a, uint32(L)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cL
	bM = *(*int32)(unsafe.Add(a, uint32(L)+8))
	fv = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < fv {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = fv + 1
ce:
	fw = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < fw {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = fw + 1
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bM
	fx = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fx {
		goto aq
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fy
	if fy != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aq:
	fz = 2
	fA = b
	bb = bM
	goto b5
b7:
	aL = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aL
	cM = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	fF = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fF {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = fF + 1
cg:
	fG = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < fG {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = fG + 1
ch:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cM
	cO = 2
	fH = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < fH {
		bd = aL
		bO = b
		bP = cO
		goto F
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = fI
	if fI != 0 {
		bd = aL
		bO = b
		bP = cO
		goto F
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
	bd = aL
	bO = b
	bP = cO
	goto F
ca:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cQ
	lJ = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[136])))
	N = Fn1644(m, lK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	if N == cQ {
		dv = ah
		goto H
	}
	cR = 152
	lL = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[80])))
	p = Fn1644(m, lM)
	a = m.M
	if p == 0 {
		dw = ah
		dx = cR
		goto I
	}
	lN = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[133])))
	O = Fn1644(m, lO)
	a = m.M
	if O != 0 {
		goto ci
	}
	cS = 0
	bv = p
	bw = ah
	bx = 153
	by = cS
	bz = cS
	bA = cS
h:
	i4 = bv
	i5 = bw
	i6 = bx
	i7 = by
	i8 = bz
	i9 = bA
	ja = 0
cj:
	jb = 0
	C = l0
	r = i4
	s = i5
	T = i6
	t = i7
	D = f
	u = i8
	E = g
	F = o
	v = i9
	w = ja
	G = jb
	H = jb
	goto b
I:
	cg = 0
	bv = cg
	bw = dw
	bx = dx
	by = cg
	bz = cg
	bA = cg
	goto h
H:
	dw = dv
	dx = 150
	goto I
ci:
	lP = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[154])))
	lQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(lQ)+72))
	if fP == 0 {
		goto ck
	}
	lR = m.T0[fP].(func(*base.Module, int32, int32) int32)(m, l0, fO)
	a = m.M
	P = lR
cl:
	if P != 0 {
		goto cm
	}
	fQ = 0
	bv = p
	bw = ah
	bx = 157
	by = fQ
	bz = fQ
	bA = O
	goto h
ck:
	lS = m.Env.PyObject_GetAttr(m, l0, fO)
	a = m.M
	P = lS
	goto cl
cm:
	lT = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[209])))
	lU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(lU)+72))
	if fS == 0 {
		goto cn
	}
	lV = m.T0[fS].(func(*base.Module, int32, int32) int32)(m, l1, fR)
	a = m.M
	aa = lV
co:
	if aa != 0 {
		goto cp
	}
	bv = p
	bw = ah
	bx = 158
	by = 0
	bz = P
	bA = O
	goto h
cn:
	lW = m.Env.PyObject_GetAttr(m, l1, fR)
	a = m.M
	aa = lW
	goto co
cp:
	lX = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[210])))
	lY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(lY)+72))
	if fU == 0 {
		goto cq
	}
	lZ = m.T0[fU].(func(*base.Module, int32, int32) int32)(m, l1, fT)
	a = m.M
	ai = lZ
cr:
	if ai != 0 {
		goto cs
	}
	bv = p
	bw = ah
	bx = 159
	by = aa
	bz = P
	bA = O
	goto h
cq:
	l5 = m.Env.PyObject_GetAttr(m, l1, fT)
	a = m.M
	ai = l5
	goto cr
cs:
	l6 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	l7 = m.G22
	if l6 == l7 {
		goto ct
	}
	fZ = b | 4
	aM = p
	bQ = 0
	f0 = -2147483647
cu:
	l8 = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l8
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(b))) = bQ
	l9 = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[211])))
	if aj != 0 {
		goto cv
	}
	i4 = aM
	i5 = ai
	i6 = cR
	i7 = aa
	i8 = P
	i9 = O
	ja = bQ
	goto cj
ct:
	cT = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(p)+12))
	fV = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < fV {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = fV + 1
cw:
	fW = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < fW {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = fW + 1
cx:
	fX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fX {
		goto ar
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fY
	if fY != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ar:
	fZ = b
	aM = cT
	bQ = cU
	f0 = 2
	goto cu
cv:
	f1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < f1 {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = f1 + 1
cy:
	aN = m.Env.PyObject_Vectorcall(m, aM, fZ, f0, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aN
	Fn1635(m, bQ)
	a = m.M
	f2 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < f2 {
		goto as
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = f3
	if f3 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
as:
	f4 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < f4 {
		goto at
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = f5
	if f5 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
at:
	f6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < f6 {
		goto au
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = f7
	if f7 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
au:
	f8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < f8 {
		goto av
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = f9
	if f9 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
av:
	ga = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ga {
		goto aw
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gb
	if gb != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aw:
	gc = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gc {
		goto ax
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gd
	if gd != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ax:
	if aN == 0 {
		i3 = cR
		goto cz
	}
	ma = *(*int32)(unsafe.Add(a, uint32(N)+4))
	mb = m.G22
	if ma == mb {
		goto cA
	}
	gi = b + 4
	gj = -2147483646
	be = N
cB:
	mc = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b))) = mc
	md = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = me
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aN
	ak = Fn1652(m, be, gi, gj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ak
	mf = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn1635(m, mf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	gk = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gk {
		goto ay
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gl
	if gl != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	gm = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gm {
		goto az
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gn
	if gn != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
az:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cW
	if ak == cW {
		dv = cW
		goto H
	}
	mg = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[212])))
	mh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(mh)+76))
	if gq == 0 {
		goto cC
	}
	mi = m.T0[gq].(func(*base.Module, int32, int32, int32) int32)(m, l0, gp, ak)
	a = m.M
	gr = mi
cD:
	gs = 0
	if gr < gs {
		dv = gs
		goto H
	}
	gt = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gt {
		goto aA
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gu
	if gu != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aA:
	al = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn1739(m, al, b+76, b+72, b+68)
	a = m.M
	gv = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gv {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = gv + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	mk = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[213])))
	ab = m.Env.PyObject_VectorcallMethod(m, ml, b, int32(-2147483646), int32(0))
	a = m.M
	Fn1635(m, g)
	a = m.M
	if ab != 0 {
		goto cF
	}
	mm = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn1635(m, mm)
	a = m.M
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	Fn1635(m, j)
	a = m.M
	Fn1635(m, j)
	a = m.M
	Fn1635(m, j)
	a = m.M
	Fn1635(m, j)
	a = m.M
	Fn1635(m, j)
	a = m.M
	Fn1635(m, j)
	a = m.M
	Fn1635(m, j)
	a = m.M
	Fn1635(m, j)
	a = m.M
	Fn1635(m, j)
	a = m.M
	Fn1635(m, j)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(al)+88))
	*(*int32)(unsafe.Add(a, uint32(al)+88)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bf
	if bf != 0 {
		goto cG
	}
	gw = 0
	bg = gw
	bS = gw
J:
	mn = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[98])))
	cX = Fn1644(m, mo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cX
	if cX != 0 {
		goto cH
	}
	du = 166
aB:
	oD = *(*int32)(unsafe.Add(a, uint32(b)+76))
	oE = *(*int32)(unsafe.Add(a, uint32(b)+72))
	oF = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn1741(m, al, oD, oE, oF)
	a = m.M
	i3 = du
cz:
	dw = 0
	dx = i3
	goto I
cA:
	cV = *(*int32)(unsafe.Add(a, uint32(N)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cV
	bR = *(*int32)(unsafe.Add(a, uint32(N)+8))
	ge = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < ge {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = ge + 1
cI:
	gf = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < gf {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = gf + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bR
	gg = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gg {
		goto aC
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gh
	if gh != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aC:
	gi = b
	gj = 3
	be = bR
	goto cB
cC:
	mj = m.Env.PyObject_SetAttr(m, l0, gp, ak)
	a = m.M
	gr = mj
	goto cD
i:
	cf = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = as
	ow = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn1635(m, ow)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = as
	Fn1635(m, ce)
	a = m.M
	Fn1635(m, cd)
	a = m.M
	Fn1635(m, cb)
	a = m.M
	Fn1743(m, cf, b+52, b+48, b+44)
	a = m.M
	Fn1740(m, cf, b+64, b+60, b+56)
	a = m.M
	i1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < i1 {
		goto aD
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = i2
	if i2 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aD:
	ox = *(*int32)(unsafe.Add(a, uint32(b)+52))
	oy = *(*int32)(unsafe.Add(a, uint32(b)+48))
	oz = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn1741(m, cf, ox, oy, oz)
	a = m.M
	oA = *(*int32)(unsafe.Add(a, uint32(b)+64))
	oB = *(*int32)(unsafe.Add(a, uint32(b)+60))
	oC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn1678(m, cf, oA, oB, oC)
	a = m.M
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aZ
	du = cc
	goto aB
K:
	i0 = 0
	cb = ds
	cc = dt
	cd = i0
	ce = i0
	goto i
aE:
	if ik == 0 {
		goto cK
	}
	nU = m.Env.PyThreadState_Get(m)
	a = m.M
	nV = *(*int32)(unsafe.Add(a, uint32(b)+84))
	nW = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn1678(m, nU, nV, h, nW)
	a = m.M
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b5
	ds = b5
	dt = 168
	goto K
cF:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bU
	mu = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn1635(m, mu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bU
	mv = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn1635(m, mv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bU
	mw = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn1635(m, mw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l1
	gF = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < gF {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = gF + 1
cL:
	mx = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[66])))
	my = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gH = *(*int32)(unsafe.Add(a, uint32(my)+72))
	if gH == 0 {
		goto cM
	}
	mz = m.T0[gH].(func(*base.Module, int32, int32) int32)(m, l0, gG)
	a = m.M
	am = mz
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = am
	gI = 0
	if am == gI {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	mB = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bh
	if bh == 0 {
		goto aF
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gJ {
		gK = bh
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = gJ + 1
	mC = *(*int32)(unsafe.Add(a, uint32(b)+92))
	gK = mC
cO:
	mD = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[215])))
	Q = m.Env.PyObject_VectorcallMethod(m, mE, b, int32(-2147483647), gK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	Fn1635(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	gL = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gL {
		goto aG
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gM
	if gM != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	gN = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < gN {
		goto aH
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = gO
	if gO != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	if Q != 0 {
		goto cP
	}
aF:
	aQ = 0
	C = l0
	r = aQ
	s = gI
	T = 172
	t = aQ
	D = f
	u = aQ
	E = g
	F = o
	v = aQ
	w = aQ
	G = ab
	H = aQ
	goto b
cG:
	aO = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aO
	gx = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gx {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = gx + 1
cQ:
	aP = *(*int32)(unsafe.Add(a, uint32(bf)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aP
	if aP == 0 {
		bg = aO
		bS = 0
		goto J
	}
	gy = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gy {
		bg = aO
		bS = aP
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = gy + 1
	bg = aO
	bS = aP
	goto J
cH:
	mp = Fn1677(m, bg, cX)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(b)+92))
	gz = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < gz {
		goto aI
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = gA
	if gA != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
aI:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bT
	Fn1678(m, al, bg, bf, bS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bT
	if mp == 0 {
		du = 165
		goto aB
	}
	gB = m.G1
	Fn1653(m, gB+11559, 165, gB+1412)
	a = m.M
	Fn1740(m, al, b+84, b+80, b+88)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+80))
	gC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gC {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = gC + 1
cR:
	mq = m.G12
	if l2 == mq {
		goto aJ
	}
	mr = m.G11
	if l2 == mr {
		goto aJ
	}
	ms = m.G5
	if l2 != ms {
		goto cS
	}
aJ:
	mt = m.G12
	ik = base.B2i32(l2 == mt)
	goto aE
cS:
	gD = 0
	gE = m.Env.PyObject_IsTrue(m, l2)
	a = m.M
	if gD <= gE {
		ik = gE
		goto aE
	}
	ds = gD
	dt = 167
	goto K
cM:
	mA = m.Env.PyObject_GetAttr(m, l0, gG)
	a = m.M
	am = mA
	goto cN
cP:
	an = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn1739(m, an, b+68, b+72, b+76)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	gP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gP {
		gQ = g
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = gP + 1
	mF = *(*int32)(unsafe.Add(a, uint32(b)+92))
	gQ = mF
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(b))) = gQ
	mG = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[216])))
	c0 = 0
	ac = m.Env.PyObject_VectorcallMethod(m, mH, b, int32(-2147483646), c0)
	a = m.M
	mI = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn1635(m, mI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c0
	if ac == c0 {
		goto cU
	}
	gR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gR {
		goto aK
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gS
	if gS != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aK:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aR
	mJ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn1635(m, mJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aR
	mK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn1635(m, mK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aR
	mL = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn1635(m, mL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aR
	mM = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[87])))
	R = Fn1644(m, mN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	if R != 0 {
		goto cV
	}
	ij = aR
cW:
	bt = 0
	C = l0
	r = bt
	s = ij
	T = 182
	t = bt
	D = f
	u = bt
	E = g
	F = o
	v = bt
	w = bt
	G = ac
	H = Q
	goto b
j:
	nR = *(*int32)(unsafe.Add(a, uint32(b)+68))
	nS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	nT = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn1741(m, an, nR, nS, nT)
	a = m.M
	aX = 0
	C = l0
	r = aX
	s = aX
	T = b4
	t = aX
	D = f
	u = aX
	E = g
	F = o
	v = aX
	w = aX
	G = ab
	H = Q
	goto b
cV:
	m1 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	m2 = m.G22
	if m1 == m2 {
		goto cX
	}
	hk = -2147483646
	hl = b + 4
	bl = R
cY:
	m3 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b))) = m3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	m4 = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = m5
	c = Fn1652(m, bl, hl, hk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	m6 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn1635(m, m6)
	a = m.M
	hm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < hn {
		goto aL
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = ho
	if ho != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aL:
	hp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hp
	if c == hp {
		ij = hm
		goto cW
	}
	hq = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hq {
		goto aM
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = hr
	if hr != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aM:
	hs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hs
	m7 = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[150])))
	m8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hu = *(*int32)(unsafe.Add(a, uint32(m8)+76))
	if hu == hs {
		goto cZ
	}
	m9 = m.T0[hu].(func(*base.Module, int32, int32, int32) int32)(m, c, ht, ac)
	a = m.M
	hv = m9
c0:
	hw = 0
	if hw <= hv {
		goto c1
	}
	bq = hw
	br = 184
	bs = 0
k:
	b3 = 0
	C = c
	r = b3
	s = bq
	T = br
	t = bs
	D = f
	u = b3
	E = g
	F = o
	v = b3
	w = b3
	G = ac
	H = Q
	goto b
cU:
	i = 0
	Fn1635(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i
	Fn1635(m, i)
	a = m.M
	Fn1635(m, i)
	a = m.M
	Fn1635(m, i)
	a = m.M
	Fn1635(m, i)
	a = m.M
	Fn1635(m, i)
	a = m.M
	Fn1635(m, i)
	a = m.M
	Fn1635(m, i)
	a = m.M
	Fn1635(m, i)
	a = m.M
	Fn1635(m, i)
	a = m.M
	Fn1635(m, i)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(an)+88))
	*(*int32)(unsafe.Add(a, uint32(an)+88)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bV
	if bV != 0 {
		goto c2
	}
	gT = 0
	bi = gT
	bW = gT
L:
	mO = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[121])))
	aU = Fn1644(m, mP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aU
	if aU != 0 {
		goto c3
	}
	b4 = 176
	goto j
c2:
	aS = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aS
	gU = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gU {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = gU + 1
c4:
	aT = *(*int32)(unsafe.Add(a, uint32(bV)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aT
	if aT == 0 {
		bi = aS
		bW = 0
		goto L
	}
	gV = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < gV {
		bi = aS
		bW = aT
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = gV + 1
	bi = aS
	bW = aT
	goto L
c3:
	mQ = Fn1677(m, bi, aU)
	a = m.M
	gW = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gW {
		goto aN
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = gX
	if gX != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aN:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bX
	mR = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn1678(m, an, bi, mR, bW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bX
	if mQ == 0 {
		b4 = 175
		goto j
	}
	c1 = m.G1
	Fn1653(m, c1+11559, 175, c1+1412)
	a = m.M
	Fn1740(m, an, b+84, b+92, b+88)
	a = m.M
	gY = 177
	mS = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[127])))
	ad = Fn1644(m, mS)
	a = m.M
	if ad == 0 {
		b4 = gY
		goto j
	}
	mT = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	mU = m.G22
	if mT == mU {
		goto c5
	}
	g3 = b + 4
	bj = ad
	c4 = 0
	g4 = -2147483647
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = c4
	bk = Fn1652(m, bj, g3, g4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bk
	Fn1635(m, c4)
	a = m.M
	g5 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < g5 {
		goto aO
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = g6
	if g6 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aO:
	if bk == 0 {
		b4 = gY
		goto j
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < g7 {
		goto aP
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = g8
	if g8 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	mV = m.G11
	g9 = *(*int32)(unsafe.Add(a, uint32(mV)))
	if 1073741823 < g9 {
		goto c7
	}
	mW = m.G11
	*(*int32)(unsafe.Add(a, uint32(mW))) = g9 + 1
c7:
	Fn1635(m, 0)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ha = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < ha {
		goto aQ
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = hb
	if hb != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	hc = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < hc {
		goto aR
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = hd
	if hd != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	he = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < he {
		goto aS
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = hf
	if hf != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	mX = *(*int32)(unsafe.Add(a, uint32(b)+68))
	mY = *(*int32)(unsafe.Add(a, uint32(b)+72))
	mZ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn1741(m, an, mX, mY, mZ)
	a = m.M
	m0 = m.G11
	av = l0
	aw = m0
	ax = f
	ay = g
	az = o
	aA = ab
	aB = Q
	goto g
c5:
	c2 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	gZ = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < gZ {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = gZ + 1
c8:
	g0 = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < g0 {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = g0 + 1
c9:
	g1 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < g1 {
		goto aT
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = g2
	if g2 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aT:
	g3 = b
	bj = c2
	c4 = c3
	g4 = 2
	goto c6
cX:
	c8 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c8
	bY = *(*int32)(unsafe.Add(a, uint32(R)+8))
	hg = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < hg {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = hg + 1
da:
	hh = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < hh {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = hh + 1
db:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bY
	hi = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hi {
		goto aU
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hj
	if hj != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aU:
	hk = 3
	hl = b
	bl = bY
	goto cY
cZ:
	na = m.Env.PyObject_SetAttr(m, c, ht, ac)
	a = m.M
	hv = na
	goto c0
c1:
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bZ
	nb = m.G1
	nc = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[105])))
	hx = Fn1644(m, nc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = hx
	c9 = 185
	if hx == bZ {
		ii = c9
		goto aV
	}
	nd = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[218])))
	ne = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hz = *(*int32)(unsafe.Add(a, uint32(ne)+72))
	if hz == 0 {
		goto dc
	}
	nf = m.T0[hz].(func(*base.Module, int32, int32) int32)(m, c, hy)
	a = m.M
	ao = nf
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ao
	if ao == 0 {
		goto aW
	}
	nh = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[200])))
	ni = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hB = *(*int32)(unsafe.Add(a, uint32(ni)+72))
	if hB == 0 {
		goto de
	}
	nj = m.T0[hB].(func(*base.Module, int32, int32) int32)(m, c, hA)
	a = m.M
	ap = nj
df:
	if ap == 0 {
		goto aW
	}
	nl = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[219])))
	nm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hD = *(*int32)(unsafe.Add(a, uint32(nm)+72))
	if hD == 0 {
		goto dg
	}
	nn = m.T0[hD].(func(*base.Module, int32, int32) int32)(m, l1, hC)
	a = m.M
	aV = nn
dh:
	if aV != 0 {
		goto di
	}
	bq = ap
	br = 186
	bs = bZ
	goto k
aV:
	bq = 0
	br = ii
	bs = bZ
	goto k
dc:
	ng = m.Env.PyObject_GetAttr(m, c, hy)
	a = m.M
	ao = ng
	goto dd
aW:
	ii = 186
	goto aV
de:
	nk = m.Env.PyObject_GetAttr(m, c, hA)
	a = m.M
	ap = nk
	goto df
dg:
	no = m.Env.PyObject_GetAttr(m, l1, hC)
	a = m.M
	aV = no
	goto dh
di:
	da = *(*int32)(unsafe.Add(a, uint32(b)+92))
	np = *(*int32)(unsafe.Add(a, uint32(da)+4))
	nq = m.G22
	if np == nq {
		goto dj
	}
	b0 = b | 4
	bm = 0
	b1 = -2147483641
M:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(b))) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Q
	nr = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ns
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao
	nt = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aq = Fn1652(m, nt, b0, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aq
	Fn1635(m, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	hI = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < hI {
		goto aX
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = hJ
	if hJ != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	hK = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hK {
		goto aY
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hL
	if hL != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aY:
	hM = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < hM {
		goto aZ
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = hN
	if hN != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aZ:
	de = *(*int32)(unsafe.Add(a, uint32(b)+92))
	hO = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < hO {
		goto a0
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = hP
	if hP != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
a0:
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = df
	if aq == df {
		bo = df
		bp = c9
		goto e
	}
	nu = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[158])))
	nv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hR = *(*int32)(unsafe.Add(a, uint32(nv)+76))
	if hR == 0 {
		goto dk
	}
	nw = m.T0[hR].(func(*base.Module, int32, int32, int32) int32)(m, c, hQ, aq)
	a = m.M
	hS = nw
dl:
	hT = 0
	if hS < hT {
		bo = hT
		bp = c9
		goto e
	}
	hU = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hU {
		goto a1
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hV
	if hV != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
a1:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b2
	dg = 188
	ny = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[90])))
	ae = Fn1644(m, nz)
	a = m.M
	if ae == b2 {
		bo = b2
		bp = dg
		goto e
	}
	nA = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	nB = m.G22
	if nA == nB {
		goto dm
	}
	bn = ae
	h0 = b + 4
	h1 = -2147483646
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac
	nC = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b))) = nC
	ar = Fn1652(m, bn, h0, h1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	nD = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn1635(m, nD)
	a = m.M
	h2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h2
	h3 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < h3 {
		goto a2
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = h4
	if h4 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
a2:
	if ar == 0 {
		bo = h2
		bp = dg
		goto e
	}
	nE = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[156])))
	nF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h6 = *(*int32)(unsafe.Add(a, uint32(nF)+76))
	if h6 == 0 {
		goto do
	}
	nG = m.T0[h6].(func(*base.Module, int32, int32, int32) int32)(m, c, h5, ar)
	a = m.M
	h7 = nG
dp:
	h8 = 0
	if h7 < h8 {
		bo = h8
		bp = dg
		goto e
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < h9 {
		goto a3
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ia
	if ia != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
a3:
	ib = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ib
	nI = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[148])))
	nJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	id = *(*int32)(unsafe.Add(a, uint32(nJ)+76))
	if id == ib {
		goto dq
	}
	nK = m.G12
	nL = m.T0[id].(func(*base.Module, int32, int32, int32) int32)(m, c, ic, nK)
	a = m.M
	ie = nL
dr:
	ig = 0
	if ig <= ie {
		goto ds
	}
	bq = ig
	br = 189
	bs = 0
	goto k
dj:
	aW = *(*int32)(unsafe.Add(a, uint32(da)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aW
	db = *(*int32)(unsafe.Add(a, uint32(da)+8))
	hE = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < hE {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = hE + 1
dt:
	hF = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < hF {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = hF + 1
du:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = db
	dd = 8
	hG = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < hG {
		b0 = b
		bm = aW
		b1 = dd
		goto M
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = hH
	if hH != 0 {
		b0 = b
		bm = aW
		b1 = dd
		goto M
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
	b0 = b
	bm = aW
	b1 = dd
	goto M
e:
	bq = bo
	br = bp
	bs = 0
	goto k
dk:
	nx = m.Env.PyObject_SetAttr(m, c, hQ, aq)
	a = m.M
	hS = nx
	goto dl
dm:
	dh = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	hW = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < hW {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = hW + 1
dv:
	hX = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < hX {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = hX + 1
dw:
	hY = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hY {
		goto a4
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hZ
	if hZ != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
a4:
	bn = di
	h0 = b
	h1 = 3
	goto dn
do:
	nH = m.Env.PyObject_SetAttr(m, c, h5, ar)
	a = m.M
	h7 = nH
	goto dp
dq:
	nM = m.G12
	nN = m.Env.PyObject_SetAttr(m, c, ic, nM)
	a = m.M
	ie = nN
	goto dr
ds:
	nO = m.G12
	ih = *(*int32)(unsafe.Add(a, uint32(nO)))
	if 1073741823 < ih {
		goto dx
	}
	nP = m.G12
	*(*int32)(unsafe.Add(a, uint32(nP))) = ih + 1
dx:
	Fn1635(m, 0)
	a = m.M
	nQ = m.G12
	av = c
	aw = nQ
	ax = f
	ay = g
	az = o
	aA = ac
	aB = Q
	goto g
cK:
	il = 0
	b6 = 169
	nX = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[127])))
	q = Fn1644(m, nY)
	a = m.M
	if q != 0 {
		goto dy
	}
	dr = 0
a5:
	cb = dr
	cc = b6
	cd = 0
	ce = il
	goto i
dy:
	nZ = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[221])))
	n0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	in = *(*int32)(unsafe.Add(a, uint32(n0)+72))
	if in == 0 {
		goto dz
	}
	n1 = m.T0[in].(func(*base.Module, int32, int32) int32)(m, h, im)
	a = m.M
	aY = n1
dA:
	if aY == 0 {
		dr = q
		goto a5
	}
	io = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < io {
		goto a6
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ip
	if ip != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
a6:
	n3 = m.G5
	if aY == n3 {
		goto dB
	}
	n4 = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[221])))
	n5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ir = *(*int32)(unsafe.Add(a, uint32(n5)+72))
	if ir == 0 {
		goto dC
	}
	n6 = m.T0[ir].(func(*base.Module, int32, int32) int32)(m, h, iq)
	a = m.M
	k = n6
dD:
	if k == 0 {
		dr = q
		goto a5
	}
	dj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	n8 = m.G25
	if dj != n8 {
		goto dE
	}
	is = *(*int32)(unsafe.Add(a, uint32(k)))
	if is <= 1073741823 {
		goto dF
	}
	A = k
N:
	ol = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iv
	*(*int32)(unsafe.Add(a, uint32(b))) = iv
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	om = *(*int32)(unsafe.Add(a, uint32(A)+8))
	iw = 2
	ix = *(*int32)(unsafe.Add(a, uint32(A)+16))
	b9 = Fn1742(m, b, om+iw, ix<<25>>31+int32(uint32(ix)>>(uint(iw)%32))&7)
	a = m.M
	if b9 != 0 {
		goto dG
	}
	cb = q
	cc = b6
	cd = 0
	ce = A
	goto i
dz:
	n2 = m.Env.PyObject_GetAttr(m, h, im)
	a = m.M
	aY = n2
	goto dA
f:
	on = *(*int32)(unsafe.Add(a, uint32(q)+4))
	oo = m.G22
	if on == oo {
		goto dH
	}
	bu = q
	dn = 0
	iH = b + 36
	iI = -2147483646
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dn
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = af
	op = Fn1652(m, bu, iH, iI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = op
	Fn1635(m, dn)
	a = m.M
	iJ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < iJ {
		goto a7
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = iK
	if iK != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
a7:
	iL = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < iL {
		goto a8
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = iM
	if iM != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
a8:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ca != 0 {
		goto dJ
	}
	ds = 0
	dt = b6
	goto K
dB:
	iA = m.G5
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	if 1073741823 < iB {
		af = iA
		goto f
	}
	iC = m.G5
	*(*int32)(unsafe.Add(a, uint32(iC))) = iB + 1
	af = iC
	goto f
dC:
	n7 = m.Env.PyObject_GetAttr(m, h, iq)
	a = m.M
	k = n7
	goto dD
a9:
	if 1073741823 < dk {
		A = b8
		goto N
	}
	iu = dk + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = iu
	if iu != 0 {
		A = b8
		goto N
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	A = b8
	goto N
dE:
	n9 = m.G24
	if dj != n9 {
		goto dK
	}
	oa = m.G24
	ob = *(*int32)(unsafe.Add(a, uint32(oa)+44))
	oc = m.T0[ob].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	b7 = oc
ba:
	if b7 == 0 {
		cb = q
		cc = b6
		cd = k
		ce = il
		goto i
	}
	ok = *(*int32)(unsafe.Add(a, uint32(k)))
	b8 = b7
	dk = ok
	goto a9
dF:
	it = is + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = it
	b8 = k
	dk = it
	goto a9
dK:
	od = m.G23
	if dj == od {
		oe = m.G23
		of = *(*int32)(unsafe.Add(a, uint32(oe)+44))
		og = m.T0[of].(func(*base.Module, int32) int32)(m, k)
		a = m.M
		b7 = og
		goto ba
	}
	oh = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[52])))
	oj = m.Env.PyObject_Format(m, k, oi)
	a = m.M
	b7 = oj
	goto ba
dG:
	iy = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < iy {
		af = b9
		goto f
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = iz
	if iz != 0 {
		af = b9
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	af = b9
	goto f
dH:
	dl = *(*int32)(unsafe.Add(a, uint32(q)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(q)+12))
	iD = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < iD {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = iD + 1
dL:
	iE = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < iE {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = iE + 1
dM:
	iF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < iF {
		goto bb
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = iG
	if iG != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bb:
	bu = dl
	dn = dm
	iH = b + 32
	iI = 3
	goto dI
dJ:
	iN = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < iN {
		goto bc
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = iO
	if iO != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	oq = m.G11
	iP = *(*int32)(unsafe.Add(a, uint32(oq)))
	if 1073741823 < iP {
		goto dN
	}
	or = m.G11
	*(*int32)(unsafe.Add(a, uint32(or))) = iP + 1
dN:
	do = *(*int32)(unsafe.Add(a, uint32(b)+88))
	iQ = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < iQ {
		goto bd
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = iR
	if iR != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	dp = *(*int32)(unsafe.Add(a, uint32(b)+84))
	iS = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < iS {
		goto be
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = iT
	if iT != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
be:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	dq = *(*int32)(unsafe.Add(a, uint32(b)+80))
	iU = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < iU {
		goto bf
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = iV
	if iV != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
bf:
	iW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = iW
	iX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < iX {
		goto bg
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = iY
	if iY != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bg:
	iZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = iZ
	os = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ot = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ou = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn1741(m, al, os, ot, ou)
	a = m.M
	ov = m.G11
	av = l0
	aw = ov
	ax = f
	ay = g
	az = o
	aA = iW
	aB = iZ
	goto g
}
func Fn2843(m *base.Module, l0 int32, l1 int32) int32 {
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
	kF = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[223])))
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
	Fn2460(m, kA+61930, f, kA+2690)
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
	kG = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[224])))
	cz = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[225])))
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
	dU = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[226])))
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
	kI = m.G17
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	kK = m.Env.PyErr_GivenExceptionMatches(m, dS, kJ)
	a = m.M
	if kK == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bO:
	dT = Fn2463(m, cz)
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
	kQ = m.G22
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
	j = Fn2447(m, bh, d2, d3)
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
	kR = m.G12
	if j == kR {
		goto H
	}
	kS = m.G11
	if j == kS {
		goto H
	}
	kT = m.G5
	if j != kT {
		goto bR
	}
H:
	kU = m.G12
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
	kW = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[224])))
	cE = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[227])))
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
	ek = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[228])))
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
	pg = m.G22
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
	j7 = Fn2447(m, bI, j5, j6)
	a = m.M
	Fn2410(m, dK)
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
	jN = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[229])))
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
	kY = m.G17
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
	ej = Fn2463(m, cE)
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
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[230])))
	t = Fn2441(m, n2)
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
	k6 = m.G22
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
	w = Fn2447(m, bj, es, et)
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
	k7 = m.G12
	if w == k7 {
		goto Z
	}
	k8 = m.G11
	if w == k8 {
		goto Z
	}
	k9 = m.G5
	if w != k9 {
		goto cj
	}
Z:
	la = m.G12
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
	lc = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[231])))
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
	ld = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[224])))
	cH = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[227])))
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
	eL = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[232])))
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
	lf = m.G17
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
	eK = Fn2463(m, cH)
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
	ln = m.G22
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
	x = Fn2447(m, bl, eT, eU)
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
	lo = m.G12
	if x == lo {
		goto ah
	}
	lp = m.G11
	if x == lp {
		goto ah
	}
	lq = m.G5
	if x != lq {
		goto cx
	}
ah:
	lr = m.G12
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
	e4 = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[233])))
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
	lG = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[224])))
	cK = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[227])))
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
	fl = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[234])))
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
		lB = Fn2464(m, lA, T)
		a = m.M
		aA = lB
		goto al
	}
cJ:
	lC = m.G8
	lD = Fn2465(m, lC, T)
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
	lF = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[235])))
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
	lI = m.G17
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
	fk = Fn2463(m, cK)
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
	lQ = m.G22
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
	y = Fn2447(m, bn, ft, fu)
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
	lR = m.G12
	if y == lR {
		goto at
	}
	lS = m.G11
	if y == lS {
		goto at
	}
	lT = m.G5
	if y != lT {
		goto cQ
	}
at:
	lU = m.G12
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
	fD = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[229])))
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
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[230])))
	z = Fn2441(m, l6)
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
	lZ = m.G12
	if s == lZ {
		goto av
	}
	l2 = m.G11
	if s == l2 {
		goto av
	}
	l3 = m.G5
	if s != l3 {
		goto cX
	}
av:
	l4 = m.G12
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
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[236])))
	ac = Fn2441(m, l8)
	a = m.M
	if ac == 0 {
		aK = z
		aL = c
		aM = fG
		goto f
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	ma = m.G22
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
	bp = Fn2447(m, bo, fL, fM)
	a = m.M
	Fn2410(m, cP)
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
	mc = m.G22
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
	A = Fn2447(m, bq, fT, fU)
	a = m.M
	Fn2410(m, cS)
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
	md = m.G12
	if A == md {
		goto aB
	}
	me = m.G11
	if A == me {
		goto aB
	}
	mf = m.G5
	if A != mf {
		goto c7
	}
aB:
	mg = m.G12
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
	mi = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[237])))
	f4 = m.Env.PyObject_VectorcallMethod(m, mi, b+16, int32(-2147483646), int32(0))
	a = m.M
	Fn2410(m, l0)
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
	mk = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[227])))
	ad = Fn2441(m, mk)
	a = m.M
	if ad == 0 {
		d = b
		e = c
		f = 1882
		goto a
	}
	ml = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[238])))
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
	mq = m.G22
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
	B = Fn2447(m, br, gd, ge)
	a = m.M
	Fn2410(m, cV)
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
	mr = m.G12
	if B == mr {
		goto aG
	}
	ms = m.G11
	if B == ms {
		goto aG
	}
	mt = m.G5
	if B != mt {
		goto dj
	}
aG:
	mu = m.G12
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
	mw = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[239])))
	gm = m.Env.PyObject_VectorcallMethod(m, mw, b+16, int32(-2147483646), int32(0))
	a = m.M
	Fn2410(m, l0)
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
	my = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[225])))
	ae = Fn2441(m, my)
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
	gq = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[240])))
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
	mE = m.G22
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
	C = Fn2447(m, bs, gz, gy)
	a = m.M
	Fn2410(m, cY)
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
	mF = m.G12
	if C == mF {
		goto aN
	}
	mG = m.G11
	if C == mG {
		goto aN
	}
	mH = m.G5
	if C != mH {
		goto dw
	}
aN:
	mI = m.G12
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
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[241])))
	h = Fn2441(m, mK)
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
	nz = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[242])))
	nA = m.G5
	ai = Fn2441(m, nz)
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
	nm = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[243])))
	ah = Fn2441(m, nm)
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
	mM = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[244])))
	mN = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	mO = m.G25
	if mN == mO {
		k = b0
		goto dG
	}
	gH = Fn2783(m, b0, mM)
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
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[245])))
	af = Fn2441(m, mQ)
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
	gI = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[246])))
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
	mW = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[236])))
	a6 = Fn2441(m, mW)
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
	a7 = Fn2447(m, a6, b+20, -2147483647)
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
	l = Fn2447(m, Y, b+20, -2147483647)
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
	mX = m.G25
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
	na = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = na
	nb = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = nb
	nc = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[249])))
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
	ag = Fn2671(m, b+16, 5, nd+ne+110, gZ<<(uint(g0)%32)>>(uint(g1)%32)+int32(uint32(gZ)>>(uint(g2)%32))&g3|(gY<<(uint(g0)%32)>>(uint(g1)%32)+int32(uint32(gY)>>(uint(g2)%32))&g3))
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
	m2 = m.G23
	if c1 == m2 {
		m3 = m.G23
		m4 = *(*int32)(unsafe.Add(a, uint32(m3)+44))
		m5 = m.T0[m4].(func(*base.Module, int32) int32)(m, l)
		a = m.M
		b1 = m5
		goto aW
	}
	m6 = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[244])))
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
	ng = m.G22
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
	hc = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[250])))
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
	Fn2410(m, hf)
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
	hd = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[250])))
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
	Fn2495(m, bv, c6, c6, c6)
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
	hr = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[251])))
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
	ns = m.G22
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
	E = Fn2447(m, bw, hA, hz)
	a = m.M
	Fn2410(m, c9)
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
	nt = m.G12
	if E == nt {
		goto a6
	}
	nu = m.G11
	if E == nu {
		goto a6
	}
	nv = m.G5
	if E != nv {
		goto d3
	}
a6:
	nw = m.G12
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
	nU = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[242])))
	aj = Fn2441(m, nU)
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
	nM = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[244])))
	nN = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	nO = m.G25
	if nN == nO {
		a8 = b4
		goto d5
	}
	hY = Fn2783(m, b4, nM)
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
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[252])))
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
	hH = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[253])))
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
	nH = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[254])))
	nI = m.G5
	bx = Fn2441(m, nH)
	a = m.M
	if bx == 0 {
		bc = b
		bd = nI
		be = 1894
		bf = F
		goto p
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	nK = m.G22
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
	hR = Fn2447(m, by, hP, hQ)
	a = m.M
	Fn2410(m, dc)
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
	nR = m.G13
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	bA = Fn2447(m, nS, b+20, -2147483647)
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
	Fn2495(m, bA, dd, dd, dd)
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
	h7 = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[253])))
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
	n0 = m.G22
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
	ii = Fn2447(m, bB, ih, ig)
	a = m.M
	Fn2410(m, dg)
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
	iO = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[255])))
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
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[236])))
	ab = Fn2441(m, n4)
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
	ir = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[229])))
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
	oa = m.G22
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
	bD = Fn2447(m, bC, ix, iy)
	a = m.M
	Fn2410(m, dk)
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
	oc = m.G22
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
	G = Fn2447(m, bE, iH, iI)
	a = m.M
	Fn2410(m, dn)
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
	od = m.G12
	if G == od {
		goto bm
	}
	oe = m.G11
	if G == oe {
		goto bm
	}
	of = m.G5
	if G != of {
		goto eA
	}
bm:
	og = m.G12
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
	ol = m.G12
	if u == ol {
		goto bn
	}
	om = m.G11
	if u == om {
		goto bn
	}
	on = m.G5
	if u != on {
		goto eB
	}
bn:
	oo = m.G12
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
	oq = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[242])))
	ao = Fn2441(m, oq)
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
	Fn2410(m, aG)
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
	oY = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[231])))
	jI = m.Env.PyObject_VectorcallMethod(m, oY, b+16, int32(-2147483647), jH)
	a = m.M
	Fn2410(m, l0)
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
	iU = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[256])))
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
	iY = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[255])))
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
	oz = m.G37
	if i0 == oz {
		goto eL
	}
	oA = m.G32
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
	oE = m.G37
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
	Fn2410(m, aD)
	a = m.M
	oJ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	oK = m.G22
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
	jm = Fn2447(m, bH, jl, jk)
	a = m.M
	Fn2410(m, dv)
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
	oG = m.G27
	oH = *(*int32)(unsafe.Add(a, uint32(oG)))
	oI = Fn2484(m, jc, oH)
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
		oQ = Fn2464(m, oP, ap)
		a = m.M
		aE = oQ
		goto bu
	}
e1:
	oR = m.G8
	oS = Fn2465(m, oR, ap)
	a = m.M
	aE = oS
	goto bu
eT:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aE
	oT = m.G1
	oU = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[235])))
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
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[242])))
	aq = Fn2441(m, o6)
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
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ba
	jP = m.Env.PyObject_VectorcallMethod(m, o4, b+16, int32(-2147483646), int32(0))
	a = m.M
	Fn2410(m, l0)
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
	jS = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[253])))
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
	jW = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[229])))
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
