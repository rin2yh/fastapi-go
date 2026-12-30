//go:build !arm64 && !amd64

package p35

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p34"
	"unsafe"
)

func Fn2164(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j0, b, dq, j1, bT, dr, cu, ds, cv, dt, j2, j3, cw, du, cx, dv int32
	var bU, j4, j5, j6, j7, j8, dw, cy, cz, dx, j9, dy, dz, cA, a8, a9 int32
	var ka, kb, kc, kd, dA, dB, bV, cB, at, dC, ke, dD, dE, bg, kf, kg int32
	var dF, dG, dH, dI, dJ, D, dK, E, cC, cD, dL, dM, F, kh, ki, kj int32
	var kk, dN, dO, bW, dP, dQ, au, dR, kl, km, dS, dT, bX, kn, dU, R int32
	var g, cE, dV, dW, cF, av, A, S, d, e, n, j, k, i, h, f int32
	var aw, ko, kp, dX, kq, cG, dY, cH, dZ, cI, d0, cJ, d1, d2, kr, ks int32
	var kt, d3, d4, bY, d5, d6, c, bh, d7, d8, d9, ku, cK, kv, bi, ea int32
	var eb, kw, kx, ky, ec, ay, kz, kA, cL, cM, ed, ee, ef, eg, ba, bj int32
	var eh, ei, ej, p, ek, el, em, en, cN, eo, ep, eq, er, es, kB, kC int32
	var et, kD, cO, kE, bk, eu, ev, kF, kG, kH, ew, az, kI, kJ, cP, cQ int32
	var ex, ey, ez, eA, bb, bl, eB, eC, kK, eD, s, eE, eF, eG, eH, bZ int32
	var b0, eI, kL, kM, eJ, eK, b1, eL, kN, eM, cR, eN, eO, bm, kO, kP int32
	var kQ, kR, cS, eP, eQ, kS, kT, kU, b2, eR, cT, eS, cU, eT, eU, bn int32
	var bo, eV, eW, G, b3, eX, eY, kV, cV, aL, bp, kW, kX, eZ, e0, e1 int32
	var e2, e3, aE, aF, e4, e5, e6, e7, kY, cW, kZ, bq, e8, e9, k0, k1 int32
	var k2, k3, k4, fa, aA, k5, k6, cX, cY, fb, fc, fd, fe, bc, br, ff int32
	var fg, fh, l, fi, fj, fk, fl, cZ, k7, fm, fn, fo, b4, fp, k8, fq int32
	var fr, aM, k9, la, fs, ft, fu, fv, aG, fw, fx, lb, bs, lc, ld, le int32
	var lf, lg, aH, fy, fz, b5, lh, bd, fA, bt, c0, fB, fC, li, fD, lj int32
	var lk, fE, fF, fG, ll, fH, t, fI, fJ, fK, fL, fM, lm, ln, fN, fO int32
	var b6, fP, lo, fQ, c1, fR, fS, bu, lp, lq, lr, ls, lt, c2, fT, lu int32
	var fU, fV, lv, lw, lx, ly, b7, fW, c3, fX, fY, c4, fZ, bv, bw, f0 int32
	var f1, b8, lz, H, f2, f3, lA, c5, aI, bx, f4, lB, lC, lD, f5, f6 int32
	var f7, f8, f9, o, v, ga, gb, gc, gd, ge, lE, c6, lF, by, gf, gg int32
	var lG, lH, lI, lJ, lK, gh, aB, lL, lM, c7, c8, gi, gj, gk, gl, be int32
	var aN, gm, gn, lN, lO, aO, gp, T, gq, gr, gs, gt, gu, gv, gw, gx int32
	var gy, gz, lP, gA, gB, lQ, gC, lR, gD, lS, lT, r, c9, lU, gE, gF int32
	var lV, lW, lX, lY, b9, lZ, aJ, l4, gG, l5, gH, l6, l7, aP, l8, gI int32
	var gJ, gK, l9, gL, gM, ma, mb, da, mc, md, me, mf, gN, mg, gO, mh int32
	var mi, aC, db, mj, mk, gP, ml, gQ, mm, mn, ca, mo, gR, gS, mp, I int32
	var gT, gU, gV, gW, mq, dc, mr, bz, gX, gY, ms, mt, mu, mv, mw, gZ int32
	var aD, mx, my, dd, de, g0, g1, g2, g3, aQ, g4, bf, g5, mz, aR, g6 int32
	var u, g7, g8, g9, ha, hb, hc, hd, he, hf, mA, hg, mB, mC, hh, hi int32
	var cb, hj, mD, hk, df, hl, hm, bA, mE, mF, mG, mH, mI, dg, hn, mJ int32
	var ho, hp, mK, mL, mM, mN, cc, hq, dh, hr, di, hs, ht, bB, bC, hu int32
	var hv, dj, mO, J, hw, hx, mP, dk, aS, bD, hy, mQ, mR, mS, hz, hA int32
	var hB, hC, hD, aT, aU, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO int32
	var hP, mT, mU, mV, mW, mX, mY, q, K, L, N, O, P, Q, B, mZ int32
	var m0, m1, m2, hQ, hR, hS, m3, m4, hT, m5, hU, m6, m7, aV, hV, hW int32
	var hX, m8, hY, hZ, h0, h1, h2, m9, na, h3, h4, nb, nc, nd, ne, h5 int32
	var cd, ce, cf, h6, h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij int32
	var ik, il, im, dl, dm, dn, do, in, io, ip, iq, ir, is, it, iu, iv int32
	var iw, ix, dp, nf, ng, iy, iz, nh, ni, nj, nk, cg, ch, ci, iA, iB int32
	var iC, iD, iE, iF, iG, iH, nl, iI, iJ, nm, nn, no, iK, iL, iM, iN int32
	var iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0, i1, i2, cj int32
	var ck, cl, cm, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int32
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, i3, w int32
	var ai, x, aj, C, ak, al, am, an, ao, ap, aq, ar, as, y, z, i4 int32
	var i5, i6, i7, i8, i9, ja, jb, jc, jd, je, jf, jg, jh, ji, jj, jk int32
	var jl, jm, jn, jo, jp, cn, jq, ax, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var a4, a5, a6, jr, js, jt, ju, jv, jw, jx, jy, jz, jA, jB, jC, jD int32
	var jE, jF, jG, jH, jI, jJ, jK, jL, jM, jN, jO, aK, a7, jP, jQ, co int32
	var jR, jS, cp, jT, jU, bR, cq, np, nq, nr, cr, jV, jW, cs, jX, jY int32
	var jZ, bS int32
	var ns, ct int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = j6, kf, kR, kU, k9, ls, lx, mH, mM, mX, nd, nj, no, nr
	j0 = m.G0
	b = j0 - 256
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 0
	dq = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = j1
	ns = *(*int64)(unsafe.Add(a, uint32(dq)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ns
	if l3 == 0 {
		goto ac
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bT < 0 {
		goto e
	}
	if bT == 0 {
		goto ac
	}
	dr = l1 + l2<<2
	switch l2 {
	case 0:
		goto bq
	case 1:
		goto ad
	case 2:
		goto br
	default:
	}
bs:
	*(*int32)(unsafe.Add(a, uint32(b+176))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 2
	bU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bU + 19979
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bU + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bU + 24961
	j4 = m.G10
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	j6 = m.Env.PyErr_Format(m, j5, bU+94797, b+160)
	a = m.M
f:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if cs == 0 {
		goto s
	}
	jX = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < jX {
		goto s
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = jY
	if jY != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
s:
	jZ = m.G1
	Fn1806(m, jZ+19952, 1075, jZ+2056)
	a = m.M
	bS = 0
g:
	m.G0 = b + 256
	return bS
e:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if cr == 0 {
		goto f
	}
	jV = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < jV {
		goto f
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = jW
	if jW != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+208))) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 2
	cq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cq + 19979
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cq + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cq + 24961
	np = m.G10
	nq = *(*int32)(unsafe.Add(a, uint32(np)))
	nr = m.Env.PyErr_Format(m, nq, cq+94797, b+192)
	a = m.M
	goto e
bt:
	bR = a8 + 2
	goto c
bu:
	bR = a8 + 3
	goto c
h:
	dB = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[2])))
	cB = *(*int32)(unsafe.Add(a, uint32(b)+220))
	at = *(*int32)(unsafe.Add(a, uint32(b)+216))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[3])))
	if dC < 1 {
		goto ae
	}
	ke = *(*int32)(unsafe.Add(a, uint32(bV)+16))
	if ke != 12 {
		goto ae
	}
	dD = m.G1
	dE = dC + -1
	*(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[3]))) = dE
	bg = *(*int32)(unsafe.Add(a, uint32(dD+826084+dE<<2)+3860))
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(bg))) = 0
	kf = m.Env.PyObject_Init(m, bg, bV)
	a = m.M
	m.Env.PyObject_GC_Track(m, bg)
	a = m.M
	D = bg
bv:
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = cB
	dK = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < dK {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = dK + 1
bw:
	E = m.Env.PyDict_New(m)
	a = m.M
	if E != 0 {
		goto bx
	}
	cC = 1079
	cD = D
af:
	dL = m.G1
	Fn1806(m, dL+19952, cC, dL+2056)
	a = m.M
	aK = 0
	a7 = cD
i:
	jP = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < jP {
		goto ag
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = jQ
	if jQ != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
ag:
	co = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if co == 0 {
		goto t
	}
	jR = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < jR {
		goto t
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = jS
	if jS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
t:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if cp == 0 {
		bS = aK
		goto g
	}
	jT = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < jT {
		bS = aK
		goto g
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = jU
	if jU != 0 {
		bS = aK
		goto g
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
	bS = aK
	goto g
ah:
	dw = (2 - l2) & 3
	if dw == 0 {
		cA = l2
		goto by
	}
	cy = l2
	cz = b + 216 + l2<<2
	dx = dw
bz:
	j9 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if j9 == 0 {
		bR = cy
		goto c
	}
	dy = cy + 1
	dz = dx + -1
	if dz != 0 {
		cy = dy
		cz = cz + 4
		dx = dz
		goto bz
	}
	cA = dy
by:
	if uint32(l2+1) < 3 {
		goto h
	}
	a8 = cA
	a9 = b + 216 + cA<<2
bA:
	ka = *(*int32)(unsafe.Add(a, uint32(a9)))
	if ka == 0 {
		bR = a8
		goto c
	}
	kb = *(*int32)(unsafe.Add(a, uint32(a9+4)))
	if kb != 0 {
		goto bB
	}
	bR = a8 + 1
	goto c
bq:
	j7 = m.G1
	j8 = Fn2072(m, l3, dr, b+224, b+216, l2, bT, j7+19979)
	a = m.M
	if j8 < 0 {
		goto e
	}
	goto ah
ac:
	if l2 != 2 {
		goto bs
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l1)))
	du = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < du {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = du + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < dv {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = dv + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cx
	goto h
ad:
	cv = *(*int32)(unsafe.Add(a, uint32(l1)))
	dt = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < dt {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = dt + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cv
	j2 = m.G1
	j3 = Fn2072(m, l3, dr, b+224, b+216, l2, bT, j2+19979)
	a = m.M
	if j3 < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto ah
br:
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < ds {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = ds + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cu
	goto ad
bB:
	kc = *(*int32)(unsafe.Add(a, uint32(a9+8)))
	if kc == 0 {
		goto bt
	}
	kd = *(*int32)(unsafe.Add(a, uint32(a9+12)))
	if kd == 0 {
		goto bu
	}
	dA = a8 + 4
	if dA != 2 {
		a8 = dA
		a9 = a9 + 16
		goto bA
	}
	goto h
bx:
	dM = 0
	F = m.Env.PyList_New(m, dM)
	a = m.M
	if F != 0 {
		goto bG
	}
	cn = 1080
u:
	jq = m.G1
	Fn1806(m, jq+19952, cn, jq+2056)
	a = m.M
	ax = 0
	aW = ax
	aX = ax
	aY = dM
	aZ = ax
	a0 = ax
	a1 = ax
	a2 = ax
	a3 = ax
	a4 = ax
	a5 = ax
	a6 = ax
v:
	jr = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < jr {
		goto ai
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = js
	if js != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ai:
	if F == 0 {
		goto w
	}
	jt = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < jt {
		goto w
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ju
	if ju != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
w:
	if aY == 0 {
		goto x
	}
	jv = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < jv {
		goto x
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = jw
	if jw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
x:
	if aZ == 0 {
		goto y
	}
	jx = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < jx {
		goto y
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = jy
	if jy != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
y:
	if a0 == 0 {
		goto z
	}
	jz = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < jz {
		goto z
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = jA
	if jA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
z:
	if a1 == 0 {
		goto A
	}
	jB = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < jB {
		goto A
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = jC
	if jC != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
A:
	if a2 == 0 {
		goto B
	}
	jD = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < jD {
		goto B
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = jE
	if jE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
B:
	if a3 == 0 {
		goto C
	}
	jF = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < jF {
		goto C
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = jG
	if jG != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
C:
	if a4 == 0 {
		goto D
	}
	jH = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < jH {
		goto D
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = jI
	if jI != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
D:
	if a5 == 0 {
		goto E
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < jJ {
		goto E
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = jK
	if jK != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
E:
	if a6 == 0 {
		goto F
	}
	jL = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < jL {
		goto F
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = jM
	if jM != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
F:
	if aX == 0 {
		aK = aW
		a7 = D
		goto i
	}
	jN = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < jN {
		aK = aW
		a7 = D
		goto i
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = jO
	if jO != 0 {
		aK = aW
		a7 = D
		goto i
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	aK = aW
	a7 = D
	goto i
ae:
	kg = *(*int32)(unsafe.Add(a, uint32(bV)+152))
	dF = m.T0[kg].(func(*base.Module, int32, int32) int32)(m, bV, 0)
	a = m.M
	if dF != 0 {
		D = dF
		goto bv
	}
	dG = 1075
	dH = m.G5
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < dI {
		cC = dG
		cD = dH
		goto af
	}
	dJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dI + 1
	cC = dG
	cD = dJ
	goto af
bG:
	kh = m.G12
	if at == kh {
		goto aj
	}
	ki = m.G11
	if at == ki {
		goto aj
	}
	kj = m.G5
	if at != kj {
		goto bH
	}
aj:
	kk = m.G12
	dO = base.B2i32(at == kk)
bI:
	if dO != 0 {
		goto bJ
	}
	bW = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bW != 0 {
		goto bK
	}
	cn = 1082
	goto u
bH:
	dN = m.Env.PyObject_IsTrue(m, at)
	a = m.M
	if 0 <= dN {
		dO = dN
		goto bI
	}
	cn = 1081
	goto u
bJ:
	dR = *(*int32)(unsafe.Add(a, uint32(at)+4))
	kl = m.G30
	if dR == kl {
		goto bL
	}
	km = m.G31
	if dR != km {
		goto bM
	}
bL:
	dS = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dS {
		dT = 0
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = dS + 1
	dT = 0
bN:
	g = at
	cE = dT
	dV = 0
bO:
	dW = b + 228
	cF = b + 224 | 4
	av = 0
	A = av
	S = av
	d = av
	e = av
	n = av
	j = av
	k = av
	i = av
	h = av
	f = av
	aw = dV
j:
	if cE != 0 {
		goto bP
	}
	ko = *(*int32)(unsafe.Add(a, uint32(g)+4))
	kp = m.G30
	dX = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ko != kp {
		goto bQ
	}
	if dX <= aw {
		goto k
	}
	kq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(kq+aw<<2)))
	dY = *(*int32)(unsafe.Add(a, uint32(cG)))
	if dY < 1073741824 {
		cI = cG
		d0 = dY
		goto ak
	}
	cJ = cG
al:
	c = cJ
	bh = aw + 1
bR:
	if S == 0 {
		goto G
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < d7 {
		goto G
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = d8
	if d8 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
G:
	d9 = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[4])))
	cK = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[5])))
	kv = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	bi = m.Env.X_PyDict_GetItem_KnownHash(m, ku, cK, kv)
	a = m.M
	if bi == 0 {
		goto bS
	}
	ea = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ea {
		ay = bi
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = ea + 1
	ay = bi
am:
	kz = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	kA = m.G21
	if kz == kA {
		goto bT
	}
	ba = 0
	bj = ay
	eh = -2147483647
	ei = dW
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ba
	ej = 0
	p = Fn1802(m, bj, ei, eh, ej)
	a = m.M
	if ba == ej {
		goto H
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ek {
		goto H
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = el
	if el != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
H:
	em = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < em {
		goto an
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = en
	if en != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
an:
	cN = 0
	if p != 0 {
		goto bV
	}
	cj = c
	ck = A
	cl = 1084
	cm = cN
I:
	bE = cj
	bF = ck
	bG = g
	bH = d
	bI = e
	bJ = j
	bK = k
	bL = i
	bM = h
	bN = f
	bO = cl
	bP = n
	bQ = cm
l:
	U = bE
	V = 0
	W = bF
	X = bG
	Y = bH
	Z = bI
	aa = bJ
	ab = bK
	ac = bL
	ad = bM
	ae = bN
	af = bO
	ag = bP
	ah = bQ
a:
	i3 = 0
	w = i3
	ai = U
	x = V
	aj = W
	C = X
	ak = Y
	al = Z
	am = aa
	an = ab
	ao = ac
	ap = ad
	aq = ae
	ar = af
	as = ag
	y = ah
	z = i3
b:
	i4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < i4 {
		goto ao
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = i5
	if i5 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ao:
	if y == 0 {
		goto J
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < i6 {
		goto J
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = i7
	if i7 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
J:
	if x == 0 {
		goto K
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < i8 {
		goto K
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = i9
	if i9 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
K:
	if w == 0 {
		goto L
	}
	ja = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ja {
		goto L
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = jb
	if jb != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
L:
	if z == 0 {
		goto M
	}
	jc = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < jc {
		goto M
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = jd
	if jd != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
M:
	je = aj
	jf = ai
	jg = ak
	jh = al
	ji = as
	jj = am
	jk = an
	jl = ao
	jm = ap
	jn = aq
	jo = ar
bW:
	jp = m.G1
	Fn1806(m, jp+19952, jo, jp+2056)
	a = m.M
	aW = 0
	aX = je
	aY = jf
	aZ = jg
	a0 = jh
	a1 = ji
	a2 = jj
	a3 = jk
	a4 = jl
	a5 = jm
	a6 = jn
	goto v
bK:
	dP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dP {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = dP + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(bW)+16)) = E
	dQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dQ {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = dQ + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(bW)+20)) = F
	au = 0
	aW = bW
	aX = au
	aY = au
	aZ = au
	a0 = au
	a1 = au
	a2 = au
	a3 = au
	a4 = au
	a5 = au
	a6 = au
	goto v
bM:
	bX = m.Env.PyObject_GetIter(m, at)
	a = m.M
	if bX == 0 {
		cn = 1083
		goto u
	}
	kn = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(kn)+112))
	if dU != 0 {
		g = bX
		cE = dU
		dV = -1
		goto bO
	}
	R = 0
	bE = R
	bF = R
	bG = bX
	bH = R
	bI = R
	bJ = R
	bK = R
	bL = R
	bM = R
	bN = R
	bO = 1083
	bP = R
	bQ = R
	goto l
ap:
	cj = c
	ck = A
	cl = 1084
	cm = 0
	goto I
aq:
	bE = c
	bF = p
	bG = g
	bH = iU
	bI = iV
	bJ = iX
	bK = iY
	bL = iZ
	bM = i0
	bN = i1
	bO = i2
	bP = iW
	bQ = cN
	goto l
ar:
	iU = d
	iV = e
	iW = n
	iX = j
	iY = k
	iZ = i
	i0 = h
	i1 = f
	i2 = 1085
	goto aq
as:
	U = c
	V = iK
	W = p
	X = g
	Y = iL
	Z = iM
	aa = iO
	ab = iP
	ac = iQ
	ad = iR
	ae = iS
	af = iT
	ag = iN
	ah = 0
	goto a
at:
	iG = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < iG {
		goto au
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = iH
	if iH != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
au:
	nl = Fn2077(m)
	a = m.M
	if nl != 0 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = iF
	iI = m.G1
	if aL != 0 {
		goto b0
	}
	iJ = 24961
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = iI + iJ
	nm = m.G24
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	no = m.Env.PyErr_Format(m, nn, iI+48057, b+144)
	a = m.M
bZ:
	U = c
	V = aL
	W = p
	X = g
	Y = d
	Z = e
	aa = j
	ab = k
	ac = i
	ad = h
	ae = f
	af = bZ
	ag = n
	ah = 0
	goto a
av:
	cj = c
	ck = iE
	cl = 1087
	cm = cN
	goto I
aw:
	U = c
	V = cZ
	W = iD
	X = g
	Y = d
	Z = e
	aa = j
	ab = k
	ac = i
	ad = h
	ae = f
	af = c0
	ag = l
	ah = 0
	goto a
ax:
	w = b5
	ai = c
	x = bd
	aj = iB
	C = g
	ak = d
	al = e
	am = j
	an = k
	ao = i
	ap = h
	aq = f
	ar = iC
	as = l
	y = aH
	z = 0
	goto b
m:
	iA = 0
	w = t
	ai = c
	x = iA
	aj = cg
	C = g
	ak = d
	al = e
	am = j
	an = k
	ao = i
	ap = h
	aq = f
	ar = ch
	as = l
	y = ci
	z = iA
	goto b
ay:
	iw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < iw {
		goto az
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ix
	if ix != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
az:
	dp = 0
	nf = m.G5
	ng = Fn2077(m)
	a = m.M
	if ng == dp {
		goto b2
	}
	U = c
	V = aI
	W = nf
	X = g
	Y = d
	Z = e
	aa = j
	ab = k
	ac = i
	ad = h
	ae = f
	af = b8
	ag = l
	ah = dp
	goto a
aA:
	bE = c
	bF = iu
	bG = g
	bH = d
	bI = e
	bJ = v
	bK = o
	bL = i
	bM = h
	bN = f
	bO = 1091
	bP = l
	bQ = 0
	goto l
aB:
	it = 0
	w = it
	ai = c
	x = it
	aj = in
	C = g
	ak = d
	al = e
	am = v
	an = o
	ao = T
	ap = io
	aq = ip
	ar = iq
	as = l
	y = ir
	z = is
	goto b
N:
	in = dl
	io = dm
	ip = dn
	iq = do
	ir = 0
	is = c9
	goto aB
aC:
	dl = il
	dm = r
	dn = f
	do = im
	goto N
aD:
	w = ie
	ai = c
	x = 0
	aj = ig
	C = g
	ak = d
	al = e
	am = v
	an = o
	ao = T
	ap = r
	aq = ih
	ar = ii
	as = l
	y = ij
	z = ik
	goto b
aE:
	ie = ib
	ig = ic
	ih = f
	ii = id
	ij = 0
	ik = c9
	goto aD
aF:
	ia = 0
	w = ia
	ai = c
	x = h7
	aj = h8
	C = g
	ak = d
	al = e
	am = v
	an = o
	ao = T
	ap = r
	aq = f
	ar = h9
	as = l
	y = ia
	z = c9
	goto b
aG:
	dl = h6
	dm = r
	dn = I
	do = 1097
	goto N
n:
	U = c
	V = u
	W = cd
	X = g
	Y = d
	Z = e
	aa = v
	ab = o
	ac = T
	ad = r
	ae = I
	af = ce
	ag = l
	ah = cf
	goto a
b3:
	h1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < h1 {
		goto aH
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = h2
	if h2 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aH:
	m9 = m.G5
	na = Fn2077(m)
	a = m.M
	if na != 0 {
		h5 = m9
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h0
	h3 = m.G1
	if aS != 0 {
		goto b5
	}
	h4 = 24961
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h3 + h4
	nb = m.G24
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	nd = m.Env.PyErr_Format(m, nc, h3+48057, b+48)
	a = m.M
	ne = m.G5
	h5 = ne
b4:
	in = h5
	io = r
	ip = I
	iq = dj
	ir = 0
	is = aS
	goto aB
k:
	d3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d3 {
		goto aI
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d4
	if d4 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aI:
	bY = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bY != 0 {
		goto b7
	}
	je = A
	jf = S
	jg = d
	jh = e
	ji = n
	jj = j
	jk = k
	jl = i
	jm = h
	jn = f
	jo = 1104
	goto bW
bP:
	d1 = m.T0[cE].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if d1 != 0 {
		c = d1
		bh = aw
		goto bR
	}
	d2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d2 == 0 {
		goto k
	}
	kr = m.G25
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	kt = Fn1841(m, d2, ks)
	a = m.M
	if kt != 0 {
		goto b8
	}
	cj = S
	ck = A
	cl = 1083
	cm = 0
	goto I
ak:
	*(*int32)(unsafe.Add(a, uint32(cI))) = d0 + 1
	cJ = cI
	goto al
bQ:
	if dX <= aw {
		goto k
	}
	cH = *(*int32)(unsafe.Add(a, uint32(g+16+aw<<2)))
	dZ = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < dZ {
		cJ = cH
		goto al
	}
	cI = cH
	d0 = dZ
	goto ak
b8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
b7:
	d5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d5 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = d5 + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(bY)+16)) = E
	d6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < d6 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = d6 + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(bY)+20)) = F
	aW = bY
	aX = A
	aY = S
	aZ = d
	a0 = e
	a1 = n
	a2 = j
	a3 = k
	a4 = i
	a5 = h
	a6 = f
	goto v
bS:
	eb = m.Env.PyErr_Occurred(m)
	a = m.M
	if eb == 0 {
		goto cb
	}
	kw = m.G15
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	ky = m.Env.PyErr_GivenExceptionMatches(m, eb, kx)
	a = m.M
	if ky == 0 {
		goto ap
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cb:
	ec = Fn1813(m, cK)
	a = m.M
	if ec == 0 {
		goto ap
	}
	ay = ec
	goto am
bT:
	cL = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	ed = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < ed {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = ed + 1
cc:
	ee = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < ee {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = ee + 1
cd:
	ef = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ef {
		goto aJ
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eg
	if eg != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aJ:
	ba = cM
	bj = cL
	eh = 2
	ei = b + 224
	goto bU
bV:
	eo = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eo {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = eo + 1
ce:
	if A == 0 {
		goto O
	}
	ep = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ep {
		goto O
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eq
	if eq != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
O:
	er = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < er {
		goto aK
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = es
	if es != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aK:
	kB = m.G5
	kC = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[4])))
	if p == kB {
		goto cf
	}
	kD = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[6])))
	kE = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	bk = m.Env.X_PyDict_GetItem_KnownHash(m, et, cO, kE)
	a = m.M
	if bk == 0 {
		goto cg
	}
	eu = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < eu {
		az = bk
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = eu + 1
	az = bk
aL:
	kI = *(*int32)(unsafe.Add(a, uint32(az)+4))
	kJ = m.G21
	if kI == kJ {
		goto ch
	}
	bb = 0
	bl = az
	eB = -2147483645
	eC = cF
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bb
	kK = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = kK
	eD = 0
	s = Fn1802(m, bl, eC, eB, eD)
	a = m.M
	if bb == eD {
		goto P
	}
	eE = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eE {
		goto P
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = eF
	if eF != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
P:
	eG = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < eG {
		goto aM
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = eH
	if eH != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aM:
	bZ = 1085
	b0 = 0
	if s == b0 {
		iK = b0
		iL = d
		iM = e
		iN = n
		iO = j
		iP = k
		iQ = i
		iR = h
		iS = f
		iT = bZ
		goto as
	}
	eI = *(*int32)(unsafe.Add(a, uint32(s)+4))
	kL = m.G31
	if eI == kL {
		goto cj
	}
	kM = m.G30
	if eI != kM {
		goto ck
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if eJ != 2 {
		bm = eJ
		goto aN
	}
	eK = *(*int32)(unsafe.Add(a, uint32(s)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(eK)))
	eL = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < eL {
		eM = eK
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = eL + 1
	kN = *(*int32)(unsafe.Add(a, uint32(s)+12))
	eM = kN
cl:
	cR = *(*int32)(unsafe.Add(a, uint32(eM)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(cR)))
	if eN <= 1073741823 {
		cU = cR
		eT = eN
		eU = b1
		goto aO
	}
	bn = cR
	bo = b1
aP:
	eV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eV {
		aE = bn
		aF = bo
		goto o
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eW
	if eW == 0 {
		e1 = bn
		e2 = s
		e3 = bo
		goto aQ
	}
	aE = bn
	aF = bo
o:
	if d == 0 {
		goto Q
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e4 {
		goto Q
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e5
	if e5 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Q:
	if e == 0 {
		q = aE
		K = n
		L = j
		N = k
		O = i
		P = h
		Q = f
		B = aF
		goto d
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e6 {
		q = aE
		K = n
		L = j
		N = k
		O = i
		P = h
		Q = f
		B = aF
		goto d
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = e7
	if e7 == 0 {
		hI = aE
		hJ = n
		hK = j
		hL = k
		hM = i
		hN = h
		hO = f
		hP = aF
		goto aR
	}
	q = aE
	K = n
	L = j
	N = k
	O = i
	P = h
	Q = f
	B = aF
d:
	mZ = m.G12
	if q == mZ {
		goto aS
	}
	m0 = m.G11
	if q == m0 {
		goto aS
	}
	m1 = m.G5
	if q != m1 {
		goto cm
	}
aS:
	m2 = m.G12
	hS = base.B2i32(q == m2)
cn:
	if hS == 0 {
		goto co
	}
	m3 = m.Env.PyList_Extend(m, F, q)
	a = m.M
	if m3 != -1 {
		A = p
		S = c
		d = B
		e = q
		n = K
		j = L
		k = N
		i = O
		h = P
		f = Q
		aw = bh
		goto j
	}
	hW = 1101
cp:
	iU = B
	iV = q
	iW = K
	iX = L
	iY = N
	iZ = O
	i0 = P
	i1 = Q
	i2 = hW
	goto aq
aT:
	goto b3
aU:
	q = aT
	K = l
	L = v
	N = o
	O = T
	P = r
	Q = I
	B = aU
	goto d
cq:
	mT = *(*int32)(unsafe.Add(a, uint32(fE)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = mT
	mU = m.G1
	mV = m.G10
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	mX = m.Env.PyErr_Format(m, mW, mU+32630, b)
	a = m.M
	mY = m.G5
	iB = mY
	iC = 1088
	goto ax
aR:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	q = hI
	K = hJ
	L = hK
	N = hL
	O = hM
	P = hN
	Q = hO
	B = hP
	goto d
cf:
	kY = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[7])))
	kZ = *(*int32)(unsafe.Add(a, uint32(cW)+12))
	bq = m.Env.X_PyDict_GetItem_KnownHash(m, et, cW, kZ)
	a = m.M
	if bq == 0 {
		goto cr
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < e8 {
		aA = bq
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = e8 + 1
	aA = bq
aV:
	k5 = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	k6 = m.G21
	if k5 == k6 {
		goto cs
	}
	bc = 0
	br = aA
	ff = -2147483647
	fg = dW
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bc
	fh = 0
	l = Fn1802(m, br, fg, ff, fh)
	a = m.M
	if bc == fh {
		goto R
	}
	fi = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fi {
		goto R
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fj
	if fj != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
R:
	fk = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fk {
		goto aW
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = fl
	if fl != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aW:
	cZ = 0
	k7 = m.G5
	if l != 0 {
		goto cu
	}
	U = c
	V = cZ
	W = k7
	X = g
	Y = d
	Z = e
	aa = j
	ab = k
	ac = i
	ad = h
	ae = f
	af = 1087
	ag = n
	ah = 0
	goto a
cg:
	ev = m.Env.PyErr_Occurred(m)
	a = m.M
	if ev == 0 {
		goto cv
	}
	kF = m.G15
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	kH = m.Env.PyErr_GivenExceptionMatches(m, ev, kG)
	a = m.M
	if kH == 0 {
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cv:
	ew = Fn1813(m, cO)
	a = m.M
	if ew == 0 {
		goto ar
	}
	az = ew
	goto aL
ch:
	cP = *(*int32)(unsafe.Add(a, uint32(az)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(az)+12))
	ex = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < ex {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = ex + 1
cw:
	ey = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < ey {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = ey + 1
cx:
	ez = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ez {
		goto aX
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eA
	if eA != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aX:
	bb = cQ
	bl = cP
	eB = 4
	eC = b + 224
	goto ci
aQ:
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
	aE = e1
	aF = e3
	goto o
cy:
	eX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eX {
		goto aY
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eY
	if eY != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aY:
	kV = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(kV)+112))
	aL = m.T0[cV].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	if aL != 0 {
		goto cz
	}
	iF = 0
	goto at
p:
	U = c
	V = b3
	W = p
	X = g
	Y = d
	Z = e
	aa = j
	ab = k
	ac = i
	ad = h
	ae = f
	af = bZ
	ag = n
	ah = s
	goto a
ck:
	G = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if G != 0 {
		goto cy
	}
	b3 = b0
	goto p
aO:
	*(*int32)(unsafe.Add(a, uint32(cU))) = eT + 1
	bn = cU
	bo = eU
	goto aP
cA:
	b2 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	eR = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < eR {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = eR + 1
cB:
	cT = *(*int32)(unsafe.Add(a, uint32(s)+20))
	eS = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741824 <= eS {
		bn = cT
		bo = b2
		goto aP
	}
	cU = cT
	eT = eS
	eU = b2
	goto aO
aN:
	if bm < 3 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 2
	kO = m.G1
	kP = m.G24
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	kR = m.Env.PyErr_Format(m, kQ, kO+94881, b+112)
	a = m.M
	b3 = b0
	goto p
cj:
	eO = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if eO == 2 {
		goto cA
	}
	bm = eO
	goto aN
cC:
	cS = 0
	if bm < cS {
		b3 = cS
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bm
	eP = m.G1
	if bm == 1 {
		goto cD
	}
	eQ = 24961
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eP + eQ
	kS = m.G24
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	kU = m.Env.PyErr_Format(m, kT, eP+48057, b+128)
	a = m.M
	b3 = cS
	goto p
cD:
	eQ = 95378
	goto cE
cz:
	bp = m.T0[cV].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	if bp == 0 {
		iF = 1
		goto at
	}
	kW = m.T0[cV].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	kX = Fn2080(m, kW, 2)
	a = m.M
	if !(0 <= kX) {
		w = bp
		ai = c
		x = aL
		aj = p
		C = g
		ak = d
		al = e
		am = j
		an = k
		ao = i
		ap = h
		aq = f
		ar = bZ
		as = n
		y = 0
		z = G
		goto b
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eZ {
		aE = bp
		aF = aL
		goto o
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = e0
	if e0 != 0 {
		aE = bp
		aF = aL
		goto o
	}
	e1 = bp
	e2 = G
	e3 = aL
	goto aQ
cr:
	e9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e9 == 0 {
		goto cF
	}
	k0 = m.G15
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	k2 = m.G5
	k3 = m.Env.PyErr_GivenExceptionMatches(m, e9, k1)
	a = m.M
	if k3 == 0 {
		iE = k2
		goto av
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cF:
	k4 = m.G5
	fa = Fn1813(m, cW)
	a = m.M
	if fa == 0 {
		iE = k4
		goto av
	}
	aA = fa
	goto aV
cs:
	cX = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	fb = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < fb {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = fb + 1
cG:
	fc = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < fc {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = fc + 1
cH:
	fd = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fd {
		goto aZ
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fe
	if fe != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aZ:
	bc = cY
	br = cX
	ff = 2
	fg = b + 224
	goto ct
cu:
	if n == 0 {
		goto S
	}
	fm = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fm {
		goto S
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fn
	if fn != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
S:
	fo = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[8])))
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[9])))
	if fp < 1 {
		goto a0
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(b4)+16))
	if k8 != 32 {
		goto a0
	}
	fq = m.G1
	fr = fp + -1
	*(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[9]))) = fr
	aM = *(*int32)(unsafe.Add(a, uint32(fq+826084+fr<<2)+3896))
	ct = 0
	*(*int64)(unsafe.Add(a, uint32(aM)+24)) = ct
	*(*int64)(unsafe.Add(a, uint32(aM)+16)) = ct
	*(*int64)(unsafe.Add(a, uint32(aM)+8)) = ct
	*(*int64)(unsafe.Add(a, uint32(aM))) = ct
	k9 = m.Env.PyObject_Init(m, aM, b4)
	a = m.M
	m.Env.PyObject_GC_Track(m, aM)
	a = m.M
	aG = aM
cI:
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = D
	fw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fw {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = fw + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = l
	fx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fx {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = fx + 1
cK:
	lb = m.G2
	bs = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[10])))
	ld = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[11])))
	le = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[12])))
	lf = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[13])))
	lg = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[14])))
	aH = Fn2089(m, lc, lb+930, ld, aG, le, lf, lg)
	a = m.M
	if aH == 0 {
		bt = aG
		goto T
	}
	fy = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fy {
		goto a1
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fz
	if fz != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
a1:
	b5 = 0
	lh = m.G5
	bd = Fn2111(m, l, b5, b5)
	a = m.M
	if bd == 0 {
		fA = 0
		w = b5
		ai = c
		x = fA
		aj = lh
		C = g
		ak = d
		al = e
		am = j
		an = k
		ao = i
		ap = h
		aq = f
		ar = 1089
		as = l
		y = aH
		z = fA
		goto b
	}
	fE = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+112))
	if fF == 0 {
		goto cq
	}
	fG = m.T0[fF].(func(*base.Module, int32) int32)(m, aH)
	a = m.M
	if fG != 0 {
		t = fG
		goto a2
	}
	ll = m.G5
	fH = Fn2090(m, bd)
	a = m.M
	if fH != 0 {
		t = fH
		goto a2
	}
	iB = ll
	iC = 1088
	goto ax
T:
	c0 = 1089
	fB = m.G1
	Fn1806(m, fB+29635, c0, fB+2056)
	a = m.M
	fC = *(*int32)(unsafe.Add(a, uint32(bt)))
	li = m.G5
	if 1073741823 < fC {
		iD = li
		goto aw
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = fD
	lj = m.G5
	if fD != 0 {
		iD = lj
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	lk = m.G5
	U = c
	V = cZ
	W = lk
	X = g
	Y = d
	Z = e
	aa = j
	ab = k
	ac = i
	ad = h
	ae = f
	af = c0
	ag = l
	ah = 0
	goto a
a0:
	la = *(*int32)(unsafe.Add(a, uint32(b4)+152))
	fs = m.T0[la].(func(*base.Module, int32, int32) int32)(m, b4, 0)
	a = m.M
	if fs != 0 {
		aG = fs
		goto cI
	}
	ft = m.G5
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < fu {
		bt = ft
		goto T
	}
	fv = m.G5
	*(*int32)(unsafe.Add(a, uint32(fv))) = fu + 1
	bt = fv
	goto T
a2:
	fI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fI {
		goto a3
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fJ
	if fJ != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
a3:
	fK = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fK {
		goto a4
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fL
	if fL != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
a4:
	fM = *(*int32)(unsafe.Add(a, uint32(t)+4))
	lm = m.G31
	if fM == lm {
		goto cL
	}
	ln = m.G30
	if fM != ln {
		goto cM
	}
	fN = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if fN != 2 {
		bu = fN
		goto a5
	}
	fO = *(*int32)(unsafe.Add(a, uint32(t)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(fO)))
	fP = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < fP {
		fQ = fO
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = fP + 1
	lo = *(*int32)(unsafe.Add(a, uint32(t)+12))
	fQ = lo
cN:
	c1 = *(*int32)(unsafe.Add(a, uint32(fQ)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(c1)))
	if fR <= 1073741823 {
		fY = fR
		c4 = c1
		fZ = b6
		goto a6
	}
	bv = c1
	bw = b6
a7:
	f0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < f0 {
		o = bv
		v = bw
		goto q
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = f1
	if f1 == 0 {
		f7 = t
		f8 = bv
		f9 = bw
		goto a8
	}
	o = bv
	v = bw
q:
	if j == 0 {
		goto U
	}
	ga = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ga {
		goto U
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gb
	if gb != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
U:
	if k == 0 {
		goto V
	}
	gc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gc {
		goto V
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gd
	if gd != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
V:
	ge = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[4])))
	c6 = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[15])))
	lF = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	by = m.Env.X_PyDict_GetItem_KnownHash(m, lE, c6, lF)
	a = m.M
	if by == 0 {
		goto cO
	}
	gf = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gf {
		aB = by
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = gf + 1
	aB = by
a9:
	lL = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	lM = m.G21
	if lL == lM {
		goto cP
	}
	be = aB
	aN = 0
	gm = -2147483646
	gn = cF
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aN
	lN = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = lN
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = o
	lO = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[16])))
	if aO != 0 {
		goto cR
	}
	gx = be
	gy = aN
cS:
	gz = 0
	lP = m.G5
	w = gz
	ai = c
	x = gx
	aj = lP
	C = g
	ak = d
	al = e
	am = v
	an = o
	ao = i
	ap = h
	aq = f
	ar = 1091
	as = l
	y = gy
	z = gz
	goto b
a8:
	m.Env.X_Py_Dealloc(m, f7)
	a = m.M
	o = f8
	v = f9
	goto q
cM:
	b8 = 1088
	lz = m.G5
	H = m.Env.PyObject_GetIter(m, t)
	a = m.M
	if H != 0 {
		goto cT
	}
	cg = lz
	ch = b8
	ci = 0
	goto m
a6:
	*(*int32)(unsafe.Add(a, uint32(c4))) = fY + 1
	bv = c4
	bw = fZ
	goto a7
cU:
	b7 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	fW = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < fW {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = fW + 1
cV:
	c3 = *(*int32)(unsafe.Add(a, uint32(t)+20))
	fX = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741824 <= fX {
		bv = c3
		bw = b7
		goto a7
	}
	fY = fX
	c4 = c3
	fZ = b7
	goto a6
a5:
	if bu < 3 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	lp = m.G1
	lq = m.G24
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	ls = m.Env.PyErr_Format(m, lr, lp+94881, b+64)
	a = m.M
	lt = m.G5
	cg = lt
	ch = 1088
	ci = 0
	goto m
cL:
	fS = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if fS == 2 {
		goto cU
	}
	bu = fS
	goto a5
cW:
	c2 = 0
	fT = 1088
	lu = m.G5
	if bu < c2 {
		cg = lu
		ch = fT
		ci = c2
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bu
	fU = m.G1
	if bu == 1 {
		goto cX
	}
	fV = 24961
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fU + fV
	lv = m.G24
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	lx = m.Env.PyErr_Format(m, lw, fU+48057, b+80)
	a = m.M
	ly = m.G5
	cg = ly
	ch = fT
	ci = c2
	goto m
cX:
	fV = 95378
	goto cY
cT:
	f2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < f2 {
		goto ba
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = f3
	if f3 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ba:
	lA = *(*int32)(unsafe.Add(a, uint32(H)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(lA)+112))
	aI = m.T0[c5].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	if aI == 0 {
		iv = 0
		goto ay
	}
	bx = m.T0[c5].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	if bx == 0 {
		iv = 1
		goto ay
	}
	f4 = 0
	lB = m.T0[c5].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	lC = Fn2080(m, lB, 2)
	a = m.M
	lD = m.G5
	if !(f4 <= lC) {
		w = f4
		ai = c
		x = aI
		aj = lD
		C = g
		ak = d
		al = e
		am = j
		an = k
		ao = i
		ap = h
		aq = f
		ar = b8
		as = l
		y = bx
		z = H
		goto b
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < f5 {
		o = bx
		v = aI
		goto q
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = f6
	if f6 != 0 {
		o = bx
		v = aI
		goto q
	}
	f7 = H
	f8 = bx
	f9 = aI
	goto a8
cO:
	gg = m.Env.PyErr_Occurred(m)
	a = m.M
	if gg == 0 {
		goto cZ
	}
	lG = m.G15
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	lI = m.G5
	lJ = m.Env.PyErr_GivenExceptionMatches(m, gg, lH)
	a = m.M
	if lJ == 0 {
		iu = lI
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cZ:
	lK = m.G5
	gh = Fn1813(m, c6)
	a = m.M
	if gh == 0 {
		iu = lK
		goto aA
	}
	aB = gh
	goto a9
cP:
	c7 = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	gi = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < gi {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = gi + 1
c0:
	gj = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < gj {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = gj + 1
c1:
	gk = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gk {
		goto bb
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gl
	if gl != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bb:
	be = c7
	aN = c8
	gm = 3
	gn = b + 224
	goto cQ
c2:
	if i == 0 {
		goto W
	}
	gA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gA {
		goto W
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gB
	if gB != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
W:
	lQ = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[17])))
	lR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gD = *(*int32)(unsafe.Add(a, uint32(lR)+72))
	if gD == 0 {
		goto c3
	}
	lS = m.T0[gD].(func(*base.Module, int32, int32) int32)(m, c, gC)
	a = m.M
	r = lS
c4:
	c9 = 0
	lU = m.G5
	if r != 0 {
		goto c5
	}
	dl = lU
	dm = h
	dn = f
	do = 1092
	goto N
cR:
	gp = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gp {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = gp + 1
c6:
	T = m.Env.PyObject_Vectorcall(m, be, gn, gm, aO)
	a = m.M
	if aN == 0 {
		goto X
	}
	gq = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gq {
		goto X
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gr
	if gr != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
X:
	gs = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gs {
		goto bc
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gt
	if gt != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bc:
	gu = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gu {
		goto bd
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gv
	if gv != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bd:
	if T != 0 {
		goto c2
	}
	gw = 0
	gx = gw
	gy = gw
	goto cS
c3:
	lT = m.Env.PyObject_GetAttr(m, c, gC)
	a = m.M
	r = lT
	goto c4
c5:
	if h == 0 {
		goto Y
	}
	gE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gE {
		goto Y
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gF
	if gF != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Y:
	lV = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[18])))
	if lW == 0 {
		goto c7
	}
	lX = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[19])))
	b9 = 1093
	lZ = m.G5
	aJ = Fn1801(m, lY)
	a = m.M
	if aJ == 0 {
		il = lZ
		im = b9
		goto aC
	}
	l4 = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[20])))
	l5 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	gH = *(*int32)(unsafe.Add(a, uint32(l5)+72))
	if gH == 0 {
		goto c8
	}
	l6 = m.T0[gH].(func(*base.Module, int32, int32) int32)(m, aJ, gG)
	a = m.M
	aP = l6
c9:
	l8 = m.G5
	if aP == 0 {
		ib = aJ
		ic = l8
		id = b9
		goto aE
	}
	gI = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < gI {
		goto be
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = gJ
	if gJ != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
be:
	gK = m.Env.PyObject_IsInstance(m, r, aP)
	a = m.M
	l9 = m.G5
	if gK == -1 {
		h7 = aP
		h8 = l9
		h9 = b9
		goto aF
	}
	gL = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gL {
		goto bf
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = gM
	if gM != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bf:
	if gK == 0 {
		ma = m.G1
		mb = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[21])))
		da = 0
		mc = m.G51
		md = *(*int32)(unsafe.Add(a, uint32(mc)))
		Fn1840(m, md, mb, da, da)
		a = m.M
		me = m.G5
		bE = c
		bF = me
		bG = g
		bH = d
		bI = e
		bJ = v
		bK = o
		bL = T
		bM = r
		bN = f
		bO = b9
		bP = l
		bQ = da
		goto l
	}
c7:
	mf = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[22])))
	mg = *(*int32)(unsafe.Add(a, uint32(r)+4))
	gO = *(*int32)(unsafe.Add(a, uint32(mg)+72))
	if gO == 0 {
		goto da
	}
	mh = m.T0[gO].(func(*base.Module, int32, int32) int32)(m, r, gN)
	a = m.M
	aC = mh
db:
	db = 1096
	mj = m.G5
	if aC == 0 {
		il = mj
		im = db
		goto aC
	}
	mk = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[23])))
	ml = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	gQ = *(*int32)(unsafe.Add(a, uint32(ml)+72))
	if gQ == 0 {
		goto dc
	}
	mm = m.T0[gQ].(func(*base.Module, int32, int32) int32)(m, aC, gP)
	a = m.M
	ca = mm
dd:
	mo = m.G5
	if ca == 0 {
		h7 = aC
		h8 = mo
		h9 = db
		goto aF
	}
	gR = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gR {
		goto bg
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = gS
	if gS != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bg:
	mp = m.G5
	I = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if I == 0 {
		ib = ca
		ic = mp
		id = db
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = ca
	gT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gT {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = gT + 1
de:
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = o
	if f == 0 {
		goto Z
	}
	gU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gU {
		goto Z
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gV
	if gV != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Z:
	gW = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[4])))
	dc = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[24])))
	mr = *(*int32)(unsafe.Add(a, uint32(dc)+12))
	bz = m.Env.X_PyDict_GetItem_KnownHash(m, mq, dc, mr)
	a = m.M
	if bz == 0 {
		goto df
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gX {
		aD = bz
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = gX + 1
	aD = bz
bh:
	mx = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	my = m.G21
	if mx == my {
		goto dg
	}
	aQ = 0
	g4 = -2147483648
	bf = aD
	g5 = cF
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aQ
	mz = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[25])))
	if aR != 0 {
		goto di
	}
	he = aQ
	hf = bf
dj:
	mA = m.G5
	ie = he
	ig = mA
	ih = I
	ii = 1097
	ij = 0
	ik = hf
	goto aD
c8:
	l7 = m.Env.PyObject_GetAttr(m, aJ, gG)
	a = m.M
	aP = l7
	goto c9
da:
	mi = m.Env.PyObject_GetAttr(m, r, gN)
	a = m.M
	aC = mi
	goto db
dc:
	mn = m.Env.PyObject_GetAttr(m, aC, gP)
	a = m.M
	ca = mn
	goto dd
df:
	gY = m.Env.PyErr_Occurred(m)
	a = m.M
	if gY == 0 {
		goto dk
	}
	ms = m.G15
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	mu = m.G5
	mv = m.Env.PyErr_GivenExceptionMatches(m, gY, mt)
	a = m.M
	if mv == 0 {
		h6 = mu
		goto aG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dk:
	mw = m.G5
	gZ = Fn1813(m, dc)
	a = m.M
	if gZ == 0 {
		h6 = mw
		goto aG
	}
	aD = gZ
	goto bh
dg:
	dd = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	de = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	g0 = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < g0 {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = g0 + 1
dl:
	g1 = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < g1 {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = g1 + 1
dm:
	g2 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < g2 {
		goto bi
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = g3
	if g3 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bi:
	aQ = de
	g4 = 1
	bf = dd
	g5 = b + 224
	goto dh
dn:
	hg = *(*int32)(unsafe.Add(a, uint32(u)+4))
	mB = m.G31
	if hg == mB {
		goto do
	}
	mC = m.G30
	if hg != mC {
		goto dp
	}
	hh = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if hh != 2 {
		bA = hh
		goto bj
	}
	hi = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(hi)))
	hj = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < hj {
		hk = hi
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = hj + 1
	mD = *(*int32)(unsafe.Add(a, uint32(u)+12))
	hk = mD
dq:
	df = *(*int32)(unsafe.Add(a, uint32(hk)+4))
	hl = *(*int32)(unsafe.Add(a, uint32(df)))
	if hl <= 1073741823 {
		di = df
		hs = hl
		ht = cb
		goto bk
	}
	bB = df
	bC = cb
bl:
	hu = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hu {
		aT = bB
		aU = bC
		goto r
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hv
	if hv == 0 {
		hB = bB
		hC = u
		hD = bC
		goto bm
	}
	aT = bB
	aU = bC
r:
	if d == 0 {
		goto aa
	}
	hE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hE {
		goto aa
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hF
	if hF != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aa:
	if e == 0 {
		goto aU
	}
	hG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hG {
		goto aU
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hH
	if hH != 0 {
		q = aT
		K = l
		L = v
		N = o
		O = T
		P = r
		Q = I
		B = aU
		goto d
	}
	hI = aT
	hJ = l
	hK = v
	hL = o
	hM = T
	hN = r
	hO = I
	hP = aU
	goto aR
di:
	g6 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < g6 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = g6 + 1
dr:
	u = m.Env.PyObject_Vectorcall(m, bf, g5, g4, aR)
	a = m.M
	if aQ == 0 {
		goto ab
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < g7 {
		goto ab
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = g8
	if g8 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ab:
	g9 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < g9 {
		goto bn
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ha
	if ha != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bn:
	hb = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < hb {
		goto bo
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = hc
	if hc != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bo:
	if u != 0 {
		goto dn
	}
	hd = 0
	he = hd
	hf = hd
	goto dj
bm:
	m.Env.X_Py_Dealloc(m, hC)
	a = m.M
	aT = hB
	aU = hD
	goto r
dp:
	dj = 1097
	mO = m.G5
	J = m.Env.PyObject_GetIter(m, u)
	a = m.M
	if J != 0 {
		goto ds
	}
	cd = mO
	ce = dj
	cf = 0
	goto n
bk:
	*(*int32)(unsafe.Add(a, uint32(di))) = hs + 1
	bB = di
	bC = ht
	goto bl
dt:
	cc = *(*int32)(unsafe.Add(a, uint32(u)+16))
	hq = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < hq {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = hq + 1
du:
	dh = *(*int32)(unsafe.Add(a, uint32(u)+20))
	hr = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741824 <= hr {
		bB = dh
		bC = cc
		goto bl
	}
	di = dh
	hs = hr
	ht = cc
	goto bk
bj:
	if bA < 3 {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	mE = m.G1
	mF = m.G24
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	mH = m.Env.PyErr_Format(m, mG, mE+94881, b+16)
	a = m.M
	mI = m.G5
	cd = mI
	ce = 1097
	cf = 0
	goto n
do:
	hm = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if hm == 2 {
		goto dt
	}
	bA = hm
	goto bj
dv:
	dg = 0
	hn = 1097
	mJ = m.G5
	if bA < dg {
		cd = mJ
		ce = hn
		cf = dg
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bA
	ho = m.G1
	if bA == 1 {
		goto dw
	}
	hp = 24961
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ho + hp
	mK = m.G24
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	mM = m.Env.PyErr_Format(m, mL, ho+48057, b+32)
	a = m.M
	mN = m.G5
	cd = mN
	ce = hn
	cf = dg
	goto n
dw:
	hp = 95378
	goto dx
ds:
	hw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hw {
		goto bp
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hx
	if hx != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bp:
	mP = *(*int32)(unsafe.Add(a, uint32(J)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(mP)+112))
	aS = m.T0[dk].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	if aS == 0 {
		h0 = 0
		goto aT
	}
	bD = m.T0[dk].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	if bD == 0 {
		h0 = 1
		goto aT
	}
	hy = 0
	mQ = m.T0[dk].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	mR = Fn2080(m, mQ, 2)
	a = m.M
	mS = m.G5
	if !(hy <= mR) {
		w = J
		ai = c
		x = hy
		aj = mS
		C = g
		ak = d
		al = e
		am = v
		an = o
		ao = T
		ap = r
		aq = I
		ar = dj
		as = l
		y = bD
		z = aS
		goto b
	}
	hz = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hz {
		aT = bD
		aU = aS
		goto r
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hA
	if hA != 0 {
		aT = bD
		aU = aS
		goto r
	}
	hB = bD
	hC = J
	hD = aS
	goto bm
cm:
	hQ = 0
	hR = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if hQ <= hR {
		hS = hR
		goto cn
	}
	iK = hQ
	iL = B
	iM = q
	iN = K
	iO = L
	iP = N
	iQ = O
	iR = P
	iS = Q
	iT = 1100
	goto as
dy:
	hX = 0
	m8 = m.Env.PyDict_SetItem(m, E, aV, B)
	a = m.M
	if hX <= m8 {
		goto dz
	}
	U = c
	V = aV
	W = p
	X = g
	Y = B
	Z = q
	aa = L
	ab = N
	ac = O
	ad = P
	ae = Q
	af = hV
	ag = K
	ah = hX
	goto a
co:
	m4 = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[26])))
	m5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hU = *(*int32)(unsafe.Add(a, uint32(m5)+72))
	if hU == 0 {
		goto dA
	}
	m6 = m.T0[hU].(func(*base.Module, int32, int32) int32)(m, c, hT)
	a = m.M
	aV = m6
dB:
	hV = 1103
	if aV != 0 {
		goto dy
	}
	hW = hV
	goto cp
dA:
	m7 = m.Env.PyObject_GetAttr(m, c, hT)
	a = m.M
	aV = m7
	goto dB
dz:
	hY = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < hY {
		A = p
		S = c
		d = B
		e = q
		n = K
		j = L
		k = N
		i = O
		h = P
		f = Q
		aw = bh
		goto j
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = hZ
	if hZ != 0 {
		A = p
		S = c
		d = B
		e = q
		n = K
		j = L
		k = N
		i = O
		h = P
		f = Q
		aw = bh
		goto j
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	A = p
	S = c
	d = B
	e = q
	n = K
	j = L
	k = N
	i = O
	h = P
	f = Q
	aw = bh
	goto j
b5:
	h4 = 95378
	goto b6
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = iv
	iy = m.G1
	if aI != 0 {
		goto dC
	}
	iz = 24961
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = iy + iz
	nh = m.G24
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	nj = m.Env.PyErr_Format(m, ni, iy+48057, b+96)
	a = m.M
	nk = m.G5
	U = c
	V = aI
	W = nk
	X = g
	Y = d
	Z = e
	aa = j
	ab = k
	ac = i
	ad = h
	ae = f
	af = b8
	ag = l
	ah = dp
	goto a
dC:
	iz = 95378
	goto dD
b0:
	iJ = 95378
	goto b1
}
func Fn3209(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aQ, gW, b, gX, d, aR, aS, b5, aT, b6, gY, gZ, g0, aU, b7, g1 int32
	var aV, b8, g2, g3, b9, g4, g5, g6, g7, ca, g8, g9, ha, hb, aW, cb int32
	var hc, aX, cc, hd, aY, cd, he, aZ, ce, hf, a0, cf, hg, a1, cg, hh int32
	var a2, ch, hi, hj, ci, hk, hl, hm, hn, cj, ho, hp, hq, hr, ck, hs int32
	var ht, hu, hv, cl, hw, hx, hy, hz, cm, hA, hB, hC, hD, cn, hE, hF int32
	var hG, hH, co, hI, hJ, hK, hL, cp, hM, hN, hO, a3, cq, hP, a4, cr int32
	var hQ, a5, cs, hR, a6, ct, hS, a7, cu, hT, a8, cv, hU, a9, cw, hV int32
	var ba, cx, hW, bb, cy, hX, bc, cz, hY, bd, cA, hZ, h0, cB, h1, h2 int32
	var h3, be, cC, h4, h5, cD, h6, h7, cE, aq, cF, bf, h8, ar, h9, ia int32
	var ib, as, cG, cH, bg, cI, ic, cJ, bh, cK, id, bi, cL, ie, ig, cM int32
	var ih, ii, ij, ik, cN, il, im, in, io, bj, cO, ip, bk, cP, iq, bl int32
	var cQ, ir, bm, cR, is, bn, cS, it, bo, cT, iu, bp, cU, iv, iw, cV int32
	var ix, iy, iz, iA, cW, iB, iC, iD, iE, cX, iF, iG, iH, iI, cY, iJ int32
	var iK, iL, iM, cZ, iN, iO, iP, iQ, c0, iR, iS, iT, iU, c1, iV, iW int32
	var iX, iY, c2, iZ, i0, i1, bq, c3, i2, br, c4, i3, bs, c5, i4, bt int32
	var c6, i5, bu, c7, i6, bv, c8, i7, bw, c9, i8, bx, da, i9, by, db int32
	var ja, bz, dc, jb, bA, dd, jc, jd, de, je, jf, jg, bB, df, jh, ji int32
	var dg, jj, jk, dh, at, di, au, dj, jl, dk, Z, jm, jn, jo, jp, jq int32
	var jr, js, jt, ju, jv, av, E, jw, jx, jy, jz, jA, jB, jC, jD, e int32
	var jE, z, dl, dm, jF, jG, jH, k, f, dn, do, dp, jI, dq, jJ, dr int32
	var jK, N, jL, ds, dt, du, jM, jN, jO, bC, aw, dv, dw, dx, dy, jP int32
	var dz, dA, jQ, dB, jR, dC, jS, jT, dD, bD, dE, jU, bE, jV, aa, dF int32
	var dG, dH, jW, jX, jY, bF, jZ, bG, ab, dI, dJ, dK, j0, bH, j1, ac int32
	var dL, dM, j2, j3, j4, dN, C, j5, dO, j6, dP, j7, j8, A, dQ, dR int32
	var dS, dT, j9, bI, ka, ad, dU, dV, kb, kc, kd, dW, I, ke, kf, ax int32
	var bJ, dX, dY, dZ, d0, O, d1, d2, d3, bK, kg, kh, ae, d4, ay, az int32
	var d5, d6, d7, d8, bL, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ki int32
	var ej, kj, ek, kk, kl, el, em, km, en, kn, eo, ko, kp, ep, eq, kq int32
	var er, kr, es, ks, kt, et, eu, c, ku, kv, kw, ev, kx, ky, kz, ew int32
	var kA, kB, kC, ex, kD, kE, kF, ey, kG, kH, kI, ez, kJ, kK, kL, eA int32
	var kM, kN, kO, eB, kP, kQ, kR, eC, kS, kT, kU, eD, kV, kW, kX, eE int32
	var kY, kZ, k0, eF, k1, k2, k3, eG, k4, k5, k6, eH, k7, k8, k9, eI int32
	var la, lb, lc, eJ, ld, le, lf, eK, lg, lh, li, eL, lj, lk, ll, eM int32
	var lm, ln, lo, eN, lp, lq, lr, ls, lt, lu, F, eO, bM, lv, eP, lw int32
	var eQ, lx, ly, B, eR, eS, lz, lA, bN, lB, lC, bO, bP, eT, eU, eV int32
	var eW, aA, P, eX, eY, bQ, lD, lE, af, eZ, aB, bR, e0, e1, bS, e2 int32
	var e3, e4, e5, e6, e7, e8, e9, fa, fb, lF, lG, lH, fc, lI, lJ, Q int32
	var fd, fe, ff, fg, lK, fh, fi, fj, fk, fl, lL, lM, fm, fn, fo, g int32
	var fp, lN, lO, R, fq, fr, fs, ft, lP, fu, fv, fw, fx, fy, fz, fA int32
	var fB, i, j, fC, S, lQ, lR, lS, fD, lT, lU, lV, fE, lW, lX, lY int32
	var fF, lZ, l4, l5, fG, l6, l7, l8, bT, l9, ma, mb, aC, fH, fI, fJ int32
	var fK, mc, md, me, mf, fL, fM, fN, fO, fP, fQ, bU, J, fR, mg, mh int32
	var mi, fS, fT, ag, D, mj, fU, bV, ah, ai, fV, mk, aD, fW, aj, ml int32
	var mm, T, fX, fY, mn, fZ, f0, G, mo, mp, mq, f1, ak, mr, ms, H int32
	var f2, f3, f4, aE, mt, f5, mu, f6, mv, mw, K, f7, f8, U, mx, my int32
	var aF, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, bW, bX, bY, aG, bZ int32
	var gj, gk, b0, b1, h, gl, t, u, o, v, w, x, gm, gn, gp, gq int32
	var gr, gs, gt, gu, gv, b2, V, W, gw, gx, gy, gz, al, am, an, ao int32
	var ap, gA, l, p, q, n, r, s, y, aH, gB, gC, gD, gE, gF, gG int32
	var aI, gH, gI, gJ, b3, aJ, aK, aL, aM, aN, gK, gL, aO, X, L, Y int32
	var gM, gN, gO, gP, gQ, gR, b4, aP, gS, gT, gU, gV int32
	_, _, _ = ib, jL, jO
	aQ = 0
	gW = m.G0
	b = gW - 368
	m.G0 = b
	base.MemoryFill(m, b+208, aQ, int32(140))
	gX = m.G1
	base.MemoryCopy(m, b+64, gX+681392, int32(144))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == aQ {
		goto w
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aR < 0 {
		goto l
	}
	if aR == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto av
	default:
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 74495
	jL = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ax
	}
	ds = N + 7248
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ds
	if l2 < 1 {
		goto az
	}
	dt = 2
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dt
	if l2 < 1 {
		goto aB
	}
	du = N + 24961
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = du
	jM = m.G10
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	jO = m.Env.PyErr_Format(m, jN, N+94797, b)
	a = m.M
l:
	bC = 0
aD:
	aw = *(*int32)(unsafe.Add(a, uint32(b+208+bC)))
	if aw == 0 {
		goto m
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dv {
		goto m
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dw
	if dw != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
m:
	dx = bC + 4
	if dx != 140 {
		bC = dx
		goto aD
	}
	dy = m.G1
	Fn3123(m, dy+69636, 500, dy+1898)
	a = m.M
	gV = 0
aE:
	m.G0 = b + 368
	return gV
z:
	dA = 0
	if dA <= dz {
		goto aF
	}
	V = dA
	W = 551
d:
	gw = V
	gx = f
	gy = e
	gz = W
aG:
	al = gw
	am = gx
	an = 0
	ao = gy
	ap = gz
f:
	gA = 0
	l = gA
	p = al
	q = am
	n = gA
	r = an
	s = ao
	y = ap
b:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if aH == 0 {
		goto n
	}
	gB = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gB {
		goto n
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gC
	if gC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
n:
	if n == 0 {
		goto o
	}
	gD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gD {
		goto o
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gE
	if gE != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	if l == 0 {
		goto p
	}
	gF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gF {
		goto p
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gG
	if gG != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if aI == 0 {
		goto q
	}
	gH = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gH {
		goto q
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = gI
	if gI != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
q:
	gJ = m.G1
	Fn3123(m, gJ+69636, y, gJ+1898)
	a = m.M
	b3 = 0
	if p == b3 {
		aO = b3
		X = q
		L = r
		Y = s
		goto r
	}
	aJ = b3
	aK = p
	aL = q
	aM = r
	aN = s
aH:
	gK = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gK {
		aO = aJ
		X = aL
		L = aM
		Y = aN
		goto r
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gL
	if gL != 0 {
		aO = aJ
		X = aL
		L = aM
		Y = aN
		goto r
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	aO = aJ
	X = aL
	L = aM
	Y = aN
r:
	if L == 0 {
		goto s
	}
	gM = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gM {
		goto s
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gN
	if gN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
s:
	gO = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gO {
		goto A
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gP
	if gP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
A:
	gQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gQ {
		goto B
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gR
	if gR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
B:
	b4 = 0
aI:
	aP = *(*int32)(unsafe.Add(a, uint32(b+208+b4)))
	if aP == 0 {
		goto t
	}
	gS = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gS {
		goto t
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = gT
	if gT != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
t:
	gU = b4 + 4
	if gU != 140 {
		b4 = gU
		goto aI
	}
	gV = aO
	goto aE
aJ:
	jP = m.Env.PyObject_SetAttr(m, k, dq, dm)
	a = m.M
	dz = jP
	goto z
g:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+340))
	jl = *(*int32)(unsafe.Add(a, uint32(b)+336))
	dk = *(*int32)(unsafe.Add(a, uint32(b)+332))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+328))
	jm = *(*int32)(unsafe.Add(a, uint32(b)+324))
	jn = *(*int32)(unsafe.Add(a, uint32(b)+320))
	jo = *(*int32)(unsafe.Add(a, uint32(b)+316))
	jp = *(*int32)(unsafe.Add(a, uint32(b)+312))
	jq = *(*int32)(unsafe.Add(a, uint32(b)+308))
	jr = *(*int32)(unsafe.Add(a, uint32(b)+304))
	js = *(*int32)(unsafe.Add(a, uint32(b)+300))
	jt = *(*int32)(unsafe.Add(a, uint32(b)+296))
	ju = *(*int32)(unsafe.Add(a, uint32(b)+292))
	jv = *(*int32)(unsafe.Add(a, uint32(b)+288))
	av = *(*int32)(unsafe.Add(a, uint32(b)+284))
	E = *(*int32)(unsafe.Add(a, uint32(b)+280))
	jw = *(*int32)(unsafe.Add(a, uint32(b)+276))
	jx = *(*int32)(unsafe.Add(a, uint32(b)+272))
	jy = *(*int32)(unsafe.Add(a, uint32(b)+268))
	jz = *(*int32)(unsafe.Add(a, uint32(b)+264))
	jA = *(*int32)(unsafe.Add(a, uint32(b)+260))
	jB = *(*int32)(unsafe.Add(a, uint32(b)+256))
	jC = *(*int32)(unsafe.Add(a, uint32(b)+252))
	jD = *(*int32)(unsafe.Add(a, uint32(b)+248))
	e = *(*int32)(unsafe.Add(a, uint32(b)+244))
	jE = *(*int32)(unsafe.Add(a, uint32(b)+236))
	z = *(*int32)(unsafe.Add(a, uint32(b)+232))
	dl = *(*int32)(unsafe.Add(a, uint32(b)+228))
	dm = *(*int32)(unsafe.Add(a, uint32(b)+224))
	jF = *(*int32)(unsafe.Add(a, uint32(b)+220))
	jG = *(*int32)(unsafe.Add(a, uint32(b)+216))
	jH = *(*int32)(unsafe.Add(a, uint32(b)+212))
	k = *(*int32)(unsafe.Add(a, uint32(b)+208))
	f = *(*int32)(unsafe.Add(a, uint32(b)+240))
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = dn
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < do {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = do + 1
aK:
	dp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dp {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dp + 1
aL:
	jI = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[27])))
	jJ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(jJ)+76))
	if dr == 0 {
		goto aJ
	}
	jK = m.T0[dr].(func(*base.Module, int32, int32, int32) int32)(m, k, dq, dm)
	a = m.M
	dz = jK
	goto z
w:
	switch l2 + -1 {
	case 0:
		cH = aQ
		goto C
	case 1:
		goto aM
	default:
		goto aw
	}
x:
	gY = m.G1
	gZ = Fn3180(m, l3, l1+l2<<2, b+64, b+208, l2, aR, gY+74495)
	a = m.M
	if gZ < 0 {
		goto l
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if g0 != 0 {
		goto aN
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < b7 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = b7 + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aU
aN:
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if g1 != 0 {
		goto aP
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < b8 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = b8 + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aV
aP:
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if g2 != 0 {
		goto aR
	}
	g3 = m.G5
	b9 = *(*int32)(unsafe.Add(a, uint32(g3)))
	if 1073741823 < b9 {
		goto aS
	}
	g4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(g4))) = b9 + 1
aS:
	g5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = g5
aR:
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if g6 != 0 {
		goto aT
	}
	g7 = m.G5
	ca = *(*int32)(unsafe.Add(a, uint32(g7)))
	if 1073741823 < ca {
		goto aU
	}
	g8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(g8))) = ca + 1
aU:
	g9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = g9
aT:
	ha = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if ha != 0 {
		goto aV
	}
	hb = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[28])))
	cb = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cb {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cb + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = aW
aV:
	hc = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if hc != 0 {
		goto aX
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cc {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cc + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aX
aX:
	hd = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if hd != 0 {
		goto aZ
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cd = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cd {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cd + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = aY
aZ:
	he = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if he != 0 {
		goto a1
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ce = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ce {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ce + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = aZ
a1:
	hf = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if hf != 0 {
		goto a3
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cf = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < cf {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = cf + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = a0
a3:
	hg = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if hg != 0 {
		goto a5
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cg = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < cg {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = cg + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = a1
a5:
	hh = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if hh != 0 {
		goto a7
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ch = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ch {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = ch + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = a2
a7:
	hi = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if hi != 0 {
		goto a9
	}
	hj = m.G5
	ci = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < ci {
		goto ba
	}
	hk = m.G5
	*(*int32)(unsafe.Add(a, uint32(hk))) = ci + 1
ba:
	hl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hl
a9:
	hm = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if hm != 0 {
		goto bb
	}
	hn = m.G5
	cj = *(*int32)(unsafe.Add(a, uint32(hn)))
	if 1073741823 < cj {
		goto bc
	}
	ho = m.G5
	*(*int32)(unsafe.Add(a, uint32(ho))) = cj + 1
bc:
	hp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = hp
bb:
	hq = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if hq != 0 {
		goto bd
	}
	hr = m.G5
	ck = *(*int32)(unsafe.Add(a, uint32(hr)))
	if 1073741823 < ck {
		goto be
	}
	hs = m.G5
	*(*int32)(unsafe.Add(a, uint32(hs))) = ck + 1
be:
	ht = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ht
bd:
	hu = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if hu != 0 {
		goto bf
	}
	hv = m.G5
	cl = *(*int32)(unsafe.Add(a, uint32(hv)))
	if 1073741823 < cl {
		goto bg
	}
	hw = m.G5
	*(*int32)(unsafe.Add(a, uint32(hw))) = cl + 1
bg:
	hx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = hx
bf:
	hy = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if hy != 0 {
		goto bh
	}
	hz = m.G5
	cm = *(*int32)(unsafe.Add(a, uint32(hz)))
	if 1073741823 < cm {
		goto bi
	}
	hA = m.G5
	*(*int32)(unsafe.Add(a, uint32(hA))) = cm + 1
bi:
	hB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = hB
bh:
	hC = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if hC != 0 {
		goto bj
	}
	hD = m.G5
	cn = *(*int32)(unsafe.Add(a, uint32(hD)))
	if 1073741823 < cn {
		goto bk
	}
	hE = m.G5
	*(*int32)(unsafe.Add(a, uint32(hE))) = cn + 1
bk:
	hF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = hF
bj:
	hG = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if hG != 0 {
		goto bl
	}
	hH = m.G5
	co = *(*int32)(unsafe.Add(a, uint32(hH)))
	if 1073741823 < co {
		goto bm
	}
	hI = m.G5
	*(*int32)(unsafe.Add(a, uint32(hI))) = co + 1
bm:
	hJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = hJ
bl:
	hK = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if hK != 0 {
		goto bn
	}
	hL = m.G5
	cp = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < cp {
		goto bo
	}
	hM = m.G5
	*(*int32)(unsafe.Add(a, uint32(hM))) = cp + 1
bo:
	hN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = hN
bn:
	hO = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if hO != 0 {
		goto bp
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	cq = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cq {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = cq + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = a3
bp:
	hP = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if hP != 0 {
		goto br
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	cr = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < cr {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = cr + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = a4
br:
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if hQ != 0 {
		goto bt
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	cs = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cs {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cs + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = a5
bt:
	hR = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if hR != 0 {
		goto bv
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	ct = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ct {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = ct + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = a6
bv:
	hS = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if hS != 0 {
		goto bx
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+56))
	cu = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cu {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = cu + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = a7
bx:
	hT = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if hT != 0 {
		goto bz
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+60))
	cv = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cv {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = cv + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = a8
bz:
	hU = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if hU != 0 {
		goto bB
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+64))
	cw = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cw {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cw + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = a9
bB:
	hV = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if hV != 0 {
		goto bD
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)+68))
	cx = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cx {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cx + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = ba
bD:
	hW = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if hW != 0 {
		goto bF
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)+72))
	cy = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cy {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cy + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = bb
bF:
	hX = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if hX != 0 {
		goto bH
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)+76))
	cz = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cz {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = cz + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = bc
bH:
	hY = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if hY != 0 {
		goto bJ
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)+80))
	cA = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cA {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = cA + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = bd
bJ:
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if hZ != 0 {
		goto bL
	}
	h0 = m.G5
	cB = *(*int32)(unsafe.Add(a, uint32(h0)))
	if 1073741823 < cB {
		goto bM
	}
	h1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(h1))) = cB + 1
bM:
	h2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = h2
bL:
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if h3 != 0 {
		goto bN
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)+84))
	cC = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cC {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = cC + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = be
bN:
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+340))
	if h4 != 0 {
		goto bP
	}
	h5 = m.G12
	cD = *(*int32)(unsafe.Add(a, uint32(h5)))
	if 1073741823 < cD {
		goto bQ
	}
	h6 = m.G12
	*(*int32)(unsafe.Add(a, uint32(h6))) = cD + 1
bQ:
	h7 = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = h7
bP:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if cE != 0 {
		bf = cE
		goto bR
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)+88))
	cF = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cF {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = cF + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = aq
	bf = aq
bR:
	if l2 != 0 {
		au = bf
		goto g
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if h8 != 0 {
		au = bf
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ar + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar + 95378
	h9 = m.G10
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	ib = m.Env.PyErr_Format(m, ia, ar+94797, b+32)
	a = m.M
	goto l
y:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	b6 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < b6 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = b6 + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aT
	goto x
av:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < b5 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = b5 + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aS
	goto y
C:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)))
	cI = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cI {
		cJ = cH
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = cI + 1
	ic = *(*int32)(unsafe.Add(a, uint32(b)+212))
	cJ = ic
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bg
	if cJ != 0 {
		goto bW
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cK {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cK + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bh
bW:
	id = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if id != 0 {
		goto bY
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cL {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cL + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bi
bY:
	ie = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if ie != 0 {
		goto b0
	}
	ig = m.G5
	cM = *(*int32)(unsafe.Add(a, uint32(ig)))
	if 1073741823 < cM {
		goto b1
	}
	ih = m.G5
	*(*int32)(unsafe.Add(a, uint32(ih))) = cM + 1
b1:
	ii = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ii
b0:
	ij = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if ij != 0 {
		goto b2
	}
	ik = m.G5
	cN = *(*int32)(unsafe.Add(a, uint32(ik)))
	if 1073741823 < cN {
		goto b3
	}
	il = m.G5
	*(*int32)(unsafe.Add(a, uint32(il))) = cN + 1
b3:
	im = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = im
b2:
	in = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if in != 0 {
		goto b4
	}
	io = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[28])))
	cO = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < cO {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = cO + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bj
b4:
	ip = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if ip != 0 {
		goto b6
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < cP {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = cP + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bk
b6:
	iq = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if iq != 0 {
		goto b8
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cQ = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cQ {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cQ + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bl
b8:
	ir = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if ir != 0 {
		goto ca
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cR = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cR {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = cR + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bm
ca:
	is = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if is != 0 {
		goto cc
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cS = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < cS {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = cS + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bn
cc:
	it = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if it != 0 {
		goto ce
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cT = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < cT {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = cT + 1
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bo
ce:
	iu = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if iu != 0 {
		goto cg
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cU = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cU {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cU + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bp
cg:
	iv = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if iv != 0 {
		goto ci
	}
	iw = m.G5
	cV = *(*int32)(unsafe.Add(a, uint32(iw)))
	if 1073741823 < cV {
		goto cj
	}
	ix = m.G5
	*(*int32)(unsafe.Add(a, uint32(ix))) = cV + 1
cj:
	iy = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = iy
ci:
	iz = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if iz != 0 {
		goto ck
	}
	iA = m.G5
	cW = *(*int32)(unsafe.Add(a, uint32(iA)))
	if 1073741823 < cW {
		goto cl
	}
	iB = m.G5
	*(*int32)(unsafe.Add(a, uint32(iB))) = cW + 1
cl:
	iC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = iC
ck:
	iD = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if iD != 0 {
		goto cm
	}
	iE = m.G5
	cX = *(*int32)(unsafe.Add(a, uint32(iE)))
	if 1073741823 < cX {
		goto cn
	}
	iF = m.G5
	*(*int32)(unsafe.Add(a, uint32(iF))) = cX + 1
cn:
	iG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = iG
cm:
	iH = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if iH != 0 {
		goto co
	}
	iI = m.G5
	cY = *(*int32)(unsafe.Add(a, uint32(iI)))
	if 1073741823 < cY {
		goto cp
	}
	iJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(iJ))) = cY + 1
cp:
	iK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = iK
co:
	iL = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if iL != 0 {
		goto cq
	}
	iM = m.G5
	cZ = *(*int32)(unsafe.Add(a, uint32(iM)))
	if 1073741823 < cZ {
		goto cr
	}
	iN = m.G5
	*(*int32)(unsafe.Add(a, uint32(iN))) = cZ + 1
cr:
	iO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = iO
cq:
	iP = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if iP != 0 {
		goto cs
	}
	iQ = m.G5
	c0 = *(*int32)(unsafe.Add(a, uint32(iQ)))
	if 1073741823 < c0 {
		goto ct
	}
	iR = m.G5
	*(*int32)(unsafe.Add(a, uint32(iR))) = c0 + 1
ct:
	iS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = iS
cs:
	iT = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if iT != 0 {
		goto cu
	}
	iU = m.G5
	c1 = *(*int32)(unsafe.Add(a, uint32(iU)))
	if 1073741823 < c1 {
		goto cv
	}
	iV = m.G5
	*(*int32)(unsafe.Add(a, uint32(iV))) = c1 + 1
cv:
	iW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = iW
cu:
	iX = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if iX != 0 {
		goto cw
	}
	iY = m.G5
	c2 = *(*int32)(unsafe.Add(a, uint32(iY)))
	if 1073741823 < c2 {
		goto cx
	}
	iZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(iZ))) = c2 + 1
cx:
	i0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = i0
cw:
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if i1 != 0 {
		goto cy
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)+40))
	c3 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < c3 {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = c3 + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = bq
cy:
	i2 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if i2 != 0 {
		goto cA
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)+44))
	c4 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < c4 {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = c4 + 1
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = br
cA:
	i3 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if i3 != 0 {
		goto cC
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)+48))
	c5 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < c5 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = c5 + 1
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bs
cC:
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if i4 != 0 {
		goto cE
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)+52))
	c6 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < c6 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = c6 + 1
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = bt
cE:
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if i5 != 0 {
		goto cG
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d)+56))
	c7 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < c7 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = c7 + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bu
cG:
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if i6 != 0 {
		goto cI
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)+60))
	c8 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < c8 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = c8 + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bv
cI:
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if i7 != 0 {
		goto cK
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)+64))
	c9 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < c9 {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = c9 + 1
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = bw
cK:
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if i8 != 0 {
		goto cM
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)+68))
	da = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < da {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = da + 1
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = bx
cM:
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if i9 != 0 {
		goto cO
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)+72))
	db = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < db {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = db + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = by
cO:
	ja = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if ja != 0 {
		goto cQ
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)+76))
	dc = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < dc {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = dc + 1
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = bz
cQ:
	jb = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if jb != 0 {
		goto cS
	}
	bA = *(*int32)(unsafe.Add(a, uint32(d)+80))
	dd = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < dd {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = dd + 1
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = bA
cS:
	jc = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if jc != 0 {
		goto cU
	}
	jd = m.G5
	de = *(*int32)(unsafe.Add(a, uint32(jd)))
	if 1073741823 < de {
		goto cV
	}
	je = m.G5
	*(*int32)(unsafe.Add(a, uint32(je))) = de + 1
cV:
	jf = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = jf
cU:
	jg = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if jg != 0 {
		goto cW
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)+84))
	df = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < df {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = df + 1
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = bB
cW:
	jh = *(*int32)(unsafe.Add(a, uint32(b)+340))
	if jh != 0 {
		goto cY
	}
	ji = m.G12
	dg = *(*int32)(unsafe.Add(a, uint32(ji)))
	if 1073741823 < dg {
		goto cZ
	}
	jj = m.G12
	*(*int32)(unsafe.Add(a, uint32(jj))) = dg + 1
cZ:
	jk = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = jk
cY:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if dh != 0 {
		au = dh
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+88))
	di = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < di {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = di + 1
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = at
	au = at
	goto g
aM:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cG {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = cG + 1
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = as
	cH = as
	goto C
ax:
	ds = N + 7675
	goto ay
az:
	dt = 1
	goto aA
aB:
	du = N + 95378
	goto aC
aF:
	jQ = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[29])))
	jR = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(jR)+76))
	if dC == 0 {
		goto c2
	}
	jS = m.T0[dC].(func(*base.Module, int32, int32, int32) int32)(m, k, dB, dl)
	a = m.M
	dD = jS
c3:
	bD = 0
	if bD <= dD {
		goto c4
	}
	V = bD
	W = 552
	goto d
c2:
	jT = m.Env.PyObject_SetAttr(m, k, dB, dl)
	a = m.M
	dD = jT
	goto c3
c4:
	dE = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[30])))
	bE = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[31])))
	jV = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, jU, bE, jV)
	a = m.M
	if aa == 0 {
		goto c5
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aa)))
	if dF < 1073741824 {
		goto c6
	}
	if Z != aa {
		goto u
	}
e:
	ki = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[32])))
	kj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(kj)+76))
	if ek == 0 {
		goto c7
	}
	kk = m.T0[ek].(func(*base.Module, int32, int32, int32) int32)(m, k, ej, Z)
	a = m.M
	el = kk
c8:
	em = 0
	if em <= el {
		goto c9
	}
	V = em
	W = 559
	goto d
D:
	V = bD
	W = 553
	goto d
E:
	V = 0
	W = 554
	goto d
F:
	b2 = 0
	l = A
	p = b2
	q = f
	n = b2
	r = b2
	s = e
	y = 556
	goto b
G:
	al = 0
	am = f
	an = eu
	ao = e
	ap = gv
	goto f
H:
	gu = 0
	l = gu
	p = gp
	q = gq
	n = gr
	r = gu
	s = gs
	y = gt
	goto b
u:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = dJ
	dK = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[30])))
	bH = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[33])))
	j1 = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, j0, bH, j1)
	a = m.M
	if ac == dJ {
		goto da
	}
	dL = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dL {
		C = ac
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = dL + 1
	C = ac
I:
	j5 = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[34])))
	j6 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(j6)+72))
	if dP == 0 {
		goto db
	}
	j7 = m.T0[dP].(func(*base.Module, int32, int32) int32)(m, C, dO)
	a = m.M
	A = j7
dc:
	dQ = 554
	if A != 0 {
		goto dd
	}
	gp = 0
	gq = f
	gr = C
	gs = e
	gt = dQ
	goto H
J:
	if 1073741823 < bG {
		goto K
	}
	dI = bG + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dI
	if dI != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	if Z != ab {
		goto u
	}
	goto e
c5:
	dH = m.Env.PyErr_Occurred(m)
	a = m.M
	if dH == 0 {
		goto de
	}
	jW = m.G15
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	jY = m.Env.PyErr_GivenExceptionMatches(m, dH, jX)
	a = m.M
	if jY == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
de:
	bF = Fn3126(m, bE)
	a = m.M
	if bF == 0 {
		goto D
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = jZ
	ab = bF
	goto J
c6:
	dG = dF + 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dG
	bG = dG
	ab = aa
	goto J
K:
	if Z == ab {
		goto e
	}
	goto u
da:
	dM = m.Env.PyErr_Occurred(m)
	a = m.M
	if dM == 0 {
		goto df
	}
	j2 = m.G15
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	j4 = m.Env.PyErr_GivenExceptionMatches(m, dM, j3)
	a = m.M
	if j4 == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
df:
	dN = Fn3126(m, bH)
	a = m.M
	if dN == 0 {
		goto E
	}
	C = dN
	goto I
db:
	j8 = m.Env.PyObject_GetAttr(m, C, dO)
	a = m.M
	A = j8
	goto dc
dd:
	dR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dR {
		goto L
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dS
	if dS != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
L:
	dT = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[30])))
	bI = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[35])))
	ka = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, j9, bI, ka)
	a = m.M
	if ad == 0 {
		goto dg
	}
	dU = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dU {
		I = ad
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = dU + 1
	I = ad
M:
	ke = *(*int32)(unsafe.Add(a, uint32(A)+4))
	kf = m.G21
	if ke == kf {
		goto dh
	}
	O = A
	d1 = 0
	d2 = b + 64 | 4
	d3 = -2147483647
di:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	bK = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kg
	kh = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = kh
	ae = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = ae
	if ae == 0 {
		ee = O
		ef = I
		goto dj
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < d4 {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = d4 + 1
dk:
	ay = m.Env.PyObject_Vectorcall(m, O, d2, d3, ae)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if az == 0 {
		goto v
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < d5 {
		goto v
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = d6
	if d6 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = 0
	d7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < d7 {
		goto N
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = d8
	if d8 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
N:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+360))
	d9 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < d9 {
		goto O
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = ea
	if ea != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
O:
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ec {
		goto P
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ed
	if ed != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
P:
	if ay != 0 {
		goto dl
	}
	ee = 0
	ef = eb
dj:
	eg = 0
	l = ee
	p = eg
	q = f
	n = ef
	r = eg
	s = e
	y = dQ
	goto b
dg:
	dV = m.Env.PyErr_Occurred(m)
	a = m.M
	if dV == 0 {
		goto dm
	}
	kb = m.G15
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	kd = m.Env.PyErr_GivenExceptionMatches(m, dV, kc)
	a = m.M
	if kd == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dm:
	dW = Fn3126(m, bI)
	a = m.M
	if dW == 0 {
		goto F
	}
	I = dW
	goto M
dh:
	ax = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = ax
	bJ = *(*int32)(unsafe.Add(a, uint32(A)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dX {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = dX + 1
dn:
	dY = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < dY {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = dY + 1
do:
	dZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dZ {
		goto Q
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = d0
	if d0 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Q:
	O = bJ
	d1 = ax
	d2 = b + 64
	d3 = 2
	goto di
dl:
	eh = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eh {
		goto e
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ei
	if ei != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto e
c7:
	kl = m.Env.PyObject_SetAttr(m, k, ej, Z)
	a = m.M
	el = kl
	goto c8
c9:
	km = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[39])))
	kn = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(kn)+76))
	if eo == 0 {
		goto dp
	}
	ko = m.T0[eo].(func(*base.Module, int32, int32, int32) int32)(m, k, en, dj)
	a = m.M
	ep = ko
dq:
	eq = 0
	if eq <= ep {
		goto dr
	}
	V = eq
	W = 560
	goto d
dp:
	kp = m.Env.PyObject_SetAttr(m, k, en, dj)
	a = m.M
	ep = kp
	goto dq
dr:
	kq = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[40])))
	kr = *(*int32)(unsafe.Add(a, uint32(k)+4))
	es = *(*int32)(unsafe.Add(a, uint32(kr)+76))
	if es == 0 {
		goto ds
	}
	ks = m.T0[es].(func(*base.Module, int32, int32, int32) int32)(m, k, er, dk)
	a = m.M
	et = ks
dt:
	eu = 0
	if eu <= et {
		goto du
	}
	gv = 561
	goto G
ds:
	kt = m.Env.PyObject_SetAttr(m, k, er, dk)
	a = m.M
	et = kt
	goto dt
du:
	c = m.Env.X_PyDict_NewPresized(m, int32(20))
	a = m.M
	if c == 0 {
		gv = 563
		goto G
	}
	ku = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[41])))
	kw = m.Env.PyDict_SetItem(m, c, kv, jH)
	a = m.M
	if 0 <= kw {
		goto dv
	}
	gl = 0
dw:
	t = f
	u = 0
	o = c
	v = gl
	w = e
	x = 563
c:
	gm = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gm {
		goto R
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gn
	if gn != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
R:
	gp = v
	gq = t
	gr = u
	gs = w
	gt = x
	goto H
dv:
	ev = 0
	kx = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[42])))
	kz = m.Env.PyDict_SetItem(m, c, ky, jG)
	a = m.M
	if kz < ev {
		h = ev
		goto a
	}
	ew = 0
	kA = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[43])))
	kC = m.Env.PyDict_SetItem(m, c, kB, z)
	a = m.M
	if kC < ew {
		h = ew
		goto a
	}
	ex = 0
	kD = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[44])))
	kF = m.Env.PyDict_SetItem(m, c, kE, jD)
	a = m.M
	if kF < ex {
		h = ex
		goto a
	}
	ey = 0
	kG = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[45])))
	kI = m.Env.PyDict_SetItem(m, c, kH, jC)
	a = m.M
	if kI < ey {
		h = ey
		goto a
	}
	ez = 0
	kJ = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[46])))
	kL = m.Env.PyDict_SetItem(m, c, kK, jm)
	a = m.M
	if kL < ez {
		h = ez
		goto a
	}
	eA = 0
	kM = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[47])))
	kO = m.Env.PyDict_SetItem(m, c, kN, jB)
	a = m.M
	if kO < eA {
		h = eA
		goto a
	}
	eB = 0
	kP = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[48])))
	kR = m.Env.PyDict_SetItem(m, c, kQ, jA)
	a = m.M
	if kR < eB {
		h = eB
		goto a
	}
	eC = 0
	kS = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[49])))
	kU = m.Env.PyDict_SetItem(m, c, kT, jz)
	a = m.M
	if kU < eC {
		h = eC
		goto a
	}
	eD = 0
	kV = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[50])))
	kX = m.Env.PyDict_SetItem(m, c, kW, jy)
	a = m.M
	if kX < eD {
		h = eD
		goto a
	}
	eE = 0
	kY = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[51])))
	k0 = m.Env.PyDict_SetItem(m, c, kZ, jx)
	a = m.M
	if k0 < eE {
		h = eE
		goto a
	}
	eF = 0
	k1 = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[52])))
	k3 = m.Env.PyDict_SetItem(m, c, k2, jw)
	a = m.M
	if k3 < eF {
		h = eF
		goto a
	}
	eG = 0
	k4 = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[53])))
	k6 = m.Env.PyDict_SetItem(m, c, k5, jv)
	a = m.M
	if k6 < eG {
		h = eG
		goto a
	}
	eH = 0
	k7 = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[54])))
	k9 = m.Env.PyDict_SetItem(m, c, k8, jt)
	a = m.M
	if k9 < eH {
		h = eH
		goto a
	}
	eI = 0
	la = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[55])))
	lc = m.Env.PyDict_SetItem(m, c, lb, js)
	a = m.M
	if lc < eI {
		h = eI
		goto a
	}
	eJ = 0
	ld = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[56])))
	lf = m.Env.PyDict_SetItem(m, c, le, jr)
	a = m.M
	if lf < eJ {
		h = eJ
		goto a
	}
	eK = 0
	lg = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[57])))
	li = m.Env.PyDict_SetItem(m, c, lh, jq)
	a = m.M
	if li < eK {
		h = eK
		goto a
	}
	eL = 0
	lj = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[58])))
	ll = m.Env.PyDict_SetItem(m, c, lk, jp)
	a = m.M
	if ll < eL {
		h = eL
		goto a
	}
	eM = 0
	lm = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[59])))
	lo = m.Env.PyDict_SetItem(m, c, ln, jo)
	a = m.M
	if lo < eM {
		h = eM
		goto a
	}
	eN = 0
	lp = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[60])))
	lr = m.Env.PyDict_SetItem(m, c, lq, jn)
	a = m.M
	if lr < eN {
		h = eN
		goto a
	}
	ls = m.G5
	if av == ls {
		goto h
	}
	lt = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[33])))
	F = Fn3105(m, lu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = F
	eO = 585
	bM = 0
	if F == bM {
		goto S
	}
	lv = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[34])))
	lw = *(*int32)(unsafe.Add(a, uint32(F)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(lw)+72))
	if eQ == 0 {
		goto dx
	}
	lx = m.T0[eQ].(func(*base.Module, int32, int32) int32)(m, F, eP)
	a = m.M
	B = lx
dy:
	if B == 0 {
		goto S
	}
	eR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eR {
		goto T
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eS
	if eS != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
T:
	lz = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[35])))
	bN = Fn3105(m, lA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = bN
	if bN != 0 {
		goto dz
	}
	l = 0
	p = c
	q = f
	n = B
	r = bM
	s = e
	y = 587
	goto b
a:
	gl = h
	goto dw
S:
	al = c
	am = f
	an = bM
	ao = e
	ap = eO
	goto f
h:
	fb = 0
	lF = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[61])))
	lH = m.Env.PyDict_SetItem(m, c, lG, jl)
	a = m.M
	if fb <= lH {
		goto dA
	}
	al = c
	am = f
	an = fb
	ao = e
	ap = 590
	goto f
dx:
	ly = m.Env.PyObject_GetAttr(m, F, eP)
	a = m.M
	B = ly
	goto dy
dz:
	lB = *(*int32)(unsafe.Add(a, uint32(B)+4))
	lC = m.G21
	if lB == lC {
		goto dB
	}
	aA = 0
	P = B
	eX = b + 64 | 4
	eY = -2147483647
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bN
	bQ = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lD
	lE = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = lE
	af = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = af
	if af == 0 {
		e7 = aA
		e8 = P
		goto dD
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eZ {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = eZ + 1
dE:
	aB = m.Env.PyObject_Vectorcall(m, P, eX, eY, af)
	a = m.M
	Fn3094(m, aA)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(b)+360))
	e0 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < e0 {
		goto U
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = e1
	if e1 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 0
	bS = *(*int32)(unsafe.Add(a, uint32(b)+364))
	e2 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < e2 {
		goto V
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = e3
	if e3 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = 0
	e4 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < e4 {
		goto W
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = e5
	if e5 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
W:
	if aB != 0 {
		goto dF
	}
	e6 = 0
	e7 = e6
	e8 = e6
dD:
	l = e7
	p = c
	q = f
	n = e8
	r = 0
	s = e
	y = eO
	goto b
dB:
	bO = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(B)+12))
	eT = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < eT {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = eT + 1
dG:
	eU = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < eU {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = eU + 1
dH:
	eV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eV {
		goto X
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eW
	if eW != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
X:
	aA = bP
	P = bO
	eX = b + 64
	eY = 2
	goto dC
dF:
	e9 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < e9 {
		goto h
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fa
	if fa != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	goto h
dA:
	fc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fc {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fc + 1
dI:
	lI = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[31])))
	Q = Fn3105(m, lJ)
	a = m.M
	if Q != 0 {
		goto dJ
	}
	b1 = 0
Y:
	t = f
	u = b1
	o = e
	v = c
	w = e
	x = 591
	goto c
dJ:
	fd = Fn3181(m, e, Q)
	a = m.M
	if fd < 0 {
		b1 = Q
		goto Y
	}
	fe = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fe {
		goto Z
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ff
	if ff != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Z:
	if fd != 0 {
		goto dK
	}
	fg = 0
	lK = m.G5
	fh = Fn3181(m, e, lK)
	a = m.M
	if fh < fg {
		b1 = fg
		goto Y
	}
	fi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fi {
		goto aa
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fj
	if fj != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aa:
	if fh != 0 {
		goto i
	}
	g = e
j:
	fp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fp {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = fp + 1
dL:
	lN = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[31])))
	R = Fn3105(m, lO)
	a = m.M
	if R != 0 {
		goto dM
	}
	b0 = 0
ab:
	t = f
	u = b0
	o = f
	v = c
	w = g
	x = 593
	goto c
i:
	lL = *(*int32)(unsafe.Add(a, uint32(z)+4))
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(lL)+87)))
	if lM&16 != 0 {
		goto dN
	}
	g = e
	goto j
dK:
	fk = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fk {
		goto i
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fl
	if fl != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto i
dN:
	fm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fm {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = fm + 1
dO:
	fn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fn {
		g = z
		goto j
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fo
	if fo != 0 {
		g = z
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = z
	goto j
dM:
	fq = Fn3181(m, f, R)
	a = m.M
	if fq < 0 {
		b0 = R
		goto ab
	}
	fr = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fr {
		goto ac
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fs
	if fs != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ac:
	if fq != 0 {
		goto dP
	}
	ft = 0
	lP = m.G5
	fu = Fn3181(m, f, lP)
	a = m.M
	if fu < ft {
		b0 = ft
		goto ab
	}
	fv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fv {
		goto ad
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fw
	if fw != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ad:
	if fu != 0 {
		goto k
	}
	i = f
dQ:
	j = m.Env.PyDict_New(m)
	a = m.M
	if j != 0 {
		goto dR
	}
	gw = c
	gx = i
	gy = g
	gz = 597
	goto aG
k:
	fz = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fz {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = fz + 1
dS:
	fA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fA {
		goto ae
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fB
	if fB != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ae:
	i = z
	goto dQ
dP:
	fx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fx {
		goto k
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fy
	if fy != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto k
dR:
	fC = 0
	S = 597
	lQ = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[63])))
	lS = m.Env.PyDict_SetItem(m, j, lR, jF)
	a = m.M
	if !(fC <= lS) {
		t = i
		u = fC
		o = j
		v = c
		w = g
		x = S
		goto c
	}
	fD = 0
	lT = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[64])))
	lV = m.Env.PyDict_SetItem(m, j, lU, jE)
	a = m.M
	if !(fD <= lV) {
		t = i
		u = fD
		o = j
		v = c
		w = g
		x = S
		goto c
	}
	fE = 0
	lW = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[65])))
	lY = m.Env.PyDict_SetItem(m, j, lX, i)
	a = m.M
	if !(fE <= lY) {
		t = i
		u = fE
		o = j
		v = c
		w = g
		x = S
		goto c
	}
	fF = 0
	lZ = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[66])))
	l5 = m.Env.PyDict_SetItem(m, j, l4, g)
	a = m.M
	if !(fF <= l5) {
		t = i
		u = fF
		o = j
		v = c
		w = g
		x = S
		goto c
	}
	fG = 0
	l6 = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[67])))
	l8 = m.Env.PyDict_SetItem(m, j, l7, ju)
	a = m.M
	if !(fG <= l8) {
		t = i
		u = fG
		o = j
		v = c
		w = g
		x = S
		goto c
	}
	bT = 0
	l9 = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[68])))
	mb = m.Env.PyDict_SetItem(m, j, ma, au)
	a = m.M
	if !(bT <= mb) {
		t = i
		u = bT
		o = j
		v = c
		w = g
		x = S
		goto c
	}
	aC = Fn3182(m, c, j)
	a = m.M
	if aC == 0 {
		t = i
		u = bT
		o = j
		v = c
		w = g
		x = 595
		goto c
	}
	fH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fH {
		goto af
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fI
	if fI != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
af:
	fJ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fJ {
		goto ag
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fK
	if fK != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ag:
	mc = m.G12
	if E == mc {
		goto ah
	}
	md = m.G11
	if E == md {
		goto ah
	}
	me = m.G5
	if E != me {
		goto dT
	}
ah:
	mf = m.G12
	fN = base.B2i32(E == mf)
dU:
	if fN == 0 {
		goto dV
	}
	fO = *(*int32)(unsafe.Add(a, uint32(E)))
	if fO < 1073741824 {
		fQ = fO
		bU = E
		goto ai
	}
	J = E
aj:
	fR = 0
	mg = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[69])))
	mi = m.Env.PyDict_SetItem(m, c, mh, J)
	a = m.M
	if fR <= mi {
		goto dW
	}
	l = 0
	p = c
	q = i
	n = J
	r = fR
	s = g
	y = 605
	goto b
dT:
	fL = 0
	fM = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if fL <= fM {
		fN = fM
		goto dU
	}
	al = c
	am = i
	an = fL
	ao = g
	ap = 605
	goto f
ai:
	*(*int32)(unsafe.Add(a, uint32(bU))) = fQ + 1
	J = bU
	goto aj
dV:
	fP = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fP {
		J = av
		goto aj
	}
	fQ = fP
	bU = av
	goto ai
dW:
	fS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fS {
		goto ak
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fT
	if fT != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ak:
	ag = 0
	D = m.Env.PyDict_New(m)
	a = m.M
	if D == ag {
		bY = ag
		aG = ag
		bZ = ag
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = 0
	mj = m.Env.PyDict_Size(m, c)
	a = m.M
	fU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fU {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fU + 1
dX:
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = bV
	ah = bV
	ai = bV
am:
	fV = 1
	mk = Fn3183(m, c, mj, b+356, b+364, b+360, fV)
	a = m.M
	switch mk + fV {
	case 0:
		bY = ah
		aG = c
		bZ = ai
		goto al
	case 1:
		goto dY
	default:
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+364))
	Fn3094(m, ai)
	a = m.M
	fW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = fW
	aj = *(*int32)(unsafe.Add(a, uint32(b)+360))
	Fn3094(m, ah)
	a = m.M
	ml = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[31])))
	T = Fn3105(m, mm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = T
	if T == fW {
		goto dZ
	}
	fX = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fX {
		goto an
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fY
	if fY != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 0
	if aj == T {
		ah = aj
		ai = aD
		goto am
	}
	mn = m.Env.PyDict_SetItem(m, D, aD, aj)
	a = m.M
	if mn == 0 {
		ah = aj
		ai = aD
		goto am
	}
dZ:
	bY = aj
	aG = c
	bZ = aD
al:
	Fn3094(m, bZ)
	a = m.M
	Fn3094(m, bY)
	a = m.M
	gj = 607
	gk = 0
	if aG == gk {
		l = gk
		p = c
		q = i
		n = D
		r = ag
		s = g
		y = gj
		goto b
	}
	t = i
	u = D
	o = aG
	v = c
	w = g
	x = gj
	goto c
dY:
	fZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fZ {
		goto ao
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = f0
	if f0 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ao:
	Fn3094(m, ai)
	a = m.M
	Fn3094(m, ah)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = G
	if G != 0 {
		goto d0
	}
	mo = m.G1
	mp = m.G6
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	m.Env.PyErr_SetString(m, mq, mo+45664)
	a = m.M
	bW = 0
	bX = 609
ap:
	l = bW
	p = c
	q = i
	n = 0
	r = D
	s = g
	y = bX
	goto b
d0:
	f1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < f1 {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = f1 + 1
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	mr = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	H = Fn3120(m, ms, b+68, -2147483646)
	a = m.M
	f2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < f2 {
		goto aq
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = f3
	if f3 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aq:
	f4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = f4
	aE = 609
	if H == f4 {
		bW = ak
		bX = aE
		goto ap
	}
	mt = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[71])))
	mu = *(*int32)(unsafe.Add(a, uint32(H)+4))
	f6 = *(*int32)(unsafe.Add(a, uint32(mu)+72))
	if f6 == 0 {
		goto d2
	}
	mv = m.T0[f6].(func(*base.Module, int32, int32) int32)(m, H, f5)
	a = m.M
	K = mv
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = K
	if K != 0 {
		goto d4
	}
	l = ak
	p = c
	q = i
	n = H
	r = D
	s = g
	y = aE
	goto b
d2:
	mw = m.Env.PyObject_GetAttr(m, H, f5)
	a = m.M
	K = mw
	goto d3
d4:
	f7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < f7 {
		goto ar
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = f8
	if f8 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ar:
	U = m.Env.PyDict_Copy(m, D)
	a = m.M
	if U == 0 {
		bW = ak
		bX = aE
		goto ap
	}
	mx = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[72])))
	aF = Fn3184(m, K, my, U)
	a = m.M
	if aF == 0 {
		l = ak
		p = c
		q = i
		n = U
		r = D
		s = g
		y = aE
		goto b
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < f9 {
		goto as
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ga
	if ga != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 0
	gb = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gb {
		goto at
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gc
	if gc != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
at:
	gd = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < gd {
		goto au
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ge
	if ge != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
au:
	gf = m.G5
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < gg {
		gi = gf
		goto d5
	}
	gh = m.G5
	*(*int32)(unsafe.Add(a, uint32(gh))) = gg + 1
	gi = gh
d5:
	aJ = gi
	aK = c
	aL = i
	aM = D
	aN = g
	goto aH
}
func Fn4691(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cT, hG, b, hH, cd, ce, cU, hI, hJ, ab, bh, hK, hL, hM, bi, cV int32
	var c, bj, hN, cW, hO, cX, hP, bk, hQ, hR, hS, cY, cZ, hT, O, cf int32
	var c0, hU, hV, c1, hW, hX, hY, h, c2, c3, c4, hZ, c5, h0, h1, h2 int32
	var cg, h3, h4, c6, c7, h5, ch, ac, c8, h6, c9, da, db, h7, h8, ci int32
	var cj, dc, dd, h9, au, V, de, ad, df, dg, ck, d, i, B, j, k int32
	var l, t, dh, n, cl, ia, ib, bl, di, dj, dk, x, dl, dm, P, dn int32
	var do, dp, dq, ic, id, dr, ie, ig, ih, u, ds, ii, ij, dt, du, dv int32
	var bm, ik, dw, il, bn, cm, bo, bp, dx, bq, br, aW, o, Q, v, p int32
	var f, ae, im, in, dy, io, cn, dz, co, dA, dB, cp, bs, cq, dC, ip int32
	var iq, ir, dD, dE, cr, dF, is, cs, it, aX, dG, dH, iu, iv, iw, dI int32
	var R, ix, dJ, iy, dK, iz, iA, C, av, dL, dM, y, dN, dO, iB, iC int32
	var aw, dP, dQ, dR, iD, iE, iF, dS, dT, ct, iG, iH, iI, iJ, iK, iL int32
	var dU, dV, iM, iN, bt, bu, dW, dX, dY, dZ, ax, aY, d0, d1, ay, d2 int32
	var d3, d4, d5, d6, d7, bv, iO, d8, iP, d9, iQ, iR, af, ea, iS, eb int32
	var ec, ed, ee, iT, cu, ef, eg, eh, q, ei, ej, ek, el, iU, iV, em int32
	var iW, iX, iY, e, en, iZ, i0, eo, i1, i2, i3, az, ep, i4, eq, er int32
	var es, et, eu, ev, aZ, ew, ex, ey, ez, i5, i6, g, eA, eB, cv, i7 int32
	var i8, i9, ja, eC, eD, eE, ag, eF, eG, eH, jb, cw, jc, a0, eI, eJ int32
	var jd, je, jf, eK, S, jg, eL, jh, eM, ji, jj, T, eN, eO, eP, jk int32
	var jl, cx, cy, eQ, eR, eS, eT, eU, a1, aA, eV, eW, jm, eX, eY, eZ int32
	var e0, U, jn, jo, jp, jq, e1, e2, e3, e4, e5, jr, e6, js, e7, a2 int32
	var z, jt, a3, ju, jv, jw, cz, jx, jy, jz, jA, jB, jC, jD, jE, e8 int32
	var e9, r, fa, fb, a4, s, fc, fd, jF, jG, jH, jI, fe, ff, fg, fh int32
	var jJ, cA, jK, a5, fi, fj, jL, jM, jN, fk, cB, ah, jO, fl, jP, fm int32
	var jQ, jR, ai, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, bw, jS, jT int32
	var jU, fx, cC, bx, a6, jV, fy, fz, fA, fB, by, jW, fC, fD, jX, cD int32
	var fE, cE, jY, bz, D, fF, bA, aj, bB, fG, fH, jZ, bC, fI, bD, bE int32
	var bF, j0, fJ, j1, fK, j2, fL, j3, cF, cG, cH, cI, fM, j4, fN, fO int32
	var j5, fP, W, j6, j7, cJ, fQ, fR, fS, fT, bG, fU, fV, j8, j9, fW int32
	var ka, kb, kc, ak, kd, ke, cK, fX, fY, fZ, f0, f1, f2, kf, cL, kg int32
	var a7, f3, f4, kh, ki, kj, f5, cM, al, kk, f6, kl, f7, km, kn, w int32
	var f8, f9, am, ko, ga, kp, gb, kq, kr, gc, ks, kt, ku, kv, gd, cN int32
	var ge, gf, gg, gh, a8, cO, kw, cP, gi, gj, kx, gk, gl, gm, ky, gn int32
	var kz, gp, kA, kB, X, cQ, bH, kC, gq, kD, kE, kF, kG, kH, Y, gr int32
	var gs, cR, E, bI, kI, kJ, kK, A, gt, gu, gv, kL, gw, kM, gx, kN int32
	var kO, an, kP, kQ, Z, gy, kR, kS, a9, gz, gA, gB, gC, gD, gE, gF int32
	var cS, gG, gH, gI, gJ, gK, gL, gM, aa, gN, gO, gP, gQ, gR, ba, bb int32
	var bc, gS, gT, gU, gV, bd, gW, gX, bJ, bK, bL, bM, bN, gY, bO, bP int32
	var bQ, bR, gZ, F, G, H, I, J, K, L, N, g0, g1, g2, g3, g4 int32
	var g5, g6, g7, g8, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, g9, ha, be, ao, bS, bT, bU, bV, bW, bX, bY, bZ, b0, hb, ap int32
	var b1, b2, aq, b3, b4, b5, b6, b7, ar, b8, as, b9, hc, hd, ca, he int32
	var hf, cb, hg, hh, hi, hj, hk, hl, hm, hn, ho, aO, aP, aQ, at, aR int32
	var aS, aT, aU, aV, hp, hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA int32
	var hB, hC, cc, hD, hE, hF, bf, bg int32
	var kT int64
	_, _, _, _, _ = hM, hS, h2, jX, kF
	cT = 0
	hG = m.G0
	b = hG - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cT
	hH = m.G1
	kT = *(*int64)(unsafe.Add(a, uint32(hH)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = kT
	if l3 == cT {
		goto X
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cd < 0 {
		goto d
	}
	if cd == 0 {
		goto X
	}
	switch l2 {
	case 0:
		goto Y
	case 1:
		goto ba
	default:
	}
bb:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	bk = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bk + 19139
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bk + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bk + 95378
	hQ = m.G10
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hS = m.Env.PyErr_Format(m, hR, bk+94797, b+32)
	a = m.M
d:
	hF = m.G1
	Fn4470(m, hF+19114, 298, hF+1187)
	a = m.M
	bf = 0
	bg = b
h:
	m.G0 = bg + 128
	return bf
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = O
	cf = 0
	if O == cf {
		be = cf
		goto i
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	hU = m.G9
	hV = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[74])))
	if c0 == hU {
		goto bc
	}
	hW = m.G32
	if c0 != hW {
		goto bd
	}
bc:
	hX = Fn4655(m, O, c1)
	a = m.M
	h = hX
be:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	if h == 0 {
		be = cf
		goto i
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < c2 {
		goto aa
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = c3
	if c3 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aa:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c4
	hZ = m.G5
	if h != hZ {
		goto bf
	}
	c5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = c5 + 18391
	h0 = m.G4
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	h2 = m.Env.PyErr_Format(m, h1, c5+95018, b)
	a = m.M
	be = c4
i:
	ao = 0
	bS = ao
	bT = ao
	bU = ao
	bV = ao
	bW = ao
	bX = 299
	bY = be
	bZ = ao
	b0 = ao
o:
	hb = 0
	ap = hb
	b1 = bS
	b2 = bT
	aq = b
	b3 = bU
	b4 = bV
	b5 = bW
	b6 = bX
	b7 = bY
	ar = bZ
	b8 = b0
	as = hb
p:
	b9 = *(*int32)(unsafe.Add(a, uint32(aq)+96))
	if b9 == 0 {
		goto q
	}
	hc = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < hc {
		goto q
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = hd
	if hd != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
q:
	ca = *(*int32)(unsafe.Add(a, uint32(aq)+92))
	if ca == 0 {
		goto r
	}
	he = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < he {
		goto r
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = hf
	if hf != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
r:
	cb = *(*int32)(unsafe.Add(a, uint32(aq)+88))
	if cb == 0 {
		goto s
	}
	hg = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < hg {
		goto s
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = hh
	if hh != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
s:
	if ar == 0 {
		goto t
	}
	hi = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hi {
		goto t
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hj
	if hj != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
t:
	if as == 0 {
		goto u
	}
	hk = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hk {
		goto u
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hl
	if hl != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
u:
	if ap == 0 {
		goto v
	}
	hm = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hm {
		goto v
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hn
	if hn != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
v:
	ho = m.G1
	Fn4470(m, ho+19114, b6, ho+1187)
	a = m.M
	aO = 0
	aP = b1
	aQ = b2
	at = aq
	aR = b3
	aS = b4
	aT = b5
	aU = b7
	aV = b8
ab:
	if aU == 0 {
		goto w
	}
	hp = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < hp {
		goto w
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = hq
	if hq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
w:
	if aQ == 0 {
		goto x
	}
	hr = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < hr {
		goto x
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = hs
	if hs != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
x:
	if aV == 0 {
		goto y
	}
	ht = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ht {
		goto y
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = hu
	if hu != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
y:
	if aR == 0 {
		goto z
	}
	hv = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < hv {
		goto z
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = hw
	if hw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
z:
	if aP == 0 {
		goto A
	}
	hx = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < hx {
		goto A
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = hy
	if hy != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
A:
	if aS == 0 {
		goto B
	}
	hz = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hz {
		goto B
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = hA
	if hA != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
B:
	if aT == 0 {
		goto C
	}
	hB = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < hB {
		goto C
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = hC
	if hC != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
C:
	cc = *(*int32)(unsafe.Add(a, uint32(at)+84))
	if cc == 0 {
		bf = aO
		bg = at
		goto h
	}
	hD = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < hD {
		bf = aO
		bg = at
		goto h
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = hE
	if hE != 0 {
		bf = aO
		bg = at
		goto h
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
	bf = aO
	bg = at
	goto h
bg:
	hT = m.Env.PyObject_GetAttr(m, c, cW)
	a = m.M
	O = hT
	goto Z
bh:
	if ab == 0 {
		goto d
	}
	cY = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cY {
		goto d
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cZ
	if cZ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto d
D:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bj
	hN = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[75])))
	hO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(hO)+72))
	if cX == bj {
		goto bg
	}
	hP = m.T0[cX].(func(*base.Module, int32, int32) int32)(m, c, cW)
	a = m.M
	O = hP
	goto Z
X:
	if l2 != 1 {
		goto bb
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	cV = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cV {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cV + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bi
	c = bi
	goto D
Y:
	hI = m.G1
	hJ = Fn4623(m, l3, l1+l2<<2, b+112, b+84, l2, cd, hI+19139)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if hJ < 0 {
		goto bh
	}
	if l2 != 0 {
		c = ab
		goto D
	}
	if ab != 0 {
		c = ab
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	bh = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bh + 19139
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bh + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bh + 95378
	hK = m.G10
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = m.Env.PyErr_Format(m, hL, bh+94797, b+64)
	a = m.M
	goto d
ba:
	ce = *(*int32)(unsafe.Add(a, uint32(l1)))
	cU = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < cU {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = cU + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ce
	goto Y
bd:
	hY = m.Env.PyObject_GetItem(m, O, c1)
	a = m.M
	h = hY
	goto be
bf:
	cg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	h3 = m.G9
	h4 = m.G1
	if cg == h3 {
		goto bk
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[76])))
	c7 = m.G32
	h5 = base.B2i32(cg == c7)
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h5
	if cg == c7 {
		goto ac
	}
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ch
	if c6 == ch {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	ac = m.Env.PyObject_VectorcallMethod(m, c6, b+112, int32(-2147483647), int32(0))
	a = m.M
	if ac != 0 {
		goto bm
	}
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c8
	be = c8
	goto i
ad:
	df = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < df {
		goto ae
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dg
	if dg != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ae:
	ck = b + 116
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	i = d
	B = d
	j = d
	k = d
	l = d
	t = d
	dh = de
	n = d
bn:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cl
	ia = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ib = Fn4692(m, ad, ia, b+108, b+96, b+92, dh)
	a = m.M
	switch ib + 1 {
	case 0:
		aB = cl
		aC = i
		aD = B
		aE = b
		aF = j
		aG = k
		aH = l
		aI = 299
		aJ = t
		aK = ad
		aL = d
		aM = n
		aN = cl
		goto E
	case 1:
		goto bo
	default:
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if t == 0 {
		goto F
	}
	di = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < di {
		goto F
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dj
	if dj != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
F:
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dk
	x = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if B == dk {
		goto G
	}
	dl = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dl {
		goto G
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dm
	if dm != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
G:
	P = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = P
	if P != 0 {
		goto bp
	}
	dn = 0
	g0 = dn
	g1 = i
	g2 = j
	g3 = k
	g4 = l
	g5 = 300
	g6 = d
	g7 = n
	g8 = dn
bq:
	aB = g0
	aC = g1
	aD = x
	aE = b
	aF = g2
	aG = g3
	aH = g4
	aI = g5
	aJ = bl
	aK = ad
	aL = g6
	aM = g7
	aN = g8
E:
	g9 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < g9 {
		ap = aB
		b1 = aC
		b2 = aD
		aq = aE
		b3 = aF
		b4 = aG
		b5 = aH
		b6 = aI
		b7 = aJ
		ar = aL
		b8 = aM
		as = aN
		goto p
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ha
	if ha != 0 {
		ap = aB
		b1 = aC
		b2 = aD
		aq = aE
		b3 = aF
		b4 = aG
		b5 = aH
		b6 = aI
		b7 = aJ
		ar = aL
		b8 = aM
		as = aN
		goto p
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	ap = aB
	b1 = aC
	b2 = aD
	aq = aE
	b3 = aF
	b4 = aG
	b5 = aH
	b6 = aI
	b7 = aJ
	ar = aL
	b8 = aM
	as = aN
	goto p
af:
	de = 0
	ad = ac
	goto ad
e:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = V
	if V != 0 {
		de = au
		ad = V
		goto ad
	}
	be = 0
	goto i
bl:
	h9 = m.Env.PyObject_GetIter(m, h)
	a = m.M
	au = ch
	V = h9
	goto e
bm:
	db = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	h7 = m.G31
	if db == h7 {
		goto af
	}
	h8 = m.G30
	if db == h8 {
		goto af
	}
	ci = m.Env.PyObject_GetIter(m, ac)
	a = m.M
	cj = 0
	dc = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dc {
		au = cj
		V = ci
		goto e
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dd
	if dd != 0 {
		au = cj
		V = ci
		goto e
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	au = cj
	V = ci
	goto e
ac:
	h6 = m.Env.PyDict_Size(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h6
	c9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c9 {
		au = 1
		V = h
		goto e
	}
	da = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = c9 + da
	au = da
	V = h
	goto e
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 1
	goto ac
a:
	g0 = F
	g1 = G
	g2 = H
	g3 = I
	g4 = J
	g5 = K
	g6 = L
	g7 = P
	g8 = N
	goto bq
j:
	gZ = 0
	F = gZ
	G = bO
	H = bP
	I = bQ
	J = bR
	K = 301
	L = d
	N = gZ
	goto a
H:
	gY = 0
	F = gY
	G = o
	H = q
	I = p
	J = f
	K = 302
	L = d
	N = gY
	goto a
k:
	F = bJ
	G = e
	H = q
	I = aZ
	J = bK
	K = bL
	L = bM
	N = bN
	goto a
I:
	gX = 0
	bJ = gX
	bK = f
	bL = cv
	bM = d
	bN = gX
	goto k
f:
	gW = 0
	bJ = bd
	bK = f
	bL = cv
	bM = gW
	bN = gW
	goto k
ag:
	bJ = gS
	bK = s
	bL = gT
	bM = gU
	bN = gV
	goto k
g:
	gS = ba
	gT = bb
	gU = 0
	gV = bc
	goto ag
J:
	ba = 0
	bb = fx
	bc = bw
	goto g
ah:
	F = gP
	G = bG
	H = q
	I = aZ
	J = s
	K = 307
	L = gQ
	N = gR
	goto a
ai:
	gP = gN
	gQ = 0
	gR = gO
	goto ah
b:
	gN = aa
	gO = 0
	goto ai
K:
	aa = 0
	goto b
bo:
	gk = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gk {
		goto aj
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gl
	if gl != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aj:
	gm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gm
	ky = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[74])))
	kz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(kz)+72))
	if gp == gm {
		goto br
	}
	kA = m.T0[gp].(func(*base.Module, int32, int32) int32)(m, c, gn)
	a = m.M
	X = kA
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = X
	cQ = 309
	bH = 0
	if X == bH {
		bS = i
		bT = B
		bU = j
		bV = k
		bW = l
		bX = cQ
		bY = t
		bZ = bH
		b0 = n
		goto o
	}
	kC = m.G5
	if X != kC {
		goto bt
	}
	gq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gq + 20412
	kD = m.G4
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	kF = m.Env.PyErr_Format(m, kE, gq+95018, b+16)
	a = m.M
	bS = i
	bT = B
	bU = j
	bV = k
	bW = l
	bX = cQ
	bY = t
	bZ = bH
	b0 = n
	goto o
bp:
	if n == 0 {
		goto L
	}
	do = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < do {
		goto L
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dp
	if dp != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
L:
	dq = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ic = m.G9
	id = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[77])))
	if dq == ic {
		goto bu
	}
	ie = m.G32
	if dq != ie {
		goto bv
	}
bu:
	ig = Fn4655(m, x, dr)
	a = m.M
	u = ig
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = u
	if u == 0 {
		bO = i
		bP = j
		bQ = k
		bR = l
		goto j
	}
	ds = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ii = m.G30
	if ds == ii {
		goto bx
	}
	ij = m.G31
	if ds != ij {
		goto by
	}
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = u
	dt = *(*int32)(unsafe.Add(a, uint32(u)))
	if dt <= 1073741823 {
		goto bz
	}
	bq = u
	br = 0
	aW = 0
M:
	o = i
	Q = bq
	v = j
	p = k
	f = l
	ae = br
bA:
	if aW != 0 {
		goto bB
	}
	im = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	in = m.G30
	dy = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if im != in {
		goto bC
	}
	if dy <= ae {
		goto l
	}
	io = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(io+ae<<2)))
	dz = *(*int32)(unsafe.Add(a, uint32(cn)))
	if dz < 1073741824 {
		dB = dz
		cp = cn
		goto ak
	}
	bs = cn
al:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bs
	q = bs
	ei = ae + 1
bD:
	if v == 0 {
		goto N
	}
	ej = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ej {
		goto N
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ek
	if ek != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	el = *(*int32)(unsafe.Add(a, uint32(q)+4))
	iU = m.G9
	iV = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[78])))
	if el == iU {
		goto bE
	}
	iW = m.G32
	if el != iW {
		goto bF
	}
bE:
	iX = Fn4655(m, q, em)
	a = m.M
	e = iX
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	if e == 0 {
		goto H
	}
	en = *(*int32)(unsafe.Add(a, uint32(q)+4))
	iZ = m.G9
	i0 = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[79])))
	if en == iZ {
		goto bH
	}
	i1 = m.G32
	if en != i1 {
		goto bI
	}
bH:
	i2 = Fn4655(m, q, eo)
	a = m.M
	az = i2
bJ:
	if az == 0 {
		goto H
	}
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = az
	i4 = m.G9
	eq = Fn4463(m, i4, ck, -2147483647, ep)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < er {
		goto am
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = es
	if es != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
am:
	if eq == 0 {
		goto H
	}
	if o == 0 {
		goto O
	}
	et = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < et {
		goto O
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eu
	if eu != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
O:
	ev = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ev
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if p == ev {
		goto P
	}
	ew = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ew {
		goto P
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ex
	if ex != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	ey = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ey {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ey + 1
bK:
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ez
	i5 = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	g = m.Env.PyObject_VectorcallMethod(m, i6, b+112, int32(-2147483647), ez)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	eA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eA {
		goto an
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eB
	if eB != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
an:
	cv = 303
	if g == 0 {
		goto I
	}
	i7 = m.G12
	if g == i7 {
		goto ao
	}
	i8 = m.G11
	if g == i8 {
		goto ao
	}
	i9 = m.G5
	if g != i9 {
		goto bL
	}
ao:
	ja = m.G12
	eE = base.B2i32(g == ja)
bM:
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	if eE == 0 {
		goto bN
	}
	if 1073741823 < ag {
		goto ap
	}
	eF = ag + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eF
	if eF != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ap:
	eG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eG
	eH = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[81])))
	cw = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[82])))
	jc = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	a0 = m.Env.X_PyDict_GetItem_KnownHash(m, jb, cw, jc)
	a = m.M
	if a0 == eG {
		goto bO
	}
	eI = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eI {
		S = a0
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = eI + 1
	S = a0
aq:
	jg = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[83])))
	jh = *(*int32)(unsafe.Add(a, uint32(S)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(jh)+72))
	if eM == 0 {
		goto bP
	}
	ji = m.T0[eM].(func(*base.Module, int32, int32) int32)(m, S, eL)
	a = m.M
	T = ji
bQ:
	if T != 0 {
		goto bR
	}
	eN = 0
	bJ = eN
	bK = f
	bL = cv
	bM = S
	bN = eN
	goto k
bv:
	ih = m.Env.PyObject_GetItem(m, x, dr)
	a = m.M
	u = ih
	goto bw
ar:
	if 1073741823 < cm {
		bq = bn
		br = bo
		aW = bp
		goto M
	}
	dx = cm + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dx
	if dx != 0 {
		bq = bn
		br = bo
		aW = bp
		goto M
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	bq = bn
	br = bo
	aW = bp
	goto M
by:
	bm = m.Env.PyObject_GetIter(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bm
	if bm == 0 {
		bO = i
		bP = j
		bQ = k
		bR = l
		goto j
	}
	ik = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(ik)+112))
	if dw == 0 {
		bO = i
		bP = j
		bQ = k
		bR = l
		goto j
	}
	il = *(*int32)(unsafe.Add(a, uint32(u)))
	bn = bm
	cm = il
	bo = -1
	bp = dw
	goto ar
bz:
	du = dt + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = du
	dv = 0
	bn = u
	cm = du
	bo = dv
	bp = dv
	goto ar
l:
	dD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dD {
		goto as
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dE
	if dE != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
as:
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cr
	dF = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[81])))
	cs = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[84])))
	it = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	aX = m.Env.X_PyDict_GetItem_KnownHash(m, is, cs, it)
	a = m.M
	if aX == cr {
		goto bS
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < dG {
		R = aX
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = dG + 1
	R = aX
at:
	ix = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[85])))
	iy = *(*int32)(unsafe.Add(a, uint32(R)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(iy)+72))
	if dK == 0 {
		goto bT
	}
	iz = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, R, dJ)
	a = m.M
	C = iz
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	av = 308
	if C != 0 {
		goto bV
	}
	F = 0
	G = o
	H = v
	I = p
	J = f
	K = av
	L = d
	N = R
	goto a
bB:
	cq = m.T0[aW].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cq
	if cq != 0 {
		q = cq
		ei = ae
		goto bD
	}
	dC = m.Env.PyErr_Occurred(m)
	a = m.M
	if dC == 0 {
		goto l
	}
	ip = m.G25
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = Fn4504(m, dC, iq)
	a = m.M
	if ir == 0 {
		bO = o
		bP = v
		bQ = p
		bR = f
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
ak:
	*(*int32)(unsafe.Add(a, uint32(cp))) = dB + 1
	bs = cp
	goto al
bC:
	if dy <= ae {
		goto l
	}
	co = *(*int32)(unsafe.Add(a, uint32(Q+ae<<2+16)))
	dA = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < dA {
		bs = co
		goto al
	}
	dB = dA
	cp = co
	goto ak
au:
	eh = 0
	F = eh
	G = o
	H = v
	I = p
	J = f
	K = eg
	L = d
	N = eh
	goto a
av:
	eg = 308
	goto au
bS:
	dH = m.Env.PyErr_Occurred(m)
	a = m.M
	if dH == 0 {
		goto bW
	}
	iu = m.G15
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	iw = m.Env.PyErr_GivenExceptionMatches(m, dH, iv)
	a = m.M
	if iw == 0 {
		goto av
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bW:
	dI = Fn4473(m, cs)
	a = m.M
	if dI == 0 {
		goto av
	}
	R = dI
	goto at
bT:
	iA = m.Env.PyObject_GetAttr(m, R, dJ)
	a = m.M
	C = iA
	goto bU
bV:
	dL = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dL {
		goto aw
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dM
	if dM != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aw:
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		eg = av
		goto au
	}
	dN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dN {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = dN + 1
bX:
	dO = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = iB
	iC = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = x
	aw = m.Env.PyObject_VectorcallMethod(m, iC, b+112, int32(-2147483646), int32(0))
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dP {
		goto ax
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dQ
	if dQ != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ax:
	if aw == 0 {
		F = y
		G = o
		H = v
		I = p
		J = f
		K = av
		L = d
		N = 0
		goto a
	}
	dR = 0
	iD = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[88])))
	iF = m.Env.PyDict_SetItem(m, y, iE, aw)
	a = m.M
	if !(dR <= iF) {
		F = y
		G = o
		H = v
		I = p
		J = f
		K = av
		L = aw
		N = dR
		goto a
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dS {
		goto ay
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dT
	if dT != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ay:
	ct = *(*int32)(unsafe.Add(a, uint32(P)+4))
	iG = *(*int32)(unsafe.Add(a, uint32(ct)+84))
	iH = m.G32
	if ct == iH {
		goto az
	}
	if iG&536870912 != 0 {
		goto az
	}
	iI = m.G32
	iJ = m.Env.PyType_IsSubtype(m, ct, iI)
	a = m.M
	if iJ == 0 {
		goto bY
	}
az:
	iK = Fn4693(m, y, P)
	a = m.M
	dU = iK
bZ:
	dV = 0
	if dV <= dU {
		goto b0
	}
	F = dV
	G = o
	H = v
	I = p
	J = f
	K = av
	L = 0
	N = y
	goto a
bY:
	iL = Fn4694(m, y, P)
	a = m.M
	dU = iL
	goto bZ
b0:
	iM = *(*int32)(unsafe.Add(a, uint32(C)+4))
	iN = m.G21
	if iM == iN {
		goto b1
	}
	ax = 0
	aY = C
	d0 = -2147483647
	d1 = ck
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ax
	ay = m.Env.PyObject_VectorcallDict(m, aY, d1, d0, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ay
	if ax == 0 {
		goto Q
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < d2 {
		goto Q
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = d3
	if d3 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	d4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < d4 {
		goto aA
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = d5
	if d5 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aA:
	d6 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < d6 {
		goto aB
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = d7
	if d7 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aB:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bv
	if ay == bv {
		cu = bv
		goto R
	}
	iO = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[74])))
	iP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(iP)+72))
	if d9 == 0 {
		goto b3
	}
	iQ = m.T0[d9].(func(*base.Module, int32, int32) int32)(m, c, d8)
	a = m.M
	af = iQ
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = af
	if af == 0 {
		cu = bv
		goto R
	}
	ea = 0
	iS = m.Env.PyObject_SetItem(m, af, bl, ay)
	a = m.M
	if iS < ea {
		cu = ea
		goto R
	}
	eb = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eb {
		goto aC
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ec
	if ec != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	ed = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ed {
		goto aD
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ee
	if ee != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aD:
	iT = *(*int32)(unsafe.Add(a, uint32(b)+100))
	i = o
	B = x
	j = v
	k = p
	l = f
	t = bl
	dh = iT
	n = P
	goto bn
b1:
	bt = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(C)+8))
	dW = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < dW {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = dW + 1
b5:
	dX = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dX {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = dX + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bu
	dY = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dY {
		goto aE
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dZ
	if dZ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aE:
	ax = bt
	aY = bu
	d0 = 2
	d1 = b + 112
	goto b2
R:
	ef = 0
	F = cu
	G = o
	H = v
	I = p
	J = f
	K = av
	L = ef
	N = ef
	goto a
b3:
	iR = m.Env.PyObject_GetAttr(m, c, d8)
	a = m.M
	af = iR
	goto b4
bF:
	iY = m.Env.PyObject_GetItem(m, q, em)
	a = m.M
	e = iY
	goto bG
bI:
	i3 = m.Env.PyObject_GetItem(m, q, eo)
	a = m.M
	az = i3
	goto bJ
bL:
	eC = 0
	eD = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if eD < eC {
		bd = eC
		goto f
	}
	eE = eD
	goto bM
c:
	if f == 0 {
		goto S
	}
	fc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fc {
		goto S
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fd
	if fd != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	jF = m.G12
	if s == jF {
		goto aF
	}
	jG = m.G11
	if s == jG {
		goto aF
	}
	jH = m.G5
	if s != jH {
		goto b7
	}
aF:
	jI = m.G12
	fg = base.B2i32(s == jI)
b8:
	if fg == 0 {
		goto aG
	}
	fh = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[81])))
	cA = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[84])))
	jK = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	a5 = m.Env.X_PyDict_GetItem_KnownHash(m, jJ, cA, jK)
	a = m.M
	if a5 == 0 {
		goto b9
	}
	fi = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fi {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = fi + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a5
	ah = a5
cb:
	jO = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[89])))
	jP = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(jP)+72))
	if fm == 0 {
		goto cc
	}
	jQ = m.T0[fm].(func(*base.Module, int32, int32) int32)(m, ah, fl)
	a = m.M
	ai = jQ
cd:
	fn = 304
	if ai != 0 {
		goto ce
	}
	fo = fn
cf:
	fp = 0
	gS = fp
	gT = fo
	gU = d
	gV = fp
	goto ag
bN:
	if ag < 1073741824 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	s = g
	goto c
bO:
	eJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eJ == 0 {
		goto ch
	}
	jd = m.G15
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	jf = m.Env.PyErr_GivenExceptionMatches(m, eJ, je)
	a = m.M
	if jf == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ch:
	eK = Fn4473(m, cw)
	a = m.M
	if eK == 0 {
		goto I
	}
	S = eK
	goto aq
cg:
	*(*int32)(unsafe.Add(a, uint32(g))) = ag + 1
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	if ag == 1073741823 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	s = g
	goto c
bP:
	jj = m.Env.PyObject_GetAttr(m, S, eL)
	a = m.M
	T = jj
	goto bQ
bR:
	eO = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eO {
		goto aI
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eP
	if eP != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aI:
	jk = *(*int32)(unsafe.Add(a, uint32(T)+4))
	jl = m.G21
	if jk == jl {
		goto ci
	}
	eU = -2147483647
	a1 = T
	aA = 0
	eV = ck
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aA
	eW = 0
	jm = Fn4463(m, a1, eV, eU, eW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = jm
	if aA == eW {
		goto T
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eX {
		goto T
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eY
	if eY != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
T:
	eZ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < eZ {
		goto aJ
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = e0
	if e0 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aJ:
	U = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if U != 0 {
		goto ck
	}
	bd = 0
	goto f
ci:
	cx = *(*int32)(unsafe.Add(a, uint32(T)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(T)+12))
	eQ = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < eQ {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = eQ + 1
cl:
	eR = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < eR {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = eR + 1
cm:
	eS = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eS {
		goto aK
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eT
	if eT != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aK:
	eU = 2
	a1 = cx
	aA = cy
	eV = b + 112
	goto cj
ck:
	jn = m.G12
	if U == jn {
		goto aL
	}
	jo = m.G11
	if U == jo {
		goto aL
	}
	jp = m.G5
	if U != jp {
		goto cn
	}
aL:
	jq = m.G12
	e3 = base.B2i32(U == jq)
co:
	e4 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < e4 {
		goto aM
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = e5
	if e5 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aM:
	if e3 == 0 {
		goto cp
	}
	jr = m.G11
	e6 = *(*int32)(unsafe.Add(a, uint32(jr)))
	if 1073741823 < e6 {
		goto cq
	}
	js = m.G11
	*(*int32)(unsafe.Add(a, uint32(js))) = e6 + 1
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	e7 = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e7
	s = e7
	goto c
cn:
	e1 = 0
	e2 = m.Env.PyObject_IsTrue(m, U)
	a = m.M
	if e2 < e1 {
		bd = e1
		goto f
	}
	e3 = e2
	goto co
cp:
	a2 = 0
	z = Fn4687(m, e, a2, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
	if z == a2 {
		bd = a2
		goto f
	}
	jt = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[90])))
	ju = m.G5
	if a3 != ju {
		goto cr
	}
	jv = m.G5
	jw = m.G11
	if z != jv {
		goto m
	}
	r = jw
n:
	fa = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fa {
		goto aN
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fb
	if fb != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if a4 < 1073741824 {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	s = r
	goto c
m:
	e9 = m.Env.PyObject_RichCompare(m, z, a3, int32(3))
	a = m.M
	if e9 == 0 {
		bd = a2
		goto f
	}
	r = e9
	goto n
cr:
	cz = *(*int32)(unsafe.Add(a, uint32(z)+4))
	jx = m.G33
	if cz == jx {
		goto m
	}
	jy = m.G34
	if cz != jy {
		goto ct
	}
	jz = m.G11
	if z == a3 {
		r = jz
		goto n
	}
	goto m
ct:
	jA = m.G20
	if cz != jA {
		goto m
	}
	jB = m.G11
	if z == a3 {
		r = jB
		goto n
	}
	jC = m.G12
	jD = m.G11
	jE = m.Env.PyUnicode_Equal(m, z, a3)
	a = m.M
	if jE != 0 {
		goto cu
	}
	e8 = jC
cv:
	r = e8
	goto n
cu:
	e8 = jD
	goto cv
cs:
	*(*int32)(unsafe.Add(a, uint32(r))) = a4 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	if a4 == 1073741823 {
		s = r
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = a4
	if a4 != 0 {
		s = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	s = r
	goto c
aO:
	fU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fU {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fU + 1
cw:
	fV = *(*int32)(unsafe.Add(a, uint32(q)+4))
	j8 = m.G9
	j9 = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[91])))
	if fV == j8 {
		goto cx
	}
	ka = m.G32
	if fV != ka {
		goto cy
	}
cx:
	kb = Fn4655(m, q, fW)
	a = m.M
	ak = kb
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ak
	if ak != 0 {
		goto cA
	}
	gP = c
	gQ = d
	gR = 0
	goto ah
aG:
	bw = 0
	jS = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[92])))
	jU = m.Env.PyDict_SetItem(m, aZ, jT, e)
	a = m.M
	if bw <= jU {
		goto cB
	}
	ba = 0
	bb = 305
	bc = bw
	goto g
aP:
	ba = fw
	bb = 304
	bc = 0
	goto g
b7:
	fe = 0
	ff = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if ff < fe {
		fw = fe
		goto aP
	}
	fg = ff
	goto b8
ce:
	fq = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fq {
		goto aQ
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fr
	if fr != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aQ:
	fs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fs
	ft = m.Env.PyObject_HasAttrWithError(m, ai, e)
	a = m.M
	if ft == -1 {
		ba = ai
		bb = fn
		bc = fs
		goto g
	}
	fu = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fu {
		goto aR
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fv
	if fv != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aR:
	if ft != 0 {
		goto aG
	}
	bG = e
	goto aO
b9:
	fj = m.Env.PyErr_Occurred(m)
	a = m.M
	if fj == 0 {
		goto aS
	}
	jL = m.G15
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	jN = m.Env.PyErr_GivenExceptionMatches(m, fj, jM)
	a = m.M
	if jN != 0 {
		goto cC
	}
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fk
	fw = fk
	goto aP
aS:
	cB = Fn4473(m, cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cB
	if cB != 0 {
		ah = cB
		goto cb
	}
	fo = 304
	goto cf
cC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aS
cc:
	jR = m.Env.PyObject_GetAttr(m, ah, fl)
	a = m.M
	ai = jR
	goto cd
cB:
	fx = 306
	cC = m.Env.PyDict_Size(m, P)
	a = m.M
	if cC == -1 {
		goto J
	}
	bx = cC
	a6 = b + 127
cD:
	jV = m.G1
	fy = 100
	fz = base.I32_div_s(bx, fy)
	fA = bx - fz*fy
	fB = fA >> 31
	by = fA ^ fB - fB
	jW = int32(*(*uint16)(unsafe.Add(a, uint32(jV+232496+by<<1))))
	*(*uint16)(unsafe.Add(a, uint32(a6+-3))) = uint16(jW)
	fC = a6 + -2
	if 198 < uint32(bx+99) {
		bx = fz
		a6 = fC
		goto cD
	}
	fD = a6 + -3
	jX = base.B2i32(uint32(by) < 10)
	if uint32(by) < 10 {
		goto cE
	}
	cD = fD
cF:
	fE = b + 126 - cD
	if -1 < cC {
		bz = cD
		D = fE
		goto cG
	}
	if uint32(by) < 10 {
		goto cH
	}
	cE = a6 + -4
cI:
	jY = 45
	*(*uint8)(unsafe.Add(a, uint32(cE))) = uint8(jY)
	bz = cE
	D = fE + 1
cG:
	if D == 1 {
		goto cJ
	}
	fF = 0
	if fF < D {
		goto cK
	}
	bA = fF
cL:
	aj = m.Env.PyUnicode_New(m, bA, int32(127))
	a = m.M
	if aj == 0 {
		goto J
	}
	bB = bA - D
	fG = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if fG&32 == 0 {
		goto cM
	}
	if fG&64 != 0 {
		goto cN
	}
	fH = 28
cO:
	bC = aj + fH
cP:
	if bB < 1 {
		goto aT
	}
	if bB == 0 {
		goto aT
	}
	base.MemoryFill(m, bC, int32(32), bB)
aT:
	if D < 1 {
		W = aj
		goto U
	}
	fI = D & 3
	if uint32(D) < 4 {
		cG = 0
		goto cQ
	}
	bD = 0
cR:
	bE = bC + bB + bD
	bF = bz + bD
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	*(*uint8)(unsafe.Add(a, uint32(bE))) = uint8(j0)
	fJ = 1
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(bF+fJ))))
	*(*uint8)(unsafe.Add(a, uint32(bE+fJ))) = uint8(j1)
	fK = 2
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(bF+fK))))
	*(*uint8)(unsafe.Add(a, uint32(bE+fK))) = uint8(j2)
	fL = 3
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(bF+fL))))
	*(*uint8)(unsafe.Add(a, uint32(bE+fL))) = uint8(j3)
	cF = bD + 4
	if D&2147483644 != cF {
		bD = cF
		goto cR
	}
	if fI == 0 {
		W = aj
		goto U
	}
	cG = cF
cQ:
	cH = bC + (cG + bA - D)
	cI = bz + cG
	fM = fI
cS:
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(cI))))
	*(*uint8)(unsafe.Add(a, uint32(cH))) = uint8(j4)
	fN = 1
	fO = fM + -1
	if fO != 0 {
		cH = cH + fN
		cI = cI + fN
		fM = fO
		goto cS
	}
	W = aj
U:
	j6 = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[93])))
	cJ = m.Env.PyUnicode_Concat(m, j7, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cJ
	if cJ == 0 {
		ba = W
		bb = fx
		bc = bw
		goto g
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fQ {
		goto aU
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fR
	if fR != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aU:
	fS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fS {
		goto aV
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fT
	if fT != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bG = cJ
	goto aO
cE:
	cD = fC
	goto cF
cH:
	cE = fD
	goto cI
cJ:
	j5 = int32(*(*int8)(unsafe.Add(a, uint32(bz))))
	fP = m.Env.PyUnicode_FromOrdinal(m, j5)
	a = m.M
	if fP == 0 {
		goto J
	}
	W = fP
	goto U
cK:
	bA = D
	goto cL
cM:
	jZ = *(*int32)(unsafe.Add(a, uint32(aj)+28))
	bC = jZ
	goto cP
cN:
	fH = 20
	goto cO
cy:
	kc = m.Env.PyObject_GetItem(m, q, fW)
	a = m.M
	ak = kc
	goto cz
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ak
	kd = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	cK = m.Env.PyObject_VectorcallMethod(m, ke, b+112, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cK
	fX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fX {
		goto aW
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fY
	if fY != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aW:
	fZ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fZ {
		goto aX
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = f0
	if f0 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aX:
	f1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f1
	if cK == f1 {
		goto K
	}
	f2 = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[81])))
	cL = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[84])))
	kg = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	a7 = m.Env.X_PyDict_GetItem_KnownHash(m, kf, cL, kg)
	a = m.M
	if a7 == 0 {
		goto cT
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < f3 {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = f3 + 1
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a7
	al = a7
cV:
	kk = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[94])))
	kl = *(*int32)(unsafe.Add(a, uint32(al)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(kl)+72))
	if f7 == 0 {
		goto cW
	}
	km = m.T0[f7].(func(*base.Module, int32, int32) int32)(m, al, f6)
	a = m.M
	w = km
cX:
	if w == 0 {
		goto K
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < f8 {
		goto aY
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = f9
	if f9 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aY:
	am = m.Env.PyDict_Copy(m, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = am
	if am == 0 {
		aa = w
		goto b
	}
	ko = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[95])))
	kp = *(*int32)(unsafe.Add(a, uint32(w)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(kp)+64))
	if gb == 0 {
		goto cY
	}
	kq = m.G1
	kr = m.Env.Py_EnterRecursiveCall(m, kq+12646)
	a = m.M
	if kr != 0 {
		aa = w
		goto b
	}
	gc = m.T0[gb].(func(*base.Module, int32, int32, int32) int32)(m, w, ga, am)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gc != 0 {
		cN = gc
		goto aZ
	}
	ks = m.Env.PyErr_Occurred(m)
	a = m.M
	if ks != 0 {
		aa = w
		goto b
	}
	kt = m.G1
	ku = m.G14
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	m.Env.PyErr_SetString(m, kv, kt+45831)
	a = m.M
	aa = w
	goto b
cT:
	f4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f4 == 0 {
		goto a0
	}
	kh = m.G15
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	kj = m.Env.PyErr_GivenExceptionMatches(m, f4, ki)
	a = m.M
	if kj != 0 {
		goto cZ
	}
	f5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f5
	aa = f5
	goto b
a0:
	cM = Fn4473(m, cL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cM
	if cM == 0 {
		goto K
	}
	al = cM
	goto cV
cZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a0
cW:
	kn = m.Env.PyObject_GetAttr(m, al, f6)
	a = m.M
	w = kn
	goto cX
aZ:
	ge = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ge {
		goto a1
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gf
	if gf != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
a1:
	gg = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gg {
		goto a2
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gh
	if gh != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
a2:
	a8 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a8
	if a8 != 0 {
		goto c0
	}
	gN = 0
	gO = cN
	goto ai
cY:
	gd = m.Env.PyObject_Call(m, w, ga, am)
	a = m.M
	if gd == 0 {
		aa = w
		goto b
	}
	cN = gd
	goto aZ
c0:
	*(*int32)(unsafe.Add(a, uint32(a8)+20)) = cN
	*(*int32)(unsafe.Add(a, uint32(a8)+16)) = cK
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cO
	kw = m.Env.PyDict_SetItem(m, P, bG, a8)
	a = m.M
	if kw < cO {
		aa = cO
		goto b
	}
	cP = *(*int32)(unsafe.Add(a, uint32(b)+92))
	gi = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < gi {
		goto a3
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = gj
	if gj != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
a3:
	kx = *(*int32)(unsafe.Add(a, uint32(b)+96))
	o = bG
	Q = kx
	v = q
	p = aZ
	f = s
	ae = ei
	goto bA
br:
	kB = m.Env.PyObject_GetAttr(m, c, gn)
	a = m.M
	X = kB
	goto bs
bt:
	kG = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[96])))
	Y = Fn4695(m, X, kH, b+108, b+100)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Y
	if Y == 0 {
		bS = i
		bT = B
		bU = j
		bV = k
		bW = l
		bX = cQ
		bY = t
		bZ = bH
		b0 = n
		goto o
	}
	gr = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gr {
		goto a4
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gs
	if gs != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
a4:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cR
	E = B
V:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bI
	kI = *(*int32)(unsafe.Add(a, uint32(b)+108))
	kJ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	kK = Fn4692(m, Y, kI, b+104, bI, b+88, kJ)
	a = m.M
	switch kK + 1 {
	case 0:
		aB = cR
		aC = i
		aD = E
		aE = b
		aF = j
		aG = k
		aH = l
		aI = 309
		aJ = t
		aK = Y
		aL = bI
		aM = n
		aN = bI
		goto E
	case 1:
		goto c1
	default:
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if E == 0 {
		goto W
	}
	gt = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gt {
		goto W
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gu
	if gu != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
	gv = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gv {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = gv + 1
c2:
	kL = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[74])))
	kM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(kM)+72))
	if gx == 0 {
		goto c3
	}
	kN = m.T0[gx].(func(*base.Module, int32, int32) int32)(m, c, gw)
	a = m.M
	an = kN
c4:
	if an != 0 {
		goto c5
	}
	cS = 0
a5:
	aB = cR
	aC = i
	aD = A
	aE = b
	aF = j
	aG = k
	aH = l
	aI = 310
	aJ = t
	aK = Y
	aL = 0
	aM = n
	aN = cS
	goto E
c1:
	gI = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gI {
		goto a6
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gJ
	if gJ != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
a6:
	gK = m.G5
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	if 1073741823 < gL {
		aO = gK
		aP = i
		aQ = E
		at = b
		aR = j
		aS = k
		aT = l
		aU = t
		aV = n
		goto ab
	}
	gM = m.G5
	*(*int32)(unsafe.Add(a, uint32(gM))) = gL + 1
	aO = gM
	aP = i
	aQ = E
	at = b
	aR = j
	aS = k
	aT = l
	aU = t
	aV = n
	goto ab
c3:
	kO = m.Env.PyObject_GetAttr(m, c, gw)
	a = m.M
	an = kO
	goto c4
c6:
	gG = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gG {
		E = A
		goto V
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = gH
	if gH != 0 {
		E = A
		goto V
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	E = A
	goto V
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = an
	kP = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = kP
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = A
	kQ = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Z
	if Z == 0 {
		cS = an
		goto a5
	}
	gy = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gy {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = gy + 1
c7:
	kR = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[98])))
	a9 = m.Env.PyObject_VectorcallMethod(m, kS, b+112, int32(-2147483647), Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a9
	gz = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gz {
		goto a7
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gA
	if gA != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	gB = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gB {
		goto a8
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gC
	if gC != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
a8:
	gD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gD {
		goto a9
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gE
	if gE != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
a9:
	gF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gF
	if a9 != 0 {
		goto c6
	}
	cS = gF
	goto a5
}
func Fn5098(m *base.Module) int32 {
	a := m.M
	var cA, b, aP, c, Y, cB, cC, cD, cE, cF, aQ, Z, cG, cH, cI, cJ int32
	var cK, aR, aa, cL, cM, cN, cO, cP, aS, ab, cQ, cR, cS, cT, cU, aT int32
	var ac, cV, cW, cX, cY, cZ, aU, ad, c0, c1, c2, c3, c4, aV, ae, c5 int32
	var c6, c7, c8, c9, aW, w, da, db, dc, dd, de, df, dg, dh, aX, aY int32
	var aH, di, dj, dk, aZ, a0, aI, dl, dm, dn, a1, af, do, dp, dq, dr int32
	var ds, a2, D, dt, du, dv, dw, dx, dy, a3, B, dz, dA, dB, dC, dD int32
	var dE, dF, a4, h, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR int32
	var dS, a5, a6, aJ, dT, dU, dV, a7, a8, aK, dW, dX, dY, a9, as, dZ int32
	var d0, d1, d2, ba, at, d3, d4, d5, d6, bb, ag, d7, d8, d9, ea, eb int32
	var bc, au, ec, ed, ee, ef, bd, av, eg, eh, ei, ej, be, E, ek, el int32
	var em, en, eo, ep, bf, ah, eq, bg, er, es, et, bh, o, eu, ev, ew int32
	var ex, ey, ez, eA, bi, ai, eB, eC, eD, eE, eF, bj, C, eG, eH, eI int32
	var eJ, eK, eL, eM, bk, p, eN, eO, eP, eQ, eR, eS, eT, eU, eV, bl int32
	var F, eW, eX, eY, eZ, e0, e1, bm, G, e2, e3, e4, e5, e6, e7, bn int32
	var H, e8, e9, fa, fb, fc, fd, bo, I, fe, ff, fg, fh, fi, fj, bp int32
	var J, fk, fl, fm, fn, fo, fp, bq, K, fq, fr, fs, ft, fu, fv, br int32
	var L, fw, fx, fy, fz, fA, fB, bs, N, fC, fD, fE, fF, fG, fH, bt int32
	var O, fI, fJ, fK, fL, fM, fN, bu, P, fO, fP, fQ, fR, fS, fT, bv int32
	var Q, fU, fV, fW, fX, fY, fZ, bw, R, f0, f1, f2, f3, f4, f5, bx int32
	var S, f6, f7, f8, f9, ga, gb, by, q, gc, gd, ge, gf, gg, gh, gi int32
	var gj, gk, bz, aj, gl, gm, gn, gp, gq, bA, r, gr, gs, gt, gu, gv int32
	var gw, gx, gy, gz, bB, T, gA, gB, gC, gD, gE, gF, bC, aw, gG, gH int32
	var gI, gJ, bD, ax, gK, gL, gM, gN, bE, ay, gO, gP, gQ, gR, bF, k int32
	var gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, bG, e, g3, g4, g5 int32
	var g6, g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, bH, s, hi, hj int32
	var hk, hl, hm, bI, hn, ho, hp, bJ, x, hq, hr, hs, ht, hu, hv, hw int32
	var hx, bK, U, hy, hz, hA, hB, hC, hD, bL, az, hE, hF, hG, hH, bM int32
	var l, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, bN, ak, hT, bO int32
	var hU, hV, hW, bP, t, hX, hY, hZ, h0, h1, h2, h3, h4, h5, bQ, aA int32
	var h6, h7, h8, h9, bR, aB, ia, ib, ic, id, bS, al, ie, ig, ih, ii int32
	var ij, bT, i, ik, il, im, in, io, ip, iq, ir, is, it, bU, iu, iv int32
	var iw, bV, y, ix, iy, iz, iA, bW, iB, iC, iD, bX, d, iE, iF, iG int32
	var iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, aL int32
	var bY, bZ, iW, iX, iY, b0, aC, iZ, i0, i1, i2, b1, n, i3, i4, i5 int32
	var i6, i7, i8, i9, ja, jb, jc, b2, f, jd, je, jf, aM, jg, jh, ji int32
	var jj, jk, jl, jm, b3, jn, jo, jp, b4, g, jq, jr, js, b5, b6, jt int32
	var ju, jv, jw, b7, jx, jy, jz, jA, b8, z, jB, jC, jD, jE, jF, jG int32
	var jH, jI, b9, j, jJ, jK, jL, jM, jN, ca, cb, cc, cd, jO, jP, jQ int32
	var jR, ce, am, jS, jT, jU, jV, jW, cf, V, jX, jY, jZ, j0, j1, j2 int32
	var cg, W, j3, j4, j5, j6, j7, j8, ch, aD, j9, ka, kb, kc, ci, an int32
	var kd, ke, kf, kg, kh, cj, A, ki, kj, kk, kl, km, kn, ko, kp, ck int32
	var ao, kq, kr, ks, kt, ku, cl, u, kv, kw, kx, ky, kz, kA, kB, kC int32
	var kD, cm, ap, kE, kF, kG, kH, kI, cn, aE, kJ, kK, kL, kM, co, aF int32
	var kN, kO, kP, kQ, cp, aq, kR, kS, kT, kU, kV, cq, X, kW, kX, kY int32
	var kZ, k0, k1, cr, v, k2, k3, k4, k5, k6, k7, k8, k9, la, cs, ar int32
	var lb, ct, lc, ld, le, cu, cv, cw, aN, cx, aO, cy, cz, aG int32
	var lf, lg, lh, li, lj, lk, ll, lm, ln, lo, lp, lq, lr, ls, lt, lu int64
	var lv, lw, lx, ly, lz, lA, lB, lC, lD, lE, lF, lG, lH, lI, lJ, lK int64
	var lL, lM, lN, lO, lP, lQ, lR, lS, lT, lU, lV, lW, lX, lY, lZ, l0 int64
	var l1, l2, l3, l4, l5, l6, l7, l8, l9, ma, mb, mc, md, me, mf, mg int64
	var mh, mi, mj, mk, ml, mm, mn, mo, mp, mq, mr, ms, mt, mu, mv, mw int64
	var mx, my, mz, mA, mB, mC, mD int64
	cA = m.G0
	b = cA - 784
	m.G0 = b
	aP = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		aG = aP
		goto b
	}
	Y = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = cC
	lf = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = lf
	cD = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[102])))
	cE = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[103])))
	cF = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[104])))
	aQ = Fn5135(m, b+664, b+672, cD, cE, cF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[105]))) = aQ
	if aQ == 0 {
		goto a
	}
	Z = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = cH
	lg = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = lg
	cI = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[102])))
	cJ = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[108])))
	cK = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[109])))
	aR = Fn5135(m, b+656, b+672, cI, cJ, cK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[110]))) = aR
	if aR == 0 {
		goto a
	}
	aa = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = cM
	lh = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = lh
	cN = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[102])))
	cO = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[112])))
	cP = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[109])))
	aS = Fn5135(m, b+648, b+672, cN, cO, cP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[113]))) = aS
	if aS == 0 {
		goto a
	}
	ab = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = cR
	li = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = li
	cS = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[102])))
	cT = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[115])))
	cU = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[116])))
	aT = Fn5135(m, b+640, b+672, cS, cT, cU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[117]))) = aT
	if aT == 0 {
		goto a
	}
	ac = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = cW
	lj = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = lj
	cX = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[102])))
	cY = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[119])))
	cZ = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[116])))
	aU = Fn5135(m, b+632, b+672, cX, cY, cZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[120]))) = aU
	if aU == 0 {
		goto a
	}
	ad = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = c1
	lk = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = lk
	c2 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[102])))
	c3 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[122])))
	c4 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[116])))
	aV = Fn5135(m, b+624, b+672, c2, c3, c4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[123]))) = aV
	if aV == 0 {
		goto a
	}
	ae = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = c6
	ll = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ll
	c7 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[102])))
	c8 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[127])))
	c9 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[128])))
	aW = Fn5135(m, b+616, b+672, c7, c8, c9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[129]))) = aW
	if aW == 0 {
		goto a
	}
	w = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = da
	db = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = de
	lm = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = lm
	df = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[102])))
	dg = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[136])))
	dh = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[137])))
	aX = Fn5135(m, b+608, b+672, df, dg, dh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[138]))) = aX
	if aX == 0 {
		goto a
	}
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = aY
	aH = m.G1
	ln = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ln
	di = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[102])))
	dj = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[140])))
	dk = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[141])))
	aZ = Fn5135(m, b+600, b+672, di, dj, dk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[142]))) = aZ
	if aZ == aY {
		goto a
	}
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = a0
	aI = m.G1
	lo = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = lo
	dl = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[102])))
	dm = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[140])))
	dn = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[141])))
	a1 = Fn5135(m, b+592, b+672, dl, dm, dn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[144]))) = a1
	if a1 == a0 {
		goto a
	}
	af = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = dp
	lp = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = lp
	dq = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[102])))
	dr = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[148])))
	ds = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[149])))
	a2 = Fn5135(m, b+584, b+672, dq, dr, ds, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[150]))) = a2
	if a2 == 0 {
		goto a
	}
	D = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = dv
	lq = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = lq
	dw = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[102])))
	dx = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[146])))
	dy = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[154])))
	a3 = Fn5135(m, b+576, b+672, dw, dx, dy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[155]))) = a3
	if a3 == 0 {
		goto a
	}
	B = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = dC
	lr = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = lr
	dD = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[102])))
	dE = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[146])))
	dF = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[158])))
	a4 = Fn5135(m, b+568, b+672, dD, dE, dF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[159]))) = a4
	if a4 == 0 {
		goto a
	}
	h = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = dP
	ls = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = lt
	dQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[102])))
	dR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[146])))
	dS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[168])))
	a5 = Fn5135(m, b+560, b+672, dQ, dR, dS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[169]))) = a5
	if a5 == 0 {
		goto a
	}
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = a6
	aJ = m.G1
	lu = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = lu
	dT = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[102])))
	dU = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[171])))
	dV = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[172])))
	a7 = Fn5135(m, b+552, b+672, dT, dU, dV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[173]))) = a7
	if a7 == a6 {
		goto a
	}
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = a8
	aK = m.G1
	lv = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = lv
	dW = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[102])))
	dX = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[175])))
	dY = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[176])))
	a9 = Fn5135(m, b+544, b+672, dW, dX, dY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[177]))) = a9
	if a9 == a8 {
		goto a
	}
	as = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = dZ
	lw = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = lw
	d0 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[102])))
	d1 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[127])))
	d2 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[180])))
	ba = Fn5135(m, b+536, b+672, d0, d1, d2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[181]))) = ba
	if ba == 0 {
		goto a
	}
	at = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = d3
	lx = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = lx
	d4 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[102])))
	d5 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[184])))
	d6 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[185])))
	bb = Fn5135(m, b+528, b+672, d4, d5, d6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[186]))) = bb
	if bb == 0 {
		goto a
	}
	ag = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = d8
	ly = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ly
	d9 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[102])))
	ea = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[188])))
	eb = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[189])))
	bc = Fn5135(m, b+520, b+672, d9, ea, eb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[190]))) = bc
	if bc == 0 {
		goto a
	}
	au = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = ec
	lz = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = lz
	ed = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[102])))
	ee = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[127])))
	ef = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[193])))
	bd = Fn5135(m, b+512, b+672, ed, ee, ef, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[194]))) = bd
	if bd == 0 {
		goto a
	}
	av = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = eg
	lA = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = lA
	eh = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[102])))
	ei = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[140])))
	ej = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[197])))
	be = Fn5135(m, b+504, b+672, eh, ei, ej, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[198]))) = be
	if be == 0 {
		goto a
	}
	E = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = el
	em = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = em
	lB = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[202])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = lB
	en = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[102])))
	eo = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[203])))
	ep = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[204])))
	bf = Fn5135(m, b+496, b+672, en, eo, ep, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[205]))) = bf
	if bf == 0 {
		goto a
	}
	ah = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = eq
	bg = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = bg
	lC = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = lC
	er = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[102])))
	es = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[207])))
	et = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[208])))
	bh = Fn5135(m, b+488, b+672, er, es, et, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[209]))) = bh
	if bh == 0 {
		goto a
	}
	o = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = ex
	lD = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[213])))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[214])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = base.I64_rotl(lF, int64(32))
	ey = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[102])))
	ez = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[215])))
	eA = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[216])))
	bi = Fn5135(m, b+480, b+672, ey, ez, eA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[217]))) = bi
	if bi == 0 {
		goto a
	}
	ai = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = eC
	lG = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = lG
	eD = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[102])))
	eE = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[146])))
	eF = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[220])))
	bj = Fn5135(m, b+472, b+672, eD, eE, eF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[221]))) = bj
	if bj == 0 {
		goto a
	}
	C = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = eJ
	lH = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = lH
	eK = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[102])))
	eL = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[146])))
	eM = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[226])))
	bk = Fn5135(m, b+464, b+672, eK, eL, eM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[227]))) = bk
	if bk == 0 {
		goto a
	}
	p = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = eS
	lI = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = lI
	eT = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[102])))
	eU = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[234])))
	eV = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[235])))
	bl = Fn5135(m, b+456, b+672, eT, eU, eV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[236]))) = bl
	if bl == 0 {
		goto a
	}
	F = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = eY
	lJ = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[237])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = lJ
	eZ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[102])))
	e0 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[238])))
	e1 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[239])))
	bm = Fn5135(m, b+448, b+672, eZ, e0, e1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[240]))) = bm
	if bm == 0 {
		goto a
	}
	G = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = e4
	lK = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[242])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = lK
	e5 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[102])))
	e6 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[243])))
	e7 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[244])))
	bn = Fn5135(m, b+440, b+672, e5, e6, e7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[245]))) = bn
	if bn == 0 {
		goto a
	}
	H = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = fa
	lL = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[246])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = lL
	fb = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[102])))
	fc = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[247])))
	fd = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[248])))
	bo = Fn5135(m, b+432, b+672, fb, fc, fd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[249]))) = bo
	if bo == 0 {
		goto a
	}
	I = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = fg
	lM = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[250])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = lM
	fh = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[102])))
	fi = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[251])))
	fj = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[252])))
	bp = Fn5135(m, b+424, b+672, fh, fi, fj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[253]))) = bp
	if bp == 0 {
		goto a
	}
	J = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = fm
	lN = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = lN
	fn = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[102])))
	fo = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[255])))
	fp = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[256])))
	bq = Fn5135(m, b+416, b+672, fn, fo, fp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[257]))) = bq
	if bq == 0 {
		goto a
	}
	K = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = fs
	lO = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[258])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = lO
	ft = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[102])))
	fu = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[259])))
	fv = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[260])))
	br = Fn5135(m, b+408, b+672, ft, fu, fv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[261]))) = br
	if br == 0 {
		goto a
	}
	L = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = fy
	lP = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = lP
	fz = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[102])))
	fA = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[263])))
	fB = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[252])))
	bs = Fn5135(m, b+400, b+672, fz, fA, fB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[264]))) = bs
	if bs == 0 {
		goto a
	}
	N = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = fE
	lQ = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[265])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = lQ
	fF = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[102])))
	fG = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[266])))
	fH = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[244])))
	bt = Fn5135(m, b+392, b+672, fF, fG, fH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[267]))) = bt
	if bt == 0 {
		goto a
	}
	O = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = fK
	lR = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = lR
	fL = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[102])))
	fM = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[269])))
	fN = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[248])))
	bu = Fn5135(m, b+384, b+672, fL, fM, fN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[270]))) = bu
	if bu == 0 {
		goto a
	}
	P = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = fQ
	lS = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[271])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = lS
	fR = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[102])))
	fS = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[272])))
	fT = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[252])))
	bv = Fn5135(m, b+376, b+672, fR, fS, fT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[273]))) = bv
	if bv == 0 {
		goto a
	}
	Q = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = fW
	lT = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = lT
	fX = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[102])))
	fY = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[275])))
	fZ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[256])))
	bw = Fn5135(m, b+368, b+672, fX, fY, fZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[276]))) = bw
	if bw == 0 {
		goto a
	}
	R = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = f2
	lU = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[277])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = lU
	f3 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[102])))
	f4 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[278])))
	f5 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[260])))
	bx = Fn5135(m, b+360, b+672, f3, f4, f5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[279]))) = bx
	if bx == 0 {
		goto a
	}
	S = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = f8
	lV = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = lV
	f9 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[102])))
	ga = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[281])))
	gb = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[252])))
	by = Fn5135(m, b+352, b+672, f9, ga, gb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[282]))) = by
	if by == 0 {
		goto a
	}
	q = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = gh
	lW = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[288])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = lW
	gi = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[102])))
	gj = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[289])))
	gk = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[290])))
	bz = Fn5135(m, b+344, b+672, gi, gj, gk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[291]))) = bz
	if bz == 0 {
		goto a
	}
	aj = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = gm
	lX = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[294])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = lX
	gn = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[102])))
	gp = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[295])))
	gq = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[296])))
	bA = Fn5135(m, b+336, b+672, gn, gp, gq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[297]))) = bA
	if bA == 0 {
		goto a
	}
	r = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = gv
	gw = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = gw
	lY = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[303])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = lY
	gx = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[102])))
	gy = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[304])))
	gz = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[305])))
	bB = Fn5135(m, b+328, b+672, gx, gy, gz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[306]))) = bB
	if bB == 0 {
		goto a
	}
	T = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = gC
	lZ = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[307])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = lZ
	gD = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[102])))
	gE = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[308])))
	gF = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[309])))
	bC = Fn5135(m, b+320, b+672, gD, gE, gF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[310]))) = bC
	if bC == 0 {
		goto a
	}
	aw = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = gG
	l0 = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[311])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = l0
	gH = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[102])))
	gI = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[312])))
	gJ = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[313])))
	bD = Fn5135(m, b+312, b+672, gH, gI, gJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[314]))) = bD
	if bD == 0 {
		goto a
	}
	ax = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = gK
	l1 = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[315])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = l1
	gL = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[102])))
	gM = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[316])))
	gN = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[317])))
	bE = Fn5135(m, b+304, b+672, gL, gM, gN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[318]))) = bE
	if bE == 0 {
		goto a
	}
	ay = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = gO
	l2 = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l2
	gP = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[102])))
	gQ = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[320])))
	gR = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[317])))
	bF = Fn5135(m, b+296, b+672, gP, gQ, gR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[321]))) = bF
	if bF == 0 {
		goto a
	}
	k = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[102])))
	g1 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[328])))
	g2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[329])))
	l3 = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = l3
	bG = Fn5135(m, b+288, b+672, g0, g1, g2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[331]))) = bG
	if bG == 0 {
		goto a
	}
	e = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = he
	l4 = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[335])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = l4
	hf = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[102])))
	hg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[336])))
	hh = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[337])))
	bH = Fn5135(m, b+280, b+672, hf, hg, hh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[338]))) = bH
	if bH == 0 {
		goto a
	}
	s = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = hm
	bI = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = bI
	l5 = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[341])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = l5
	hn = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[102])))
	ho = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[342])))
	hp = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[343])))
	bJ = Fn5135(m, b+272, b+672, hn, ho, hp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[344]))) = bJ
	if bJ == 0 {
		goto a
	}
	x = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = hr
	hs = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = hs
	ht = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = ht
	hu = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = hu
	l6 = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l6
	hv = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[102])))
	hw = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[346])))
	hx = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[347])))
	bK = Fn5135(m, b+264, b+672, hv, hw, hx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[348]))) = bK
	if bK == 0 {
		goto a
	}
	U = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = hy
	hz = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = hz
	hA = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = hA
	l7 = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[350])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = l7
	hB = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[102])))
	hC = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[351])))
	hD = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[352])))
	bL = Fn5135(m, b+256, b+672, hB, hC, hD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[353]))) = bL
	if bL == 0 {
		goto a
	}
	az = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = hE
	l8 = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[354])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = l8
	hF = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[102])))
	hG = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[320])))
	hH = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[355])))
	bM = Fn5135(m, b+248, b+672, hF, hG, hH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[356]))) = bM
	if bM == 0 {
		goto a
	}
	l = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = hI
	hJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = hJ
	hK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = hP
	hQ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[102])))
	hR = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[359])))
	hS = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[360])))
	l9 = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[361])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = l9
	bN = Fn5135(m, b+240, b+672, hQ, hR, hS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[362]))) = bN
	if bN == 0 {
		goto a
	}
	ak = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = hT
	bO = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = bO
	ma = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ma
	hU = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[102])))
	hV = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[364])))
	hW = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[365])))
	bP = Fn5135(m, b+232, b+672, hU, hV, hW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[366]))) = bP
	if bP == 0 {
		goto a
	}
	t = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = hX
	hY = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = h1
	h2 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = h2
	mb = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[369])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = mb
	h3 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[102])))
	h4 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[351])))
	h5 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[370])))
	bQ = Fn5135(m, b+224, b+672, h3, h4, h5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[371]))) = bQ
	if bQ == 0 {
		goto a
	}
	aA = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = h6
	mc = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[372])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = mc
	h7 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[102])))
	h8 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[373])))
	h9 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[374])))
	bR = Fn5135(m, b+216, b+672, h7, h8, h9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[375]))) = bR
	if bR == 0 {
		goto a
	}
	aB = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = ia
	md = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[376])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = md
	ib = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[102])))
	ic = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[377])))
	id = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[378])))
	bS = Fn5135(m, b+208, b+672, ib, ic, id, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[379]))) = bS
	if bS == 0 {
		goto a
	}
	al = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = ie
	ig = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = ig
	me = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[381])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = me
	ih = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[102])))
	ii = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[382])))
	ij = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[383])))
	bT = Fn5135(m, b+200, b+672, ih, ii, ij, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[384]))) = bT
	if bT == 0 {
		goto a
	}
	i = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = ik
	il = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = il
	im = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = im
	in = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = in
	io = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[387])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = io
	ip = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[388])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = ip
	iq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = iq
	ir = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = ir
	is = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = is
	it = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = it
	bU = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = bU
	mf = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[392])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = mf
	iu = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[102])))
	iv = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[393])))
	iw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[394])))
	bV = Fn5135(m, b+192, b+672, iu, iv, iw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[395]))) = bV
	if bV == 0 {
		goto a
	}
	y = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[396])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = ix
	iy = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = iy
	iz = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = iz
	iA = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = iA
	bW = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = bW
	mg = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[397])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = mg
	iB = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[102])))
	iC = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[398])))
	iD = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[399])))
	bX = Fn5135(m, b+184, b+672, iB, iC, iD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[400]))) = bX
	if bX == 0 {
		goto a
	}
	d = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = iE
	iF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[396])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = iF
	iG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = iG
	iH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[401])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = iH
	iI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = iI
	iJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[403])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = iJ
	iK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = iK
	iL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[405])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = iL
	iM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = iM
	iN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[407])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = iN
	iO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[408])))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = iO
	iP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[409])))
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = iP
	iQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[410])))
	*(*int32)(unsafe.Add(a, uint32(b)+720)) = iQ
	iR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[411])))
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = iR
	iS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[412])))
	*(*int32)(unsafe.Add(a, uint32(b)+728)) = iS
	iT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[413])))
	*(*int32)(unsafe.Add(a, uint32(b)+732)) = iT
	iU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[414])))
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = iU
	iV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+740)) = iV
	aL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = aL
	bY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+772)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+768)) = bZ
	iW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[102])))
	iX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[415])))
	iY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[416])))
	mh = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[417])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = mh
	b0 = Fn5135(m, b+176, b+672, iW, iX, iY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[418]))) = b0
	if b0 == 0 {
		goto a
	}
	aC = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = iZ
	mi = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[419])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = mi
	i0 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[102])))
	i1 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[408])))
	i2 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[420])))
	b1 = Fn5135(m, b+168, b+672, i0, i1, i2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[421]))) = b1
	if b1 == 0 {
		goto a
	}
	n = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[422])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = i3
	i4 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = i4
	i5 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[423])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = i5
	i6 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[424])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = i6
	i7 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[425])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = i7
	i8 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[426])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = i8
	i9 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[427])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = i9
	ja = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[102])))
	jb = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[428])))
	jc = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[429])))
	mj = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = mj
	b2 = Fn5135(m, b+160, b+672, ja, jb, jc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[431]))) = b2
	if b2 == 0 {
		goto a
	}
	f = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = jd
	je = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[432])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = je
	jf = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = jf
	aM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[433])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = aM
	jg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[434])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = jg
	jh = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = jh
	ji = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[436])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = ji
	jj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[437])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = jj
	jk = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[438])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = jk
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+728)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+732)) = aM
	jl = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[439])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = jl
	jm = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[440])))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = jm
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+720)) = b3
	mk = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[441])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = mk
	jn = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[102])))
	jo = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[442])))
	jp = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[443])))
	b4 = Fn5135(m, b+152, b+672, jn, jo, jp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[444]))) = b4
	if b4 == 0 {
		goto a
	}
	g = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = jq
	jr = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[445])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = jr
	js = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[446])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = js
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = b6
	jt = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[447])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = jt
	ju = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[448])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = ju
	jv = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = jv
	jw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[449])))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = jw
	ml = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[450])))
	*(*int64)(unsafe.Add(a, uint32(b)+716)) = ml
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[451])))
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+728)) = b7
	jx = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[427])))
	*(*int32)(unsafe.Add(a, uint32(b)+732)) = jx
	mm = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[452])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = mm
	jy = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[102])))
	jz = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[453])))
	jA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[454])))
	b8 = Fn5135(m, b+144, b+672, jy, jz, jA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[455]))) = b8
	if b8 == 0 {
		goto a
	}
	z = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = jB
	jC = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[456])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = jC
	jD = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[448])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = jD
	jE = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[457])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = jE
	jF = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[458])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = jF
	mn = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[459])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = mn
	jG = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[102])))
	jH = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[460])))
	jI = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[461])))
	b9 = Fn5135(m, b+136, b+672, jG, jH, jI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[462]))) = b9
	if b9 == 0 {
		goto a
	}
	j = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = jJ
	jK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[463])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = jK
	jL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[456])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = jL
	jM = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[464])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = jM
	jN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[465])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = jN
	ca = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+720)) = cd
	jO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[466])))
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = jO
	mo = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[467])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = mo
	jP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[102])))
	jQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[468])))
	jR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[469])))
	ce = Fn5135(m, b+128, b+672, jP, jQ, jR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[470]))) = ce
	if ce == 0 {
		goto a
	}
	am = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = jS
	jT = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = jT
	mp = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[471])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = mp
	jU = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[102])))
	jV = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[103])))
	jW = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[472])))
	cf = Fn5135(m, b+120, b+672, jU, jV, jW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[473]))) = cf
	if cf == 0 {
		goto a
	}
	V = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = jX
	jY = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = jY
	jZ = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[474])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = jZ
	mq = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[475])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = mq
	j0 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[102])))
	j1 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[215])))
	j2 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[476])))
	cg = Fn5135(m, b+112, b+672, j0, j1, j2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[477]))) = cg
	if cg == 0 {
		goto a
	}
	W = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = j3
	j4 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = j4
	j5 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = j5
	mr = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[478])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = mr
	j6 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[102])))
	j7 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[351])))
	j8 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[479])))
	ch = Fn5135(m, b+104, b+672, j6, j7, j8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[480]))) = ch
	if ch == 0 {
		goto a
	}
	aD = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = j9
	ms = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[481])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ms
	ka = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[102])))
	kb = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[373])))
	kc = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[374])))
	ci = Fn5135(m, b+96, b+672, ka, kb, kc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[482]))) = ci
	if ci == 0 {
		goto a
	}
	an = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = kd
	ke = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[483])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = ke
	mt = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[484])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = mt
	kf = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[102])))
	kg = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[316])))
	kh = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[485])))
	cj = Fn5135(m, b+88, b+672, kf, kg, kh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[486]))) = cj
	if cj == 0 {
		goto a
	}
	A = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = ki
	kj = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[487])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = kj
	kk = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = kk
	kl = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = kl
	km = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = km
	mu = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[488])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = mu
	kn = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[102])))
	ko = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[103])))
	kp = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[489])))
	ck = Fn5135(m, b+80, b+672, kn, ko, kp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[490]))) = ck
	if ck == 0 {
		goto a
	}
	ao = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = kq
	kr = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[483])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = kr
	mv = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[491])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = mv
	ks = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[102])))
	kt = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[316])))
	ku = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[492])))
	cl = Fn5135(m, b+72, b+672, ks, kt, ku, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[493]))) = cl
	if cl == 0 {
		goto a
	}
	u = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = kv
	kw = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = kw
	kx = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = kx
	ky = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[466])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = ky
	kz = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[474])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = kz
	kA = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[494])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = kA
	mw = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = mw
	kB = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[102])))
	kC = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[346])))
	kD = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[496])))
	cm = Fn5135(m, b+64, b+672, kB, kC, kD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[497]))) = cm
	if cm == 0 {
		goto a
	}
	ap = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = kE
	kF = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[483])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = kF
	mx = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[498])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = mx
	kG = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[102])))
	kH = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[499])))
	kI = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[500])))
	cn = Fn5135(m, b+56, b+672, kG, kH, kI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[501]))) = cn
	if cn == 0 {
		goto a
	}
	aE = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = kJ
	my = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[502])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = my
	kK = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[102])))
	kL = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[503])))
	kM = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[504])))
	co = Fn5135(m, b+48, b+672, kK, kL, kM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[505]))) = co
	if co == 0 {
		goto a
	}
	aF = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = kN
	mz = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[506])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = mz
	kO = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[102])))
	kP = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[215])))
	kQ = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[504])))
	cp = Fn5135(m, b+40, b+672, kO, kP, kQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[507]))) = cp
	if cp == 0 {
		goto a
	}
	aq = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = kR
	kS = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = kS
	mA = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[508])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = mA
	kT = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[102])))
	kU = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[103])))
	kV = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[509])))
	cq = Fn5135(m, b+32, b+672, kT, kU, kV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[510]))) = cq
	if cq == 0 {
		goto a
	}
	X = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = kW
	kX = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[511])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = kX
	kY = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[483])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = kY
	mB = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[512])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = mB
	kZ = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[102])))
	k0 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[513])))
	k1 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[514])))
	cr = Fn5135(m, b+24, b+672, kZ, k0, k1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[515]))) = cr
	if cr == 0 {
		goto a
	}
	v = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = k2
	k3 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[516])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = k3
	k4 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[511])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = k4
	k5 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[408])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = k5
	k6 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[517])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = k6
	k7 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[518])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = k7
	mC = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[519])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = mC
	k8 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[102])))
	k9 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[351])))
	la = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[520])))
	cs = Fn5135(m, b+16, b+672, k8, k9, la, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[521]))) = cs
	if cs == 0 {
		goto a
	}
	ar = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[522])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = lb
	ct = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = ct
	mD = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[523])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = mD
	lc = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[102])))
	ld = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[524])))
	le = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[525])))
	cu = Fn5135(m, b+8, b+672, lc, ld, le, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[526]))) = cu
	if cu == 0 {
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cv {
		aG = 0
		goto b
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cw
	aN = 0
	if cw == aN {
		cz = aN
		goto c
	}
	aG = aN
b:
	m.G0 = b + 784
	return aG
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aG = cz
	goto b
a:
	cx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cx {
		aG = aP
		goto b
	}
	aO = -1
	cy = cx + aO
	*(*int32)(unsafe.Add(a, uint32(c))) = cy
	if cy != 0 {
		aG = aO
		goto b
	}
	cz = aO
	goto c
}
func Fn6806(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, ii, b, c7, ak, ij, cf, C, ik, c8, aH, c9, bb, da, il, D int32
	var E, x, im, db, in, dc, io, ip, y, iq, dd, ir, de, is, it, cg int32
	var df, dg, ch, dh, di, dj, dk, dl, dm, dn, do, aI, iu, iv, iw, ci int32
	var bc, dp, ix, dq, iy, iz, cj, dr, iA, iB, iC, ck, ds, iD, bd, iE int32
	var iF, aJ, iG, dt, du, aK, iH, iI, iJ, al, iK, iL, iM, iN, iO, iP int32
	var c, dv, iQ, cl, iR, aL, dw, dx, iS, iT, iU, dy, cm, S, iV, dz int32
	var iW, dA, iX, iY, l, dB, dC, dD, dE, iZ, i0, am, dF, cn, dG, dH int32
	var dI, co, dJ, dK, cp, i1, dL, i2, i3, i4, i5, i6, i7, i8, i9, ja int32
	var jb, jc, aM, dM, jd, cq, je, aN, dN, dO, jf, jg, jh, dP, cr, dQ int32
	var dR, dS, cs, dT, dU, dV, ji, be, jj, u, dW, dX, dY, jk, jl, jm int32
	var dZ, ct, d0, d1, jn, jo, jp, d2, cu, d3, d4, jq, cv, d5, d6, d7 int32
	var jr, an, d8, js, jt, d9, ao, ea, eb, ec, ap, ed, z, h, ee, ef int32
	var eg, ju, jv, jw, jx, eh, ei, bf, ej, bg, jy, cw, F, jz, ek, aO int32
	var el, bh, em, jA, aq, aP, aQ, en, jB, cx, jC, aR, eo, ep, jD, jE int32
	var jF, eq, cy, er, es, et, eu, T, jG, ev, jH, ew, jI, jJ, n, ex int32
	var ey, ez, eA, eB, eC, jK, jL, jM, jN, A, eD, eE, eF, jO, eG, jP int32
	var eH, jQ, jR, bi, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, j, i, eR int32
	var eS, eT, jS, cz, jT, aS, eU, eV, jU, jV, jW, cA, cB, eW, U, jX int32
	var eX, jY, eY, jZ, j0, v, cC, eZ, e0, e1, e2, j1, j2, ar, as, e3 int32
	var e4, cD, e5, e6, bj, V, G, bk, d, e7, e8, e9, fa, fb, fc, j3 int32
	var fd, j4, fe, j5, j6, ff, fg, fh, fi, cE, j7, fj, j8, aT, j9, ka int32
	var kb, kc, cF, kd, fk, ke, kf, H, cG, kg, fl, kh, fm, ki, kj, w int32
	var fn, fo, kk, kl, at, au, fp, fq, cH, fr, fs, bl, W, bm, aU, aV int32
	var ft, fu, aW, fv, fw, km, kn, I, cI, ko, fx, kp, fy, kq, kr, bn int32
	var fz, fA, cJ, cK, cL, fB, fC, bo, av, ks, kt, cM, ku, kv, kw, fD int32
	var fE, kx, J, ky, kz, kA, kB, kC, kD, bp, fF, fG, fH, kE, kF, kG int32
	var cN, fI, fJ, bq, kH, kI, kJ, kK, kL, kM, kN, aX, kO, kP, aw, kQ int32
	var cO, cP, fK, fL, fM, kR, K, fN, kS, kT, ax, fO, fP, fQ, fR, kU int32
	var fS, fT, fU, kV, L, N, O, br, kW, P, kX, kY, kZ, k0, k1, k2 int32
	var k3, cQ, fV, aY, k4, k5, k6, cR, X, fW, k7, k8, bs, k9, fX, ay int32
	var fY, fZ, bt, la, Q, f0, lb, lc, az, f1, f2, f3, f4, f5, cS, ld int32
	var f6, f7, f8, aZ, a0, bu, bv, bw, le, lf, lg, cT, o, p, q, r int32
	var s, t, bx, aA, by, bz, bA, cU, bB, aB, Y, bC, f9, ga, gb, bD int32
	var gc, gd, ge, bE, gf, gg, gh, gi, gj, bF, gk, gl, gm, bG, gn, gp int32
	var gq, bH, gr, gs, gt, B, lh, cV, li, gu, gv, cW, gw, a1, gx, cX int32
	var gy, gz, gA, gB, aC, lj, cY, Z, lk, gC, cZ, gD, c0, gE, ll, aa int32
	var ab, ac, gF, lm, c1, ln, a2, gG, gH, lo, lp, lq, c2, gI, lr, ls int32
	var lt, lu, c3, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, c4, gS, gT, gU int32
	var lv, ad, lw, lx, ly, lz, lA, bI, gV, gW, gX, gY, bJ, lB, bK, bL int32
	var gZ, g0, g1, g2, g3, g4, aD, bM, bN, lC, lD, bO, g5, g6, g7, g8 int32
	var g9, ha, aE, hb, bP, lE, bQ, bR, hc, hd, he, hf, hg, hh, bS, hi int32
	var hj, hk, bT, hl, hm, hn, bU, ho, hp, bV, a3, hq, hr, hs, ht, lF int32
	var lG, lH, lI, a4, c5, hu, hv, aF, hw, hx, hy, hz, hA, hB, hC, ae int32
	var hD, lJ, lK, lL, hE, hF, bW, bX, hG, hH, hI, bY, lM, R, hJ, lN int32
	var lO, aG, hK, hL, hM, hN, hO, hP, hQ, hR, e, f, g, bZ, a5, a6 int32
	var a7, a8, a9, b0, ba, b1, hS, hT, b2, hU, hV, b3, hW, hX, b4, hY int32
	var hZ, b5, h0, h1, b6, h2, h3, h4, c6, b7, b8, b9, ca, cb, cc, cd int32
	var h5, h6, af, ce, ag, ah, ai, aj, h7, h8, h9, ia, ib, ic, id, ie int32
	var ig, ih int32
	_ = lD
	k = 0
	ii = m.G0
	b = ii - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	c7 = 4
	ak = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ij = *(*int32)(unsafe.Add(a, uint32(ak)+92))
	cf = ij
a5:
	C = *(*int32)(unsafe.Add(a, uint32(cf)))
	if C == 0 {
		goto a6
	}
	ik = m.G5
	if C != ik {
		goto a7
	}
a6:
	c8 = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	if c8 != 0 {
		cf = c8
		goto a5
	}
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aH
	D = aH
	E = aH
	x = aH
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	im = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[527])))
	in = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(in)+72))
	if dc == 0 {
		goto a9
	}
	io = m.T0[dc].(func(*base.Module, int32, int32) int32)(m, l0, db)
	a = m.M
	y = io
ba:
	if y == 0 {
		goto af
	}
	iq = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[528])))
	ir = *(*int32)(unsafe.Add(a, uint32(y)+4))
	de = *(*int32)(unsafe.Add(a, uint32(ir)+72))
	if de == 0 {
		goto bb
	}
	is = m.T0[de].(func(*base.Module, int32, int32) int32)(m, y, dd)
	a = m.M
	cg = is
bc:
	if cg == 0 {
		goto af
	}
	df = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < df {
		goto ag
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dg
	if dg != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ag:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ch
	if E == ch {
		goto g
	}
	dh = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dh {
		goto g
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = di
	if di != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
g:
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dj
	if D == dj {
		goto h
	}
	dk = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dk {
		goto h
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dl
	if dl != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dm
	if x == dm {
		goto i
	}
	dn = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dn {
		goto i
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = do
	if do != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	c = cg
bd:
	dv = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[529])))
	cl = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[530])))
	iR = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	aL = m.Env.X_PyDict_GetItem_KnownHash(m, iQ, cl, iR)
	a = m.M
	if aL == 0 {
		goto be
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dw {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = dw + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aL
	S = aL
bg:
	iV = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[531])))
	iW = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(iW)+72))
	if dA == 0 {
		goto bh
	}
	iX = m.T0[dA].(func(*base.Module, int32, int32) int32)(m, S, dz)
	a = m.M
	l = iX
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	dB = 108
	if l != 0 {
		goto bj
	}
	e = 0
	f = c
	g = dB
a:
	bZ = 0
	a5 = bZ
	a6 = bZ
	a7 = e
	a8 = f
	a9 = bZ
	b0 = g
	ba = bZ
j:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if b1 == 0 {
		goto k
	}
	hS = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < hS {
		goto k
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = hT
	if hT != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
k:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if b2 == 0 {
		goto l
	}
	hU = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < hU {
		goto l
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = hV
	if hV != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
l:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if b3 == 0 {
		goto m
	}
	hW = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < hW {
		goto m
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = hX
	if hX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
m:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if b4 == 0 {
		goto n
	}
	hY = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < hY {
		goto n
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = hZ
	if hZ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
n:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if b5 == 0 {
		goto o
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < h0 {
		goto o
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = h1
	if h1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
o:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if b6 == 0 {
		goto p
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < h2 {
		goto p
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = h3
	if h3 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
p:
	h4 = m.G1
	Fn6747(m, h4+65976, b0, h4+4249)
	a = m.M
	c6 = 0
	if a8 == c6 {
		af = a5
		ce = c6
		ag = a6
		ah = a7
		ai = a9
		aj = ba
		goto q
	}
	b7 = a5
	b8 = c6
	b9 = a6
	ca = a7
	cb = a8
	cc = a9
	cd = ba
bk:
	h5 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < h5 {
		af = b7
		ce = b8
		ag = b9
		ah = ca
		ai = cc
		aj = cd
		goto q
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = h6
	if h6 != 0 {
		af = b7
		ce = b8
		ag = b9
		ah = ca
		ai = cc
		aj = cd
		goto q
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
	af = b7
	ce = b8
	ag = b9
	ah = ca
	ai = cc
	aj = cd
q:
	if af == 0 {
		goto r
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < h7 {
		goto r
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = h8
	if h8 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
r:
	if ag == 0 {
		goto s
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < h9 {
		goto s
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ia
	if ia != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
s:
	if ai == 0 {
		goto t
	}
	ib = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ib {
		goto t
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ic
	if ic != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
t:
	if aj == 0 {
		goto u
	}
	id = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < id {
		goto u
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ie
	if ie != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
u:
	if ah == 0 {
		goto v
	}
	ig = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ig {
		goto v
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ih
	if ih != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
v:
	m.G0 = b + 80
	return ce
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	c9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c9 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = c9 + 1
bl:
	bb = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bb
	da = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < da {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = da + 1
bm:
	il = m.Env.PyException_GetTraceback(m, C)
	a = m.M
	D = C
	E = bb
	x = il
	goto a8
a9:
	ip = m.Env.PyObject_GetAttr(m, l0, db)
	a = m.M
	y = ip
	goto ba
af:
	Fn6735(m, y)
	a = m.M
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI
	Fn6735(m, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aI
	iu = m.G4
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	iw = Fn6746(m, ak, iv)
	a = m.M
	if iw != 0 {
		goto bn
	}
	Fn6751(m, ak, E, D, x)
	a = m.M
	e = 0
	f = aI
	g = 101
	goto a
bb:
	it = m.Env.PyObject_GetAttr(m, y, dd)
	a = m.M
	cg = it
	goto bc
bn:
	ci = m.G1
	Fn6747(m, ci+65976, 101, ci+4249)
	a = m.M
	Fn6748(m, ak, b+60, b+64, b+56)
	a = m.M
	bc = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn6743(m, bc, b+52, b+48, b+44)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[532])))
	ix = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(ix)+72))
	if dq == 0 {
		goto bo
	}
	iy = m.T0[dq].(func(*base.Module, int32, int32) int32)(m, l0, dp)
	a = m.M
	cj = iy
bp:
	if cj != 0 {
		goto bq
	}
	dr = 0
	Fn6735(m, dr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dr
	iA = m.G4
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = Fn6746(m, bc, iB)
	a = m.M
	if iC != 0 {
		goto br
	}
	aK = 104
d:
	iH = *(*int32)(unsafe.Add(a, uint32(b)+52))
	iI = *(*int32)(unsafe.Add(a, uint32(b)+48))
	iJ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn6751(m, bc, iH, iI, iJ)
	a = m.M
	Fn6751(m, ak, E, D, x)
	a = m.M
	e = 0
	f = aI
	g = aK
	goto a
bo:
	iz = m.Env.PyObject_GetAttr(m, l0, dp)
	a = m.M
	cj = iz
	goto bp
bq:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = al
	iK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn6735(m, iK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = al
	iL = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn6735(m, iL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = al
	iM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn6735(m, iM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = al
	iN = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn6735(m, iN)
	a = m.M
	iO = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn6735(m, iO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	iP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn6735(m, iP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = al
	Fn6751(m, ak, E, D, x)
	a = m.M
	c = cj
	goto bd
br:
	ck = m.G1
	Fn6747(m, ck+65976, 104, ck+4249)
	a = m.M
	Fn6748(m, bc, b+40, b+36, b+32)
	a = m.M
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = ds
	iD = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[533])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iD
	bd = 106
	iE = m.G10
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	aJ = Fn6750(m, iF, b+4, -2147483647)
	a = m.M
	if aJ == ds {
		aK = bd
		goto d
	}
	iG = m.G5
	Fn6799(m, aJ, iG)
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dt {
		aK = bd
		goto d
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = du
	if du != 0 {
		aK = bd
		goto d
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	aK = bd
	goto d
be:
	dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if dx == 0 {
		goto ah
	}
	iS = m.G15
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	iU = m.Env.PyErr_GivenExceptionMatches(m, dx, iT)
	a = m.M
	if iU != 0 {
		goto bs
	}
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dy
	e = dy
	f = c
	g = 108
	goto a
ah:
	cm = Fn6754(m, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cm
	if cm != 0 {
		S = cm
		goto bg
	}
	e = 0
	f = c
	g = 108
	goto a
bs:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ah
bh:
	iY = m.Env.PyObject_GetAttr(m, S, dz)
	a = m.M
	l = iY
	goto bi
bj:
	dC = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dC {
		goto ai
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dD
	if dD != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	dE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dE {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = dE + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	iZ = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[534])))
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	am = m.Env.PyObject_VectorcallMethod(m, i0, b, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = am
	dF = *(*int32)(unsafe.Add(a, uint32(l)))
	if dF < 1073741824 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
w:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = co
	if am == co {
		e = co
		f = c
		g = dB
		goto a
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dJ {
		goto aj
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dK
	if dK != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	if am == l0 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	cp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i1 = m.G20
	if cp != i1 {
		goto bw
	}
	dL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dL {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dL + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ae = c
by:
	hD = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[535])))
	*(*int32)(unsafe.Add(a, uint32(b))) = lJ
	lK = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[536])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = lK
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae
	lL = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	hE = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	hF = Fn6811(m, b, lL+26, hE<<25>>31+int32(uint32(hE)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hF
	bW = 0
	bX = 109
	if hF == bW {
		e = bW
		f = c
		g = bX
		goto a
	}
	hG = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hG {
		goto ak
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hH
	if hH != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ak:
	hI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hI
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	bY = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bY
	lM = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[537])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	if R == 0 {
		e = bW
		f = c
		g = bX
		goto a
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hJ {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = hJ + 1
bz:
	lN = m.G3
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	aG = m.Env.PyObject_Vectorcall(m, lO, b+24, int32(-2147483647), R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aG
	Fn6735(m, hI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	hK = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < hK {
		goto al
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = hL
	if hL != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	hM = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hM {
		goto am
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hN
	if hN != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
am:
	hO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hO
	if aG == hO {
		e = bW
		f = c
		g = bX
		goto a
	}
	Fn6799(m, aG, 0)
	a = m.M
	hP = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < hP {
		goto an
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = hQ
	if hQ != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
an:
	hR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hR
	e = hR
	f = c
	g = bX
	goto a
bu:
	cn = dF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cn
	if cn == 0 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	dH = cn
bB:
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dI
	if dI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto w
bA:
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	dG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dG {
		goto w
	}
	dH = dG
	goto bB
bv:
	dM = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[529])))
	cq = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[538])))
	je = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, jd, cq, je)
	a = m.M
	if aN == 0 {
		goto bC
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dN {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = dN + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aN
	dQ = aN
bE:
	dR = 0
	dS = m.Env.PySequence_Contains(m, dQ, c)
	a = m.M
	if dS < dR {
		dX = dR
		goto ao
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dT = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < dT {
		goto ap
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = dU
	if dU != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	dV = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[529])))
	be = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[538])))
	jj = *(*int32)(unsafe.Add(a, uint32(be)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, ji, be, jj)
	a = m.M
	if dS != 1 {
		goto bF
	}
	if u == 0 {
		goto bG
	}
	dW = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dW {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = dW + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	a3 = u
bI:
	hq = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+52))
	hs = *(*int32)(unsafe.Add(a, uint32(hq)+56))
	if hs == 0 {
		goto aq
	}
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+4))
	if ht == 0 {
		goto aq
	}
	lF = m.T0[ht].(func(*base.Module, int32, int32) int32)(m, a3, c)
	a = m.M
	a4 = lF
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a4
	if a4 == 0 {
		goto as
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hu = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < hu {
		goto at
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = hv
	if hv != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
at:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aF
	hw = aF
	hx = a4
	hy = b + 64
	hz = aF
	hA = aF
	hB = aF
	hC = aF
bJ:
	*(*int32)(unsafe.Add(a, uint32(hy))) = 0
	b7 = hC
	b8 = hx
	b9 = hz
	ca = hA
	cb = c
	cc = hB
	cd = hw
	goto bk
bw:
	i2 = m.G34
	if cp != i2 {
		goto bK
	}
	i3 = m.G34
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)+44))
	i5 = m.T0[i4].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	aM = i5
au:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aM
	if aM != 0 {
		ae = aM
		goto by
	}
	e = 0
	f = c
	g = 109
	goto a
bK:
	i6 = m.G33
	if cp == i6 {
		i7 = m.G33
		i8 = *(*int32)(unsafe.Add(a, uint32(i7)+44))
		i9 = m.T0[i8].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		aM = i9
		goto au
	}
	ja = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[539])))
	jc = m.Env.PyObject_Format(m, c, jb)
	a = m.M
	aM = jc
	goto au
as:
	e = 0
	f = c
	g = 111
	goto a
bF:
	if u == 0 {
		goto bL
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d0 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = d0 + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	d3 = u
bN:
	d4 = 0
	jq = m.Env.PyObject_SetItem(m, d3, c, l0)
	a = m.M
	if jq < d4 {
		ed = d4
		goto av
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b)+64))
	d5 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < d5 {
		goto aw
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = d6
	if d6 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d7 {
		an = c
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d7 + 1
	jr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	an = jr
bO:
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	d8 = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[540])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = js
	jt = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[541])))
	d9 = 0
	ao = m.Env.PyObject_VectorcallMethod(m, jt, b, int32(-2147483646), d9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	if an == d9 {
		goto x
	}
	ea = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ea {
		goto x
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = eb
	if eb != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	ec = 114
	if ao != 0 {
		goto bP
	}
	ap = 0
	bx = ap
	aA = ap
	by = ap
	bz = ap
	bA = ap
	cU = ec
	bB = ap
ax:
	aB = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y
	bC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bC == Y {
		goto y
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < f9 {
		goto y
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = ga
	if ga != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
y:
	gb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gb
	bD = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bD == gb {
		goto z
	}
	gc = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gc {
		goto z
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gd
	if gd != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
z:
	ge = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ge
	bE = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bE == ge {
		goto A
	}
	gf = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gf {
		goto A
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = gg
	if gg != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
A:
	gh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gh
	if aA == gh {
		goto B
	}
	gi = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gi {
		goto B
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = gj
	if gj != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
B:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bF == 0 {
		goto C
	}
	gk = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gk {
		goto C
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = gl
	if gl != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
C:
	gm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gm
	bG = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bG == gm {
		goto D
	}
	gn = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < gn {
		goto D
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = gp
	if gp != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
D:
	gq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gq
	bH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bH == gq {
		goto E
	}
	gr = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gr {
		goto E
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gs
	if gs != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
E:
	gt = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	B = *(*int32)(unsafe.Add(a, uint32(gt)))
	lh = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(gt))) = lh
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cV
	if B == cV {
		goto bQ
	}
	li = m.G5
	if B != li {
		goto bR
	}
bQ:
	if B == 0 {
		goto F
	}
	gu = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gu {
		goto F
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gv
	if gv != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
F:
	gy = 0
	gz = gy
	gA = gy
	gB = cV
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gB
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gz
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gA
	Fn6748(m, aB, b+76, b+72, b+68)
	a = m.M
	aC = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	lj = *(*int32)(unsafe.Add(a, uint32(aC)+92))
	cY = lj
bT:
	Z = *(*int32)(unsafe.Add(a, uint32(cY)))
	if Z == 0 {
		goto bU
	}
	lk = m.G5
	if Z != lk {
		goto bV
	}
bU:
	gC = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	if gC != 0 {
		cY = gC
		goto bT
	}
	cZ = 0
	aa = cZ
	ab = cZ
	ac = cZ
bW:
	gF = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[529])))
	c1 = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[538])))
	ln = *(*int32)(unsafe.Add(a, uint32(c1)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, lm, c1, ln)
	a = m.M
	if a2 == 0 {
		goto bX
	}
	gG = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gG {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = gG + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a2
	gI = a2
bZ:
	lr = m.Env.PyObject_DelItem(m, gI, c)
	a = m.M
	if -1 < lr {
		goto b0
	}
	ls = *(*int32)(unsafe.Add(a, uint32(b)+56))
	lt = *(*int32)(unsafe.Add(a, uint32(b)+60))
	lu = *(*int32)(unsafe.Add(a, uint32(b)+64))
	gS = lt
	gT = ls
	gU = lu
b1:
	lv = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn6735(m, lv)
	a = m.M
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ad
	lw = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn6735(m, lw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad
	lx = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn6735(m, lx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad
	Fn6735(m, gU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	Fn6735(m, gS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	Fn6735(m, gT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad
	ly = m.G46
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	lA = Fn6746(m, aC, lz)
	a = m.M
	if lA == ad {
		goto b2
	}
	bI = *(*int32)(unsafe.Add(a, uint32(aC)+88))
	gV = 0
	*(*int32)(unsafe.Add(a, uint32(aC)+88)) = gV
	if bI == gV {
		goto G
	}
	gW = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < gW {
		goto G
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = gX
	if gX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
G:
	Fn6751(m, aC, ac, ab, aa)
	a = m.M
e:
	gY = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	bJ = *(*int32)(unsafe.Add(a, uint32(gY)))
	lB = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(gY))) = lB
	bK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bJ == 0 {
		goto H
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < gZ {
		goto H
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = g0
	if g0 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
H:
	if bL == 0 {
		goto I
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < g1 {
		goto I
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = g2
	if g2 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
I:
	if bK == 0 {
		goto J
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < g3 {
		goto J
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = g4
	if g4 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
J:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bM = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bN == 0 {
		goto ay
	}
	lC = *(*int32)(unsafe.Add(a, uint32(bN)+20))
	if lC == aD {
		goto ay
	}
	lD = m.Env.PyException_SetTraceback(m, bN, aD)
	a = m.M
ay:
	bO = *(*int32)(unsafe.Add(a, uint32(aB)+88))
	*(*int32)(unsafe.Add(a, uint32(aB)+88)) = bN
	if bO == 0 {
		goto K
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < g5 {
		goto K
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = g6
	if g6 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
K:
	if bM == 0 {
		goto L
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < g7 {
		goto L
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = g8
	if g8 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
L:
	if aD == 0 {
		goto M
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < g9 {
		goto M
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ha
	if ha != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
M:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aE
	a5 = bx
	a6 = by
	a7 = bz
	a8 = c
	a9 = bA
	b0 = cU
	ba = bB
	goto j
bG:
	dY = m.Env.PyErr_Occurred(m)
	a = m.M
	if dY == 0 {
		goto az
	}
	jk = m.G15
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	jm = m.Env.PyErr_GivenExceptionMatches(m, dY, jl)
	a = m.M
	if jm != 0 {
		goto b3
	}
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dZ
	e = dZ
	f = c
	g = 111
	goto a
ao:
	e = dX
	f = c
	g = 110
	goto a
bC:
	dO = m.Env.PyErr_Occurred(m)
	a = m.M
	if dO == 0 {
		goto aA
	}
	jf = m.G15
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	jh = m.Env.PyErr_GivenExceptionMatches(m, dO, jg)
	a = m.M
	if jh != 0 {
		goto b4
	}
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dP
	e = dP
	f = c
	g = 110
	goto a
aA:
	cr = Fn6754(m, cq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cr
	if cr != 0 {
		dQ = cr
		goto bE
	}
	dX = 0
	goto ao
b4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aA
az:
	ct = Fn6754(m, be)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ct
	if ct != 0 {
		a3 = ct
		goto bI
	}
	goto as
b3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto az
bP:
	z = 0
	h = Fn6807(m, ao, z, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	if h == z {
		bx = z
		aA = z
		by = z
		bz = z
		bA = z
		cU = ec
		bB = z
		goto ax
	}
	ee = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ee {
		goto aB
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ef
	if ef != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aB:
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eg
	ju = m.G12
	if h == ju {
		goto aC
	}
	jv = m.G11
	if h == jv {
		goto aC
	}
	jw = m.G5
	if h != jw {
		goto b5
	}
aC:
	jx = m.G12
	ej = base.B2i32(h == jx)
b6:
	if ej == 0 {
		goto b7
	}
	bg = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jy = *(*int32)(unsafe.Add(a, uint32(bg)+92))
	cw = jy
b8:
	F = *(*int32)(unsafe.Add(a, uint32(cw)))
	if F == 0 {
		goto b9
	}
	jz = m.G5
	if F != jz {
		goto ca
	}
b9:
	ek = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	if ek != 0 {
		cw = ek
		goto b8
	}
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aO
	aq = aO
	aP = aO
	aQ = aO
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aq
	en = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[529])))
	cx = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[530])))
	jC = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, jB, cx, jC)
	a = m.M
	if aR == 0 {
		goto cc
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eo {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = eo + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aR
	T = aR
ce:
	jG = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[531])))
	jH = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(jH)+72))
	if ew == 0 {
		goto cf
	}
	jI = m.T0[ew].(func(*base.Module, int32, int32) int32)(m, T, ev)
	a = m.M
	n = jI
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	if n != 0 {
		goto ch
	}
	br = 0
N:
	kW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn6735(m, kW)
	a = m.M
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = P
	kX = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn6735(m, kX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P
	kY = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn6735(m, kY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P
	Fn6735(m, P)
	a = m.M
	Fn6735(m, br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	kZ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn6735(m, kZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	k0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn6735(m, k0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	k1 = m.G46
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	k3 = Fn6746(m, bg, k2)
	a = m.M
	if k3 != 0 {
		goto ci
	}
	aZ = P
	a0 = 117
f:
	bu = aZ
	bv = 0
	bw = a0
O:
	le = *(*int32)(unsafe.Add(a, uint32(b)+68))
	lf = *(*int32)(unsafe.Add(a, uint32(b)+72))
	lg = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn6751(m, bg, le, lf, lg)
	a = m.M
	cT = 0
	o = bu
	p = bv
	q = cT
	r = cT
	s = bw
	t = cT
b:
	bx = h
	aA = o
	by = p
	bz = q
	bA = r
	cU = s
	bB = t
	goto ax
av:
	e = ed
	f = c
	g = 112
	goto a
bL:
	d1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d1 == 0 {
		goto aD
	}
	jn = m.G15
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	jp = m.Env.PyErr_GivenExceptionMatches(m, d1, jo)
	a = m.M
	if jp != 0 {
		goto cj
	}
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d2
	e = d2
	f = c
	g = 112
	goto a
aD:
	cu = Fn6754(m, be)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cu
	if cu != 0 {
		d3 = cu
		goto bN
	}
	ed = 0
	goto av
cj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aD
b5:
	eh = 0
	ei = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if eh <= ei {
		ej = ei
		goto b6
	}
	bf = 0
	o = eh
	p = bf
	q = bf
	r = bf
	s = 115
	t = bf
	goto b
P:
	eR = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < eR {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = eR + 1
ck:
	eS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eS
	eT = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[529])))
	cz = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[542])))
	jT = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	aS = m.Env.X_PyDict_GetItem_KnownHash(m, jS, cz, jT)
	a = m.M
	if aS == eS {
		goto cl
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eU {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = eU + 1
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aS
	U = aS
cn:
	jX = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[543])))
	jY = *(*int32)(unsafe.Add(a, uint32(U)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(jY)+72))
	if eY == 0 {
		goto co
	}
	jZ = m.T0[eY].(func(*base.Module, int32, int32) int32)(m, U, eX)
	a = m.M
	v = jZ
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	cC = 126
	if v != 0 {
		goto cq
	}
	eZ = 0
	o = eZ
	p = j
	q = eZ
	r = i
	s = cC
	t = l0
	goto b
b7:
	er = 0
	es = m.G5
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < et {
		j = er
		i = es
		goto P
	}
	eu = m.G5
	*(*int32)(unsafe.Add(a, uint32(eu))) = et + 1
	j = er
	i = eu
	goto P
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	el = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < el {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = el + 1
cr:
	bh = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bh
	em = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < em {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = em + 1
cs:
	jA = m.Env.PyException_GetTraceback(m, F)
	a = m.M
	aq = jA
	aP = F
	aQ = bh
	goto cb
cc:
	ep = m.Env.PyErr_Occurred(m)
	a = m.M
	if ep == 0 {
		goto aE
	}
	jD = m.G15
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	jF = m.Env.PyErr_GivenExceptionMatches(m, ep, jE)
	a = m.M
	if jF != 0 {
		goto ct
	}
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eq
	br = eq
	goto N
aE:
	cy = Fn6754(m, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cy
	if cy != 0 {
		T = cy
		goto ce
	}
	br = 0
	goto N
ct:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aE
cf:
	jJ = m.Env.PyObject_GetAttr(m, T, ev)
	a = m.M
	n = jJ
	goto cg
ch:
	ex = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ex {
		goto aF
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ey
	if ey != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aF:
	ez = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+52))
	eB = *(*int32)(unsafe.Add(a, uint32(ez)+56))
	if eB == 0 {
		goto aG
	}
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+4))
	if eC == 0 {
		goto aG
	}
	jK = m.T0[eC].(func(*base.Module, int32, int32) int32)(m, n, h)
	a = m.M
	A = jK
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	if A == 0 {
		br = n
		goto N
	}
	eD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eD {
		goto aI
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eE
	if eE != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aI:
	eF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eF
	jO = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[544])))
	jP = *(*int32)(unsafe.Add(a, uint32(A)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(jP)+72))
	if eH == eF {
		goto cu
	}
	jQ = m.T0[eH].(func(*base.Module, int32, int32) int32)(m, A, eG)
	a = m.M
	bi = jQ
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bi
	if bi != 0 {
		goto cw
	}
	bu = 0
	bv = A
	bw = 122
	goto O
aG:
	if eA == 0 {
		goto cx
	}
	jL = *(*int32)(unsafe.Add(a, uint32(eA)+12))
	if jL != 0 {
		jM = Fn6808(m, n, h)
		a = m.M
		A = jM
		goto aH
	}
cx:
	jN = Fn6809(m, n, h)
	a = m.M
	A = jN
	goto aH
cu:
	jR = m.Env.PyObject_GetAttr(m, A, eG)
	a = m.M
	bi = jR
	goto cv
cw:
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eI
	if aQ == eI {
		goto Q
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eJ {
		goto Q
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eK
	if eK != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
Q:
	eL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eL
	if aP == eL {
		goto R
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eM {
		goto R
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eN
	if eN != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
R:
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eO
	if aq == eO {
		goto S
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eP {
		goto S
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eQ
	if eQ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	j = A
	i = bi
	goto P
cl:
	eV = m.Env.PyErr_Occurred(m)
	a = m.M
	if eV == 0 {
		goto aJ
	}
	jU = m.G15
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	jW = m.Env.PyErr_GivenExceptionMatches(m, eV, jV)
	a = m.M
	if jW != 0 {
		goto cy
	}
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cA
	o = cA
	p = j
	q = cA
	r = i
	s = 126
	t = l0
	goto b
aJ:
	cB = Fn6754(m, cz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cB
	if cB != 0 {
		U = cB
		goto cn
	}
	eW = 0
	o = eW
	p = j
	q = eW
	r = i
	s = 126
	t = l0
	goto b
cy:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aJ
co:
	j0 = m.Env.PyObject_GetAttr(m, U, eX)
	a = m.M
	v = j0
	goto cp
cq:
	e0 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < e0 {
		goto aK
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = e1
	if e1 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aK:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e2
	j1 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	j2 = m.G21
	if j1 == j2 {
		goto cz
	}
	bj = b | c7
	V = v
	G = e2
	bk = -2147483645
T:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	d = Fn6750(m, V, bj, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	if G == 0 {
		goto U
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < e7 {
		goto U
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = e8
	if e8 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
U:
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fa {
		goto aL
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fb
	if fb != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	if d != 0 {
		goto cA
	}
	o = e9
	p = j
	q = 0
	r = i
	s = cC
	t = l0
	goto b
cz:
	ar = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(v)+8))
	e3 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < e3 {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = e3 + 1
cB:
	e4 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < e4 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = e4 + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = as
	cD = 4
	e5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < e5 {
		bj = b
		V = as
		G = ar
		bk = cD
		goto T
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = e6
	if e6 != 0 {
		bj = b
		V = as
		G = ar
		bk = cD
		goto T
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	bj = b
	V = as
	G = ar
	bk = cD
	goto T
cA:
	fc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fc {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fc + 1
cD:
	j3 = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[527])))
	j4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(j4)+76))
	if fe == 0 {
		goto cE
	}
	j5 = m.T0[fe].(func(*base.Module, int32, int32, int32) int32)(m, l0, fd, d)
	a = m.M
	ff = j5
cF:
	fg = 0
	if ff < fg {
		L = fg
		N = d
		O = cC
		goto c
	}
	fh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fh {
		goto aM
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fi
	if fi != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aM:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cE
	j7 = m.G5
	if d != j7 {
		goto cG
	}
	fj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fj
	j8 = m.G1
	aT = m.Env.PyObject_Repr(m, c)
	a = m.M
	if aT != 0 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	j9 = m.G5
	o = fj
	p = j
	q = j9
	r = i
	s = 128
	t = l0
	goto b
cE:
	j6 = m.Env.PyObject_SetAttr(m, l0, fd, d)
	a = m.M
	ff = j6
	goto cF
c:
	o = L
	p = j
	q = N
	r = i
	s = O
	t = l0
	goto b
aN:
	kO = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[545])))
	aw = m.Env.PyUnicode_Concat(m, kP, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aw
	kQ = m.G5
	cO = 0
	cP = 128
	if aw == cO {
		L = cO
		N = kQ
		O = cP
		goto c
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fK {
		goto aO
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fL
	if fL != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw
	fM = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b))) = fM
	kR = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[537])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	if K == 0 {
		goto cI
	}
	fN = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fN {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = fN + 1
cJ:
	kS = m.G58
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	ax = m.Env.PyObject_Vectorcall(m, kT, b+4, int32(-2147483647), K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ax
	Fn6735(m, fM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	fO = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fO {
		goto aP
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fP
	if fP != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	fQ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fQ {
		goto aQ
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fR
	if fR != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	if ax != 0 {
		goto cK
	}
cI:
	kU = m.G5
	o = cO
	p = j
	q = kU
	r = i
	s = cP
	t = l0
	goto b
cG:
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fk
	ke = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[542])))
	H = Fn6744(m, kf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	cG = 129
	if H == fk {
		L = cE
		N = d
		O = cG
		goto c
	}
	kg = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[546])))
	kh = *(*int32)(unsafe.Add(a, uint32(H)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(kh)+72))
	if fm == 0 {
		goto cL
	}
	ki = m.T0[fm].(func(*base.Module, int32, int32) int32)(m, H, fl)
	a = m.M
	w = ki
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	if w == 0 {
		L = cE
		N = d
		O = cG
		goto c
	}
	fn = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fn {
		goto aR
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fo
	if fo != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	kk = *(*int32)(unsafe.Add(a, uint32(w)+4))
	kl = m.G21
	if kk == kl {
		goto cN
	}
	bl = b + c7
	W = w
	bm = -2147483646
	aU = 0
V:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = aU
	aV = Fn6750(m, W, bl, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aV
	Fn6735(m, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ft = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ft {
		goto aS
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fu
	if fu != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aS:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aW
	if aV == aW {
		L = aW
		N = d
		O = cG
		goto c
	}
	fv = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fv {
		goto aT
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fw
	if fw != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aT:
	km = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[530])))
	I = Fn6744(m, kn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	cI = 131
	if I == 0 {
		L = aW
		N = d
		O = cI
		goto c
	}
	ko = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[531])))
	kp = *(*int32)(unsafe.Add(a, uint32(I)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(kp)+72))
	if fy == 0 {
		goto cO
	}
	kq = m.T0[fy].(func(*base.Module, int32, int32) int32)(m, I, fx)
	a = m.M
	bn = kq
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bn
	if bn == 0 {
		L = aW
		N = d
		O = cI
		goto c
	}
	fz = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fz {
		goto aU
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fA
	if fA != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aU:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cJ
	cK = Fn6810(m, bn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cK
	if cK == cJ {
		L = cJ
		N = d
		O = cI
		goto c
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b)+32))
	fB = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < fB {
		goto aV
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = fC
	if fC != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cK
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bo
	av = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn6743(m, av, b+48, b+44, b+68)
	a = m.M
	ks = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[538])))
	cM = Fn6744(m, kt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cM
	if cM == bo {
		fD = bo
		fE = bo
		goto cQ
	}
	ku = m.Env.PyObject_DelItem(m, cM, c)
	a = m.M
	if -1 < ku {
		goto cR
	}
	kv = *(*int32)(unsafe.Add(a, uint32(b)+60))
	kw = *(*int32)(unsafe.Add(a, uint32(b)+32))
	fD = kv
	fE = kw
cQ:
	kx = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn6735(m, kx)
	a = m.M
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
	ky = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn6735(m, ky)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J
	Fn6735(m, fE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J
	Fn6735(m, J)
	a = m.M
	kz = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn6735(m, kz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	Fn6735(m, fD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	kA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn6735(m, kA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	kB = m.G46
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	kD = Fn6746(m, av, kC)
	a = m.M
	if kD == J {
		goto cS
	}
	bp = *(*int32)(unsafe.Add(a, uint32(av)+88))
	fF = 0
	*(*int32)(unsafe.Add(a, uint32(av)+88)) = fF
	if bp == fF {
		goto W
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fG {
		goto W
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fH
	if fH != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
W:
	kE = *(*int32)(unsafe.Add(a, uint32(b)+48))
	kF = *(*int32)(unsafe.Add(a, uint32(b)+44))
	kG = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn6751(m, av, kE, kF, kG)
	a = m.M
cT:
	kK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	hw = l0
	hx = kK
	hy = b + 52
	hz = j
	hA = d
	hB = i
	hC = h
	goto bJ
cH:
	ka = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[539])))
	kb = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	kc = m.G20
	if kb == kc {
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = aT
		aX = aT
		goto aN
	}
	cF = Fn6798(m, aT, ka)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cF
	kd = m.G5
	if cF != 0 {
		aX = cF
		goto aN
	}
	o = 0
	p = j
	q = kd
	r = i
	s = 128
	t = l0
	goto b
cL:
	kj = m.Env.PyObject_GetAttr(m, H, fl)
	a = m.M
	w = kj
	goto cM
cN:
	at = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	au = *(*int32)(unsafe.Add(a, uint32(w)+8))
	fp = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fp {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = fp + 1
cU:
	fq = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fq {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = fq + 1
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = au
	cH = 3
	fr = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fr {
		bl = b
		W = au
		bm = cH
		aU = at
		goto V
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fs
	if fs != 0 {
		bl = b
		W = au
		bm = cH
		aU = at
		goto V
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	bl = b
	W = au
	bm = cH
	aU = at
	goto V
cO:
	kr = m.Env.PyObject_GetAttr(m, I, fx)
	a = m.M
	bn = kr
	goto cP
cS:
	kL = *(*int32)(unsafe.Add(a, uint32(b)+48))
	kM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	kN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn6751(m, av, kL, kM, kN)
	a = m.M
	a5 = h
	a6 = j
	a7 = d
	a8 = c
	a9 = i
	b0 = 134
	ba = l0
	goto j
cR:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+60))
	fI = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < fI {
		goto aW
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = fJ
	if fJ != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
aW:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bq
	kH = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn6735(m, kH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bq
	kI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn6735(m, kI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bq
	kJ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn6735(m, kJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bq
	goto cT
cK:
	Fn6799(m, ax, 0)
	a = m.M
	fS = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fS {
		goto aX
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fT
	if fT != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aX:
	fU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fU
	kV = m.G5
	o = fU
	p = j
	q = kV
	r = i
	s = cP
	t = l0
	goto b
ci:
	cQ = m.G1
	Fn6747(m, cQ+65976, 117, cQ+4249)
	a = m.M
	Fn6748(m, bg, b+56, b+64, b+60)
	a = m.M
	fV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fV
	aY = m.Env.PyObject_Repr(m, h)
	a = m.M
	if aY == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
		aZ = fV
		a0 = 119
		goto f
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[539])))
	k5 = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	k6 = m.G20
	if k5 != k6 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aY
	X = aY
cX:
	fW = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[547])))
	*(*int32)(unsafe.Add(a, uint32(b))) = k7
	k8 = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[536])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k8
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X
	bs = 119
	k9 = *(*int32)(unsafe.Add(a, uint32(X)+8))
	fX = *(*int32)(unsafe.Add(a, uint32(X)+16))
	ay = Fn6811(m, b, k9+26, fX<<25>>31+int32(uint32(fX)>>2)&7)
	a = m.M
	if ay != 0 {
		goto cY
	}
	aZ = 0
	a0 = bs
	goto f
cW:
	cR = Fn6798(m, aY, k4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cR
	if cR != 0 {
		X = cR
		goto cX
	}
	aZ = 0
	a0 = 119
	goto f
cY:
	fY = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fY {
		goto aY
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fZ
	if fZ != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ay
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bt
	la = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[537])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Q
	if Q == bt {
		bu = ay
		bv = bt
		bw = bs
		goto O
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < f0 {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = f0 + 1
cZ:
	lb = m.G3
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	az = m.Env.PyObject_Vectorcall(m, lc, b+24, int32(-2147483647), Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = az
	f1 = 0
	Fn6735(m, f1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < f2 {
		goto aZ
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = f3
	if f3 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aZ:
	f4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < f4 {
		goto a0
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = f5
	if f5 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
a0:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cS
	if az == cS {
		bu = cS
		bv = bt
		bw = bs
		goto O
	}
	ld = m.G5
	Fn6799(m, az, ld)
	a = m.M
	f6 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < f6 {
		goto a1
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = f7
	if f7 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
a1:
	f8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f8
	aZ = f8
	a0 = bs
	goto f
bR:
	cW = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < gw {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = gw + 1
c0:
	a1 = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if a1 != 0 {
		goto c1
	}
	cX = 0
a2:
	gz = cW
	gA = cX
	gB = B
	goto bS
c1:
	gx = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gx {
		cX = a1
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = gx + 1
	cX = a1
	goto a2
bV:
	gD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gD {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = gD + 1
c2:
	c0 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < gE {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = gE + 1
c3:
	ll = m.Env.PyException_GetTraceback(m, Z)
	a = m.M
	aa = ll
	ab = Z
	ac = c0
	goto bW
b2:
	Fn6751(m, aC, ac, ab, aa)
	a = m.M
	hb = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	bP = *(*int32)(unsafe.Add(a, uint32(hb)))
	lE = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(hb))) = lE
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bP == 0 {
		goto X
	}
	hc = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hc {
		goto X
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = hd
	if hd != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
X:
	if bR == 0 {
		goto Y
	}
	he = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < he {
		goto Y
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = hf
	if hf != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
Y:
	if bQ == 0 {
		goto Z
	}
	hg = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hg {
		goto Z
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hh
	if hh != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
Z:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bS == 0 {
		goto aa
	}
	hi = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < hi {
		goto aa
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = hj
	if hj != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
aa:
	hk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hk
	bT = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bT == hk {
		goto ab
	}
	hl = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < hl {
		goto ab
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = hm
	if hm != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
ab:
	hn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hn
	bU = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bU == hn {
		goto ac
	}
	ho = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < ho {
		goto ac
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = hp
	if hp != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
ac:
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bV
	a5 = bx
	a6 = by
	a7 = bz
	a8 = c
	a9 = bA
	b0 = 134
	ba = bB
	goto j
a3:
	c4 = 0
	gS = c4
	gT = c4
	gU = c4
	goto b1
bX:
	gH = m.Env.PyErr_Occurred(m)
	a = m.M
	if gH == 0 {
		goto c4
	}
	lo = m.G15
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	lq = m.Env.PyErr_GivenExceptionMatches(m, gH, lp)
	a = m.M
	if lq == 0 {
		goto a3
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c4:
	c2 = Fn6754(m, c1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c2
	if c2 == 0 {
		goto a3
	}
	gI = c2
	goto bZ
b0:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	gJ = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < gJ {
		goto a4
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = gK
	if gK != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
a4:
	gL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gL
	if ac == gL {
		goto ad
	}
	gM = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gM {
		goto ad
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gN
	if gN != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ad:
	if ab == 0 {
		goto ae
	}
	gO = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gO {
		goto ae
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gP
	if gP != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ae:
	if aa == 0 {
		goto e
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gQ {
		goto e
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gR
	if gR != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto e
aq:
	if hr == 0 {
		goto c5
	}
	lG = *(*int32)(unsafe.Add(a, uint32(hr)+12))
	if lG != 0 {
		lH = Fn6808(m, a3, c)
		a = m.M
		a4 = lH
		goto ar
	}
c5:
	lI = Fn6809(m, a3, c)
	a = m.M
	a4 = lI
	goto ar
}
func Fn10816(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, iN, b, c, iO, iP, cS, iQ, iR, iS, cT, iT, b1, X, iU, cU int32
	var b2, cV, b3, cW, iV, cX, cY, cZ, iW, b4, iX, aE, c0, c1, iY, iZ int32
	var i0, b5, b6, aF, c2, aG, aH, Y, Z, i1, i2, R, c3, i3, b7, i4 int32
	var aI, c4, c5, i5, i6, i7, b8, b9, i8, c6, i9, c7, ja, jb, w, c8 int32
	var c9, jc, jd, bg, bh, da, db, dc, dd, de, aJ, df, ca, je, aK, dg int32
	var dh, cb, di, dj, H, jf, jg, jh, ji, jj, jk, aa, jl, dk, jm, dl int32
	var jn, jo, x, dm, dn, do, dp, jp, jq, bi, cc, dq, dr, ds, dt, du int32
	var an, dv, aL, jr, aM, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG int32
	var dH, dI, aN, js, jt, ju, jv, dJ, dK, ao, dL, dM, jw, jx, bj, dN int32
	var dO, dP, dQ, dR, dS, dT, cd, jy, jz, jA, jB, ab, jC, jD, ac, jE int32
	var dU, jF, dV, jG, jH, f, S, bk, dW, dX, dY, dZ, d0, jI, ce, jJ int32
	var aO, d1, d2, jK, jL, jM, d3, I, jN, d4, jO, d5, jP, jQ, u, d6 int32
	var d7, d8, jR, cf, jS, aP, d9, ea, jT, jU, jV, eb, ap, jW, jX, cg int32
	var ch, ec, ed, ee, ef, aQ, eg, aq, eh, jY, jZ, ei, ej, ek, el, em int32
	var en, eo, j0, j1, j2, bl, ci, ep, eq, er, es, et, eu, ev, aR, j3 int32
	var bm, ew, ex, cj, ey, ez, eA, eB, eC, eD, ck, eE, j4, eF, j5, j6 int32
	var j7, bn, eG, eH, cl, eI, eJ, g, h, i, j, bo, eK, eL, y, T int32
	var J, U, eM, bp, eN, eO, eP, bq, eQ, eR, eS, eT, eU, eV, eW, eX int32
	var j8, ad, V, j9, eY, ka, kb, kc, kd, ke, cm, eZ, cn, e0, kf, e1 int32
	var co, e2, kg, kh, cp, e3, cq, e4, e5, ki, cr, kj, aS, e6, e7, kk int32
	var kl, km, e8, ae, e9, kn, fa, fb, fc, ar, fd, v, ko, kp, z, fe int32
	var ff, br, kq, kr, ks, kt, fg, fh, fi, fj, as, fk, fl, fm, aT, ku int32
	var kv, kw, kx, fn, fo, fp, at, fq, ky, kz, kA, fr, bs, fs, ft, fu int32
	var fv, aU, kB, kC, kD, kE, fw, fx, fy, n, fz, fA, kF, cs, kG, aV int32
	var fB, fC, kH, kI, kJ, fD, d, fE, kK, ct, kL, aW, fF, fG, kM, kN int32
	var kO, fH, K, kP, fI, kQ, fJ, kR, kS, o, fK, fL, fM, kT, fN, kU int32
	var cu, kV, fO, kW, kX, p, af, fP, cv, kY, fQ, fR, kZ, k0, k1, k2 int32
	var k3, k4, k5, k6, k7, k8, k9, bt, la, cw, bu, fS, e, ag, cx, lb int32
	var fT, lc, ld, le, lf, lg, lh, li, lj, lk, ll, lm, ln, aX, k, fU int32
	var fV, fW, aY, lo, lp, cy, fX, fY, fZ, f0, f1, f2, cz, lq, l, ah int32
	var f3, f4, lr, bv, bw, cA, L, cB, f5, ls, f6, f7, cC, lt, aZ, cD int32
	var f8, lu, f9, ga, lv, gb, bx, by, cE, gc, lw, gd, ge, lx, gf, ly int32
	var lz, lA, gg, gh, gi, gj, gk, gl, lB, lC, cF, cG, gm, gn, gp, gq int32
	var au, gr, gs, ai, lD, aj, gt, a0, gu, gv, gw, gx, gy, gz, gA, gB int32
	var gC, gD, bz, gE, gF, gG, gH, gI, lE, lF, gJ, bA, gK, gL, gM, gN int32
	var gO, av, bB, bC, lG, lH, bD, gP, gQ, gR, gS, gT, gU, bE, gV, gW int32
	var cH, aw, ax, bF, gX, gY, gZ, g0, g1, g2, A, B, C, D, E, F int32
	var G, g3, g4, g5, g6, g7, g8, g9, ha, a1, a2, hb, a3, a4, a5, a6 int32
	var a7, a8, ay, ak, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn int32
	var ho, hp, hq, hr, hs, N, lI, lJ, ht, hu, hv, cI, hw, a9, hx, cJ int32
	var hy, az, aA, cK, cL, hz, hA, hB, hC, bG, hD, hE, hF, hG, hH, hI int32
	var aB, bH, bI, lK, lL, bJ, hJ, hK, hL, hM, hN, hO, aC, ba, W, hP int32
	var bK, lM, bL, bM, hQ, hR, hS, hT, hU, hV, q, al, bN, hW, hX, hY int32
	var bO, hZ, h0, h1, bP, h2, h3, h4, O, cM, lN, h5, h6, h7, cN, h8 int32
	var bb, h9, cO, ia, P, Q, cP, bc, lO, lP, lQ, lR, ib, ic, am, id int32
	var ie, lS, lT, bQ, ig, ih, bd, ii, bR, ij, ik, il, im, in, io, bS int32
	var ip, iq, bT, ir, is, bU, it, iu, iv, iw, ix, bV, iy, iz, iA, iB int32
	var iC, iD, aD, bW, bX, lU, lV, bY, iE, iF, iG, iH, iI, iJ, r, s int32
	var bZ, iK, iL, be, bf, cQ, lW, iM, b0, cR int32
	_, _, _ = lH, lL, lV
	t = 0
	iN = m.G0
	b = iN - 64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	iO = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch iO {
	case 0:
		goto bw
	case 1:
		goto bx
	default:
		cR = t
	}
ar:
	m.G0 = b + 64
	return cR
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn10690(m, l0)
	a = m.M
	cR = b0
	goto ar
f:
	cQ = 0
	lW = *(*int32)(unsafe.Add(a, uint32(be)+88))
	if lW == cQ {
		b0 = cQ
		goto h
	}
	iM = m.G1
	Fn10806(m)
	a = m.M
	Fn10677(m, iM+44559, bf, iM+4210)
	a = m.M
	b0 = cQ
	goto h
b:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bZ == 0 {
		be = r
		bf = s
		goto f
	}
	iK = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < iK {
		be = r
		bf = s
		goto f
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = iL
	if iL != 0 {
		be = r
		bf = s
		goto f
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
	be = r
	bf = s
	goto f
g:
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eM
	bp = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bp == eM {
		goto q
	}
	eN = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < eN {
		goto q
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = eO
	if eO != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
q:
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eP
	bq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bq == eP {
		goto r
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < eQ {
		goto r
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = eR
	if eR != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
r:
	eS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eS
	if U == eS {
		goto s
	}
	eT = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eT {
		goto s
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eU
	if eU != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
s:
	if T == 0 {
		goto t
	}
	eV = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eV {
		goto t
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eW
	if eW != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
t:
	eX = *(*int32)(unsafe.Add(a, uint32(y)+88))
	j8 = m.G15
	if eX == 0 {
		ba = y
		W = J
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(eX)+4))
	V = *(*int32)(unsafe.Add(a, uint32(j8)))
	if ad == V {
		goto u
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(j9)+84))
	if eY&67108864 == 0 {
		goto by
	}
	ka = Fn10818(m, ad, V)
	a = m.M
	cp = ka
as:
	if cp == 0 {
		ba = y
		W = J
		goto i
	}
u:
	e3 = m.G1
	Fn10677(m, e3+44539, J, e3+4210)
	a = m.M
	Fn10804(m, y, b+48, b+40, b+44)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	e4 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < e4 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = e4 + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cq
	e5 = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[548])))
	cr = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[549])))
	kj = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	aS = m.Env.X_PyDict_GetItem_KnownHash(m, ki, cr, kj)
	a = m.M
	if aS == 0 {
		goto bA
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < e6 {
		ae = aS
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = e6 + 1
	ae = aS
at:
	e9 = 642
	kn = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fa = m.Env.PyObject_IsInstance(m, kn, ae)
	a = m.M
	if fa != -1 {
		goto bB
	}
	fi = 0
	fj = ae
bC:
	as = 0
	a1 = fi
	a2 = fj
	hb = e9
	a3 = as
	a4 = as
	a5 = as
	a6 = as
	a7 = as
	a8 = as
bD:
	ay = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ak
	if a4 == ak {
		goto v
	}
	hc = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < hc {
		goto v
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = hd
	if hd != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
v:
	if a1 == 0 {
		goto w
	}
	he = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < he {
		goto w
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = hf
	if hf != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
w:
	if a5 == 0 {
		goto x
	}
	hg = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < hg {
		goto x
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = hh
	if hh != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
x:
	if a3 == 0 {
		goto y
	}
	hi = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < hi {
		goto y
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = hj
	if hj != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
y:
	if a6 == 0 {
		goto z
	}
	hk = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < hk {
		goto z
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = hl
	if hl != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
z:
	if a8 == 0 {
		goto A
	}
	hm = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < hm {
		goto A
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = hn
	if hn != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
A:
	if a2 == 0 {
		goto B
	}
	ho = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ho {
		goto B
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = hp
	if hp != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
B:
	if a7 == 0 {
		goto C
	}
	hq = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < hq {
		goto C
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = hr
	if hr != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
C:
	hs = *(*int32)(unsafe.Add(a, uint32(ay)+92))
	N = *(*int32)(unsafe.Add(a, uint32(hs)))
	lI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(hs))) = lI
	if N == 0 {
		goto bE
	}
	lJ = m.G5
	if N != lJ {
		goto bF
	}
bE:
	ht = 0
	if N == ht {
		goto D
	}
	hu = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hu {
		goto D
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hv
	if hv != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
D:
	hy = 0
	az = hy
	aA = hy
	cK = ht
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aA
	Fn10804(m, ay, b+16, b+20, b+24)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hz = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < hz {
		goto au
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = hA
	if hA != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
au:
	hB = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(ay)+92))
	bG = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = cK
	if bG == hB {
		goto E
	}
	hD = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < hD {
		goto E
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = hE
	if hE != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
E:
	if az == 0 {
		goto F
	}
	hF = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < hF {
		goto F
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = hG
	if hG != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
F:
	if aA == 0 {
		goto G
	}
	hH = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < hH {
		goto G
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = hI
	if hI != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
G:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bI == 0 {
		goto av
	}
	lK = *(*int32)(unsafe.Add(a, uint32(bI)+20))
	if lK == aB {
		goto av
	}
	lL = m.Env.PyException_SetTraceback(m, bI, aB)
	a = m.M
av:
	bJ = *(*int32)(unsafe.Add(a, uint32(ay)+88))
	*(*int32)(unsafe.Add(a, uint32(ay)+88)) = bI
	if bJ == 0 {
		goto H
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < hJ {
		goto H
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = hK
	if hK != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
H:
	if bH == 0 {
		goto I
	}
	hL = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hL {
		goto I
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = hM
	if hM != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
I:
	if aB == 0 {
		goto J
	}
	hN = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < hN {
		goto J
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = hO
	if hO != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
J:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aC
	ba = ay
	W = hb
i:
	hP = *(*int32)(unsafe.Add(a, uint32(ba)+92))
	bK = *(*int32)(unsafe.Add(a, uint32(hP)))
	lM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(hP))) = lM
	bL = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bM = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bK == 0 {
		goto K
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < hQ {
		goto K
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = hR
	if hR != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
K:
	if bM == 0 {
		goto L
	}
	hS = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hS {
		goto L
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hT
	if hT != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
L:
	if bL == 0 {
		goto M
	}
	hU = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hU {
		goto M
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = hV
	if hV != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
M:
	q = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = al
	bN = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bN == al {
		goto N
	}
	hW = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < hW {
		goto N
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = hX
	if hX != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
N:
	hY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hY
	bO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bO == hY {
		goto O
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hZ {
		goto O
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = h0
	if h0 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
O:
	h1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h1
	bP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bP == h1 {
		goto P
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < h2 {
		goto P
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = h3
	if h3 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
P:
	h4 = *(*int32)(unsafe.Add(a, uint32(q)+92))
	O = *(*int32)(unsafe.Add(a, uint32(h4)))
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(h4))) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cM
	if O == cM {
		goto bH
	}
	lN = m.G5
	if O != lN {
		goto bI
	}
bH:
	h5 = 0
	if O == h5 {
		goto Q
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < h6 {
		goto Q
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = h7
	if h7 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Q:
	ia = 0
	P = ia
	Q = ia
	cP = h5
bJ:
	Fn10804(m, q, b+52, b+56, b+60)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	lO = m.G12
	if bc == lO {
		goto aw
	}
	lP = m.G11
	if bc == lP {
		goto aw
	}
	lQ = m.G5
	if bc != lQ {
		goto bK
	}
aw:
	lR = m.G12
	ic = base.B2i32(bc == lR)
bL:
	if ic == 0 {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = am
	id = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < id {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = id + 1
bM:
	ie = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ie
	lS = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[550])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am
	bQ = m.Env.PyObject_VectorcallMethod(m, lT, b+4, int32(-2147483647), ie)
	a = m.M
	ig = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ig {
		goto ax
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ih
	if ih != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if bQ != 0 {
		goto bN
	}
	bd = 664
bO:
	ii = *(*int32)(unsafe.Add(a, uint32(q)+92))
	bR = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = cP
	if bR == 0 {
		goto R
	}
	ij = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ij {
		goto R
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = ik
	if ik != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
R:
	if P == 0 {
		goto S
	}
	il = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < il {
		goto S
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = im
	if im != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
S:
	if Q == 0 {
		goto T
	}
	in = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < in {
		goto T
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = io
	if io != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
T:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bS == 0 {
		goto U
	}
	ip = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ip {
		goto U
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = iq
	if iq != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
U:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bT == 0 {
		goto V
	}
	ir = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < ir {
		goto V
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = is
	if is != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
V:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bU == 0 {
		r = q
		s = bd
		goto b
	}
	it = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < it {
		r = q
		s = bd
		goto b
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = iu
	if iu != 0 {
		r = q
		s = bd
		goto b
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
	r = q
	s = bd
	goto b
a:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bo == 0 {
		y = g
		T = h
		J = i
		U = j
		goto g
	}
	eK = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < eK {
		y = g
		T = h
		J = i
		U = j
		goto g
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = eL
	if eL != 0 {
		y = g
		T = h
		J = i
		U = j
		goto g
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	y = g
	T = h
	J = i
	U = j
	goto g
bP:
	dX = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dX {
		goto ay
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dY
	if dY != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ay:
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dZ
	d0 = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[548])))
	ce = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[551])))
	jJ = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, jI, ce, jJ)
	a = m.M
	if aO == dZ {
		goto bQ
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < d1 {
		I = aO
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = d1 + 1
	I = aO
az:
	jN = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[552])))
	jO = *(*int32)(unsafe.Add(a, uint32(I)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(jO)+72))
	if d5 == 0 {
		goto bR
	}
	jP = m.T0[d5].(func(*base.Module, int32, int32) int32)(m, I, d4)
	a = m.M
	u = jP
bS:
	if u == 0 {
		g = l1
		h = I
		i = S
		j = f
		goto a
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < d6 {
		goto aA
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = d7
	if d7 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aA:
	d8 = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[548])))
	cf = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[553])))
	jS = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, jR, cf, jS)
	a = m.M
	if aP == 0 {
		goto bT
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < d9 {
		ap = aP
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = d9 + 1
	ap = aP
aB:
	jW = *(*int32)(unsafe.Add(a, uint32(u)+4))
	jX = m.G21
	if jW == jX {
		goto bU
	}
	aQ = u
	eg = cT
	aq = 0
	eh = -2147483646
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq
	jY = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = jY
	jZ = Fn10663(m, aQ, eg, eh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jZ
	if aq == 0 {
		goto W
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ei {
		goto W
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ej
	if ej != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
W:
	ek = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ek {
		goto aC
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = el
	if el != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aC:
	em = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < em {
		goto aD
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = en
	if en != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aD:
	eo = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if eo != 0 {
		goto bW
	}
	g = l1
	h = 0
	i = S
	j = f
	goto a
k:
	dW = 0
	g = l1
	h = dW
	i = bk
	j = dW
	goto a
aE:
	jE = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[554])))
	jF = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(jF)+72))
	if dV == 0 {
		goto bX
	}
	jG = m.T0[dV].(func(*base.Module, int32, int32) int32)(m, ac, dU)
	a = m.M
	f = jG
bY:
	S = 632
	if f != 0 {
		goto bP
	}
	bk = S
	goto k
bx:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+32))
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c2
	aG = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aG
	if l2 != 0 {
		goto bZ
	}
	Y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Z
	Fn10648(m, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z
	Fn10648(m, Z)
	a = m.M
	Fn10648(m, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Z
	Fn10817(m, Y, b+24, b+20, b+16)
	a = m.M
	Fn10804(m, Y, b+36, b+32, b+28)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z
	i1 = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[551])))
	R = Fn10662(m, i2)
	a = m.M
	if R != 0 {
		goto b0
	}
	cd = c2
aF:
	jy = *(*int32)(unsafe.Add(a, uint32(b)+24))
	jz = *(*int32)(unsafe.Add(a, uint32(b)+20))
	jA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn10805(m, Y, jy, jz, jA)
	a = m.M
	jB = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn10648(m, jB)
	a = m.M
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ab
	jC = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn10648(m, jC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ab
	jD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn10648(m, jD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ab
	g = Y
	h = ab
	i = 636
	j = cd
	goto a
bw:
	iP = m.G5
	if l2 == iP {
		goto b1
	}
	cS = 610
	if l2 == 0 {
		r = l1
		s = cS
		goto b
	}
	iQ = m.G1
	iR = m.G10
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	m.Env.PyErr_SetString(m, iS, iQ+32934)
	a = m.M
	r = l1
	s = cS
	goto b
b1:
	cT = b + 8
	iT = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	b1 = iT
b2:
	X = *(*int32)(unsafe.Add(a, uint32(b1)))
	if X == 0 {
		goto b3
	}
	iU = m.G5
	if X != iU {
		goto b4
	}
b3:
	cU = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	if cU != 0 {
		b1 = cU
		goto b2
	}
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b2
	cX = b2
b5:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cY
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cX
	cZ = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[548])))
	b4 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[551])))
	iX = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, iW, b4, iX)
	a = m.M
	if aE == cY {
		goto b6
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < c0 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = c0 + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aE
	ac = aE
	goto aE
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	cV = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cV {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cV + 1
b8:
	b3 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b3
	cW = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < cW {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = cW + 1
b9:
	iV = m.Env.PyException_GetTraceback(m, X)
	a = m.M
	cX = iV
	goto b5
b6:
	c1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c1 == 0 {
		goto aG
	}
	iY = m.G15
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	i0 = m.Env.PyErr_GivenExceptionMatches(m, c1, iZ)
	a = m.M
	if i0 != 0 {
		goto ca
	}
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b5
	g = l1
	h = b5
	i = 632
	j = b5
	goto a
aG:
	b6 = Fn10680(m, b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b6
	if b6 != 0 {
		ac = b6
		goto aE
	}
	bk = 632
	goto k
ca:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aG
aH:
	jl = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[555])))
	jm = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(jm)+72))
	if dl == 0 {
		goto cb
	}
	jn = m.T0[dl].(func(*base.Module, int32, int32) int32)(m, aa, dk)
	a = m.M
	x = jn
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x
	dm = 636
	if x == 0 {
		bk = dm
		goto k
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dn {
		goto aI
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = do
	if do != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aI:
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dp
	jp = *(*int32)(unsafe.Add(a, uint32(x)+4))
	jq = m.G21
	if jp == jq {
		goto cd
	}
	du = b + 8
	an = dp
	dv = -2147483647
	aL = x
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an
	jr = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jr
	aM = Fn10663(m, aL, du, dv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aM
	if an == 0 {
		goto X
	}
	dw = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dw {
		goto X
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dx
	if dx != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
X:
	dy = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dy {
		goto aJ
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dz
	if dz != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aJ:
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dA
	if aM != 0 {
		goto cf
	}
	g = l1
	h = 0
	i = dm
	j = dA
	goto a
b0:
	i8 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[555])))
	i9 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(i9)+72))
	if c7 == 0 {
		goto cg
	}
	ja = m.T0[c7].(func(*base.Module, int32, int32) int32)(m, R, c6)
	a = m.M
	w = ja
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	if w != 0 {
		goto ci
	}
	cd = R
	goto aF
bZ:
	c3 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[548])))
	b7 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[551])))
	i4 = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, i3, b7, i4)
	a = m.M
	if aI == 0 {
		goto cj
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < c4 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = c4 + 1
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aI
	aa = aI
	goto aH
cj:
	c5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c5 == 0 {
		goto aK
	}
	i5 = m.G15
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	i7 = m.Env.PyErr_GivenExceptionMatches(m, c5, i6)
	a = m.M
	if i7 != 0 {
		goto cl
	}
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b8
	g = l1
	h = b8
	i = 636
	j = b8
	goto a
aK:
	b9 = Fn10680(m, b7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b9
	if b9 != 0 {
		aa = b9
		goto aH
	}
	bk = 636
	goto k
cl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aK
cg:
	jb = m.Env.PyObject_GetAttr(m, R, c6)
	a = m.M
	w = jb
	goto ch
ci:
	c8 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < c8 {
		goto aL
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = c9
	if c9 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aL:
	jc = *(*int32)(unsafe.Add(a, uint32(w)+4))
	jd = m.G21
	if jc == jd {
		goto cm
	}
	de = b + 8
	aJ = w
	df = -2147483647
	ca = 0
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ca
	je = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = je
	aK = Fn10663(m, aJ, de, df)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aK
	Fn10648(m, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	dg = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dg {
		goto aM
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dh
	if dh != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aM:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cb
	if aK == cb {
		cd = cb
		goto aF
	}
	di = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < di {
		goto aN
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dj
	if dj != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aN:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H
	jf = *(*int32)(unsafe.Add(a, uint32(b)+24))
	jg = *(*int32)(unsafe.Add(a, uint32(b)+20))
	jh = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn10805(m, Y, jf, jg, jh)
	a = m.M
	ji = *(*int32)(unsafe.Add(a, uint32(b)+36))
	jj = *(*int32)(unsafe.Add(a, uint32(b)+32))
	jk = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn10702(m, Y, ji, jj, jk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H
	g = Y
	h = H
	i = 634
	j = H
	goto a
cm:
	bg = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(w)+8))
	da = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < da {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = da + 1
co:
	db = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < db {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = db + 1
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bh
	dc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dc {
		goto aO
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dd
	if dd != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aO:
	de = b + 4
	aJ = bh
	df = 2
	ca = bg
	goto cn
cb:
	jo = m.Env.PyObject_GetAttr(m, aa, dk)
	a = m.M
	x = jo
	goto cc
cd:
	bi = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < dq {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = dq + 1
cq:
	dr = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < dr {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = dr + 1
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bi
	ds = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ds {
		goto aP
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dt
	if dt != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aP:
	du = b + 4
	an = cc
	dv = 2
	aL = bi
	goto ce
cf:
	dB = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dB {
		goto aQ
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dC
	if dC != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aQ:
	if aF == 0 {
		goto Y
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dD {
		goto Y
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dE
	if dE != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
Y:
	if aH == 0 {
		goto Z
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dF {
		goto Z
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dG
	if dG != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
Z:
	if aG == 0 {
		goto aa
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dH {
		goto aa
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dI
	if dI != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aa:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	js = m.G12
	if aN == js {
		goto aR
	}
	jt = m.G11
	if aN == jt {
		goto aR
	}
	ju = m.G5
	if aN != ju {
		goto cs
	}
aR:
	jv = m.G12
	dK = base.B2i32(aN == jv)
ct:
	if dK == 0 {
		goto l
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dL = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dL {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dL + 1
cu:
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dM
	jw = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[550])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ao
	bj = m.Env.PyObject_VectorcallMethod(m, jx, b+4, int32(-2147483647), dM)
	a = m.M
	dN = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dN {
		goto aS
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dO
	if dO != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aS:
	if bj != 0 {
		goto cv
	}
	be = l1
	bf = 664
	goto f
cs:
	dJ = m.Env.PyObject_IsTrue(m, aN)
	a = m.M
	if 0 <= dJ {
		dK = dJ
		goto ct
	}
	r = l1
	s = 663
	goto b
l:
	dR = m.G5
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < dS {
		b0 = dR
		goto h
	}
	dT = m.G5
	*(*int32)(unsafe.Add(a, uint32(dT))) = dS + 1
	b0 = dT
	goto h
cv:
	dP = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < dP {
		goto l
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = dQ
	if dQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	goto l
bX:
	jH = m.Env.PyObject_GetAttr(m, ac, dU)
	a = m.M
	f = jH
	goto bY
bQ:
	d2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d2 == 0 {
		goto aT
	}
	jK = m.G15
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	jM = m.Env.PyErr_GivenExceptionMatches(m, d2, jL)
	a = m.M
	if jM != 0 {
		goto cw
	}
	g = l1
	h = 0
	i = S
	j = f
	goto a
aT:
	d3 = Fn10680(m, ce)
	a = m.M
	if d3 != 0 {
		I = d3
		goto az
	}
	g = l1
	h = 0
	i = S
	j = f
	goto a
cw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aT
bR:
	jQ = m.Env.PyObject_GetAttr(m, I, d4)
	a = m.M
	u = jQ
	goto bS
aU:
	cl = 0
	eI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eI {
		g = l1
		h = cl
		i = S
		j = f
		goto a
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eJ
	if eJ != 0 {
		g = l1
		h = cl
		i = S
		j = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	g = l1
	h = cl
	i = S
	j = f
	goto a
bT:
	ea = m.Env.PyErr_Occurred(m)
	a = m.M
	if ea == 0 {
		goto cx
	}
	jT = m.G15
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	jV = m.Env.PyErr_GivenExceptionMatches(m, ea, jU)
	a = m.M
	if jV == 0 {
		goto aU
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cx:
	eb = Fn10680(m, cf)
	a = m.M
	if eb == 0 {
		goto aU
	}
	ap = eb
	goto aB
bU:
	cg = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ec = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < ec {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = ec + 1
cy:
	ed = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ed {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = ed + 1
cz:
	ee = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ee {
		goto aV
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ef
	if ef != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aV:
	aQ = cg
	eg = b + 4
	aq = ch
	eh = 3
	goto bV
bW:
	j0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j1 = m.G21
	if j0 == j1 {
		goto cA
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	et = j2
	eu = -2147483647
	ev = cT
	aR = f
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eo
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = et
	j3 = Fn10663(m, aR, ev, eu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j3
	bm = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bm == 0 {
		goto ab
	}
	ew = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ew {
		goto ab
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = ex
	if ex != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	cj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ey = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < ey {
		goto aW
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = ez
	if ez != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	eA = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eA {
		goto aX
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eB
	if eB != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aX:
	eC = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if eC != 0 {
		goto cC
	}
	eD = 0
	y = l1
	T = eD
	J = 632
	U = eD
	goto g
cA:
	bl = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bl
	ci = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ep = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ep {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = ep + 1
cD:
	eq = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < eq {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = eq + 1
cE:
	er = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < er {
		goto aY
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = es
	if es != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aY:
	et = bl
	eu = 2
	ev = b + 4
	aR = ci
	goto cB
cC:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = eC
	ck = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eE = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < eE {
		eF = ck
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = eE + 1
	j4 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eF = j4
cF:
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = j5
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = j6
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = j7
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bn == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	eG = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < eG {
		goto ac
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = eH
	if eH != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	cR = eF
	goto ar
by:
	kb = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+84))
	if -1 < kc {
		goto m
	}
	if -1 < eY {
		goto m
	}
	kd = *(*int32)(unsafe.Add(a, uint32(ad)+84))
	if kd&1073741824 == 0 {
		goto m
	}
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(V)+87)))
	if ke&64 == 0 {
		goto m
	}
	cm = *(*int32)(unsafe.Add(a, uint32(ad)+172))
	if cm == 0 {
		goto cG
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	if eZ < 1 {
		ba = y
		W = J
		goto i
	}
	cn = cm + 16
	e0 = eZ
cH:
	kf = *(*int32)(unsafe.Add(a, uint32(cn)))
	if kf == V {
		goto u
	}
	e1 = e0 + -1
	if e1 == 0 {
		ba = y
		W = J
		goto i
	}
	cn = cn + 4
	e0 = e1
	goto cH
m:
	kh = m.Env.PyErr_GivenExceptionMatches(m, ad, V)
	a = m.M
	cp = kh
	goto as
cG:
	co = ad
cI:
	if co == 0 {
		goto cJ
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(co)+128))
	if e2 != V {
		co = e2
		goto cI
	}
	goto u
cJ:
	kg = m.G18
	cp = base.B2i32(V == kg)
	goto as
aZ:
	a1 = g3
	a2 = 0
	hb = g4
	a3 = g5
	a4 = g6
	a5 = g7
	a6 = g8
	a7 = g9
	a8 = ha
	goto bD
c:
	g3 = A
	g4 = B
	g5 = C
	g6 = D
	g7 = E
	g8 = F
	g9 = 0
	ha = G
	goto aZ
a0:
	A = gX
	B = gY
	C = gZ
	D = 0
	E = g0
	F = g1
	G = g2
	goto c
d:
	bF = 0
	gX = aw
	gY = ax
	gZ = bF
	g0 = bF
	g1 = bF
	g2 = bF
	goto a0
a1:
	aw = 0
	ax = 642
	goto d
bA:
	e7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e7 == 0 {
		goto cK
	}
	kk = m.G15
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	km = m.Env.PyErr_GivenExceptionMatches(m, e7, kl)
	a = m.M
	if km == 0 {
		goto a1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cK:
	e8 = Fn10680(m, cr)
	a = m.M
	if e8 == 0 {
		goto a1
	}
	ae = e8
	goto at
a2:
	cH = 0
	A = gV
	B = gW
	C = cH
	D = n
	E = cH
	F = cH
	G = v
	goto c
a3:
	gV = 0
	gW = 650
	goto a2
a4:
	gV = d
	gW = 651
	goto a2
e:
	gO = m.Env.PyThreadState_Get(m)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bC == 0 {
		goto a5
	}
	lG = *(*int32)(unsafe.Add(a, uint32(bC)+20))
	if lG == av {
		goto a5
	}
	lH = m.Env.PyException_SetTraceback(m, bC, av)
	a = m.M
a5:
	bD = *(*int32)(unsafe.Add(a, uint32(gO)+88))
	*(*int32)(unsafe.Add(a, uint32(gO)+88)) = bC
	if bD == 0 {
		goto ad
	}
	gP = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gP {
		goto ad
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gQ
	if gQ != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
ad:
	if bB == 0 {
		goto ae
	}
	gR = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gR {
		goto ae
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gS
	if gS != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
ae:
	if av == 0 {
		goto af
	}
	gT = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gT {
		goto af
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = gU
	if gU != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
af:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bE
	aw = bE
	ax = 660
	goto d
a6:
	fl = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fl {
		goto a7
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fm
	if fm != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
a7:
	if fk == 0 {
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ku = m.G12
	if aT == ku {
		goto a8
	}
	kv = m.G11
	if aT == kv {
		goto a8
	}
	kw = m.G5
	if aT != kw {
		goto cL
	}
a8:
	kx = m.G12
	fp = base.B2i32(aT == kx)
cM:
	if fp == 0 {
		goto n
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fq = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fq {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = fq + 1
cN:
	ky = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ky
	kz = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[556])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = at
	fr = 0
	bs = m.Env.PyObject_VectorcallMethod(m, kA, b+4, int32(-2147483646), fr)
	a = m.M
	fs = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fs {
		goto a9
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ft
	if ft != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
a9:
	if bs != 0 {
		goto cO
	}
	aw = fr
	ax = 645
	goto d
bB:
	fb = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fb {
		goto ba
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fc
	if fc != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ba:
	if fa == 0 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fd = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fd {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = fd + 1
cP:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	ko = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[557])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar
	z = m.Env.PyObject_VectorcallMethod(m, kp, b+4, int32(-2147483647), v)
	a = m.M
	fe = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fe {
		goto bb
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ff
	if ff != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bb:
	if z == 0 {
		br = 0
		gX = br
		gY = e9
		gZ = br
		g0 = br
		g1 = br
		g2 = v
		goto a0
	}
	kq = m.G12
	if z == kq {
		goto bc
	}
	kr = m.G11
	if z == kr {
		goto bc
	}
	ks = m.G5
	if z != ks {
		goto cQ
	}
bc:
	kt = m.G12
	fk = base.B2i32(z == kt)
	goto a6
cQ:
	fg = 0
	fh = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if fg <= fh {
		fk = fh
		goto a6
	}
	fi = fg
	fj = z
	goto bC
cL:
	fn = 0
	fo = m.Env.PyObject_IsTrue(m, aT)
	a = m.M
	if fn <= fo {
		fp = fo
		goto cM
	}
	aw = fn
	ax = 644
	goto d
n:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+20))
	kB = m.G12
	if aU == kB {
		goto bd
	}
	kC = m.G11
	if aU == kC {
		goto bd
	}
	kD = m.G5
	if aU != kD {
		goto cR
	}
bd:
	kE = m.G12
	fy = base.B2i32(aU == kE)
cS:
	if fy == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fz = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fz {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = fz + 1
cT:
	fA = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[548])))
	cs = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[558])))
	kG = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	aV = m.Env.X_PyDict_GetItem_KnownHash(m, kF, cs, kG)
	a = m.M
	if aV == 0 {
		goto cU
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fB {
		d = aV
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = fB + 1
	d = aV
be:
	fE = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[548])))
	ct = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[559])))
	kL = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, kK, ct, kL)
	a = m.M
	if aW == 0 {
		goto cV
	}
	fF = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fF {
		K = aW
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = fF + 1
	K = aW
bf:
	kP = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[560])))
	kQ = *(*int32)(unsafe.Add(a, uint32(K)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(kQ)+72))
	if fJ == 0 {
		goto cW
	}
	kR = m.T0[fJ].(func(*base.Module, int32, int32) int32)(m, K, fI)
	a = m.M
	o = kR
cX:
	if o != 0 {
		goto cY
	}
	fK = 0
	A = d
	B = 651
	C = fK
	D = n
	E = K
	F = fK
	G = v
	goto c
cO:
	fu = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fu {
		goto n
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = fv
	if fv != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	goto n
cR:
	fw = 0
	fx = m.Env.PyObject_IsTrue(m, aU)
	a = m.M
	if fw <= fx {
		fy = fx
		goto cS
	}
	aw = fw
	ax = 648
	goto d
cU:
	fC = m.Env.PyErr_Occurred(m)
	a = m.M
	if fC == 0 {
		goto cZ
	}
	kH = m.G15
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	kJ = m.Env.PyErr_GivenExceptionMatches(m, fC, kI)
	a = m.M
	if kJ == 0 {
		goto a3
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cZ:
	fD = Fn10680(m, cs)
	a = m.M
	if fD == 0 {
		goto a3
	}
	d = fD
	goto be
cV:
	fG = m.Env.PyErr_Occurred(m)
	a = m.M
	if fG == 0 {
		goto c0
	}
	kM = m.G15
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	kO = m.Env.PyErr_GivenExceptionMatches(m, fG, kN)
	a = m.M
	if kO == 0 {
		goto a4
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c0:
	fH = Fn10680(m, ct)
	a = m.M
	if fH == 0 {
		goto a4
	}
	K = fH
	goto bf
cW:
	kS = m.Env.PyObject_GetAttr(m, K, fI)
	a = m.M
	o = kS
	goto cX
cY:
	fL = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fL {
		goto bg
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fM
	if fM != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bg:
	kT = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[561])))
	kU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(kU)+4))
	kV = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(kV)+72))
	if fO == 0 {
		goto c1
	}
	kW = m.T0[fO].(func(*base.Module, int32, int32) int32)(m, cu, fN)
	a = m.M
	p = kW
c2:
	af = 652
	if p != 0 {
		goto c3
	}
	fP = 0
	A = d
	B = af
	C = o
	D = n
	E = fP
	F = fP
	G = v
	goto c
c1:
	kX = m.Env.PyObject_GetAttr(m, cu, fN)
	a = m.M
	p = kX
	goto c2
c3:
	cv = *(*int32)(unsafe.Add(a, uint32(p)+4))
	kY = m.G20
	if cv != kY {
		goto c4
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if fQ <= 1073741823 {
		goto c5
	}
	e = p
ag:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	lb = m.G20
	if cx != lb {
		goto c6
	}
	fT = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fT {
		k = ag
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = fT + 1
	lc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aX = lc
ah:
	if aX != 0 {
		k = aX
		goto bh
	}
	A = d
	B = af
	C = o
	D = n
	E = 0
	F = e
	G = v
	goto c
bi:
	if 1073741823 < cw {
		e = bu
		goto ag
	}
	fS = cw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fS
	if fS != 0 {
		e = bu
		goto ag
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	e = bu
	goto ag
c4:
	kZ = m.G34
	if cv != kZ {
		goto c7
	}
	k0 = m.G34
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)+44))
	k2 = m.T0[k1].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	bt = k2
bj:
	if bt != 0 {
		goto c8
	}
	A = d
	B = af
	C = o
	D = n
	E = p
	F = 0
	G = v
	goto c
c5:
	fR = fQ + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = fR
	cw = fR
	bu = p
	goto bi
c7:
	k3 = m.G33
	if cv == k3 {
		k4 = m.G33
		k5 = *(*int32)(unsafe.Add(a, uint32(k4)+44))
		k6 = m.T0[k5].(func(*base.Module, int32) int32)(m, p)
		a = m.M
		bt = k6
		goto bj
	}
	k7 = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[562])))
	k9 = m.Env.PyObject_Format(m, p, k8)
	a = m.M
	bt = k9
	goto bj
c8:
	la = *(*int32)(unsafe.Add(a, uint32(p)))
	cw = la
	bu = bt
	goto bi
bh:
	fU = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fV = *(*int32)(unsafe.Add(a, uint32(k)+16))
	fW = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[563])))
	lo = *(*int32)(unsafe.Add(a, uint32(e)+8))
	lp = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cy = 2
	fX = lo + lp + cy
	fY = 25
	fZ = 31
	f0 = 7
	f1 = fV<<(uint(fY)%32)>>(uint(fZ)%32) + int32(uint32(fV)>>(uint(cy)%32))&f0 | (fU<<(uint(fY)%32)>>(uint(fZ)%32) + int32(uint32(fU)>>(uint(cy)%32))&f0)
	f2 = 4
	if f1 < f2 {
		goto c9
	}
	cz = f2
da:
	lq = *(*int32)(unsafe.Add(a, uint32(fW+602240+cz<<2)))
	l = m.Env.PyUnicode_New(m, fX, lq)
	a = m.M
	if l == 0 {
		A = d
		B = af
		C = o
		D = n
		E = k
		F = e
		G = v
		goto c
	}
	ah = cz >> 1
	f3 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if f3&32 == 0 {
		goto db
	}
	if f3&64 != 0 {
		goto dc
	}
	f4 = 28
dd:
	bv = l + f4
de:
	bw = int32(base.Ui32(int32(2147483647)) >> (uint(ah) % 32))
	if bw < fX {
		goto o
	}
	cA = int32(1) << (uint(ah) % 32)
	L = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if L == 0 {
		goto ai
	}
	if bw < L {
		goto o
	}
	cB = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if cB&32 == 0 {
		goto df
	}
	if cB&64 != 0 {
		goto dg
	}
	f5 = 28
dh:
	f6 = e + f5
di:
	if int32(uint32(cB)>>2)&7 != cA {
		goto dj
	}
	f7 = L << (uint(ah) % 32)
	if f7 == 0 {
		goto ai
	}
	base.MemoryCopy(m, bv, f6, f7)
ai:
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	if aZ == 0 {
		bx = L
		goto bk
	}
	if bw-aZ < L {
		goto o
	}
	cD = *(*int32)(unsafe.Add(a, uint32(aY)+16))
	if cD&32 == 0 {
		goto dk
	}
	if cD&64 != 0 {
		goto dl
	}
	f8 = 28
dm:
	f9 = aY + f8
dn:
	if int32(uint32(cD)>>2)&7 == cA {
		goto do
	}
	ga = 0
	lv = m.Env.PyUnicode_CopyCharacters(m, l, L, aY, ga, aZ)
	a = m.M
	if ga <= lv {
		goto aj
	}
ak:
	gg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gg {
		A = d
		B = af
		C = o
		D = n
		E = k
		F = e
		G = v
		goto c
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gh
	if gh != 0 {
		A = d
		B = af
		C = o
		D = n
		E = k
		F = e
		G = v
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	A = d
	B = af
	C = o
	D = n
	E = k
	F = e
	G = v
	goto c
c6:
	ld = m.G34
	if cx == ld {
		le = m.G34
		lf = *(*int32)(unsafe.Add(a, uint32(le)+44))
		lg = m.T0[lf].(func(*base.Module, int32) int32)(m, ag)
		a = m.M
		aX = lg
		goto ah
	}
	lh = m.G33
	if cx == lh {
		li = m.G33
		lj = *(*int32)(unsafe.Add(a, uint32(li)+44))
		lk = m.T0[lj].(func(*base.Module, int32) int32)(m, ag)
		a = m.M
		aX = lk
		goto ah
	}
	ll = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[562])))
	ln = m.Env.PyObject_Format(m, ag, lm)
	a = m.M
	aX = ln
	goto ah
c9:
	cz = f1
	goto da
db:
	lr = *(*int32)(unsafe.Add(a, uint32(l)+28))
	bv = lr
	goto de
dc:
	f4 = 20
	goto dd
p:
	gi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gi {
		goto bl
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gj
	if gj != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bl:
	gk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gk {
		goto bm
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gl
	if gl != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bm:
	lB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	lC = m.G21
	if lB == lC {
		goto dp
	}
	au = d
	gr = -2147483648
	gs = b + 8
	ai = 0
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	lD = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[564])))
	if aj != 0 {
		goto dr
	}
	gE = au
	gF = o
	gG = ai
	gH = l
ds:
	gI = 0
	g3 = gE
	g4 = 650
	g5 = gF
	g6 = n
	g7 = gI
	g8 = gI
	g9 = gG
	ha = gH
	goto aZ
o:
	ly = m.G1
	lz = m.G28
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	m.Env.PyErr_SetString(m, lA, ly+50295)
	a = m.M
	goto ak
df:
	ls = *(*int32)(unsafe.Add(a, uint32(e)+28))
	f6 = ls
	goto di
dg:
	f5 = 20
	goto dh
dj:
	cC = 0
	lt = m.Env.PyUnicode_CopyCharacters(m, l, cC, e, cC, L)
	a = m.M
	if lt < cC {
		goto ak
	}
	goto ai
bk:
	by = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if by == 0 {
		goto p
	}
	if bw-by < bx {
		goto o
	}
	cE = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if cE&32 == 0 {
		goto dt
	}
	if cE&64 != 0 {
		goto du
	}
	gc = 28
dv:
	gd = k + gc
dw:
	if int32(uint32(cE)>>2)&7 == cA {
		goto dx
	}
	ge = 0
	lx = m.Env.PyUnicode_CopyCharacters(m, l, bx, k, ge, by)
	a = m.M
	if lx < ge {
		goto ak
	}
	goto p
dk:
	lu = *(*int32)(unsafe.Add(a, uint32(aY)+28))
	f9 = lu
	goto dn
dl:
	f8 = 20
	goto dm
aj:
	bx = aZ + L
	goto bk
do:
	gb = aZ << (uint(ah) % 32)
	if gb == 0 {
		goto aj
	}
	base.MemoryCopy(m, int32(int64(bv)+int64(L<<(uint(ah)%32))), f9, gb)
	goto aj
dt:
	lw = *(*int32)(unsafe.Add(a, uint32(k)+28))
	gd = lw
	goto dw
du:
	gc = 20
	goto dv
dx:
	gf = by << (uint(ah) % 32)
	if gf == 0 {
		goto p
	}
	base.MemoryCopy(m, int32(int64(bv)+int64(bx<<(uint(ah)%32))), gd, gf)
	goto p
dp:
	cF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	gm = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < gm {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = gm + 1
dy:
	gn = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < gn {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = gn + 1
dz:
	gp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gp {
		goto bn
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gq
	if gq != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bn:
	au = cF
	gr = 1
	gs = b + 4
	ai = cG
	goto dq
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	lE = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[565])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a0
	gJ = 0
	bA = m.Env.PyObject_VectorcallMethod(m, lF, b+4, int32(-2147483646), gJ)
	a = m.M
	Fn10648(m, n)
	a = m.M
	gK = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gK {
		goto bo
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gL
	if gL != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bo:
	if bA != 0 {
		goto dB
	}
	aw = gJ
	ax = 649
	goto d
dr:
	gt = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gt {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = gt + 1
dC:
	a0 = m.Env.PyObject_Vectorcall(m, au, gs, gr, aj)
	a = m.M
	if ai == 0 {
		goto al
	}
	gu = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gu {
		goto al
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gv
	if gv != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
al:
	gw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gw {
		goto bp
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gx
	if gx != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bp:
	gy = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gy {
		goto bq
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gz
	if gz != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bq:
	gA = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gA {
		goto br
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gB
	if gB != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
br:
	gC = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gC {
		goto bs
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gD
	if gD != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bs:
	if a0 != 0 {
		goto dA
	}
	bz = 0
	gE = bz
	gF = bz
	gG = bz
	gH = bz
	goto ds
dB:
	gM = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gM {
		goto e
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = gN
	if gN != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	goto e
bF:
	cI = *(*int32)(unsafe.Add(a, uint32(N)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < hw {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = hw + 1
dD:
	a9 = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if a9 != 0 {
		goto dE
	}
	cJ = 0
bt:
	az = cI
	aA = cJ
	cK = N
	goto bG
dE:
	hx = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < hx {
		cJ = a9
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = hx + 1
	cJ = a9
	goto bt
bI:
	cN = *(*int32)(unsafe.Add(a, uint32(O)+4))
	h8 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < h8 {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = h8 + 1
dF:
	bb = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if bb != 0 {
		goto dG
	}
	cO = 0
bu:
	P = cN
	Q = cO
	cP = O
	goto bJ
dG:
	h9 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < h9 {
		cO = bb
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = h9 + 1
	cO = bb
	goto bu
j:
	ix = *(*int32)(unsafe.Add(a, uint32(q)+92))
	bV = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = cP
	if bV == 0 {
		goto am
	}
	iy = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < iy {
		goto am
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = iz
	if iz != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
am:
	if P == 0 {
		goto an
	}
	iA = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < iA {
		goto an
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = iB
	if iB != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
an:
	if Q == 0 {
		goto ao
	}
	iC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < iC {
		goto ao
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = iD
	if iD != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ao:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bX == 0 {
		goto bv
	}
	lU = *(*int32)(unsafe.Add(a, uint32(bX)+20))
	if lU == aD {
		goto bv
	}
	lV = m.Env.PyException_SetTraceback(m, bX, aD)
	a = m.M
bv:
	bY = *(*int32)(unsafe.Add(a, uint32(q)+88))
	*(*int32)(unsafe.Add(a, uint32(q)+88)) = bX
	if bY == 0 {
		goto ap
	}
	iE = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < iE {
		goto ap
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = iF
	if iF != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
ap:
	if bW == 0 {
		goto aq
	}
	iG = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < iG {
		goto aq
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = iH
	if iH != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
aq:
	if aD == 0 {
		r = q
		s = W
		goto b
	}
	iI = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < iI {
		r = q
		s = W
		goto b
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = iJ
	if iJ != 0 {
		r = q
		s = W
		goto b
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	r = q
	s = W
	goto b
bN:
	iv = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < iv {
		goto j
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = iw
	if iw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
	goto j
bK:
	ib = m.Env.PyObject_IsTrue(m, bc)
	a = m.M
	if 0 <= ib {
		ic = ib
		goto bL
	}
	bd = 663
	goto bO
}
