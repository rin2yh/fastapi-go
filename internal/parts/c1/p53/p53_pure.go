//go:build !arm64 && !amd64

package p53

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p52"
	"unsafe"
)

func Fn5018(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bU + 23288
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bU + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bU + 29282
	j4 = m.G16
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	j6 = m.Env.PyErr_Format(m, j5, bU+107279, b+160)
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
	Fn4659(m, jZ+23261, 1075, jZ+1823)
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
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cq + 23288
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cq + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cq + 29282
	np = m.G16
	nq = *(*int32)(unsafe.Add(a, uint32(np)))
	nr = m.Env.PyErr_Format(m, nq, cq+107279, b+192)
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
	bg = *(*int32)(unsafe.Add(a, uint32(dD+950452+dE<<2)+3860))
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
	Fn4659(m, dL+23261, cC, dL+1823)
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
	j8 = Fn4926(m, l3, dr, b+224, b+216, l2, bT, j7+23288)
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
	j3 = Fn4926(m, l3, dr, b+224, b+216, l2, bT, j2+23288)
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
	Fn4659(m, jq+23261, cn, jq+1823)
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
	kh = m.G26
	if at == kh {
		goto aj
	}
	ki = m.G14
	if at == ki {
		goto aj
	}
	kj = m.G5
	if at != kj {
		goto bH
	}
aj:
	kk = m.G26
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
	kl = m.G11
	if dR == kl {
		goto bL
	}
	km = m.G13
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
	kp = m.G11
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
	kA = m.G32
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
	p = Fn4655(m, bj, ei, eh, ej)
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
	Fn4659(m, jp+23261, jo, jp+1823)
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
	nl = Fn4931(m)
	a = m.M
	if nl != 0 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = iF
	iI = m.G1
	if aL != 0 {
		goto b0
	}
	iJ = 29282
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = iI + iJ
	nm = m.G34
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	no = m.Env.PyErr_Format(m, nn, iI+56102, b+144)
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
	ng = Fn4931(m)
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
	na = Fn4931(m)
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
	h4 = 29282
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h3 + h4
	nb = m.G34
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	nd = m.Env.PyErr_Format(m, nc, h3+56102, b+48)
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
	kr = m.G15
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	kt = Fn4694(m, d2, ks)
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
	kw = m.G20
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	ky = m.Env.PyErr_GivenExceptionMatches(m, eb, kx)
	a = m.M
	if ky == 0 {
		goto ap
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cb:
	ec = Fn4666(m, cK)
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
	kJ = m.G32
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
	s = Fn4655(m, bl, eC, eB, eD)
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
	kL = m.G13
	if eI == kL {
		goto cj
	}
	kM = m.G11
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
	mZ = m.G26
	if q == mZ {
		goto aS
	}
	m0 = m.G14
	if q == m0 {
		goto aS
	}
	m1 = m.G5
	if q != m1 {
		goto cm
	}
aS:
	m2 = m.G26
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
	mV = m.G16
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	mX = m.Env.PyErr_Format(m, mW, mU+38654, b)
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
	k6 = m.G32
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
	l = Fn4655(m, br, fg, ff, fh)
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
	kF = m.G20
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	kH = m.Env.PyErr_GivenExceptionMatches(m, ev, kG)
	a = m.M
	if kH == 0 {
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cv:
	ew = Fn4666(m, cO)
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
	kP = m.G34
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	kR = m.Env.PyErr_Format(m, kQ, kO+107363, b+112)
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
	eQ = 29282
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eP + eQ
	kS = m.G34
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	kU = m.Env.PyErr_Format(m, kT, eP+56102, b+128)
	a = m.M
	b3 = cS
	goto p
cD:
	eQ = 107899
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
	kX = Fn4934(m, kW, 2)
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
	k0 = m.G20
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
	fa = Fn4666(m, cW)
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
	aM = *(*int32)(unsafe.Add(a, uint32(fq+950452+fr<<2)+3896))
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
	aH = Fn4943(m, lc, lb+2559, ld, aG, le, lf, lg)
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
	bd = Fn4965(m, l, b5, b5)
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
	fH = Fn4944(m, bd)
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
	Fn4659(m, fB+34570, c0, fB+1823)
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
	lm = m.G13
	if fM == lm {
		goto cL
	}
	ln = m.G11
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
	lM = m.G32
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
	lq = m.G34
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	ls = m.Env.PyErr_Format(m, lr, lp+107363, b+64)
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
	fV = 29282
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fU + fV
	lv = m.G34
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	lx = m.Env.PyErr_Format(m, lw, fU+56102, b+80)
	a = m.M
	ly = m.G5
	cg = ly
	ch = fT
	ci = c2
	goto m
cX:
	fV = 107899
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
	lC = Fn4934(m, lB, 2)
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
	lG = m.G20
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
	gh = Fn4666(m, c6)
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
	aJ = Fn4654(m, lY)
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
		mc = m.G12
		md = *(*int32)(unsafe.Add(a, uint32(mc)))
		Fn4693(m, md, mb, da, da)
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
	my = m.G32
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
	ms = m.G20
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
	gZ = Fn4666(m, dc)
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
	mB = m.G13
	if hg == mB {
		goto do
	}
	mC = m.G11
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
	mF = m.G34
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	mH = m.Env.PyErr_Format(m, mG, mE+107363, b+16)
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
	hp = 29282
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ho + hp
	mK = m.G34
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	mM = m.Env.PyErr_Format(m, mL, ho+56102, b+32)
	a = m.M
	mN = m.G5
	cd = mN
	ce = hn
	cf = dg
	goto n
dw:
	hp = 107899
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
	mR = Fn4934(m, mQ, 2)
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
	h4 = 107899
	goto b6
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = iv
	iy = m.G1
	if aI != 0 {
		goto dC
	}
	iz = 29282
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = iy + iz
	nh = m.G34
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	nj = m.Env.PyErr_Format(m, ni, iy+56102, b+96)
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
	iz = 107899
	goto dD
b0:
	iJ = 107899
	goto b1
}
func Fn5056(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k4, b, fa, k5, dR, dS, fb, k6, k7, fc, k8, fd, k9, fe, dT, la int32
	var cH, lb, lc, ld, cI, ff, fg, dU, fh, le, fi, lf, fj, I, fk, h int32
	var lg, dV, lh, bp, fl, cJ, li, lj, lk, cK, fm, fn, fo, fp, ll, lm int32
	var ln, fq, J, lo, lp, dW, dX, fr, fs, ft, fu, fv, aG, bq, fw, fx int32
	var c, fy, fz, fA, fB, dY, fC, fD, lq, lr, ls, fE, lt, fF, fG, fH int32
	var lu, fI, lv, fJ, lw, lx, aa, fK, fL, fM, fN, ly, fO, lz, fP, lA int32
	var lB, p, lC, fQ, lD, fR, dZ, lE, lF, d0, fS, lG, lH, lI, lJ, fT int32
	var fU, cL, fV, fW, fX, fY, d, lK, fZ, lL, f0, lM, lN, K, lO, f1 int32
	var lP, f2, lQ, lR, f, T, f3, f4, lS, f5, lT, f6, lU, lV, L, f7 int32
	var lW, d1, lX, br, f8, f9, lY, lZ, l4, ga, N, l5, gb, l6, gc, l7 int32
	var l8, ab, gd, cM, ge, gf, gg, d2, gh, gi, gj, gk, gl, l9, d3, ma int32
	var bs, gm, gn, mb, mc, md, gp, ac, gq, gr, gs, bt, gt, gu, d4, me int32
	var d5, bu, gv, gw, l, mf, gx, mg, d6, mh, bv, gy, gz, mi, mj, mk int32
	var gA, ad, gB, gC, gD, ml, gE, mm, gF, mn, mo, t, gG, cN, gH, mp int32
	var gI, gJ, bw, mq, mr, gK, gL, gM, gN, ae, gO, ms, bx, mt, mu, mv int32
	var mw, mx, w, gP, gQ, gR, gS, my, mz, d7, by, cO, gT, d8, gU, gV int32
	var d9, mA, mB, x, gW, gX, gY, mC, mD, mE, mF, gZ, g0, g1, g2, g3 int32
	var g4, g5, O, g6, mG, ea, mH, bz, g7, g8, mI, mJ, mK, g9, u, mL int32
	var ha, hb, hc, hd, mM, mN, mO, mP, mQ, mR, mS, mT, mU, mV, U, bA int32
	var he, mW, hf, mX, hg, mY, mZ, aH, m0, m1, eb, ec, hh, hi, hj, hk int32
	var hl, bB, hm, aI, hn, q, ho, hp, hq, hr, hs, ht, hu, hv, hw, m2 int32
	var m3, hx, hy, hz, hA, cP, m4, hB, m5, ed, cQ, cR, cS, hC, bC, n int32
	var cT, af, ag, m6, m7, hD, m8, ee, hE, ef, hF, eg, hG, eh, hH, hI int32
	var m9, na, nb, hJ, hK, hL, hM, y, hN, hO, hP, P, hQ, hR, nc, ei int32
	var nd, ej, hS, hT, cU, ek, el, em, en, eo, g, ne, hU, nf, hV, ng int32
	var nh, j, hW, ni, nj, nk, nl, hX, hY, cV, hZ, ah, h0, V, bD, h1 int32
	var h2, bE, h3, ep, cW, e, h4, nm, nn, eq, bF, h5, h6, h7, h8, h9 int32
	var no, ia, np, ib, nq, ic, nr, ns, ai, cX, id, nt, nu, bG, ie, ig int32
	var ih, ii, nv, nw, z, ij, ik, il, im, nx, ny, nz, nA, in, io, ip int32
	var iq, ir, is, it, er, iu, iv, iw, nB, ix, nC, iy, nD, nE, r, nF int32
	var iz, iA, nG, iB, nH, iC, nI, nJ, aj, iD, nK, nL, iE, iF, iG, iH int32
	var iI, i, iJ, iK, nM, nN, bH, iL, iM, iN, iO, nO, nP, cY, nQ, cZ int32
	var nR, nS, c0, bI, iP, es, nT, nU, nV, Q, R, o, et, iQ, iR, nW int32
	var iS, c1, eu, W, iT, X, nX, k, iU, iV, nY, nZ, iW, iX, c2, iY int32
	var n0, iZ, ev, i0, i1, bJ, n1, n2, n3, n4, ew, i2, i3, n5, n6, n7 int32
	var c3, i4, ex, i5, i6, i7, ey, bK, bL, i8, i9, s, ja, jb, n8, ez int32
	var ak, bM, jc, n9, oa, jd, je, jf, jg, jh, v, al, ji, jj, jk, jl int32
	var ob, eA, jm, oc, od, c4, jn, oe, of, eB, jo, jp, jq, jr, js, jt int32
	var ju, jv, jw, og, jx, oh, jy, oi, oj, c5, Y, jz, ok, jA, jB, bN int32
	var jC, jD, jE, jF, jG, jH, ol, jI, jJ, om, on, oo, jK, c6, jL, aJ int32
	var aK, bO, aL, aM, aN, bP, jM, eC, eD, eE, eF, jN, jO, jP, jQ, jR int32
	var eG, eH, eI, eJ, eK, bQ, bR, bS, bT, jS, jT, jU, jV, jW, jX, jY int32
	var jZ, j0, j1, c7, c8, c9, aO, j2, j3, j4, j5, Z, am, an, ao, ap int32
	var j6, j7, j8, j9, ka, kb, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl int32
	var km, kn, ko, kp, kq, kr, ks, kt, ku, eL, eM, eN, eO, eP, eQ, eR int32
	var eS, eT, eU, eV, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl int32
	var dm, kv, kw, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, kx, ky, bU, bV, bW int32
	var bX, bY, bZ, b0, b1, b2, b3, b4, dn, do, dp, dq, dr, ds, dt, du int32
	var dv, dw, dx, kz, kA, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn int32
	var bo, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, kB, kC, b5 int32
	var b6, b7, b8, b9, ca, cb, cc, cd, aq, ce, kD, kE, cf, cg, ch, ci int32
	var cj, ck, cl, cm, cn, co, kF, kG, ar, as, at, au, av, aw, ax, ay int32
	var az, kH, kI, A, B, C, D, E, F, G, H, dK, kJ, kK, eW, dL int32
	var dM, dN, dO, eX, eY, eZ, e0, e1, kL, cp, cq, cr, cs, ct, cu, cv int32
	var cw, kM, e2, e3, e4, e5, e6, e7, e8, e9, cx, cy, cz, cA, cB, cC int32
	var cD, cE, kN, kO, aA, aB, S, aC, aD, aE, aF, kP, kQ, kR, kS, kT int32
	var kU, kV, kW, kX, kY, dP, kZ, k0, dQ, k1, k2, cF, cG int32
	var op, k3 int64
	_, _, _, _, _, _, _ = ld, lk, mq, mB, n4, n7, oo
	k4 = m.G0
	b = k4 - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	fa = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = k5
	op = *(*int64)(unsafe.Add(a, uint32(fa)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = op
	if l3 == 0 {
		goto Z
	}
	dR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dR < 0 {
		goto w
	}
	if dR == 0 {
		goto Z
	}
	switch l2 {
	case 0:
		goto aa
	case 1:
		goto bt
	default:
	}
bu:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	cJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cJ + 25533
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cJ + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cJ + 107899
	li = m.G16
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	lk = m.Env.PyErr_Format(m, lj, cJ+107279, b+48)
	a = m.M
k:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cK == 0 {
		goto x
	}
	fm = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < fm {
		goto x
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = fn
	if fn != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
x:
	fo = m.G1
	Fn4659(m, fo+25506, 1577, fo+1823)
	a = m.M
	cF = 0
	cG = b
l:
	m.G0 = cG + 128
	return cF
m:
	if aD == 0 {
		goto y
	}
	kP = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < kP {
		goto y
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = kQ
	if kQ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
y:
	if aB == 0 {
		goto z
	}
	kR = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < kR {
		goto z
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = kS
	if kS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
z:
	if aE == 0 {
		goto A
	}
	kT = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < kT {
		goto A
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = kU
	if kU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
A:
	if aF == 0 {
		goto B
	}
	kV = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < kV {
		goto B
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = kW
	if kW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
B:
	if aC == 0 {
		goto C
	}
	kX = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < kX {
		goto C
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = kY
	if kY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
C:
	dP = *(*int32)(unsafe.Add(a, uint32(S)+104))
	if dP == 0 {
		goto D
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < kZ {
		goto D
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = k0
	if k0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
D:
	dQ = *(*int32)(unsafe.Add(a, uint32(S)+108))
	if dQ == 0 {
		cF = aA
		cG = S
		goto l
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < k1 {
		cF = aA
		cG = S
		goto l
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = k2
	if k2 != 0 {
		cF = aA
		cG = S
		goto l
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
	cF = aA
	cG = S
	goto l
E:
	kN = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < kN {
		aA = cy
		aB = cz
		S = cA
		aC = cB
		aD = cC
		aE = cD
		aF = cE
		goto m
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = kO
	if kO != 0 {
		aA = cy
		aB = cz
		S = cA
		aC = cB
		aD = cC
		aE = cD
		aF = cE
		goto m
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
	aA = cy
	aB = cz
	S = cA
	aC = cB
	aD = cC
	aE = cD
	aF = cE
	goto m
ab:
	if e2 == 0 {
		aA = e3
		aB = e4
		S = e5
		aC = e6
		aD = e7
		aE = e8
		aF = e9
		goto m
	}
	cx = e2
	cy = e3
	cz = e4
	cA = e5
	cB = e6
	cC = e7
	cD = e8
	cE = e9
	goto E
c:
	kM = m.G1
	Fn4659(m, kM+25506, cv, kM+1823)
	a = m.M
	e2 = cp
	e3 = 0
	e4 = cq
	e5 = cr
	e6 = cs
	e7 = ct
	e8 = cu
	e9 = cw
	goto ab
F:
	kL = 0
	cp = eX
	cq = eY
	cr = b
	cs = kL
	ct = eZ
	cu = e0
	cv = e1
	cw = kL
	goto c
n:
	eX = dL
	eY = dM
	eZ = dN
	e0 = 0
	e1 = dO
	goto F
ac:
	eW = 0
	dL = eW
	dM = eW
	dN = eW
	dO = 1581
	goto n
G:
	lo = *(*int32)(unsafe.Add(a, uint32(J)+4))
	lp = m.G32
	if lo == lp {
		goto bv
	}
	fv = b + 116
	aG = 0
	bq = J
	fw = -2147483647
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aG
	fx = 0
	c = Fn4655(m, bq, fv, fw, fx)
	a = m.M
	if aG == fx {
		goto H
	}
	fy = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fy {
		goto H
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fz
	if fz != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
H:
	fA = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fA {
		goto ad
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = fB
	if fB != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
ad:
	dY = 0
	if c != 0 {
		goto bx
	}
	fC = 0
	dL = fC
	dM = dY
	dN = fC
	dO = 1581
	goto n
by:
	fp = m.Env.PyErr_Occurred(m)
	a = m.M
	if fp == 0 {
		goto bz
	}
	ll = m.G20
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	ln = m.Env.PyErr_GivenExceptionMatches(m, fp, lm)
	a = m.M
	if ln == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bz:
	fq = Fn4666(m, dV)
	a = m.M
	if fq == 0 {
		goto ac
	}
	J = fq
	goto G
I:
	fk = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(b)+104))
	lg = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[4])))
	dV = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[29])))
	lh = *(*int32)(unsafe.Add(a, uint32(dV)+12))
	bp = m.Env.X_PyDict_GetItem_KnownHash(m, lg, dV, lh)
	a = m.M
	if bp == 0 {
		goto by
	}
	fl = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fl {
		J = bp
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = fl + 1
	J = bp
	goto G
Z:
	if l2 != 1 {
		goto bu
	}
	dU = *(*int32)(unsafe.Add(a, uint32(l1)))
	fh = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < fh {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = fh + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dU
	le = m.G14
	fi = *(*int32)(unsafe.Add(a, uint32(le)))
	if 1073741823 < fi {
		goto bB
	}
	lf = m.G14
	*(*int32)(unsafe.Add(a, uint32(lf))) = fi + 1
bB:
	fj = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fj
	I = fj
	goto I
w:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cI == 0 {
		goto k
	}
	ff = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < ff {
		goto k
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = fg
	if fg != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
	goto k
aa:
	k6 = m.G1
	k7 = Fn4926(m, l3, l1+l2<<2, b+112, b+104, l2, dR, k6+25533)
	a = m.M
	if k7 < 0 {
		goto w
	}
	fc = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if fc != 0 {
		dT = fc
		goto bC
	}
	k8 = m.G14
	fd = *(*int32)(unsafe.Add(a, uint32(k8)))
	if 1073741823 < fd {
		goto bD
	}
	k9 = m.G14
	*(*int32)(unsafe.Add(a, uint32(k9))) = fd + 1
bD:
	fe = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fe
	dT = fe
bC:
	if l2 != 0 {
		I = dT
		goto I
	}
	la = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if la != 0 {
		I = dT
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	cH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cH + 25533
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cH + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cH + 107899
	lb = m.G16
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	ld = m.Env.PyErr_Format(m, lc, cH+107279, b+80)
	a = m.M
	goto w
bt:
	dS = *(*int32)(unsafe.Add(a, uint32(l1)))
	fb = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < fb {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = fb + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dS
	goto aa
bv:
	dW = *(*int32)(unsafe.Add(a, uint32(J)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(J)+12))
	fr = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < fr {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = fr + 1
bF:
	fs = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < fs {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(dW))) = fs + 1
bG:
	ft = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ft {
		goto ae
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fu
	if fu != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ae:
	fv = b + 112
	aG = dX
	bq = dW
	fw = 2
	goto bw
bx:
	fD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fD {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fD + 1
bH:
	lq = m.G5
	lr = m.G14
	ls = m.G26
	fE = base.B2i32(I == ls) | (base.B2i32(I == lr) | base.B2i32(I == lq))
	if fE != 1 {
		goto bI
	}
	lt = m.G26
	fH = base.B2i32(I == lt)
bJ:
	if fH == 0 {
		d = c
		goto d
	}
	lu = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[26])))
	lv = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(lv)+72))
	if fJ == 0 {
		goto bK
	}
	lw = m.T0[fJ].(func(*base.Module, int32, int32) int32)(m, h, fI)
	a = m.M
	aa = lw
bL:
	if aa != 0 {
		goto bM
	}
	kJ = dY
	kK = 1583
bN:
	dL = c
	dM = kJ
	dN = c
	dO = kK
	goto n
bI:
	fF = 0
	fG = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	if fF <= fG {
		fH = fG
		goto bJ
	}
	eX = c
	eY = 0
	eZ = c
	e0 = fF
	e1 = 1583
	goto F
o:
	eX = c
	eY = f
	eZ = d
	e0 = 0
	e1 = dK
	goto F
a:
	cp = A
	cq = F
	cr = B
	cs = H
	ct = C
	cu = D
	cv = E
	cw = G
	goto c
p:
	if az == 0 {
		A = ar
		B = as
		C = at
		D = au
		E = av
		F = aw
		G = ax
		H = ay
		goto a
	}
	kH = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < kH {
		A = ar
		B = as
		C = at
		D = au
		E = av
		F = aw
		G = ax
		H = ay
		goto a
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = kI
	if kI != 0 {
		A = ar
		B = as
		C = at
		D = au
		E = av
		F = aw
		G = ax
		H = ay
		goto a
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	A = ar
	B = as
	C = at
	D = au
	E = av
	F = aw
	G = ax
	H = ay
	goto a
J:
	kF = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < kF {
		ar = cf
		as = cg
		at = ch
		au = ci
		av = cj
		aw = cl
		ax = cm
		ay = cn
		az = co
		goto p
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = kG
	if kG != 0 {
		ar = cf
		as = cg
		at = ch
		au = ci
		av = cj
		aw = cl
		ax = cm
		ay = cn
		az = co
		goto p
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
	ar = cf
	as = cg
	at = ch
	au = ci
	av = cj
	aw = cl
	ax = cm
	ay = cn
	az = co
	goto p
q:
	if aq == 0 {
		goto K
	}
	kD = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < kD {
		goto K
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = kE
	if kE != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
K:
	if ca == 0 {
		ar = b5
		as = b6
		at = b7
		au = b8
		av = b9
		aw = cb
		ax = cc
		ay = cd
		az = ce
		goto p
	}
	cf = b5
	cg = b6
	ch = b7
	ci = b8
	cj = b9
	ck = ca
	cl = cb
	cm = cc
	cn = cd
	co = ce
	goto J
af:
	kB = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < kB {
		b5 = dy
		b6 = dz
		b7 = dA
		b8 = dB
		b9 = dC
		ca = dD
		cb = dE
		cc = dF
		cd = dG
		aq = dI
		ce = dJ
		goto q
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = kC
	if kC != 0 {
		b5 = dy
		b6 = dz
		b7 = dA
		b8 = dB
		b9 = dC
		ca = dD
		cb = dE
		cc = dF
		cd = dG
		aq = dI
		ce = dJ
		goto q
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
	b5 = dy
	b6 = dz
	b7 = dA
	b8 = dB
	b9 = dC
	ca = dD
	cb = dE
	cc = dF
	cd = dG
	aq = dI
	ce = dJ
	goto q
e:
	if bm == 0 {
		b5 = bd
		b6 = be
		b7 = bf
		b8 = bg
		b9 = bh
		ca = bi
		cb = bj
		cc = bk
		cd = bl
		aq = bn
		ce = bo
		goto q
	}
	dy = bd
	dz = be
	dA = bf
	dB = bg
	dC = bh
	dD = bi
	dE = bj
	dF = bk
	dG = bl
	dH = bm
	dI = bn
	dJ = bo
	goto af
ag:
	kz = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < kz {
		bd = c
		be = b
		bf = do
		bg = dp
		bh = dq
		bi = dr
		bj = ds
		bk = dt
		bl = du
		bm = dv
		bn = dw
		bo = dx
		goto e
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = kA
	if kA != 0 {
		bd = c
		be = b
		bf = do
		bg = dp
		bh = dq
		bi = dr
		bj = ds
		bk = dt
		bl = du
		bm = dv
		bn = dw
		bo = dx
		goto e
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
	bd = c
	be = b
	bf = do
	bg = dp
	bh = dq
	bi = dr
	bj = ds
	bk = dt
	bl = du
	bm = dv
	bn = dw
	bo = dx
	goto e
r:
	if bU == 0 {
		bd = c
		be = b
		bf = bV
		bg = bW
		bh = bX
		bi = bY
		bj = bZ
		bk = b0
		bl = b1
		bm = b2
		bn = b3
		bo = b4
		goto e
	}
	dn = bU
	do = bV
	dp = bW
	dq = bX
	dr = bY
	ds = bZ
	dt = b0
	du = b1
	dv = b2
	dw = b3
	dx = b4
	goto ag
s:
	kx = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < kx {
		bU = a2
		bV = a3
		bW = a4
		bX = a5
		bY = a6
		bZ = a7
		b0 = a8
		b1 = a9
		b2 = ba
		b3 = bb
		b4 = bc
		goto r
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ky
	if ky != 0 {
		bU = a2
		bV = a3
		bW = a4
		bX = a5
		bY = a6
		bZ = a7
		b0 = a8
		b1 = a9
		b2 = ba
		b3 = bb
		b4 = bc
		goto r
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	bU = a2
	bV = a3
	bW = a4
	bX = a5
	bY = a6
	bZ = a7
	b0 = a8
	b1 = a9
	b2 = ba
	b3 = bb
	b4 = bc
	goto r
f:
	if aP == 0 {
		bU = aQ
		bV = aR
		bW = aS
		bX = aT
		bY = aU
		bZ = aV
		b0 = aW
		b1 = aX
		b2 = aY
		b3 = aZ
		b4 = a0
		goto r
	}
	a1 = aP
	a2 = aQ
	a3 = aR
	a4 = aS
	a5 = aT
	a6 = aU
	a7 = aV
	a8 = aW
	a9 = aX
	ba = aY
	bb = aZ
	bc = a0
	goto s
ah:
	kv = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < kv {
		aP = db
		aQ = dc
		aR = dd
		aS = de
		aT = df
		aU = dg
		aV = dh
		aW = di
		aX = dj
		aY = dk
		aZ = dl
		a0 = dm
		goto f
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = kw
	if kw != 0 {
		aP = db
		aQ = dc
		aR = dd
		aS = de
		aT = df
		aU = dg
		aV = dh
		aW = di
		aX = dj
		aY = dk
		aZ = dl
		a0 = dm
		goto f
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
	aP = db
	aQ = dc
	aR = dd
	aS = de
	aT = df
	aU = dg
	aV = dh
	aW = di
	aX = dj
	aY = dk
	aZ = dl
	a0 = dm
	goto f
L:
	eV = 0
	da = eL
	db = eM
	dc = eN
	dd = eO
	de = eP
	df = eQ
	dg = eV
	dh = eR
	di = eS
	dj = eT
	dk = eU
	dl = eV
	dm = eV
	goto ah
ai:
	eL = km
	eM = kn
	eN = ko
	eO = kp
	eP = kq
	eQ = kr
	eR = ks
	eS = kt
	eT = ku
	eU = 0
	goto L
aj:
	km = ke
	kn = kf
	ko = 0
	kp = kg
	kq = kh
	kr = ki
	ks = kj
	kt = kk
	ku = kl
	goto ai
ak:
	kd = 0
	ke = j7
	kf = kd
	kg = j8
	kh = j9
	ki = ka
	kj = kb
	kk = kc
	kl = kd
	goto aj
b:
	j6 = 0
	j7 = am
	j8 = an
	j9 = j6
	ka = ao
	kb = ap
	kc = j6
	goto ak
d:
	lK = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[17])))
	lL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(lL)+72))
	if f0 == 0 {
		goto bO
	}
	lM = m.T0[f0].(func(*base.Module, int32, int32) int32)(m, h, fZ)
	a = m.M
	K = lM
bP:
	if K != 0 {
		goto bQ
	}
	dL = c
	dM = dY
	dN = d
	dO = 1585
	goto n
bK:
	lx = m.Env.PyObject_GetAttr(m, h, fI)
	a = m.M
	aa = lx
	goto bL
bM:
	fK = 0
	fL = Fn4941(m, c, aa)
	a = m.M
	if !(fK <= fL) {
		am = aa
		an = c
		ao = 1583
		ap = fK
		goto b
	}
	fM = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fM {
		goto al
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fN
	if fN != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
al:
	if fL == 0 {
		d = c
		goto d
	}
	ly = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[30])))
	lz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(lz)+72))
	if fP == 0 {
		goto bR
	}
	lA = m.T0[fP].(func(*base.Module, int32, int32) int32)(m, c, fO)
	a = m.M
	p = lA
bS:
	if p != 0 {
		goto bT
	}
	kJ = 0
	kK = 1584
	goto bN
bR:
	lB = m.Env.PyObject_GetAttr(m, c, fO)
	a = m.M
	p = lB
	goto bS
bT:
	lC = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[31])))
	lD = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(lD)+64))
	if fR == 0 {
		goto bU
	}
	dZ = 1584
	lE = m.G1
	lF = m.Env.Py_EnterRecursiveCall(m, lE+14230)
	a = m.M
	if lF == 0 {
		goto bV
	}
	am = p
	an = c
	ao = dZ
	ap = 0
	goto b
am:
	fV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fV {
		goto an
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fW
	if fW != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
an:
	fX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fX {
		d = cL
		goto d
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fY
	if fY != 0 {
		d = cL
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = cL
	goto d
bU:
	fT = 0
	fU = m.Env.PyObject_Call(m, p, fQ, fT)
	a = m.M
	if fU != 0 {
		cL = fU
		goto am
	}
	am = p
	an = c
	ao = 1584
	ap = fT
	goto b
bV:
	d0 = 0
	fS = m.T0[fR].(func(*base.Module, int32, int32, int32) int32)(m, p, fQ, d0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fS != 0 {
		cL = fS
		goto am
	}
	lG = m.Env.PyErr_Occurred(m)
	a = m.M
	if lG != 0 {
		am = p
		an = c
		ao = dZ
		ap = d0
		goto b
	}
	lH = m.G1
	lI = m.G24
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	m.Env.PyErr_SetString(m, lJ, lH+53532)
	a = m.M
	am = p
	an = c
	ao = dZ
	ap = d0
	goto b
bO:
	lN = m.Env.PyObject_GetAttr(m, h, fZ)
	a = m.M
	K = lN
	goto bP
bQ:
	lO = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[32])))
	lP = *(*int32)(unsafe.Add(a, uint32(K)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(lP)+72))
	if f2 == 0 {
		goto bW
	}
	lQ = m.T0[f2].(func(*base.Module, int32, int32) int32)(m, K, f1)
	a = m.M
	f = lQ
bX:
	if f != 0 {
		goto bY
	}
	T = 0
	dn = K
	do = d
	dp = T
	dq = 1585
	dr = T
	ds = T
	dt = T
	du = T
	dv = T
	dw = T
	dx = T
	goto ag
bW:
	lR = m.Env.PyObject_GetAttr(m, K, f1)
	a = m.M
	f = lR
	goto bX
bY:
	f3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < f3 {
		goto ao
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = f4
	if f4 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ao:
	lS = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[17])))
	lT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f6 = *(*int32)(unsafe.Add(a, uint32(lT)+72))
	if f6 == 0 {
		goto bZ
	}
	lU = m.T0[f6].(func(*base.Module, int32, int32) int32)(m, h, f5)
	a = m.M
	L = lU
b0:
	if L != 0 {
		goto b1
	}
	dK = 1586
	goto o
bZ:
	lV = m.Env.PyObject_GetAttr(m, h, f5)
	a = m.M
	L = lV
	goto b0
b1:
	f7 = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[4])))
	d1 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[19])))
	lX = *(*int32)(unsafe.Add(a, uint32(d1)+12))
	br = m.Env.X_PyDict_GetItem_KnownHash(m, lW, d1, lX)
	a = m.M
	if br == 0 {
		goto b2
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < f8 {
		N = br
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = f8 + 1
	N = br
ap:
	l5 = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[33])))
	l6 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(l6)+72))
	if gc == 0 {
		goto b3
	}
	l7 = m.T0[gc].(func(*base.Module, int32, int32) int32)(m, N, gb)
	a = m.M
	ab = l7
b4:
	gd = 1586
	if ab != 0 {
		goto b5
	}
	cM = 0
	km = L
	kn = cM
	ko = N
	kp = d
	kq = cM
	kr = gd
	ks = f
	kt = cM
	ku = cM
	goto ai
aq:
	am = L
	an = d
	ao = 1586
	ap = f
	goto b
b2:
	f9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f9 == 0 {
		goto b6
	}
	lY = m.G20
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	l4 = m.Env.PyErr_GivenExceptionMatches(m, f9, lZ)
	a = m.M
	if l4 == 0 {
		goto aq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b6:
	ga = Fn4666(m, d1)
	a = m.M
	if ga == 0 {
		goto aq
	}
	N = ga
	goto ap
b3:
	l8 = m.Env.PyObject_GetAttr(m, N, gb)
	a = m.M
	ab = l8
	goto b4
b5:
	ge = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ge {
		goto ar
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gf
	if gf != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ar:
	gg = m.Env.PyObject_IsInstance(m, L, ab)
	a = m.M
	if gg == -1 {
		d2 = 0
		ke = L
		kf = ab
		kg = d
		kh = d2
		ki = gd
		kj = f
		kk = d2
		kl = d2
		goto aj
	}
	gh = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gh {
		goto as
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gi
	if gi != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
as:
	gj = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gj {
		goto at
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gk
	if gk != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
at:
	if gg != 0 {
		goto au
	}
	gl = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[4])))
	d3 = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[34])))
	ma = *(*int32)(unsafe.Add(a, uint32(d3)+12))
	bs = m.Env.X_PyDict_GetItem_KnownHash(m, l9, d3, ma)
	a = m.M
	if bs == 0 {
		goto b7
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gm {
		ac = bs
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = gm + 1
	ac = bs
av:
	gq = m.Env.PyObject_IsInstance(m, f, ac)
	a = m.M
	if gq != -1 {
		goto b8
	}
	j4 = ac
	j5 = 1586
b9:
	Z = 0
	a1 = j4
	a2 = Z
	a3 = d
	a4 = Z
	a5 = j5
	a6 = Z
	a7 = f
	a8 = Z
	a9 = Z
	ba = Z
	bb = Z
	bc = Z
	goto s
aw:
	dK = 1587
	goto o
ca:
	bu = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bu != 0 {
		goto cb
	}
	dK = 1590
	goto o
au:
	bt = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bt != 0 {
		goto cc
	}
	dK = 1589
	goto o
b7:
	gn = m.Env.PyErr_Occurred(m)
	a = m.M
	if gn == 0 {
		goto cd
	}
	mb = m.G20
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	md = m.Env.PyErr_GivenExceptionMatches(m, gn, mc)
	a = m.M
	if md == 0 {
		goto aw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cd:
	gp = Fn4666(m, d3)
	a = m.M
	if gp == 0 {
		goto aw
	}
	ac = gp
	goto av
b8:
	gr = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gr {
		goto ax
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gs
	if gs != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ax:
	if gq == 0 {
		goto ca
	}
	goto au
cc:
	gt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gt {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gt + 1
ce:
	*(*int32)(unsafe.Add(a, uint32(bt)+16)) = c
	gu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gu {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gu + 1
cf:
	*(*int32)(unsafe.Add(a, uint32(bt)+20)) = d
	d4 = m.Env.PyList_New(m, int32(1))
	a = m.M
	if d4 == 0 {
		j4 = bt
		j5 = 1589
		goto b9
	}
	me = *(*int32)(unsafe.Add(a, uint32(d4)+12))
	*(*int32)(unsafe.Add(a, uint32(me))) = bt
	d5 = 0
	cx = c
	cy = d4
	cz = f
	cA = b
	cB = d5
	cC = d
	cD = d5
	cE = d5
	goto E
cb:
	gv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gv {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gv + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(bu)+16)) = c
	gw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gw {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gw + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(bu)+20)) = d
	l = m.Env.PyList_New(m, int32(1))
	a = m.M
	if l == 0 {
		am = bu
		an = d
		ao = 1590
		ap = f
		goto b
	}
	mf = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(mf))) = bu
	gx = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[4])))
	d6 = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[35])))
	mh = *(*int32)(unsafe.Add(a, uint32(d6)+12))
	bv = m.Env.X_PyDict_GetItem_KnownHash(m, mg, d6, mh)
	a = m.M
	if bv == 0 {
		goto ci
	}
	gy = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gy {
		ad = bv
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = gy + 1
	ad = bv
ay:
	gB = m.Env.PyObject_IsInstance(m, f, ad)
	a = m.M
	if gB != -1 {
		goto cj
	}
	c7 = ad
	c8 = 1591
	c9 = 0
M:
	aO = 0
	a1 = c7
	a2 = aO
	a3 = d
	a4 = l
	a5 = c8
	a6 = aO
	a7 = f
	a8 = aO
	a9 = aO
	ba = aO
	bb = aO
	bc = c9
	goto s
az:
	j3 = 0
	cp = c
	cq = f
	cr = b
	cs = j3
	ct = d
	cu = l
	cv = j2
	cw = j3
	goto c
aA:
	j2 = 1591
	goto az
ci:
	gz = m.Env.PyErr_Occurred(m)
	a = m.M
	if gz == 0 {
		goto ck
	}
	mi = m.G20
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	mk = m.Env.PyErr_GivenExceptionMatches(m, gz, mj)
	a = m.M
	if mk == 0 {
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ck:
	gA = Fn4666(m, d6)
	a = m.M
	if gA == 0 {
		goto aA
	}
	ad = gA
	goto ay
cj:
	gC = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gC {
		goto aB
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gD
	if gD != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aB:
	if gB == 0 {
		g = l
		goto aC
	}
	ml = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[36])))
	mm = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gF = *(*int32)(unsafe.Add(a, uint32(mm)+72))
	if gF == 0 {
		goto cl
	}
	mn = m.T0[gF].(func(*base.Module, int32, int32) int32)(m, f, gE)
	a = m.M
	t = mn
cm:
	if t != 0 {
		goto cn
	}
	j2 = 1592
	goto az
aD:
	cx = c
	cy = l
	cz = f
	cA = b
	cB = 0
	cC = d
	cD = l
	cE = 0
	goto E
aE:
	j1 = 0
	aP = jT
	aQ = jU
	aR = d
	aS = jV
	aT = jW
	aU = j1
	aV = f
	aW = jX
	aX = jY
	aY = jZ
	aZ = j0
	a0 = j1
	goto f
g:
	Fn4616(m, bQ)
	a = m.M
	jS = 0
	jT = O
	jU = jS
	jV = l
	jW = bR
	jX = g5
	jY = jS
	jZ = bS
	j0 = bT
	goto aE
N:
	eK = 0
	bQ = eK
	bR = eJ
	bS = eK
	bT = eK
	goto g
aF:
	eJ = 1596
	goto N
aG:
	cp = c
	cq = f
	cr = b
	cs = hW
	ct = d
	cu = g
	cv = 1598
	cw = 0
	goto c
O:
	cp = c
	cq = f
	cr = b
	cs = eH
	ct = d
	cu = g
	cv = eI
	cw = e
	goto c
aH:
	eG = 0
	a1 = jN
	a2 = eG
	a3 = d
	a4 = g
	a5 = jO
	a6 = jP
	a7 = f
	a8 = e
	a9 = jQ
	ba = eG
	bb = eG
	bc = jR
	goto s
P:
	jN = eC
	jO = eD
	jP = 0
	jQ = eE
	jR = eF
	goto aH
h:
	Fn4616(m, bO)
	a = m.M
	Fn4616(m, bP)
	a = m.M
	jM = 1607
	if aJ == 0 {
		aP = o
		aQ = aK
		aR = d
		aS = g
		aT = jM
		aU = Q
		aV = f
		aW = e
		aX = i
		aY = aL
		aZ = aM
		a0 = aN
		goto f
	}
	da = aJ
	db = o
	dc = aK
	dd = d
	de = g
	df = jM
	dg = Q
	dh = f
	di = e
	dj = i
	dk = aL
	dl = aM
	dm = aN
	goto ah
t:
	jL = 0
	aJ = k
	aK = jL
	bO = W
	aL = g
	aM = jL
	aN = c6
	bP = X
	goto h
aI:
	jG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < jG {
		goto aJ
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = jH
	if jH != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aJ:
	ol = Fn4931(m)
	a = m.M
	if ol != 0 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jF
	jI = m.G1
	if ak != 0 {
		goto cp
	}
	jJ = 29282
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jI + jJ
	om = m.G34
	on = *(*int32)(unsafe.Add(a, uint32(om)))
	oo = m.Env.PyErr_Format(m, on, jI+56102, b+32)
	a = m.M
co:
	jK = 0
	aJ = jK
	aK = jK
	bO = W
	aL = g
	aM = ak
	aN = 0
	bP = X
	goto h
aK:
	e2 = c
	e3 = jD
	e4 = f
	e5 = b
	e6 = jE
	e7 = d
	e8 = g
	e9 = e
	goto ab
i:
	jC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < jC {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = jC + 1
cr:
	jD = g
	jE = bN
	goto aK
aL:
	nB = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[26])))
	nC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	iy = *(*int32)(unsafe.Add(a, uint32(nC)+72))
	if iy == 0 {
		goto cs
	}
	nD = m.T0[iy].(func(*base.Module, int32, int32) int32)(m, h, ix)
	a = m.M
	r = nD
ct:
	if r != 0 {
		goto cu
	}
	eH = eq
	eI = 1602
	goto O
aM:
	iv = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < iv {
		goto aN
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = iw
	if iw != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aN:
	if iu != 0 {
		goto aL
	}
	bN = 0
	goto i
aO:
	er = 0
	jT = ip
	jU = er
	jV = iq
	jW = ir
	jX = is
	jY = it
	jZ = er
	j0 = er
	goto aE
aC:
	ne = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[37])))
	nf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hV = *(*int32)(unsafe.Add(a, uint32(nf)+72))
	if hV == 0 {
		goto cv
	}
	ng = m.T0[hV].(func(*base.Module, int32, int32) int32)(m, h, hU)
	a = m.M
	j = ng
cw:
	hW = 0
	if j == hW {
		goto aG
	}
	ni = m.G26
	if j == ni {
		goto aP
	}
	nj = m.G14
	if j == nj {
		goto aP
	}
	nk = m.G5
	if j != nk {
		goto cx
	}
aP:
	nl = m.G26
	hZ = base.B2i32(j == nl)
cy:
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	if hZ != 0 {
		goto cz
	}
	if 1073741823 < ah {
		goto aQ
	}
	h0 = ah + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = h0
	if h0 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aQ:
	V = m.Env.PyDict_New(m)
	a = m.M
	if V == 0 {
		goto aG
	}
	bD = *(*int32)(unsafe.Add(a, uint32(V)))
	if bD <= 1073741823 {
		goto cA
	}
	e = V
j:
	h4 = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = nm
	nn = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	eq = 0
	bF = m.Env.PyObject_VectorcallMethod(m, nn, b+112, int32(-2147483646), eq)
	a = m.M
	h5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h5 {
		goto aR
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = h6
	if h6 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aR:
	h7 = 1599
	if bF == 0 {
		eH = eq
		eI = h7
		goto O
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < h8 {
		goto aS
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = h9
	if h9 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
aS:
	no = m.G14
	if bF == no {
		goto aL
	}
	ia = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ia {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ia + 1
cB:
	np = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[39])))
	nq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ic = *(*int32)(unsafe.Add(a, uint32(nq)+72))
	if ic == 0 {
		goto cC
	}
	nr = m.T0[ic].(func(*base.Module, int32, int32) int32)(m, e, ib)
	a = m.M
	ai = nr
cD:
	if ai != 0 {
		goto cE
	}
	cX = 0
	dy = c
	dz = b
	dA = d
	dB = g
	dC = 1600
	dD = cX
	dE = f
	dF = e
	dG = cX
	dH = e
	dI = cX
	dJ = cX
	goto af
cl:
	mo = m.Env.PyObject_GetAttr(m, f, gE)
	a = m.M
	t = mo
	goto cm
cn:
	gG = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[40])))
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[41])))
	if gH < 1 {
		goto aT
	}
	mp = *(*int32)(unsafe.Add(a, uint32(cN)+16))
	if mp != 16 {
		goto aT
	}
	gI = m.G1
	gJ = gH + -1
	*(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[41]))) = gJ
	bw = *(*int32)(unsafe.Add(a, uint32(gI+950452+gJ<<2)+uint32(_consts[42])))
	k3 = 0
	*(*int64)(unsafe.Add(a, uint32(bw)+8)) = k3
	*(*int64)(unsafe.Add(a, uint32(bw))) = k3
	mq = m.Env.PyObject_Init(m, bw, cN)
	a = m.M
	m.Env.PyObject_GC_Track(m, bw)
	a = m.M
	ae = bw
cF:
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = t
	gO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gO {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = gO + 1
cG:
	ms = m.G2
	bx = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[10])))
	mu = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[43])))
	mv = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[12])))
	mw = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[44])))
	mx = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[14])))
	w = Fn4943(m, mt, ms+2574, mu, ae, mv, mw, mx)
	a = m.M
	if w == 0 {
		by = ae
		goto Q
	}
	gP = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gP {
		goto aU
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gQ
	if gQ != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aU:
	gR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gR {
		goto aV
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gS
	if gS != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aV:
	my = int32(*(*uint8)(unsafe.Add(a, uint32(w)+60)))
	mz = 1
	*(*uint8)(unsafe.Add(a, uint32(w)+60)) = uint8(mz)
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d7
	if my == d7 {
		goto cH
	}
	Fn4676(m, w)
	a = m.M
	gW = d7
cI:
	j7 = w
	j8 = d
	j9 = l
	ka = 1592
	kb = f
	kc = gW
	goto ak
cJ:
	gX = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gX {
		goto aW
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gY
	if gY != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aW:
	mC = m.G26
	if x == mC {
		goto aX
	}
	mD = m.G14
	if x == mD {
		goto aX
	}
	mE = m.G5
	if x != mE {
		goto cK
	}
aX:
	mF = m.G26
	g1 = base.B2i32(x == mF)
cL:
	g2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < g2 {
		goto aY
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = g3
	if g3 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aY:
	if g1 == 0 {
		goto cM
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < g4 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = g4 + 1
	goto aD
cH:
	d9 = 0
	mA = m.G5
	mB = Fn4679(m, w, mA, b+112, d9)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(w)+60)) = uint8(d9)
	x = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if x != 0 {
		goto cJ
	}
	gW = d9
	goto cI
Q:
	cO = 1592
	gT = m.G1
	Fn4659(m, gT+34941, cO, gT+1823)
	a = m.M
	d8 = 0
	gU = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gU {
		c7 = t
		c8 = cO
		c9 = d8
		goto M
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = gV
	if gV != 0 {
		c7 = t
		c8 = cO
		c9 = d8
		goto M
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	c7 = t
	c8 = cO
	c9 = d8
	goto M
aT:
	mr = *(*int32)(unsafe.Add(a, uint32(cN)+152))
	gK = m.T0[mr].(func(*base.Module, int32, int32) int32)(m, cN, 0)
	a = m.M
	if gK != 0 {
		ae = gK
		goto cF
	}
	gL = m.G5
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < gM {
		by = gL
		goto Q
	}
	gN = m.G5
	*(*int32)(unsafe.Add(a, uint32(gN))) = gM + 1
	by = gN
	goto Q
cK:
	gZ = 0
	g0 = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if gZ <= g0 {
		g1 = g0
		goto cL
	}
	ip = x
	iq = l
	ir = 1592
	is = gZ
	it = 0
	goto aO
cM:
	g5 = 0
	O = m.Env.PyList_New(m, g5)
	a = m.M
	if O == 0 {
		eJ = 1595
		goto N
	}
	g6 = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[4])))
	ea = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[45])))
	mH = *(*int32)(unsafe.Add(a, uint32(ea)+12))
	bz = m.Env.X_PyDict_GetItem_KnownHash(m, mG, ea, mH)
	a = m.M
	if bz == 0 {
		goto cN
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < g7 {
		u = bz
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = g7 + 1
	u = bz
aZ:
	mL = m.G11
	ha = *(*int32)(unsafe.Add(a, uint32(mL)+4))
	hb = *(*int32)(unsafe.Add(a, uint32(ha)+52))
	hc = *(*int32)(unsafe.Add(a, uint32(ha)+56))
	if hc == 0 {
		goto a0
	}
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+4))
	if hd == 0 {
		goto a0
	}
	mM = m.G33
	mN = m.G11
	mO = m.T0[hd].(func(*base.Module, int32, int32) int32)(m, mN, mM)
	a = m.M
	U = mO
a1:
	bA = 1596
	if U != 0 {
		goto cO
	}
	he = 0
	bQ = he
	bR = bA
	bS = u
	bT = he
	goto g
cN:
	g8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g8 == 0 {
		goto cP
	}
	mI = m.G20
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	mK = m.Env.PyErr_GivenExceptionMatches(m, g8, mJ)
	a = m.M
	if mK == 0 {
		goto aF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cP:
	g9 = Fn4666(m, ea)
	a = m.M
	if g9 == 0 {
		goto aF
	}
	u = g9
	goto aZ
a0:
	if hb == 0 {
		goto cQ
	}
	mP = *(*int32)(unsafe.Add(a, uint32(hb)+12))
	if mP != 0 {
		mQ = m.G33
		mR = m.G11
		mS = Fn4973(m, mR, mQ)
		a = m.M
		U = mS
		goto a1
	}
cQ:
	mT = m.G33
	mU = m.G11
	mV = Fn4974(m, mU, mT)
	a = m.M
	U = mV
	goto a1
cO:
	mW = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[36])))
	mX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hg = *(*int32)(unsafe.Add(a, uint32(mX)+72))
	if hg == 0 {
		goto cR
	}
	mY = m.T0[hg].(func(*base.Module, int32, int32) int32)(m, f, hf)
	a = m.M
	aH = mY
cS:
	if aH != 0 {
		goto cT
	}
	bQ = 0
	bR = bA
	bS = u
	bT = U
	goto g
cR:
	mZ = m.Env.PyObject_GetAttr(m, f, hf)
	a = m.M
	aH = mZ
	goto cS
cT:
	m0 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	m1 = m.G32
	if m0 == m1 {
		goto cU
	}
	hl = b + 116
	bB = u
	hm = -2147483646
	aI = 0
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aI
	hn = 0
	q = Fn4655(m, bB, hl, hm, hn)
	a = m.M
	if aI == hn {
		goto R
	}
	ho = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ho {
		goto R
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = hp
	if hp != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
R:
	hq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hq {
		goto a2
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hr
	if hr != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
a2:
	hs = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < hs {
		goto a3
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ht
	if ht != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
a3:
	hu = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hu {
		goto a4
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = hv
	if hv != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
a4:
	if q == 0 {
		eJ = bA
		goto N
	}
	hw = *(*int32)(unsafe.Add(a, uint32(q)+4))
	m2 = m.G11
	if hw == m2 {
		goto cW
	}
	m3 = m.G13
	if hw != m3 {
		goto cX
	}
cW:
	hx = *(*int32)(unsafe.Add(a, uint32(q)))
	if hx <= 1073741823 {
		goto cY
	}
	bC = 0
	n = q
	cT = 0
S:
	af = 0
	ag = cT
cZ:
	if bC != 0 {
		goto c0
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	m7 = m.G11
	hD = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if m6 != m7 {
		goto c1
	}
	if hD <= ag {
		goto u
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(m8+ag<<2)))
	hE = *(*int32)(unsafe.Add(a, uint32(ee)))
	if hE < 1073741824 {
		eg = ee
		hG = hE
		goto a5
	}
	eh = ee
a6:
	y = eh
	hN = ag + 1
c2:
	if af == 0 {
		goto T
	}
	hO = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hO {
		goto T
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hP
	if hP != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
T:
	P = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if P != 0 {
		goto c3
	}
	bQ = y
	bR = bA
	bS = n
	bT = 0
	goto g
cU:
	eb = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ec = *(*int32)(unsafe.Add(a, uint32(u)+12))
	hh = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < hh {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(ec))) = hh + 1
c4:
	hi = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < hi {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(eb))) = hi + 1
c5:
	hj = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hj {
		goto a7
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hk
	if hk != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
a7:
	hl = b + 112
	bB = eb
	hm = 3
	aI = ec
	goto cV
U:
	Fn4616(m, el)
	a = m.M
	eo = 0
	eL = ek
	eM = O
	eN = eo
	eO = d
	eP = l
	eQ = em
	eR = f
	eS = eo
	eT = eo
	eU = en
	goto L
a8:
	if 1073741823 < ed {
		bC = cQ
		n = cR
		cT = cS
		goto S
	}
	hC = ed + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hC
	if hC != 0 {
		bC = cQ
		n = cR
		cT = cS
		goto S
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	bC = cQ
	n = cR
	cT = cS
	goto S
cX:
	hA = 0
	cP = m.Env.PyObject_GetIter(m, q)
	a = m.M
	if cP != 0 {
		goto c6
	}
	ek = q
	el = hA
	em = 1596
	en = 0
	goto U
cY:
	hy = hx + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = hy
	hz = 0
	ed = hy
	cQ = hz
	cR = q
	cS = hz
	goto a8
c6:
	m4 = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	hB = *(*int32)(unsafe.Add(a, uint32(m4)+112))
	if hB == 0 {
		ek = q
		el = hA
		em = 1596
		en = cP
		goto U
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(q)))
	ed = m5
	cQ = hB
	cR = cP
	cS = -1
	goto a8
c7:
	ek = P
	el = y
	em = 1595
	en = n
	goto U
u:
	hJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hJ {
		goto a9
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = hK
	if hK != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
a9:
	Fn4616(m, af)
	a = m.M
	hL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hL {
		goto ba
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hM
	if hM != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ba:
	g = O
	goto aC
c0:
	hH = m.T0[bC].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if hH != 0 {
		y = hH
		hN = ag
		goto c2
	}
	hI = m.Env.PyErr_Occurred(m)
	a = m.M
	if hI == 0 {
		goto u
	}
	m9 = m.G15
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	nb = Fn4694(m, hI, na)
	a = m.M
	if nb != 0 {
		goto c8
	}
	bQ = af
	bR = bA
	bS = n
	bT = 0
	goto g
a5:
	*(*int32)(unsafe.Add(a, uint32(eg))) = hG + 1
	eh = eg
	goto a6
c1:
	if hD <= ag {
		goto u
	}
	ef = *(*int32)(unsafe.Add(a, uint32(n+16+ag<<2)))
	hF = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < hF {
		eh = ef
		goto a6
	}
	eg = ef
	hG = hF
	goto a5
c8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
c3:
	hQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hQ {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = hQ + 1
c9:
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = y
	hR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hR {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = hR + 1
da:
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = y
	nc = *(*int32)(unsafe.Add(a, uint32(O)+16))
	ei = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if nc <= ei {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = ei + 1
	nd = *(*int32)(unsafe.Add(a, uint32(O)+12))
	*(*int32)(unsafe.Add(a, uint32(nd+ei<<2))) = P
	cU = 0
V:
	if cU == 0 {
		af = y
		ag = hN
		goto cZ
	}
	goto c7
db:
	ej = m.Env.PyList_Append(m, O, P)
	a = m.M
	hS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hS {
		cU = ej
		goto V
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hT
	if hT != 0 {
		cU = ej
		goto V
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	cU = ej
	goto V
cv:
	nh = m.Env.PyObject_GetAttr(m, h, hU)
	a = m.M
	j = nh
	goto cw
cx:
	hX = 0
	hY = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if hX <= hY {
		hZ = hY
		goto cy
	}
	cV = 0
	bd = c
	be = b
	bf = d
	bg = g
	bh = 1598
	bi = cV
	bj = f
	bk = hX
	bl = cV
	bm = j
	bn = cV
	bo = cV
	goto e
W:
	*(*int32)(unsafe.Add(a, uint32(cW))) = ep
	e = cW
	goto j
bb:
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	h3 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if h3 <= 1073741823 {
		goto dc
	}
	e = bE
	goto j
cA:
	h2 = bD + 1
	*(*int32)(unsafe.Add(a, uint32(V))) = h2
	if bD != 1073741823 {
		goto dd
	}
	e = V
	goto j
cz:
	if !(ah <= 1073741823) {
		e = j
		goto j
	}
	h1 = ah + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = h1
	if ah == 1073741823 {
		e = j
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ah
	if ah == 0 {
		bE = j
		goto bb
	}
	ep = h1
	cW = j
	goto W
dd:
	*(*int32)(unsafe.Add(a, uint32(V))) = bD
	if bD != 0 {
		ep = h2
		cW = V
		goto W
	}
	bE = V
	goto bb
dc:
	ep = h3 + 1
	cW = bE
	goto W
cC:
	ns = m.Env.PyObject_GetAttr(m, e, ib)
	a = m.M
	ai = ns
	goto cD
cE:
	id = 0
	nt = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[46])))
	bG = Fn4697(m, ai, nu, id)
	a = m.M
	if bG == 0 {
		ie = 0
		eL = ai
		eM = ie
		eN = ie
		eO = d
		eP = g
		eQ = 1600
		eR = f
		eS = e
		eT = id
		eU = e
		goto L
	}
	ig = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ig {
		goto bc
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ih
	if ih != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bG
	ii = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = nv
	nw = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	z = m.Env.PyObject_VectorcallMethod(m, nw, b+112, int32(-2147483645), int32(0))
	a = m.M
	ij = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ij {
		goto bd
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ik
	if ik != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bd:
	il = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < il {
		goto be
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = im
	if im != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
be:
	if z == 0 {
		eH = 0
		eI = h7
		goto O
	}
	nx = m.G26
	if z == nx {
		goto bf
	}
	ny = m.G14
	if z == ny {
		goto bf
	}
	nz = m.G5
	if z != nz {
		goto de
	}
bf:
	nA = m.G26
	iu = base.B2i32(z == nA)
	goto aM
de:
	in = 0
	io = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if in <= io {
		iu = io
		goto aM
	}
	ip = z
	iq = g
	ir = 1599
	is = e
	it = in
	goto aO
cs:
	nE = m.Env.PyObject_GetAttr(m, h, ix)
	a = m.M
	r = nE
	goto ct
cu:
	if fE == 0 {
		goto df
	}
	nF = m.G26
	iA = base.B2i32(I == nF)
dg:
	if iA == 0 {
		i = r
		goto bg
	}
	nG = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[30])))
	nH = *(*int32)(unsafe.Add(a, uint32(r)+4))
	iC = *(*int32)(unsafe.Add(a, uint32(nH)+72))
	if iC == 0 {
		goto dh
	}
	nI = m.T0[iC].(func(*base.Module, int32, int32) int32)(m, r, iB)
	a = m.M
	aj = nI
di:
	if aj != 0 {
		goto dj
	}
	A = c
	B = b
	C = d
	D = g
	E = 1604
	F = f
	G = e
	H = r
	goto a
df:
	iz = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	if 0 <= iz {
		iA = iz
		goto dg
	}
	A = c
	B = b
	C = d
	D = g
	E = 1603
	F = f
	G = e
	H = r
	goto a
bg:
	iJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < iJ {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = iJ + 1
dk:
	iK = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = nM
	nN = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	bH = m.Env.PyObject_VectorcallMethod(m, nN, b+112, int32(-2147483646), int32(0))
	a = m.M
	iL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < iL {
		goto bh
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = iM
	if iM != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bh:
	if bH != 0 {
		goto dl
	}
	A = c
	B = b
	C = d
	D = g
	E = 1605
	F = f
	G = e
	H = i
	goto a
dh:
	nJ = m.Env.PyObject_GetAttr(m, r, iB)
	a = m.M
	aj = nJ
	goto di
dj:
	iD = 0
	nK = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[31])))
	iE = Fn4697(m, aj, nL, iD)
	a = m.M
	if iE == 0 {
		eC = aj
		eD = 1604
		eE = r
		eF = iD
		goto P
	}
	iF = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < iF {
		goto bi
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = iG
	if iG != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bi:
	iH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < iH {
		goto bj
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = iI
	if iI != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bj:
	i = iE
	goto bg
dl:
	iN = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < iN {
		goto bk
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = iO
	if iO != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
bk:
	nO = m.G14
	nP = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[26])))
	nQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(nQ)+72))
	if bH != nO {
		goto dm
	}
	if cZ == 0 {
		goto dn
	}
	nR = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, h, cY)
	a = m.M
	c0 = nR
do:
	if c0 != 0 {
		goto dp
	}
	A = c
	B = b
	C = d
	D = g
	E = 1606
	F = f
	G = e
	H = i
	goto a
dm:
	if cZ == 0 {
		goto dq
	}
	nU = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, h, cY)
	a = m.M
	Q = nU
dr:
	if Q != 0 {
		goto ds
	}
	A = c
	B = b
	C = d
	D = g
	E = 1607
	F = f
	G = e
	H = i
	goto a
dn:
	nS = m.Env.PyObject_GetAttr(m, h, cY)
	a = m.M
	c0 = nS
	goto do
dp:
	bI = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bI == 0 {
		cf = c
		cg = b
		ch = d
		ci = g
		cj = 1606
		ck = c0
		cl = f
		cm = e
		cn = i
		co = 0
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(bI)+16)) = c0
	iP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < iP {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = iP + 1
dt:
	*(*int32)(unsafe.Add(a, uint32(bI)+20)) = i
	es = m.Env.PyList_New(m, int32(1))
	a = m.M
	if es == 0 {
		eC = bI
		eD = 1606
		eE = i
		eF = 0
		goto P
	}
	nT = *(*int32)(unsafe.Add(a, uint32(es)+12))
	*(*int32)(unsafe.Add(a, uint32(nT))) = bI
	jD = es
	jE = i
	goto aK
dq:
	nV = m.Env.PyObject_GetAttr(m, h, cY)
	a = m.M
	Q = nV
	goto dr
ds:
	R = 0
	o = m.Env.PyList_New(m, R)
	a = m.M
	if o == R {
		aJ = R
		aK = R
		bO = R
		aL = R
		aM = R
		aN = R
		bP = R
		goto h
	}
	et = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < et {
		iR = et
		goto du
	}
	iQ = et + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = iQ
	iR = iQ
du:
	nW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 1 <= nW {
		goto dv
	}
	iS = 0
	eB = iR
	jo = iS
	jp = iS
dw:
	if 1073741823 < eB {
		goto bl
	}
	jq = eB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = jq
	if jq != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bl:
	Fn4616(m, jp)
	a = m.M
	Fn4616(m, jo)
	a = m.M
	jr = 0
	js = m.Env.PySequence_Contains(m, o, Q)
	a = m.M
	if jr <= js {
		goto dx
	}
	jN = o
	jO = 1607
	jP = Q
	jQ = i
	jR = jr
	goto aH
dv:
	c1 = 0
	eu = c1
	W = c1
	iT = c1
	X = c1
dy:
	nX = *(*int32)(unsafe.Add(a, uint32(g)+12))
	k = *(*int32)(unsafe.Add(a, uint32(nX+eu)))
	iU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < iU {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = iU + 1
dz:
	iV = *(*int32)(unsafe.Add(a, uint32(k)+4))
	nY = m.G13
	if iV == nY {
		goto dA
	}
	nZ = m.G11
	if iV != nZ {
		goto dB
	}
	iW = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if iW != 2 {
		bJ = iW
		goto bm
	}
	iX = *(*int32)(unsafe.Add(a, uint32(k)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(iX)))
	iY = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < iY {
		iZ = iX
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = iY + 1
	n0 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	iZ = n0
dC:
	ev = *(*int32)(unsafe.Add(a, uint32(iZ)+4))
	i0 = *(*int32)(unsafe.Add(a, uint32(ev)))
	if i0 <= 1073741823 {
		i6 = c2
		i7 = i0
		ey = ev
		goto bn
	}
	bK = c2
	bL = ev
bo:
	i8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < i8 {
		v = bK
		al = bL
		goto v
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = i9
	if i9 == 0 {
		jf = k
		jg = bK
		jh = bL
		goto bp
	}
	v = bK
	al = bL
v:
	if X == 0 {
		goto X
	}
	ji = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ji {
		goto X
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = jj
	if jj != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
X:
	if W == 0 {
		goto Y
	}
	jk = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < jk {
		goto Y
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = jl
	if jl != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
Y:
	ob = *(*int32)(unsafe.Add(a, uint32(o)+16))
	eA = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if ob <= eA {
		goto dD
	}
	jm = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jm {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = jm + 1
dE:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = eA + 1
	oc = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(oc+eA<<2))) = v
dF:
	jn = iT + 1
	oe = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if jn < oe {
		eu = eu + 4
		W = al
		iT = jn
		X = v
		goto dy
	}
	of = *(*int32)(unsafe.Add(a, uint32(g)))
	eB = of
	jo = v
	jp = al
	goto dw
bp:
	m.Env.X_Py_Dealloc(m, jf)
	a = m.M
	v = jg
	al = jh
	goto v
dB:
	s = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if s != 0 {
		goto dG
	}
	c6 = 0
	goto t
bn:
	*(*int32)(unsafe.Add(a, uint32(ey))) = i7 + 1
	bK = i6
	bL = ey
	goto bo
dH:
	c3 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	i4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < i4 {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = i4 + 1
dI:
	ex = *(*int32)(unsafe.Add(a, uint32(k)+20))
	i5 = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741824 <= i5 {
		bK = c3
		bL = ex
		goto bo
	}
	i6 = c3
	i7 = i5
	ey = ex
	goto bn
bm:
	if bJ < 3 {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	n1 = m.G1
	n2 = m.G34
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	n4 = m.Env.PyErr_Format(m, n3, n1+107363, b)
	a = m.M
	c6 = 0
	goto t
dA:
	i1 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if i1 == 2 {
		goto dH
	}
	bJ = i1
	goto bm
dJ:
	ew = 0
	if bJ < ew {
		c6 = ew
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bJ
	i2 = m.G1
	if bJ == 1 {
		goto dK
	}
	i3 = 29282
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i2 + i3
	n5 = m.G34
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	n7 = m.Env.PyErr_Format(m, n6, i2+56102, b+16)
	a = m.M
	c6 = ew
	goto t
dK:
	i3 = 107899
	goto dL
dG:
	ja = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ja {
		goto bq
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = jb
	if jb != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bq:
	n8 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(n8)+112))
	ak = m.T0[ez].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if ak == 0 {
		jF = 0
		goto aI
	}
	bM = m.T0[ez].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if bM == 0 {
		jF = 1
		goto aI
	}
	jc = 0
	n9 = m.T0[ez].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	oa = Fn4934(m, n9, 2)
	a = m.M
	if !(jc <= oa) {
		aJ = jc
		aK = bM
		bO = W
		aL = g
		aM = ak
		aN = s
		bP = X
		goto h
	}
	jd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < jd {
		v = ak
		al = bM
		goto v
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = je
	if je != 0 {
		v = ak
		al = bM
		goto v
	}
	jf = s
	jg = ak
	jh = bM
	goto bp
dD:
	od = m.Env.PyList_Append(m, o, v)
	a = m.M
	if od == 0 {
		goto dF
	}
	c4 = 0
	aJ = c4
	aK = c4
	bO = al
	aL = g
	aM = c4
	aN = c4
	bP = v
	goto h
dx:
	jt = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < jt {
		goto br
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ju
	if ju != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
br:
	jv = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jv {
		goto bs
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = jw
	if jw != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bs:
	if js != 0 {
		bN = i
		goto i
	}
	og = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[26])))
	oh = *(*int32)(unsafe.Add(a, uint32(h)+4))
	jy = *(*int32)(unsafe.Add(a, uint32(oh)+72))
	if jy == 0 {
		goto dM
	}
	oi = m.T0[jy].(func(*base.Module, int32, int32) int32)(m, h, jx)
	a = m.M
	c5 = oi
dN:
	if c5 != 0 {
		goto dO
	}
	A = c
	B = b
	C = d
	D = g
	E = 1608
	F = f
	G = e
	H = i
	goto a
dM:
	oj = m.Env.PyObject_GetAttr(m, h, jx)
	a = m.M
	c5 = oj
	goto dN
dO:
	Y = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if Y == 0 {
		eC = c5
		eD = 1608
		eE = i
		eF = 0
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = c5
	jz = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < jz {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = jz + 1
dP:
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = i
	ok = Fn4952(m, g, Y)
	a = m.M
	if ok == -1 {
		cf = c
		cg = b
		ch = d
		ci = g
		cj = 1608
		ck = Y
		cl = f
		cm = e
		cn = i
		co = 0
		goto J
	}
	jA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < jA {
		bN = i
		goto i
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = jB
	if jB != 0 {
		bN = i
		goto i
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	bN = i
	goto i
cp:
	jJ = 107899
	goto cq
}
func Fn7611(m *base.Module, l0 int32) int32 {
	a := m.M
	var h0, e, h1, cP, h2, h3, h4, cQ, cR, bu, bU, cS, cT, cU, cV, cW int32
	var cX, bV, h5, h6, h7, h8, bW, cY, bX, cZ, h9, c0, bY, ia, c1, ib int32
	var c2, c3, c4, c5, c6, c7, c8, bZ, v, aZ, c9, da, b0, ic, id, aD int32
	var bv, ap, ie, ig, db, dc, ih, dd, de, b1, a0, ii, ij, b2, bw, b3 int32
	var b4, bx, by, b5, bz, b6, b7, ik, il, df, dg, bA, im, bB, dh, di int32
	var in, dj, dk, io, aq, dl, ip, dm, iq, dn, ir, do, is, dp, it, dq int32
	var iu, dr, ds, dt, b8, du, b9, iv, iw, ix, dv, iy, dw, ca, iz, dx int32
	var iA, dy, a1, dz, dA, dB, dC, iB, iC, dD, iD, iE, iF, iG, cb, iH int32
	var iI, iJ, iK, cc, iL, iM, dE, iN, iO, V, cd, iP, iQ, iR, dF, iS int32
	var T, dG, dH, bC, dI, aE, dJ, iT, iU, iV, dK, dL, aF, dM, iW, iX int32
	var iY, dN, dO, dP, dQ, dR, iZ, ce, i0, ar, dS, i1, dT, aG, dU, i2 int32
	var i3, i4, dV, dW, dX, dY, a2, i5, i6, i7, i8, dZ, i9, r, bD, d0 int32
	var d1, d2, aa, d3, aH, d4, ja, jb, jc, d5, d6, aI, d7, jd, je, jf int32
	var d8, d9, aJ, ea, jg, jh, ji, eb, ec, aK, ed, jj, jk, jl, ee, ef int32
	var eg, eh, ei, jm, bE, jn, as, ej, jo, ek, aL, el, jp, jq, jr, em int32
	var en, eo, ep, j, bF, eq, js, jt, ju, o, ab, er, es, jv, jw, jx int32
	var et, jy, jz, jA, eu, ev, ew, ac, ex, ey, jB, jC, jD, ez, jE, jF int32
	var jG, eA, eB, eC, ad, eD, eE, jH, jI, jJ, eF, jK, jL, jM, eG, eH int32
	var cf, U, eI, eJ, jN, jO, jP, eK, eL, jQ, jR, jS, eM, jT, jU, jV int32
	var eN, eO, eP, jW, jX, jY, eQ, eR, bG, eS, jZ, j0, j1, eT, eU, j2 int32
	var j3, aM, eV, p, eW, eX, eY, s, cg, eZ, e0, K, bH, ch, e1, j4 int32
	var j5, w, e2, j6, j7, e3, e4, j8, j9, e5, e6, e7, ka, kb, e8, ci int32
	var kc, kd, at, ke, e9, fa, kf, kg, kh, fb, fc, fd, fe, ff, fg, fh int32
	var fi, bI, x, fj, bJ, fk, ki, kj, kk, fl, fm, kl, km, kn, cj, fn int32
	var ko, kp, kq, a3, kr, ks, kt, ku, ae, kv, a4, fo, fp, kw, kx, ky int32
	var fq, fr, L, fs, ck, ft, kz, kA, kB, cl, fu, kC, kD, kE, a5, kF int32
	var kG, kH, kI, af, kJ, a6, fv, fw, kK, kL, kM, fx, fy, N, fz, cm int32
	var fA, kN, kO, kP, cn, fB, kQ, kR, kS, a7, kT, kU, kV, kW, ag, kX int32
	var a8, bK, fC, kY, kZ, k0, fD, fE, k1, k2, aN, fF, q, fG, fH, fI int32
	var f, co, fJ, fK, g, fL, cp, fM, k3, k4, b, fN, k5, k6, fO, fP int32
	var h, fQ, fR, k7, k8, k9, fS, fT, la, lb, lc, fU, fV, ld, le, lf int32
	var fW, fX, lg, lh, li, fY, fZ, lj, lk, ll, f0, f1, lm, ln, lo, lp int32
	var lq, lr, f2, ls, lt, f3, f4, f5, f6, lu, lv, lw, f7, lx, ly, lz int32
	var lA, f8, f9, lB, lC, lD, ga, lE, lF, lG, lH, gb, gc, lI, lJ, lK int32
	var gd, lL, lM, lN, lO, ge, gf, lP, lQ, lR, gg, lS, lT, lU, lV, gh int32
	var gi, lW, lX, lY, gj, lZ, l1, l2, l3, gk, gl, l4, l5, l6, gm, l7 int32
	var l8, l9, ma, gn, cq, ah, mb, mc, aO, cr, gp, md, au, gq, ai, gr int32
	var gs, gt, gu, W, cs, gv, me, mf, mg, a9, mh, mi, mj, mk, av, ml int32
	var ba, aw, gw, gx, gy, gz, gA, mm, mn, mo, gB, mp, mq, gC, gD, gE int32
	var gF, mr, ms, ax, mt, gG, gH, mu, mv, mw, gI, gJ, gK, gL, gM, gN int32
	var gO, gP, bL, O, gQ, ct, gR, mx, my, mz, cu, gS, mA, mB, mC, bb int32
	var mD, mE, mF, mG, aj, mH, bc, gT, gU, mI, mJ, mK, gV, gW, i, gX int32
	var ay, mL, mM, mN, mO, gY, mP, mQ, mR, mS, gZ, mT, mU, mV, mW, g0 int32
	var mX, mY, mZ, m0, cv, m1, m2, m3, m4, t, g1, g2, m5, m6, m7, g3 int32
	var g4, m8, m9, na, g5, g6, nb, nc, nd, g7, g8, ne, nf, ng, g9, ha int32
	var nh, ni, nj, cw, hb, nk, nl, nm, bd, nn, no, np, nq, X, nr, hc int32
	var hd, he, hf, hg, hh, hi, hj, ns, nt, nu, hk, hl, cx, nv, nw, nx int32
	var ny, cy, nz, nA, nB, nC, aP, hm, hn, nD, nE, nF, ho, hp, az, hq int32
	var Y, Z, ak, al, am, hr, cz, cA, cB, cC, cD, hs, cE, cF, cG, cH int32
	var cI, be, bf, aQ, aR, aS, aT, aU, ht, P, Q, R, S, hu, y, z int32
	var A, B, C, D, an, ao, k, l, n, hv, hw, hx, hy, hz, hA, hB int32
	var E, F, G, H, u, I, J, hC, hD, bM, bN, bO, bP, bQ, bR, hE int32
	var hF, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, hG, hH, bq, br, bs int32
	var bt, aV, aW, aX, aY, hI, hJ, aA, aB, aC, hK, hL, bS, hM, hN, hO int32
	var cJ, cK, hP, hQ, nG, nH, nI, cL, cM, hR, hS, hT, hU, c, d, nJ int32
	var hV, nK, nL, cN, hW, bT, nM, hX, hY, nN, nO, nP, nQ, nR, nS, hZ int32
	var cO int32
	var nT int64
	_, _, _, _, _, _, _, _, _ = h9, ke, kv, kJ, kX, ml, mt, mH, nr
	h0 = m.G0
	e = h0 - 256
	m.G0 = e
	h1 = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[48])))
	if cP == 0 {
		goto aG
	}
	if cP != l0 {
		goto aH
	}
	cO = 0
A:
	m.G0 = e + 256
	return cO
aG:
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cQ {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cQ + 1
aI:
	cR = m.G1
	*(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[48]))) = l0
	bu = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[49]))) = bu
	bU = 0
	if bu != 0 {
		goto aJ
	}
	c = bU
	d = 1
a:
	nJ = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[48])))
	if hV == 0 {
		goto aK
	}
	nK = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[49])))
	if c^1|base.B2i32(nL == 0) != 0 {
		bT = hV
		goto aL
	}
	cN = m.G1
	Fn7625(m, cN+64456, d, cN+2777)
	a = m.M
	hW = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[48])))
	if hW == 0 {
		goto h
	}
	bT = hW
aL:
	nM = m.G1
	*(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[48]))) = 0
	hX = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < hX {
		goto h
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = hY
	if hY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
h:
	nR = m.G1
	nS = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[48])))
	if nS != 0 {
		goto aM
	}
	hZ = -1
aN:
	cO = hZ
	goto A
aH:
	h2 = m.G1
	h3 = m.G6
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	m.Env.PyErr_SetString(m, h4, h2+105684)
	a = m.M
	cO = -1
	goto A
aJ:
	cS = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cS {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cS + 1
aO:
	cT = m.G1
	cU = m.Env.PyImport_AddModuleRef(m, cT+21141)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[50]))) = cU
	if cU == 0 {
		c = bU
		d = 1
		goto a
	}
	cV = m.G1
	cW = m.Env.PyImport_AddModuleRef(m, cV+69297)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[51]))) = cW
	if cW == 0 {
		c = bU
		d = 1
		goto a
	}
	cX = 0
	bV = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[48])))
	h6 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[50])))
	h7 = m.Env.PyObject_SetAttrString(m, h5, bV+89047, h6)
	a = m.M
	if !(cX <= h7) {
		c = cX
		d = 1
		goto a
	}
	h8 = m.G7
	bW = *(*int32)(unsafe.Add(a, uint32(h8)))
	if bW&-65536 == 51314688 {
		goto aP
	}
	cY = 16
	*(*int32)(unsafe.Add(a, uint32(e+32))) = int32(uint32(bW) >> 24)
	*(*int32)(unsafe.Add(a, uint32(e+36))) = int32(uint32(bW)>>(uint(cY)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 64424509443
	bX = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bX + 64461
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = bX + 58501
	cZ = e + 48
	h9 = m.Env.PyOS_snprintf(m, cZ, int32(200), bX+80033, e+cY)
	a = m.M
	c0 = 1
	bY = 0
	ia = m.Env.PyErr_WarnEx(m, bY, cZ, c0)
	a = m.M
	if ia < bY {
		c = bY
		d = c0
		goto a
	}
aP:
	c1 = 0
	ib = m.G1
	c2 = m.Env.PyTuple_New(m, c1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[52]))) = c2
	if c2 == 0 {
		c = c1
		d = 1
		goto a
	}
	c3 = 0
	c4 = m.G1
	c5 = m.Env.PyBytes_FromStringAndSize(m, c4+107899, c3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[53]))) = c5
	if c5 == 0 {
		c = c3
		d = 1
		goto a
	}
	c6 = 0
	c7 = m.G1
	c8 = m.Env.PyUnicode_FromStringAndSize(m, c7+107899, c6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[54]))) = c8
	if c8 == 0 {
		c = c6
		d = 1
		goto a
	}
	bZ = 0
	v = m.Env.PyBytes_FromStringAndSize(m, bZ, int32(5012))
	a = m.M
	if v == bZ {
		c = bZ
		d = 1
		goto a
	}
	aZ = v + 16
	c9 = 0
	da = c9
	b0 = c9
aQ:
	ic = m.G1
	id = int32(*(*uint8)(unsafe.Add(a, uint32(ic+434432+b0))))
	aD = da
	bv = id | 65280
	ap = b0 + 1
aR:
	if bv&1 == 0 {
		goto aS
	}
	ie = m.G1
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(ie+434432+ap))))
	*(*uint8)(unsafe.Add(a, uint32(aZ+aD))) = uint8(ig)
	db = 1
	bx = aD + db
	by = ap + db
aT:
	if 5012 <= uint32(bx) {
		goto aU
	}
	if bv&512 == 0 {
		da = bx
		b0 = by
		goto aQ
	}
	aD = bx
	bv = int32(uint32(bv) >> 1)
	ap = by
	goto aR
aU:
	if by != 2956 {
		goto aV
	}
	b5 = 0
	bz = b5
	b6 = b5
	b7 = b5
aW:
	ik = m.G1
	il = int32(*(*uint16)(unsafe.Add(a, uint32(ik+434000+bz))))
	df = il & 1023
	dg = 0
	bA = m.Env.PyUnicode_DecodeUTF8(m, aZ+b6, df, dg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = bA
	if bA == dg {
		bB = bA
		goto B
	}
	if uint32(b7) < 34 {
		bB = bA
		goto B
	}
	m.Env.PyUnicode_InternInPlace(m, e+48)
	a = m.M
	im = *(*int32)(unsafe.Add(a, uint32(e)+48))
	bB = im
B:
	if bB != 0 {
		goto aX
	}
	dh = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dh {
		goto C
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = di
	if di != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
C:
	c = 0
	d = 1
	goto a
aS:
	dc = ap + 2
	ih = m.G1
	dd = ih + 434432 + ap
	de = int32(*(*int8)(unsafe.Add(a, uint32(dd))))
	b1 = de & 255
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(dd+1))))
	if de <= -1 {
		goto aY
	}
	b2 = dc
	bw = a0
	b3 = b1
D:
	b4 = bw + 3
	if b4 == 0 {
		goto aZ
	}
	base.MemoryCopy(m, aZ+aD, aZ+(aD-(b3+bw))+-3, b4)
aZ:
	bx = b4 + aD
	by = b2
	goto aT
aY:
	if !(base.I32_extend8_s(a0) < 0) {
		b2 = dc
		bw = a0 & 31
		b3 = a0<<2&384 + b1
		goto D
	}
	ii = m.G1
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(ii+434432+ap+2))))
	b2 = ap + 3
	bw = ij
	b3 = a0<<7&16256 + b1
	goto D
E:
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	c = hT
	d = hU
	goto a
aV:
	nG = m.G1
	nH = m.G6
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	m.Env.PyErr_SetString(m, nI, nG+78537)
	a = m.M
	cL = 0
	cM = 1
	hR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hR {
		c = cL
		d = cM
		goto a
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hS
	if hS != 0 {
		c = cL
		d = cM
		goto a
	}
	hT = cL
	hU = cM
	goto E
a0:
	io = m.G1
	aq = aZ + dj
	dl = m.Env.PyBytes_FromStringAndSize(m, aq, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[55]))) = dl
	if dl == 0 {
		goto k
	}
	ip = m.G1
	dm = m.Env.PyBytes_FromStringAndSize(m, aq+8, int32(216))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[56]))) = dm
	if dm == 0 {
		goto k
	}
	iq = m.G1
	dn = m.Env.PyBytes_FromStringAndSize(m, aq+224, int32(43))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[57]))) = dn
	if dn == 0 {
		goto k
	}
	ir = m.G1
	do = m.Env.PyBytes_FromStringAndSize(m, aq+267, int32(45))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[58]))) = do
	if do == 0 {
		goto k
	}
	is = m.G1
	dp = m.Env.PyBytes_FromStringAndSize(m, aq+312, int32(53))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[59]))) = dp
	if dp == 0 {
		goto k
	}
	it = m.G1
	dq = m.Env.PyBytes_FromStringAndSize(m, aq+365, int32(36))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[60]))) = dq
	if dq == 0 {
		goto k
	}
	iu = m.G1
	dr = m.Env.PyBytes_FromStringAndSize(m, aq+401, int32(19))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[61]))) = dr
	if dr == 0 {
		goto k
	}
	ds = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ds {
		goto F
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dt
	if dt != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
F:
	b8 = 120
a1:
	du = 0
	b9 = 1
	iv = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(iv+979188+b8)))
	ix = m.Env.PyObject_Hash(m, iw)
	a = m.M
	if ix == -1 {
		c = du
		d = b9
		goto a
	}
	dv = b8 + 4
	if dv != 572 {
		b8 = dv
		goto a1
	}
	iy = m.G1
	dw = m.Env.PyFloat_FromDouble(m, float64(15))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[62]))) = dw
	if dw == 0 {
		c = du
		d = b9
		goto a
	}
	ca = 0
	iz = m.G1
	dx = m.Env.PyLong_FromLong(m, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[63]))) = dx
	if dx == ca {
		c = ca
		d = b9
		goto a
	}
	iA = m.G8
	*(*int32)(unsafe.Add(a, uint32(e))) = iA
	dy = 1
	a1 = m.Env.PyTuple_Pack(m, dy, e)
	a = m.M
	if a1 == 0 {
		goto a2
	}
	dz = m.G1
	dA = Fn7612(m, 0, dz+833184, a1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[64]))) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dB {
		dD = dA
		goto a3
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = dC
	if dC != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
a4:
	iB = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[64])))
	dD = iC
a3:
	if dD != 0 {
		goto G
	}
a2:
	iD = m.Env.PyErr_Occurred(m)
	a = m.M
	if iD == 0 {
		goto G
	}
	c = 1
	d = dy
	goto a
aX:
	in = m.G1
	*(*int32)(unsafe.Add(a, uint32(in+979188+bz+120))) = bB
	dj = b6 + df
	dk = b7 + 1
	if dk != 106 {
		bz = bz + 4
		b6 = dj
		b7 = dk
		goto aW
	}
	goto a0
k:
	cJ = 0
	cK = 1
	hP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hP {
		c = cJ
		d = cK
		goto a
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hQ
	if hQ == 0 {
		hT = cJ
		hU = cK
		goto E
	}
	c = cJ
	d = cK
	goto a
G:
	iE = m.Env.PyErr_Occurred(m)
	a = m.M
	if iE != 0 {
		goto f
	}
	iF = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[65])))
	if iG == 0 {
		goto a5
	}
	cb = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[48])))
	iI = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[66])))
	iJ = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[67])))
	iK = m.Env.PyObject_SetAttr(m, iH, iI, iJ)
	a = m.M
	if iK < 0 {
		goto f
	}
a5:
	cc = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cc == 0 {
		goto f
	}
	iL = m.G1
	iM = m.Env.PyDict_GetItemString(m, cc, iL+64461)
	a = m.M
	if iM != 0 {
		goto a6
	}
	dE = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[48])))
	iO = m.Env.PyDict_SetItemString(m, cc, dE+64461, iN)
	a = m.M
	if iO < 0 {
		goto f
	}
a6:
	V = m.G1
	cd = m.G9
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[68]))) = cd
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[69]))) = cd
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[70]))) = cd
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[71]))) = V + 979728
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[72]))) = V + 979660
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[73]))) = V + 979628
	iP = Fn7613(m)
	a = m.M
	if iP < 0 {
		goto f
	}
	iQ = Fn7614(m)
	a = m.M
	if iQ < 0 {
		goto f
	}
	iR = Fn7615(m)
	a = m.M
	if iR < 0 {
		goto f
	}
	dF = m.G1
	nT = *(*int64)(unsafe.Add(a, uint32(dF)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = nT
	iS = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[75])))
	T = Fn7616(m, iS, e+48, 2)
	a = m.M
	if T == 0 {
		goto f
	}
	dG = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[76])))
	bC = 1
	dI = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[74])))
	aE = Fn7617(m, T, dI)
	a = m.M
	if aE == 0 {
		an = bC
		ao = T
		goto i
	}
	dJ = 0
	iT = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[49])))
	iV = m.Env.PyDict_SetItem(m, iU, dI, aE)
	a = m.M
	if iV < dJ {
		P = aE
		Q = bC
		R = dJ
		S = T
		goto e
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dK {
		goto H
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dL
	if dL != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
H:
	aF = Fn7617(m, T, dH)
	a = m.M
	if aF == 0 {
		an = bC
		ao = T
		goto i
	}
	dM = 0
	iW = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[49])))
	iY = m.Env.PyDict_SetItem(m, iX, dH, aF)
	a = m.M
	if iY < dM {
		P = aF
		Q = bC
		R = dM
		S = T
		goto e
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dN {
		goto I
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dO
	if dO != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
I:
	dP = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dP {
		goto J
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dQ
	if dQ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
J:
	dR = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = iZ
	ce = 1
	i0 = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[78])))
	ar = Fn7616(m, i0, e+48, ce)
	a = m.M
	if ar != 0 {
		goto a7
	}
	c = ce
	d = 3
	goto a
f:
	hO = 1
	c = hO
	d = hO
	goto a
o:
	if aC == 0 {
		goto s
	}
	hK = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < hK {
		goto s
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = hL
	if hL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
s:
	bS = 1
	if aB == 0 {
		c = bS
		d = aA
		goto a
	}
	hM = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < hM {
		c = bS
		d = aA
		goto a
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = hN
	if hN != 0 {
		c = bS
		d = aA
		goto a
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	c = bS
	d = aA
	goto a
p:
	hI = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < hI {
		aA = aV
		aB = aW
		aC = aX
		goto o
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = hJ
	if hJ != 0 {
		aA = aV
		aB = aW
		aC = aX
		goto o
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	aA = aV
	aB = aW
	aC = aX
	goto o
q:
	if bt == 0 {
		aA = bq
		aB = br
		aC = bs
		goto o
	}
	aV = bq
	aW = br
	aX = bs
	aY = bt
	goto p
t:
	hG = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < hG {
		bq = bl
		br = bm
		bs = bn
		bt = bp
		goto q
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = hH
	if hH != 0 {
		bq = bl
		br = bm
		bs = bn
		bt = bp
		goto q
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	bq = bl
	br = bm
	bs = bn
	bt = bp
	goto q
r:
	if bj == 0 {
		bq = bg
		br = bh
		bs = bi
		bt = bk
		goto q
	}
	bl = bg
	bm = bh
	bn = bi
	bo = bj
	bp = bk
	goto t
K:
	hE = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hE {
		bg = bN
		bh = bO
		bi = bP
		bj = bQ
		bk = bR
		goto r
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hF
	if hF != 0 {
		bg = bN
		bh = bO
		bi = bP
		bj = bQ
		bk = bR
		goto r
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	bg = bN
	bh = bO
	bi = bP
	bj = bQ
	bk = bR
	goto r
d:
	hC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hC {
		goto L
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hD
	if hD != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
L:
	if E == 0 {
		bg = F
		bh = G
		bi = H
		bj = I
		bk = J
		goto r
	}
	bM = E
	bN = F
	bO = G
	bP = H
	bQ = I
	bR = J
	goto K
M:
	hB = 0
	E = hB
	F = hw
	G = hx
	H = hy
	u = hz
	I = hB
	J = hA
	goto d
b:
	hv = 0
	hw = k
	hx = l
	hy = hv
	hz = n
	hA = hv
	goto M
i:
	k = an
	l = 0
	n = ao
	goto b
c:
	E = y
	F = z
	G = A
	H = B
	u = C
	I = 0
	J = D
	goto d
e:
	hu = 0
	y = P
	z = Q
	A = R
	B = hu
	C = S
	D = hu
	goto c
a7:
	dS = 3
	i1 = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[77])))
	aG = Fn7617(m, ar, dT)
	a = m.M
	if aG == 0 {
		an = dS
		ao = ar
		goto i
	}
	dU = 0
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[49])))
	i4 = m.Env.PyDict_SetItem(m, i3, dT, aG)
	a = m.M
	if i4 < dU {
		P = aG
		Q = dS
		R = dU
		S = ar
		goto e
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dV {
		goto N
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dW
	if dW != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
N:
	dX = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dX {
		goto O
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dY
	if dY != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
O:
	a2 = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = i5
	i6 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = i6
	i7 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = i7
	i8 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = i8
	dZ = 4
	i9 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[83])))
	r = Fn7616(m, i9, e+48, dZ)
	a = m.M
	if r == 0 {
		c = ce
		d = dZ
		goto a
	}
	bD = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[82])))
	d1 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[81])))
	d2 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[80])))
	aa = 4
	d3 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[79])))
	aH = Fn7617(m, r, d3)
	a = m.M
	if aH == 0 {
		an = aa
		ao = r
		goto i
	}
	d4 = 0
	ja = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[49])))
	jc = m.Env.PyDict_SetItem(m, jb, d3, aH)
	a = m.M
	if jc < d4 {
		P = aH
		Q = aa
		R = d4
		S = r
		goto e
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < d5 {
		goto P
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = d6
	if d6 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
P:
	aI = Fn7617(m, r, d2)
	a = m.M
	if aI == 0 {
		an = aa
		ao = r
		goto i
	}
	d7 = 0
	jd = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[49])))
	jf = m.Env.PyDict_SetItem(m, je, d2, aI)
	a = m.M
	if jf < d7 {
		P = aI
		Q = aa
		R = d7
		S = r
		goto e
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < d8 {
		goto Q
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = d9
	if d9 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
Q:
	aJ = Fn7617(m, r, d1)
	a = m.M
	if aJ == 0 {
		an = aa
		ao = r
		goto i
	}
	ea = 0
	jg = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[49])))
	ji = m.Env.PyDict_SetItem(m, jh, d1, aJ)
	a = m.M
	if ji < ea {
		P = aJ
		Q = aa
		R = ea
		S = r
		goto e
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eb {
		goto R
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ec
	if ec != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
R:
	aK = Fn7617(m, r, d0)
	a = m.M
	if aK == 0 {
		an = aa
		ao = r
		goto i
	}
	ed = 0
	jj = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[49])))
	jl = m.Env.PyDict_SetItem(m, jk, d0, aK)
	a = m.M
	if jl < ed {
		P = aK
		Q = aa
		R = ed
		S = r
		goto e
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ee {
		goto S
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ef
	if ef != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
S:
	eg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eg {
		goto T
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eh
	if eh != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
T:
	ei = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = jm
	bE = 1
	jn = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[85])))
	as = Fn7616(m, jn, e+48, bE)
	a = m.M
	if as == 0 {
		c = bE
		d = 5
		goto a
	}
	ej = 5
	jo = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[84])))
	aL = Fn7617(m, as, ek)
	a = m.M
	if aL == 0 {
		an = ej
		ao = as
		goto i
	}
	el = 0
	jp = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[49])))
	jr = m.Env.PyDict_SetItem(m, jq, ek, aL)
	a = m.M
	if jr < el {
		P = aL
		Q = ej
		R = el
		S = as
		goto e
	}
	em = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < em {
		goto U
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = en
	if en != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
U:
	eo = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eo {
		goto V
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ep
	if ep != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
V:
	j = m.Env.PyDict_New(m)
	a = m.M
	if j == 0 {
		c = bE
		d = 10
		goto a
	}
	bF = 0
	eq = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[86])))
	jt = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[87])))
	ju = m.Env.PyDict_SetItem(m, j, js, jt)
	a = m.M
	if !(bF <= ju) {
		k = 10
		l = bF
		n = j
		goto b
	}
	o = m.Env.PyDict_New(m)
	a = m.M
	if o == 0 {
		k = 12
		l = bF
		n = j
		goto b
	}
	ab = m.Env.PyDict_New(m)
	a = m.M
	if ab == 0 {
		P = o
		Q = 12
		R = bF
		S = j
		goto e
	}
	er = 0
	es = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[86])))
	jw = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[88])))
	jx = m.Env.PyDict_SetItem(m, ab, jv, jw)
	a = m.M
	if jx < er {
		be = er
		bf = ab
		goto n
	}
	et = 0
	jy = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[89])))
	jA = m.Env.PyDict_SetItem(m, o, jz, ab)
	a = m.M
	if jA < et {
		be = et
		bf = ab
		goto n
	}
	eu = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eu {
		goto W
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ev
	if ev != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
W:
	ew = 13
	ac = m.Env.PyDict_New(m)
	a = m.M
	if ac == 0 {
		cI = ew
		goto u
	}
	ex = 0
	ey = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[86])))
	jC = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[88])))
	jD = m.Env.PyDict_SetItem(m, ac, jB, jC)
	a = m.M
	if jD < ex {
		aQ = o
		aR = ew
		aS = ex
		aT = j
		aU = ac
		goto m
	}
	ez = 0
	jE = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[90])))
	jG = m.Env.PyDict_SetItem(m, o, jF, ac)
	a = m.M
	if jG < ez {
		be = ez
		bf = ac
		goto n
	}
	eA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eA {
		goto X
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eB
	if eB != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
X:
	eC = 14
	ad = m.Env.PyDict_New(m)
	a = m.M
	if ad == 0 {
		cI = eC
		goto u
	}
	eD = 0
	eE = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[86])))
	jI = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[88])))
	jJ = m.Env.PyDict_SetItem(m, ad, jH, jI)
	a = m.M
	if jJ < eD {
		aQ = o
		aR = eC
		aS = eD
		aT = j
		aU = ad
		goto m
	}
	eF = 0
	jK = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[91])))
	jM = m.Env.PyDict_SetItem(m, o, jL, ad)
	a = m.M
	if jM < eF {
		be = eF
		bf = ad
		goto n
	}
	eG = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eG {
		goto Y
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eH
	if eH != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
Y:
	cf = 15
	U = m.Env.PyDict_New(m)
	a = m.M
	if U == 0 {
		cI = cf
		goto u
	}
	eI = 0
	eJ = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[86])))
	jO = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[92])))
	jP = m.Env.PyDict_SetItem(m, U, jN, jO)
	a = m.M
	if jP < eI {
		aQ = o
		aR = cf
		aS = eI
		aT = j
		aU = U
		goto m
	}
	eK = 0
	eL = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[93])))
	jR = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[63])))
	jS = m.Env.PyDict_SetItem(m, U, jQ, jR)
	a = m.M
	if jS < eK {
		aQ = o
		aR = cf
		aS = eK
		aT = j
		aU = U
		goto m
	}
	eM = 0
	jT = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[94])))
	jV = m.Env.PyDict_SetItem(m, o, jU, U)
	a = m.M
	if jV < eM {
		be = eM
		bf = U
		goto n
	}
	eN = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eN {
		goto Z
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eO
	if eO != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
Z:
	eP = 0
	jW = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[95])))
	jY = m.Env.PyDict_SetItem(m, j, jX, o)
	a = m.M
	if eP <= jY {
		goto a8
	}
	P = o
	Q = 10
	R = eP
	S = j
	goto e
m:
	ht = 0
	E = aQ
	F = aR
	G = aS
	H = ht
	u = aT
	I = aU
	J = ht
	goto d
n:
	aQ = o
	aR = 12
	aS = be
	aT = j
	aU = bf
	goto m
u:
	P = o
	Q = cI
	R = 0
	S = j
	goto e
a8:
	eQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eQ {
		goto aa
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eR
	if eR != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aa:
	bG = 0
	eS = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[49])))
	j0 = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[96])))
	j1 = m.Env.PyDict_SetItem(m, jZ, j0, j)
	a = m.M
	if !(bG <= j1) {
		k = 9
		l = bG
		n = j
		goto b
	}
	eT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eT {
		goto ab
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eU
	if eU != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ab:
	j2 = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[84])))
	aM = Fn7618(m, j3)
	a = m.M
	if aM == 0 {
		c = bE
		d = 20
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = aM
	eV = 20
	p = m.Env.PyTuple_FromArray(m, e+48, int32(1))
	a = m.M
	if p == 0 {
		k = eV
		l = bG
		n = aM
		goto b
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eW {
		goto ac
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eX
	if eX != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ac:
	eY = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eY {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = eY + 1
a9:
	s = Fn7619(m, p)
	a = m.M
	if s == 0 {
		cg = 0
		E = p
		F = eV
		G = bG
		H = cg
		u = p
		I = cg
		J = cg
		goto d
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eZ {
		goto ad
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = e0
	if e0 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ad:
	K = Fn7620(m, s)
	a = m.M
	if K != 0 {
		goto ba
	}
	cE = p
	cF = 20
	cG = s
ae:
	cH = 0
	bM = cE
	bN = cF
	bO = cH
	bP = cH
	bQ = cG
	bR = cH
	goto K
ba:
	bH = 20
	ch = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[97])))
	j4 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[98])))
	j5 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[99])))
	w = Fn7621(m, K, s, e1, e1, j4, j5)
	a = m.M
	if w == 0 {
		aQ = p
		aR = bH
		aS = 0
		aT = K
		aU = s
		goto m
	}
	if s == p {
		goto bb
	}
	e2 = 0
	j6 = m.G1
	j7 = m.Env.PyDict_SetItemString(m, w, j6+89379, p)
	a = m.M
	if !(e2 <= j7) {
		E = p
		F = bH
		G = e2
		H = 0
		u = K
		I = s
		J = w
		goto d
	}
bb:
	e3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < e3 {
		goto af
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = e4
	if e4 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
af:
	j8 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	j9 = m.G9
	e5 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[100])))
	e7 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[101])))
	if j8 != j9 {
		goto bc
	}
	ka = m.Env.PyDict_SetItem(m, w, e7, e6)
	a = m.M
	e8 = ka
bd:
	ci = 0
	if ci <= e8 {
		goto be
	}
	cz = 33
	cA = ci
	cB = K
	cC = s
	cD = w
ag:
	hs = 0
	E = hs
	F = cz
	G = cA
	H = hs
	u = cB
	I = cC
	J = cD
	goto d
bc:
	kb = m.Env.PyObject_SetItem(m, w, e7, e6)
	a = m.M
	e8 = kb
	goto bd
be:
	kc = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[97])))
	at = Fn7622(m, K, kd, s, w)
	a = m.M
	if at == 0 {
		cz = bH
		cA = ci
		cB = K
		cC = s
		cD = w
		goto ag
	}
	ke = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, at)
	a = m.M
	e9 = 0
	fa = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[49])))
	kg = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[97])))
	kh = m.Env.PyDict_SetItem(m, kf, kg, at)
	a = m.M
	if !(e9 <= kh) {
		E = at
		F = bH
		G = e9
		H = 0
		u = K
		I = s
		J = w
		goto d
	}
	fb = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fb {
		goto ah
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fc
	if fc != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ah:
	fd = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fd {
		goto ai
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fe
	if fe != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ai:
	ff = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ff {
		goto aj
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fg
	if fg != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aj:
	fh = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fh {
		goto ak
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fi
	if fi != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ak:
	bI = 1
	x = m.Env.PyDict_New(m)
	a = m.M
	if x == 0 {
		c = bI
		d = 36
		goto a
	}
	fj = 0
	bJ = 36
	fk = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[102])))
	kj = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[103])))
	kk = m.Env.PyDict_SetItem(m, x, ki, kj)
	a = m.M
	if kk < fj {
		ak = bJ
		al = fj
		am = x
		goto j
	}
	fl = 0
	fm = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[104])))
	km = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[105])))
	kn = m.Env.PyDict_SetItem(m, x, kl, km)
	a = m.M
	if kn < fl {
		ak = bJ
		al = fl
		am = x
		goto j
	}
	cj = 0
	fn = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[106])))
	kp = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[103])))
	kq = m.Env.PyDict_SetItem(m, x, ko, kp)
	a = m.M
	if kq < cj {
		ak = bJ
		al = cj
		am = x
		goto j
	}
	a3 = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[107])))
	ks = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[98])))
	kt = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[49])))
	ku = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[108])))
	ae = Fn7623(m, a3+833088, kr, ks, kt, ku)
	a = m.M
	if ae == 0 {
		ak = bJ
		al = cj
		am = x
		goto j
	}
	kv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+76)) = x
	a4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a4 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = a4 + 1
	if a4 == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = a4
	if a4 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
v:
	fo = 0
	fp = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[49])))
	kx = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[107])))
	ky = m.Env.PyDict_SetItem(m, kw, kx, ae)
	a = m.M
	if fo <= ky {
		goto bf
	}
	k = 36
	l = fo
	n = ae
	goto b
j:
	hr = 0
	bl = ak
	bm = al
	bn = hr
	bo = am
	bp = hr
	goto t
bf:
	fq = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fq {
		goto al
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fr
	if fr != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
al:
	L = m.Env.PyDict_New(m)
	a = m.M
	if L == 0 {
		c = bI
		d = 42
		goto a
	}
	fs = 0
	ck = 42
	ft = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[102])))
	kA = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[103])))
	kB = m.Env.PyDict_SetItem(m, L, kz, kA)
	a = m.M
	if kB < fs {
		k = ck
		l = fs
		n = L
		goto b
	}
	cl = 0
	fu = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[106])))
	kD = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[103])))
	kE = m.Env.PyDict_SetItem(m, L, kC, kD)
	a = m.M
	if kE < cl {
		k = ck
		l = cl
		n = L
		goto b
	}
	a5 = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[109])))
	kG = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[98])))
	kH = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[49])))
	kI = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[110])))
	af = Fn7623(m, a5+833104, kF, kG, kH, kI)
	a = m.M
	if af == 0 {
		k = ck
		l = cl
		n = L
		goto b
	}
	kJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+76)) = L
	a6 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a6 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = a6 + 1
	if a6 == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = a6
	if a6 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
w:
	fv = 0
	fw = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[49])))
	kL = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[109])))
	kM = m.Env.PyDict_SetItem(m, kK, kL, af)
	a = m.M
	if !(fv <= kM) {
		ak = 42
		al = fv
		am = af
		goto j
	}
	fx = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fx {
		goto am
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fy
	if fy != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
am:
	N = m.Env.PyDict_New(m)
	a = m.M
	if N == 0 {
		c = bI
		d = 46
		goto a
	}
	fz = 0
	cm = 46
	fA = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[102])))
	kO = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[103])))
	kP = m.Env.PyDict_SetItem(m, N, kN, kO)
	a = m.M
	if kP < fz {
		ak = cm
		al = fz
		am = N
		goto j
	}
	cn = 0
	fB = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[106])))
	kR = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[103])))
	kS = m.Env.PyDict_SetItem(m, N, kQ, kR)
	a = m.M
	if kS < cn {
		ak = cm
		al = cn
		am = N
		goto j
	}
	a7 = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[111])))
	kU = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[98])))
	kV = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[49])))
	kW = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[112])))
	ag = Fn7623(m, a7+833120, kT, kU, kV, kW)
	a = m.M
	if ag == 0 {
		ak = cm
		al = cn
		am = N
		goto j
	}
	kX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+76)) = N
	a8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a8 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = a8 + 1
	if a8 == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = a8
	if a8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
x:
	bK = 0
	fC = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[49])))
	kZ = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[111])))
	k0 = m.Env.PyDict_SetItem(m, kY, kZ, ag)
	a = m.M
	if !(bK <= k0) {
		k = 46
		l = bK
		n = ag
		goto b
	}
	fD = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fD {
		goto an
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fE
	if fE != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
an:
	k1 = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[80])))
	aN = Fn7618(m, k2)
	a = m.M
	if aN == 0 {
		c = bI
		d = 52
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = aN
	fF = 52
	q = m.Env.PyTuple_FromArray(m, e+48, int32(1))
	a = m.M
	if q == 0 {
		k = fF
		l = bK
		n = aN
		goto b
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fG {
		goto ao
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fH
	if fH != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ao:
	fI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fI {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = fI + 1
bg:
	f = Fn7619(m, q)
	a = m.M
	if f == 0 {
		co = 0
		E = co
		F = fF
		G = bK
		H = co
		u = q
		I = q
		J = co
		goto d
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fJ {
		goto ap
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fK
	if fK != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ap:
	g = Fn7620(m, f)
	a = m.M
	if g == 0 {
		fL = 0
		bl = 52
		bm = fL
		bn = fL
		bo = q
		bp = f
		goto t
	}
	cp = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[113])))
	k3 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[98])))
	k4 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[114])))
	b = Fn7621(m, g, f, fM, fM, k3, k4)
	a = m.M
	if b == 0 {
		cz = 52
		cA = 0
		cB = g
		cC = q
		cD = f
		goto ag
	}
	if f == q {
		goto bh
	}
	fN = 0
	k5 = m.G1
	k6 = m.Env.PyDict_SetItemString(m, b, k5+89379, q)
	a = m.M
	if k6 < fN {
		Y = fN
		Z = q
		goto g
	}
bh:
	fO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fO {
		goto aq
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fP
	if fP != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aq:
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == 0 {
		goto ar
	}
	fQ = 0
	fR = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[89])))
	k8 = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[115])))
	k9 = m.Env.PyDict_SetItem(m, h, k7, k8)
	a = m.M
	if k9 < fQ {
		Y = fQ
		Z = h
		goto g
	}
	fS = 0
	fT = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[116])))
	lb = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[117])))
	lc = m.Env.PyDict_SetItem(m, h, la, lb)
	a = m.M
	if lc < fS {
		Y = fS
		Z = h
		goto g
	}
	fU = 0
	fV = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[90])))
	le = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[118])))
	lf = m.Env.PyDict_SetItem(m, h, ld, le)
	a = m.M
	if lf < fU {
		Y = fU
		Z = h
		goto g
	}
	fW = 0
	fX = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[91])))
	lh = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[119])))
	li = m.Env.PyDict_SetItem(m, h, lg, lh)
	a = m.M
	if li < fW {
		Y = fW
		Z = h
		goto g
	}
	fY = 0
	fZ = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[94])))
	lk = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[120])))
	ll = m.Env.PyDict_SetItem(m, h, lj, lk)
	a = m.M
	if ll < fY {
		Y = fY
		Z = h
		goto g
	}
	f0 = 0
	f1 = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[121])))
	ln = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[122])))
	lo = m.Env.PyDict_SetItem(m, h, lm, ln)
	a = m.M
	if lo < f0 {
		Y = f0
		Z = h
		goto g
	}
	lp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lq = m.G9
	lr = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[123])))
	if lp != lq {
		goto bi
	}
	ls = m.Env.PyDict_SetItem(m, b, f2, h)
	a = m.M
	f3 = ls
bj:
	f4 = 0
	if f3 < f4 {
		Y = f4
		Z = h
		goto g
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < f5 {
		goto as
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = f6
	if f6 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
as:
	lu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lv = m.G9
	lw = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[89])))
	if lu != lv {
		goto bk
	}
	lx = m.G5
	ly = m.Env.PyDict_SetItem(m, b, f7, lx)
	a = m.M
	f8 = ly
bl:
	f9 = 0
	if f9 <= f8 {
		goto bm
	}
	y = b
	z = 69
	A = f9
	B = 0
	C = g
	D = f
	goto c
g:
	E = b
	F = 52
	G = Y
	H = 0
	u = g
	I = Z
	J = f
	goto d
ar:
	hq = 0
	y = b
	z = 52
	A = hq
	B = hq
	C = g
	D = f
	goto c
bi:
	lt = m.Env.PyObject_SetItem(m, b, f2, h)
	a = m.M
	f3 = lt
	goto bj
bk:
	lz = m.G5
	lA = m.Env.PyObject_SetItem(m, b, f7, lz)
	a = m.M
	f8 = lA
	goto bl
bm:
	lB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lC = m.G9
	lD = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[116])))
	if lB != lC {
		goto bn
	}
	lE = m.G5
	lF = m.Env.PyDict_SetItem(m, b, ga, lE)
	a = m.M
	gb = lF
bo:
	gc = 0
	if gc <= gb {
		goto bp
	}
	y = b
	z = 83
	A = gc
	B = 0
	C = g
	D = f
	goto c
bn:
	lG = m.G5
	lH = m.Env.PyObject_SetItem(m, b, ga, lG)
	a = m.M
	gb = lH
	goto bo
bp:
	lI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lJ = m.G9
	lK = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[90])))
	if lI != lJ {
		goto bq
	}
	lL = m.G5
	lM = m.Env.PyDict_SetItem(m, b, gd, lL)
	a = m.M
	ge = lM
br:
	gf = 0
	if gf <= ge {
		goto bs
	}
	y = b
	z = 97
	A = gf
	B = 0
	C = g
	D = f
	goto c
bq:
	lN = m.G5
	lO = m.Env.PyObject_SetItem(m, b, gd, lN)
	a = m.M
	ge = lO
	goto br
bs:
	lP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lQ = m.G9
	lR = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[91])))
	if lP != lQ {
		goto bt
	}
	lS = m.G5
	lT = m.Env.PyDict_SetItem(m, b, gg, lS)
	a = m.M
	gh = lT
bu:
	gi = 0
	if gi <= gh {
		goto bv
	}
	y = b
	z = 110
	A = gi
	B = 0
	C = g
	D = f
	goto c
bt:
	lU = m.G5
	lV = m.Env.PyObject_SetItem(m, b, gg, lU)
	a = m.M
	gh = lV
	goto bu
bv:
	lW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lX = m.G9
	lY = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[94])))
	if lW != lX {
		goto bw
	}
	lZ = m.G5
	l1 = m.Env.PyDict_SetItem(m, b, gj, lZ)
	a = m.M
	gk = l1
bx:
	gl = 0
	if gl <= gk {
		goto by
	}
	y = b
	z = 123
	A = gl
	B = 0
	C = g
	D = f
	goto c
bw:
	l2 = m.G5
	l3 = m.Env.PyObject_SetItem(m, b, gj, l2)
	a = m.M
	gk = l3
	goto bx
by:
	l4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l5 = m.G9
	l6 = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[121])))
	if l4 != l5 {
		goto bz
	}
	l7 = m.G5
	l8 = m.Env.PyDict_SetItem(m, b, gm, l7)
	a = m.M
	gn = l8
bA:
	cq = 0
	if cq <= gn {
		goto bB
	}
	y = b
	z = 135
	A = cq
	B = 0
	C = g
	D = f
	goto c
bz:
	l9 = m.G5
	ma = m.Env.PyObject_SetItem(m, b, gm, l9)
	a = m.M
	gn = ma
	goto bA
bB:
	ah = 148
	mb = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[82])))
	aO = Fn7618(m, mc)
	a = m.M
	if aO == 0 {
		y = b
		z = ah
		A = cq
		B = 0
		C = g
		D = f
		goto c
	}
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = cr
	gp = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = md
	au = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[125])))
	if au == 0 {
		y = b
		z = ah
		A = aO
		B = cr
		C = g
		D = f
		goto c
	}
	gq = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gq {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = gq + 1
bC:
	ai = m.Env.PyObject_Vectorcall(m, aO, e+52, int32(-2147483648), au)
	a = m.M
	gr = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gr {
		goto at
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gs
	if gs != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
at:
	gt = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gt {
		goto au
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gu
	if gu != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
au:
	if ai == 0 {
		y = b
		z = ah
		A = 0
		B = cr
		C = g
		D = f
		goto c
	}
	W = m.Env.PyDict_New(m)
	a = m.M
	if W == 0 {
		y = b
		z = ah
		A = 0
		B = ai
		C = g
		D = f
		goto c
	}
	cs = 0
	gv = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[106])))
	mf = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[126])))
	mg = m.Env.PyDict_SetItem(m, W, me, mf)
	a = m.M
	if !(cs <= mg) {
		E = b
		F = ah
		G = W
		H = ai
		u = g
		I = cs
		J = f
		goto d
	}
	a9 = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[127])))
	mi = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[98])))
	mj = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[49])))
	mk = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[128])))
	av = Fn7623(m, a9+833136, mh, mi, mj, mk)
	a = m.M
	if av == 0 {
		E = b
		F = ah
		G = W
		H = ai
		u = g
		I = cs
		J = f
		goto d
	}
	ml = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+76)) = W
	ba = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ba {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ba + 1
	if ba == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ba
	if ba != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = av
	aw = Fn7624(m, ai, e+52, -2147483647)
	a = m.M
	gw = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gw {
		goto av
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = gx
	if gx != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
av:
	gy = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gy {
		goto aw
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gz
	if gz != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aw:
	if aw == 0 {
		gA = 0
		y = b
		z = ah
		A = gA
		B = gA
		C = g
		D = f
		goto c
	}
	mm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mn = m.G9
	mo = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[129])))
	if mm != mn {
		goto bD
	}
	mp = m.Env.PyDict_SetItem(m, b, gB, aw)
	a = m.M
	gC = mp
bE:
	gD = 0
	if gD <= gC {
		goto bF
	}
	E = b
	F = ah
	G = gD
	H = 0
	u = g
	I = aw
	J = f
	goto d
bD:
	mq = m.Env.PyObject_SetItem(m, b, gB, aw)
	a = m.M
	gC = mq
	goto bE
bF:
	gE = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < gE {
		goto ax
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = gF
	if gF != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ax:
	mr = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[113])))
	ax = Fn7622(m, g, ms, f, b)
	a = m.M
	if ax == 0 {
		goto ar
	}
	mt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ax)
	a = m.M
	gG = 0
	gH = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[49])))
	mv = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[113])))
	mw = m.Env.PyDict_SetItem(m, mu, mv, ax)
	a = m.M
	if mw < gG {
		Y = gG
		Z = ax
		goto g
	}
	gI = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gI {
		goto ay
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gJ
	if gJ != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ay:
	gK = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < gK {
		goto az
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = gL
	if gL != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
az:
	gM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gM {
		goto aA
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gN
	if gN != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aA:
	gO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gO {
		goto aB
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gP
	if gP != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aB:
	bL = 1
	O = m.Env.PyDict_New(m)
	a = m.M
	if O == 0 {
		c = bL
		d = 159
		goto a
	}
	gQ = 0
	ct = 159
	gR = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[130])))
	my = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[105])))
	mz = m.Env.PyDict_SetItem(m, O, mx, my)
	a = m.M
	if !(gQ <= mz) {
		aV = ct
		aW = 0
		aX = gQ
		aY = O
		goto p
	}
	cu = 0
	gS = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[106])))
	mB = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[131])))
	mC = m.Env.PyDict_SetItem(m, O, mA, mB)
	a = m.M
	if !(cu <= mC) {
		aV = ct
		aW = 0
		aX = cu
		aY = O
		goto p
	}
	bb = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[132])))
	mE = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[98])))
	mF = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[49])))
	mG = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[133])))
	aj = Fn7623(m, bb+833152, mD, mE, mF, mG)
	a = m.M
	if aj == 0 {
		aV = ct
		aW = 0
		aX = cu
		aY = O
		goto p
	}
	mH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+76)) = O
	bc = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bc {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bc + 1
	if bc == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bc
	if bc != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
z:
	gT = 0
	gU = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[49])))
	mJ = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[132])))
	mK = m.Env.PyDict_SetItem(m, mI, mJ, aj)
	a = m.M
	if !(gT <= mK) {
		k = 159
		l = gT
		n = aj
		goto b
	}
	gV = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gV {
		goto aC
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gW
	if gW != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aC:
	i = m.Env.PyDict_New(m)
	a = m.M
	if i == 0 {
		c = bL
		d = 165
		goto a
	}
	gX = 0
	ay = 165
	mL = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[134])))
	mN = m.G5
	mO = m.Env.PyDict_SetItem(m, i, mM, mN)
	a = m.M
	if mO < gX {
		k = ay
		l = gX
		n = i
		goto b
	}
	gY = 0
	mP = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[90])))
	mR = m.G5
	mS = m.Env.PyDict_SetItem(m, i, mQ, mR)
	a = m.M
	if mS < gY {
		k = ay
		l = gY
		n = i
		goto b
	}
	gZ = 0
	mT = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[91])))
	mV = m.G5
	mW = m.Env.PyDict_SetItem(m, i, mU, mV)
	a = m.M
	if mW < gZ {
		k = ay
		l = gZ
		n = i
		goto b
	}
	g0 = 0
	mX = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[94])))
	mZ = m.G5
	m0 = m.Env.PyDict_SetItem(m, i, mY, mZ)
	a = m.M
	if m0 < g0 {
		k = ay
		l = g0
		n = i
		goto b
	}
	cv = 0
	m1 = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[121])))
	m3 = m.G5
	m4 = m.Env.PyDict_SetItem(m, i, m2, m3)
	a = m.M
	if m4 < cv {
		k = ay
		l = cv
		n = i
		goto b
	}
	t = m.Env.PyDict_New(m)
	a = m.M
	if t == 0 {
		k = ay
		l = cv
		n = i
		goto b
	}
	g1 = 0
	g2 = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[134])))
	m6 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[135])))
	m7 = m.Env.PyDict_SetItem(m, t, m5, m6)
	a = m.M
	if m7 < g1 {
		az = g1
		goto l
	}
	g3 = 0
	g4 = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[90])))
	m9 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[136])))
	na = m.Env.PyDict_SetItem(m, t, m8, m9)
	a = m.M
	if na < g3 {
		az = g3
		goto l
	}
	g5 = 0
	g6 = m.G1
	nb = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[91])))
	nc = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[137])))
	nd = m.Env.PyDict_SetItem(m, t, nb, nc)
	a = m.M
	if nd < g5 {
		az = g5
		goto l
	}
	g7 = 0
	g8 = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[94])))
	nf = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[138])))
	ng = m.Env.PyDict_SetItem(m, t, ne, nf)
	a = m.M
	if ng < g7 {
		az = g7
		goto l
	}
	g9 = 0
	ha = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[121])))
	ni = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[139])))
	nj = m.Env.PyDict_SetItem(m, t, nh, ni)
	a = m.M
	if nj < g9 {
		az = g9
		goto l
	}
	cw = 0
	hb = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[106])))
	nl = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[140])))
	nm = m.Env.PyDict_SetItem(m, t, nk, nl)
	a = m.M
	if nm < cw {
		az = cw
		goto l
	}
	bd = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[141])))
	no = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[98])))
	np = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[49])))
	nq = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[142])))
	X = Fn7623(m, bd+833168, nn, no, np, nq)
	a = m.M
	if X == 0 {
		az = cw
		goto l
	}
	nr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+68)) = i
	hc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hc {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = hc + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(X)+76)) = t
	hd = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hd {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = hd + 1
bH:
	he = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < he {
		goto aD
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hf
	if hf != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aD:
	hg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hg {
		goto aE
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hh
	if hh != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aE:
	hi = 0
	hj = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[49])))
	nt = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[141])))
	nu = m.Env.PyDict_SetItem(m, ns, nt, X)
	a = m.M
	if hi <= nu {
		goto bI
	}
	cE = X
	cF = 165
	cG = hi
	goto ae
l:
	hw = ay
	hx = az
	hy = 0
	hz = i
	hA = t
	goto M
bI:
	hk = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hk {
		goto aF
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hl
	if hl != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aF:
	cx = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[49])))
	nw = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[143])))
	nx = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[55])))
	ny = m.Env.PyDict_SetItem(m, nv, nw, nx)
	a = m.M
	if !(0 <= ny) {
		c = bL
		d = 237
		goto a
	}
	cy = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[49])))
	nA = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[144])))
	nB = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[62])))
	nC = m.Env.PyDict_SetItem(m, nz, nA, nB)
	a = m.M
	if !(0 <= nC) {
		c = bL
		d = 241
		goto a
	}
	aP = m.Env.PyDict_New(m)
	a = m.M
	if aP == 0 {
		goto f
	}
	hm = 0
	hn = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[49])))
	nE = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[145])))
	nF = m.Env.PyDict_SetItem(m, nD, nE, aP)
	a = m.M
	if !(hm <= nF) {
		cE = aP
		cF = 1
		cG = hm
		goto ae
	}
	ho = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ho {
		goto h
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = hp
	if hp != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	goto h
aK:
	nN = m.Env.PyErr_Occurred(m)
	a = m.M
	if nN != 0 {
		goto h
	}
	nO = m.G1
	nP = m.G3
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	m.Env.PyErr_SetString(m, nQ, nO+64456)
	a = m.M
	goto h
aM:
	hZ = 0
	goto aN
}
func Fn8917(m *base.Module) int32 {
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
	cB = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = cC
	lf = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = lf
	cD = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[149])))
	cE = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[150])))
	cF = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[151])))
	aQ = Fn8954(m, b+664, b+672, cD, cE, cF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[152]))) = aQ
	if aQ == 0 {
		goto a
	}
	Z = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = cH
	lg = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = lg
	cI = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[149])))
	cJ = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[155])))
	cK = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[156])))
	aR = Fn8954(m, b+656, b+672, cI, cJ, cK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[157]))) = aR
	if aR == 0 {
		goto a
	}
	aa = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = cM
	lh = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = lh
	cN = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[149])))
	cO = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[159])))
	cP = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[156])))
	aS = Fn8954(m, b+648, b+672, cN, cO, cP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[160]))) = aS
	if aS == 0 {
		goto a
	}
	ab = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = cR
	li = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = li
	cS = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[149])))
	cT = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[162])))
	cU = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[163])))
	aT = Fn8954(m, b+640, b+672, cS, cT, cU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[164]))) = aT
	if aT == 0 {
		goto a
	}
	ac = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = cW
	lj = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = lj
	cX = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[149])))
	cY = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[166])))
	cZ = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[163])))
	aU = Fn8954(m, b+632, b+672, cX, cY, cZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[167]))) = aU
	if aU == 0 {
		goto a
	}
	ad = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = c1
	lk = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = lk
	c2 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[149])))
	c3 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[169])))
	c4 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[163])))
	aV = Fn8954(m, b+624, b+672, c2, c3, c4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[170]))) = aV
	if aV == 0 {
		goto a
	}
	ae = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = c6
	ll = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ll
	c7 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[149])))
	c8 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[174])))
	c9 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[175])))
	aW = Fn8954(m, b+616, b+672, c7, c8, c9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[176]))) = aW
	if aW == 0 {
		goto a
	}
	w = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = da
	db = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = de
	lm = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = lm
	df = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[149])))
	dg = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[183])))
	dh = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[184])))
	aX = Fn8954(m, b+608, b+672, df, dg, dh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[185]))) = aX
	if aX == 0 {
		goto a
	}
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = aY
	aH = m.G1
	ln = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ln
	di = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[149])))
	dj = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[187])))
	dk = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[188])))
	aZ = Fn8954(m, b+600, b+672, di, dj, dk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[189]))) = aZ
	if aZ == aY {
		goto a
	}
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = a0
	aI = m.G1
	lo = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = lo
	dl = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[149])))
	dm = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[187])))
	dn = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[188])))
	a1 = Fn8954(m, b+592, b+672, dl, dm, dn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[191]))) = a1
	if a1 == a0 {
		goto a
	}
	af = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = dp
	lp = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[194])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = lp
	dq = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[149])))
	dr = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[195])))
	ds = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[196])))
	a2 = Fn8954(m, b+584, b+672, dq, dr, ds, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[197]))) = a2
	if a2 == 0 {
		goto a
	}
	D = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = dv
	lq = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = lq
	dw = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[149])))
	dx = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[193])))
	dy = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[201])))
	a3 = Fn8954(m, b+576, b+672, dw, dx, dy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[202]))) = a3
	if a3 == 0 {
		goto a
	}
	B = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = dC
	lr = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = lr
	dD = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[149])))
	dE = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[193])))
	dF = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[205])))
	a4 = Fn8954(m, b+568, b+672, dD, dE, dF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[206]))) = a4
	if a4 == 0 {
		goto a
	}
	h = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = dP
	ls = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[213])))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[214])))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = lt
	dQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[149])))
	dR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[193])))
	dS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[215])))
	a5 = Fn8954(m, b+560, b+672, dQ, dR, dS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[216]))) = a5
	if a5 == 0 {
		goto a
	}
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = a6
	aJ = m.G1
	lu = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = lu
	dT = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[149])))
	dU = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[218])))
	dV = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[219])))
	a7 = Fn8954(m, b+552, b+672, dT, dU, dV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[220]))) = a7
	if a7 == a6 {
		goto a
	}
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = a8
	aK = m.G1
	lv = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = lv
	dW = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[149])))
	dX = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[222])))
	dY = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[223])))
	a9 = Fn8954(m, b+544, b+672, dW, dX, dY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[224]))) = a9
	if a9 == a8 {
		goto a
	}
	as = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = dZ
	lw = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = lw
	d0 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[149])))
	d1 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[174])))
	d2 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[227])))
	ba = Fn8954(m, b+536, b+672, d0, d1, d2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[228]))) = ba
	if ba == 0 {
		goto a
	}
	at = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = d3
	lx = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = lx
	d4 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[149])))
	d5 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[231])))
	d6 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[232])))
	bb = Fn8954(m, b+528, b+672, d4, d5, d6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[233]))) = bb
	if bb == 0 {
		goto a
	}
	ag = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = d8
	ly = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ly
	d9 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[149])))
	ea = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[235])))
	eb = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[236])))
	bc = Fn8954(m, b+520, b+672, d9, ea, eb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[237]))) = bc
	if bc == 0 {
		goto a
	}
	au = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = ec
	lz = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[239])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = lz
	ed = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[149])))
	ee = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[174])))
	ef = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[240])))
	bd = Fn8954(m, b+512, b+672, ed, ee, ef, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[241]))) = bd
	if bd == 0 {
		goto a
	}
	av = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = eg
	lA = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[243])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = lA
	eh = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[149])))
	ei = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[187])))
	ej = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[244])))
	be = Fn8954(m, b+504, b+672, eh, ei, ej, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[245]))) = be
	if be == 0 {
		goto a
	}
	E = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = el
	em = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = em
	lB = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = lB
	en = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[149])))
	eo = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[250])))
	ep = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[251])))
	bf = Fn8954(m, b+496, b+672, en, eo, ep, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[252]))) = bf
	if bf == 0 {
		goto a
	}
	ah = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = eq
	bg = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = bg
	lC = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[253])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = lC
	er = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[149])))
	es = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[254])))
	et = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[255])))
	bh = Fn8954(m, b+488, b+672, er, es, et, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[256]))) = bh
	if bh == 0 {
		goto a
	}
	o = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = ex
	lD = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = base.I64_rotl(lF, int64(32))
	ey = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[149])))
	ez = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[262])))
	eA = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[263])))
	bi = Fn8954(m, b+480, b+672, ey, ez, eA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[264]))) = bi
	if bi == 0 {
		goto a
	}
	ai = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = eC
	lG = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[266])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = lG
	eD = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[149])))
	eE = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[193])))
	eF = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[267])))
	bj = Fn8954(m, b+472, b+672, eD, eE, eF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[268]))) = bj
	if bj == 0 {
		goto a
	}
	C = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = eJ
	lH = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[272])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = lH
	eK = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[149])))
	eL = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[193])))
	eM = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[273])))
	bk = Fn8954(m, b+464, b+672, eK, eL, eM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[274]))) = bk
	if bk == 0 {
		goto a
	}
	p = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = eS
	lI = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = lI
	eT = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[149])))
	eU = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[281])))
	eV = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[282])))
	bl = Fn8954(m, b+456, b+672, eT, eU, eV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[283]))) = bl
	if bl == 0 {
		goto a
	}
	F = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = eY
	lJ = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[284])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = lJ
	eZ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[149])))
	e0 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[285])))
	e1 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[286])))
	bm = Fn8954(m, b+448, b+672, eZ, e0, e1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[287]))) = bm
	if bm == 0 {
		goto a
	}
	G = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = e4
	lK = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[289])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = lK
	e5 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[149])))
	e6 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[290])))
	e7 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[291])))
	bn = Fn8954(m, b+440, b+672, e5, e6, e7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[292]))) = bn
	if bn == 0 {
		goto a
	}
	H = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = fa
	lL = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[293])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = lL
	fb = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[149])))
	fc = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[294])))
	fd = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[295])))
	bo = Fn8954(m, b+432, b+672, fb, fc, fd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[296]))) = bo
	if bo == 0 {
		goto a
	}
	I = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = fg
	lM = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[297])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = lM
	fh = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[149])))
	fi = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[298])))
	fj = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[299])))
	bp = Fn8954(m, b+424, b+672, fh, fi, fj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[300]))) = bp
	if bp == 0 {
		goto a
	}
	J = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = fm
	lN = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[301])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = lN
	fn = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[149])))
	fo = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[302])))
	fp = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[303])))
	bq = Fn8954(m, b+416, b+672, fn, fo, fp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[304]))) = bq
	if bq == 0 {
		goto a
	}
	K = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = fs
	lO = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[305])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = lO
	ft = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[149])))
	fu = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[306])))
	fv = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[307])))
	br = Fn8954(m, b+408, b+672, ft, fu, fv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[308]))) = br
	if br == 0 {
		goto a
	}
	L = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = fy
	lP = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = lP
	fz = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[149])))
	fA = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[310])))
	fB = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[299])))
	bs = Fn8954(m, b+400, b+672, fz, fA, fB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[311]))) = bs
	if bs == 0 {
		goto a
	}
	N = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = fE
	lQ = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[312])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = lQ
	fF = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[149])))
	fG = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[313])))
	fH = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[291])))
	bt = Fn8954(m, b+392, b+672, fF, fG, fH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[314]))) = bt
	if bt == 0 {
		goto a
	}
	O = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = fK
	lR = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[315])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = lR
	fL = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[149])))
	fM = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[316])))
	fN = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[295])))
	bu = Fn8954(m, b+384, b+672, fL, fM, fN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[317]))) = bu
	if bu == 0 {
		goto a
	}
	P = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = fQ
	lS = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[318])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = lS
	fR = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[149])))
	fS = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[319])))
	fT = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[299])))
	bv = Fn8954(m, b+376, b+672, fR, fS, fT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[320]))) = bv
	if bv == 0 {
		goto a
	}
	Q = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = fW
	lT = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[321])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = lT
	fX = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[149])))
	fY = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[322])))
	fZ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[303])))
	bw = Fn8954(m, b+368, b+672, fX, fY, fZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[323]))) = bw
	if bw == 0 {
		goto a
	}
	R = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = f2
	lU = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[324])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = lU
	f3 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[149])))
	f4 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[325])))
	f5 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[307])))
	bx = Fn8954(m, b+360, b+672, f3, f4, f5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[326]))) = bx
	if bx == 0 {
		goto a
	}
	S = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = f8
	lV = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[327])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = lV
	f9 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[149])))
	ga = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[328])))
	gb = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[299])))
	by = Fn8954(m, b+352, b+672, f9, ga, gb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[329]))) = by
	if by == 0 {
		goto a
	}
	q = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = gh
	lW = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[335])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = lW
	gi = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[149])))
	gj = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[336])))
	gk = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[337])))
	bz = Fn8954(m, b+344, b+672, gi, gj, gk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[338]))) = bz
	if bz == 0 {
		goto a
	}
	aj = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = gm
	lX = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[341])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = lX
	gn = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[149])))
	gp = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[342])))
	gq = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[343])))
	bA = Fn8954(m, b+336, b+672, gn, gp, gq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[344]))) = bA
	if bA == 0 {
		goto a
	}
	r = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = gv
	gw = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = gw
	lY = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[350])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = lY
	gx = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[149])))
	gy = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[351])))
	gz = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[352])))
	bB = Fn8954(m, b+328, b+672, gx, gy, gz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[353]))) = bB
	if bB == 0 {
		goto a
	}
	T = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = gC
	lZ = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[354])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = lZ
	gD = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[149])))
	gE = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[355])))
	gF = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[356])))
	bC = Fn8954(m, b+320, b+672, gD, gE, gF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[357]))) = bC
	if bC == 0 {
		goto a
	}
	aw = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = gG
	l0 = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[358])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = l0
	gH = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[149])))
	gI = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[359])))
	gJ = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[360])))
	bD = Fn8954(m, b+312, b+672, gH, gI, gJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[361]))) = bD
	if bD == 0 {
		goto a
	}
	ax = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = gK
	l1 = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[362])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = l1
	gL = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[149])))
	gM = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[363])))
	gN = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[364])))
	bE = Fn8954(m, b+304, b+672, gL, gM, gN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[365]))) = bE
	if bE == 0 {
		goto a
	}
	ay = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = gO
	l2 = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[366])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l2
	gP = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[149])))
	gQ = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[367])))
	gR = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[364])))
	bF = Fn8954(m, b+296, b+672, gP, gQ, gR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[368]))) = bF
	if bF == 0 {
		goto a
	}
	k = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[149])))
	g1 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[375])))
	g2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[376])))
	l3 = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[377])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = l3
	bG = Fn8954(m, b+288, b+672, g0, g1, g2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[378]))) = bG
	if bG == 0 {
		goto a
	}
	e = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = he
	l4 = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[382])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = l4
	hf = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[149])))
	hg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[383])))
	hh = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[384])))
	bH = Fn8954(m, b+280, b+672, hf, hg, hh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[385]))) = bH
	if bH == 0 {
		goto a
	}
	s = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[387])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = hm
	bI = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = bI
	l5 = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[388])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = l5
	hn = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[149])))
	ho = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[389])))
	hp = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[390])))
	bJ = Fn8954(m, b+272, b+672, hn, ho, hp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[391]))) = bJ
	if bJ == 0 {
		goto a
	}
	x = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = hr
	hs = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = hs
	ht = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = ht
	hu = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = hu
	l6 = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[392])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l6
	hv = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[149])))
	hw = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[393])))
	hx = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[394])))
	bK = Fn8954(m, b+264, b+672, hv, hw, hx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[395]))) = bK
	if bK == 0 {
		goto a
	}
	U = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = hy
	hz = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = hz
	hA = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[396])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = hA
	l7 = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[397])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = l7
	hB = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[149])))
	hC = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[398])))
	hD = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[399])))
	bL = Fn8954(m, b+256, b+672, hB, hC, hD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[400]))) = bL
	if bL == 0 {
		goto a
	}
	az = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = hE
	l8 = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[401])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = l8
	hF = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[149])))
	hG = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[367])))
	hH = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[402])))
	bM = Fn8954(m, b+248, b+672, hF, hG, hH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[403]))) = bM
	if bM == 0 {
		goto a
	}
	l = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = hI
	hJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = hJ
	hK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[405])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = hP
	hQ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[149])))
	hR = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[406])))
	hS = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[407])))
	l9 = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = l9
	bN = Fn8954(m, b+240, b+672, hQ, hR, hS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[409]))) = bN
	if bN == 0 {
		goto a
	}
	ak = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = hT
	bO = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = bO
	ma = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[410])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ma
	hU = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[149])))
	hV = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[411])))
	hW = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[412])))
	bP = Fn8954(m, b+232, b+672, hU, hV, hW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[413]))) = bP
	if bP == 0 {
		goto a
	}
	t = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = hX
	hY = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[414])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = h1
	h2 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[415])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = h2
	mb = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[416])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = mb
	h3 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[149])))
	h4 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[398])))
	h5 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[417])))
	bQ = Fn8954(m, b+224, b+672, h3, h4, h5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[418]))) = bQ
	if bQ == 0 {
		goto a
	}
	aA = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = h6
	mc = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[419])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = mc
	h7 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[149])))
	h8 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[420])))
	h9 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[421])))
	bR = Fn8954(m, b+216, b+672, h7, h8, h9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[422]))) = bR
	if bR == 0 {
		goto a
	}
	aB = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = ia
	md = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[423])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = md
	ib = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[149])))
	ic = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[424])))
	id = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[425])))
	bS = Fn8954(m, b+208, b+672, ib, ic, id, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[426]))) = bS
	if bS == 0 {
		goto a
	}
	al = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = ie
	ig = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[427])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = ig
	me = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[428])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = me
	ih = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[149])))
	ii = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[429])))
	ij = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[430])))
	bT = Fn8954(m, b+200, b+672, ih, ii, ij, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[431]))) = bT
	if bT == 0 {
		goto a
	}
	i = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = ik
	il = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = il
	im = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[432])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = im
	in = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[433])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = in
	io = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[434])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = io
	ip = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = ip
	iq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[436])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = iq
	ir = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[437])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = ir
	is = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = is
	it = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[438])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = it
	bU = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = bU
	mf = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[439])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = mf
	iu = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[149])))
	iv = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[440])))
	iw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[441])))
	bV = Fn8954(m, b+192, b+672, iu, iv, iw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[442]))) = bV
	if bV == 0 {
		goto a
	}
	y = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[443])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = ix
	iy = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[432])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = iy
	iz = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = iz
	iA = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = iA
	bW = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = bW
	mg = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[444])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = mg
	iB = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[149])))
	iC = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[445])))
	iD = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[446])))
	bX = Fn8954(m, b+184, b+672, iB, iC, iD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[447]))) = bX
	if bX == 0 {
		goto a
	}
	d = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = iE
	iF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[443])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = iF
	iG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[432])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = iG
	iH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[448])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = iH
	iI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[449])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = iI
	iJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[450])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = iJ
	iK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[451])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = iK
	iL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[452])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = iL
	iM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[453])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = iM
	iN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[454])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = iN
	iO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[455])))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = iO
	iP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[456])))
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = iP
	iQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[457])))
	*(*int32)(unsafe.Add(a, uint32(b)+720)) = iQ
	iR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[458])))
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = iR
	iS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[459])))
	*(*int32)(unsafe.Add(a, uint32(b)+728)) = iS
	iT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[460])))
	*(*int32)(unsafe.Add(a, uint32(b)+732)) = iT
	iU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[461])))
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = iU
	iV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+740)) = iV
	aL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = aL
	bY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+772)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+768)) = bZ
	iW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[149])))
	iX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[462])))
	iY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[463])))
	mh = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[464])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = mh
	b0 = Fn8954(m, b+176, b+672, iW, iX, iY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[465]))) = b0
	if b0 == 0 {
		goto a
	}
	aC = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = iZ
	mi = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[466])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = mi
	i0 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[149])))
	i1 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[455])))
	i2 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[467])))
	b1 = Fn8954(m, b+168, b+672, i0, i1, i2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[468]))) = b1
	if b1 == 0 {
		goto a
	}
	n = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[469])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = i3
	i4 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = i4
	i5 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[470])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = i5
	i6 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[471])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = i6
	i7 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[472])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = i7
	i8 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[473])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = i8
	i9 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[474])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = i9
	ja = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[149])))
	jb = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[475])))
	jc = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[476])))
	mj = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[477])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = mj
	b2 = Fn8954(m, b+160, b+672, ja, jb, jc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[478]))) = b2
	if b2 == 0 {
		goto a
	}
	f = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = jd
	je = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[479])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = je
	jf = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = jf
	aM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[480])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = aM
	jg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[481])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = jg
	jh = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[482])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = jh
	ji = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[483])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = ji
	jj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[484])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = jj
	jk = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[485])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = jk
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+728)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+732)) = aM
	jl = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[486])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = jl
	jm = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[487])))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = jm
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+720)) = b3
	mk = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[488])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = mk
	jn = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[149])))
	jo = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[489])))
	jp = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[490])))
	b4 = Fn8954(m, b+152, b+672, jn, jo, jp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[491]))) = b4
	if b4 == 0 {
		goto a
	}
	g = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = jq
	jr = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[492])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = jr
	js = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[493])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = js
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = b6
	jt = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[494])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = jt
	ju = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[495])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = ju
	jv = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = jv
	jw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[496])))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = jw
	ml = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[497])))
	*(*int64)(unsafe.Add(a, uint32(b)+716)) = ml
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[498])))
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+728)) = b7
	jx = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[474])))
	*(*int32)(unsafe.Add(a, uint32(b)+732)) = jx
	mm = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[499])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = mm
	jy = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[149])))
	jz = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[500])))
	jA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[501])))
	b8 = Fn8954(m, b+144, b+672, jy, jz, jA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[502]))) = b8
	if b8 == 0 {
		goto a
	}
	z = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = jB
	jC = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[503])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = jC
	jD = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[495])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = jD
	jE = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[504])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = jE
	jF = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[505])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = jF
	mn = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[506])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = mn
	jG = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[149])))
	jH = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[507])))
	jI = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[508])))
	b9 = Fn8954(m, b+136, b+672, jG, jH, jI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[509]))) = b9
	if b9 == 0 {
		goto a
	}
	j = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = jJ
	jK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[510])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = jK
	jL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[503])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = jL
	jM = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[511])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = jM
	jN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[512])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = jN
	ca = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+720)) = cd
	jO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[513])))
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = jO
	mo = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[514])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = mo
	jP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[149])))
	jQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[515])))
	jR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[516])))
	ce = Fn8954(m, b+128, b+672, jP, jQ, jR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[517]))) = ce
	if ce == 0 {
		goto a
	}
	am = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = jS
	jT = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = jT
	mp = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = mp
	jU = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[149])))
	jV = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[150])))
	jW = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[519])))
	cf = Fn8954(m, b+120, b+672, jU, jV, jW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[520]))) = cf
	if cf == 0 {
		goto a
	}
	V = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = jX
	jY = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = jY
	jZ = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[521])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = jZ
	mq = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[522])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = mq
	j0 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[149])))
	j1 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[262])))
	j2 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[523])))
	cg = Fn8954(m, b+112, b+672, j0, j1, j2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[524]))) = cg
	if cg == 0 {
		goto a
	}
	W = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = j3
	j4 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = j4
	j5 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = j5
	mr = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[525])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = mr
	j6 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[149])))
	j7 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[398])))
	j8 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[526])))
	ch = Fn8954(m, b+104, b+672, j6, j7, j8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[527]))) = ch
	if ch == 0 {
		goto a
	}
	aD = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = j9
	ms = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[528])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ms
	ka = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[149])))
	kb = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[420])))
	kc = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[421])))
	ci = Fn8954(m, b+96, b+672, ka, kb, kc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[529]))) = ci
	if ci == 0 {
		goto a
	}
	an = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = kd
	ke = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[530])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = ke
	mt = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[531])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = mt
	kf = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[149])))
	kg = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[363])))
	kh = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[532])))
	cj = Fn8954(m, b+88, b+672, kf, kg, kh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[533]))) = cj
	if cj == 0 {
		goto a
	}
	A = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = ki
	kj = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[534])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = kj
	kk = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = kk
	kl = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = kl
	km = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = km
	mu = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[535])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = mu
	kn = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[149])))
	ko = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[150])))
	kp = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[536])))
	ck = Fn8954(m, b+80, b+672, kn, ko, kp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[537]))) = ck
	if ck == 0 {
		goto a
	}
	ao = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = kq
	kr = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[530])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = kr
	mv = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[538])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = mv
	ks = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[149])))
	kt = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[363])))
	ku = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[539])))
	cl = Fn8954(m, b+72, b+672, ks, kt, ku, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[540]))) = cl
	if cl == 0 {
		goto a
	}
	u = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = kv
	kw = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = kw
	kx = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = kx
	ky = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[513])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = ky
	kz = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[521])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = kz
	kA = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[541])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = kA
	mw = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = mw
	kB = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[149])))
	kC = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[393])))
	kD = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[543])))
	cm = Fn8954(m, b+64, b+672, kB, kC, kD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[544]))) = cm
	if cm == 0 {
		goto a
	}
	ap = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = kE
	kF = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[530])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = kF
	mx = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[545])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = mx
	kG = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[149])))
	kH = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[546])))
	kI = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[547])))
	cn = Fn8954(m, b+56, b+672, kG, kH, kI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[548]))) = cn
	if cn == 0 {
		goto a
	}
	aE = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = kJ
	my = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[549])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = my
	kK = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[149])))
	kL = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[550])))
	kM = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[551])))
	co = Fn8954(m, b+48, b+672, kK, kL, kM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[552]))) = co
	if co == 0 {
		goto a
	}
	aF = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = kN
	mz = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[553])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = mz
	kO = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[149])))
	kP = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[262])))
	kQ = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[551])))
	cp = Fn8954(m, b+40, b+672, kO, kP, kQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[554]))) = cp
	if cp == 0 {
		goto a
	}
	aq = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = kR
	kS = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = kS
	mA = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[555])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = mA
	kT = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[149])))
	kU = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[150])))
	kV = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[556])))
	cq = Fn8954(m, b+32, b+672, kT, kU, kV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[557]))) = cq
	if cq == 0 {
		goto a
	}
	X = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = kW
	kX = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[558])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = kX
	kY = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[530])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = kY
	mB = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[559])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = mB
	kZ = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[149])))
	k0 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[560])))
	k1 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[561])))
	cr = Fn8954(m, b+24, b+672, kZ, k0, k1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[562]))) = cr
	if cr == 0 {
		goto a
	}
	v = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = k2
	k3 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[563])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = k3
	k4 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[558])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = k4
	k5 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[455])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = k5
	k6 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[564])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = k6
	k7 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[565])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = k7
	mC = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[566])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = mC
	k8 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[149])))
	k9 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[398])))
	la = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[567])))
	cs = Fn8954(m, b+16, b+672, k8, k9, la, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[568]))) = cs
	if cs == 0 {
		goto a
	}
	ar = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[569])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = lb
	ct = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = ct
	mD = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[570])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = mD
	lc = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[149])))
	ld = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[571])))
	le = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[572])))
	cu = Fn8954(m, b+8, b+672, lc, ld, le, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[573]))) = cu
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
func Fn9459(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bo, jf, b, c, jg, jh, dh, ji, jj, jk, di, jl, b4, jm, aJ, dj int32
	var dk, jn, jo, jp, dl, dm, dn, jq, jr, js, jt, A, ju, do, jv, dp int32
	var jw, jx, n, dq, dr, ds, jy, jz, jA, i, dt, b5, du, dv, dw, dx int32
	var jB, jC, dy, dz, bp, dA, jD, dB, b6, dC, dD, aK, jE, jF, jG, jH int32
	var b7, dE, dF, dG, jI, jJ, jK, bq, dH, b8, dI, dJ, b9, dK, aL, aM int32
	var dL, dM, j, dN, dO, jL, ca, Q, aN, dP, jM, jN, dQ, dR, dS, dT int32
	var dU, aO, al, dV, jO, cb, jP, aP, dW, dX, jQ, jR, jS, dY, B, jT int32
	var jU, cc, cd, dZ, d0, d1, d2, am, aQ, d3, d4, jV, r, d5, d6, d7 int32
	var d8, jW, jX, jY, jZ, d9, ea, eb, ec, ed, j0, j1, aR, j2, j3, j4 int32
	var j5, ee, aS, j6, j7, j8, j9, ef, eg, aT, ka, kb, kc, kd, eh, ce int32
	var ke, kf, ei, kg, kh, R, ki, kj, cf, cg, ej, ek, el, em, ch, aU int32
	var en, eo, kk, s, ep, eq, kl, km, kn, ko, er, es, et, eu, ev, kp int32
	var kq, S, kr, ks, ci, cj, ew, ex, ey, ez, an, aV, eA, eB, kt, ku int32
	var kv, kw, kx, ky, kz, af, eC, eD, eE, eF, eG, eH, eI, eJ, eK, ck int32
	var cl, eL, kA, eM, kB, eN, eO, eP, kC, kD, T, kE, kF, cm, cn, eQ int32
	var eR, eS, eT, co, aW, eU, eV, kG, t, eW, eX, kH, kI, kJ, kK, eY int32
	var eZ, e0, e1, e2, aX, kL, kM, kN, kO, e3, kP, kQ, e4, e5, e6, kR int32
	var kS, U, kT, kU, cp, cq, e7, e8, e9, fa, cr, aY, fb, fc, kV, u int32
	var fd, fe, kW, kX, kY, kZ, ff, fg, fh, fi, fj, k0, k1, fk, k2, k3 int32
	var fl, cs, aZ, fm, k4, k5, fn, fo, br, k6, fp, fq, fr, fs, ft, fu int32
	var h, fv, fw, bs, fx, ct, V, bt, ao, k, k7, k8, fy, k9, cu, fz int32
	var cv, fA, cw, fB, cx, fC, fD, cy, cz, fE, fF, cA, fG, la, o, fH int32
	var lb, cB, lc, a0, fI, fJ, ld, le, lf, fK, lg, lh, li, fL, C, lj int32
	var lk, a1, a2, fM, fN, cC, cD, fO, fP, bu, W, ag, bv, ll, lm, ap int32
	var fQ, fR, fS, fT, a3, ln, lo, a4, a5, fU, fV, cE, cF, fW, fX, bw int32
	var D, X, bx, lp, lq, lr, ls, lt, ah, fY, l, fZ, f0, f1, f2, f3 int32
	var f4, f5, f6, f7, lu, lv, f8, f9, ga, gb, by, gc, lw, gd, lx, cG int32
	var ge, gf, gg, gh, Y, Z, bz, ly, lz, gi, lA, cH, gj, cI, gk, cJ int32
	var gl, cK, gm, gn, lB, lC, lD, ai, bA, bB, gp, gq, gr, gs, gt, gu int32
	var lE, gv, aq, gw, gx, gy, bC, gz, gA, gB, lF, cL, lG, a6, gC, gD int32
	var lH, lI, lJ, gE, E, lK, gF, lL, gG, lM, lN, p, gH, gI, gJ, gK int32
	var lO, lP, lQ, lR, gL, gM, gN, cM, gO, gP, gQ, bD, gR, gS, cN, cO int32
	var cP, gT, gU, lS, lT, aa, lU, lV, cQ, cR, gV, gW, gX, gY, gZ, cS int32
	var a7, g0, lW, v, g1, g2, lX, lY, lZ, l3, g3, g4, g5, g6, g7, g8 int32
	var l4, l5, ab, l6, l7, cT, cU, g9, ha, hb, hc, bE, ar, hd, he, l8 int32
	var l9, ma, mb, mc, md, aj, hf, a8, hg, hh, hi, hj, hk, hl, hm, hn int32
	var ho, hp, cV, hq, hr, hs, me, mf, ac, mg, mh, cW, cX, ht, hu, hv int32
	var hw, as, bF, hx, hy, mi, mj, mk, ml, mm, mn, ak, hz, a9, hA, hB int32
	var hC, hD, hE, hF, hG, hH, hI, hJ, cY, hK, hL, hM, hN, hO, hP, hQ int32
	var hR, hS, mo, hT, mp, mq, hU, ba, mr, ms, mt, mu, hV, hW, mv, mw int32
	var F, mx, my, ad, mz, mA, cZ, c0, hX, hY, hZ, h0, h1, bb, c1, h2 int32
	var mB, mC, bc, h3, h4, mD, mE, c2, c3, h5, h6, h7, h8, bd, c4, h9 int32
	var ia, mF, w, ib, ic, id, ie, mG, mH, mI, mJ, ig, ih, mK, mL, x int32
	var ii, mM, mN, ae, mO, mP, c5, c6, ij, ik, il, im, c7, in, be, io int32
	var mQ, mR, bf, ip, iq, mS, mT, c8, c9, ir, is, it, iu, iv, da, bg int32
	var iw, mU, y, ix, iy, iz, iA, mV, mW, mX, mY, iB, iC, G, H, I int32
	var at, au, av, aw, iD, iE, iF, iG, iH, bG, bH, bI, bJ, bK, bL, iI int32
	var iJ, iK, db, iL, mZ, iM, dc, dd, iN, iO, iP, iQ, de, iR, m0, iS int32
	var bM, iT, iU, m1, iV, iW, df, iX, iY, iZ, i0, i1, m2, i2, i3, m3 int32
	var m4, m5, bN, bO, bP, dg, bQ, bR, bS, bT, bU, bV, i4, i5, ax, ay int32
	var az, aA, aB, bh, bi, bj, bk, bl, i6, i7, aC, aD, aE, aF, aG, aH int32
	var aI, bW, bX, bY, bZ, b0, b1, b2, i8, i9, J, K, L, N, O, P int32
	var ja, jb, jc, jd, d, f, e, g, m6, je, q, z, b3, m7, bm, bn int32
	_, _, _ = jH, jK, m5
	bo = 0
	jf = m.G0
	b = jf - 80
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bo
	jg = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch jg {
	case 0:
		goto bn
	case 1:
		goto bo
	case 2:
		goto bp
	case 3:
		goto bq
	case 4:
		goto br
	case 5:
		goto bs
	default:
		bm = b
		bn = bo
	}
i:
	m.G0 = bm + 80
	return bn
o:
	m7 = *(*int32)(unsafe.Add(a, uint32(b3)+76))
	bm = b3
	bn = m7
	goto i
b:
	*(*int32)(unsafe.Add(a, uint32(q)+56)) = -1
	Fn9308(m, q)
	a = m.M
	b3 = z
	goto o
a:
	m6 = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if m6 == 0 {
		q = d
		z = e
		goto b
	}
	je = m.G1
	Fn9465(m)
	a = m.M
	Fn9297(m, je+80916, g, je+3054)
	a = m.M
	q = d
	z = e
	goto b
e:
	if P == 0 {
		goto p
	}
	ja = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ja {
		goto p
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = jb
	if jb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
p:
	if L == 0 {
		d = J
		f = K
		e = N
		g = O
		goto a
	}
	jc = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < jc {
		d = J
		f = K
		e = N
		g = O
		goto a
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = jd
	if jd != 0 {
		d = J
		f = K
		e = N
		g = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	d = J
	f = K
	e = N
	g = O
	goto a
H:
	i8 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < i8 {
		J = bW
		K = bX
		L = bY
		N = bZ
		O = b0
		P = b1
		goto e
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = i9
	if i9 != 0 {
		J = bW
		K = bX
		L = bY
		N = bZ
		O = b0
		P = b1
		goto e
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	J = bW
	K = bX
	L = bY
	N = bZ
	O = b0
	P = b1
	goto e
g:
	if aI == 0 {
		J = aC
		K = aD
		L = aE
		N = aF
		O = aG
		P = aH
		goto e
	}
	bW = aC
	bX = aD
	bY = aE
	bZ = aF
	b0 = aG
	b1 = aH
	b2 = aI
	goto H
q:
	i6 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < i6 {
		aC = l0
		aD = l1
		aE = bh
		aF = b
		aG = bj
		aH = bk
		aI = bl
		goto g
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = i7
	if i7 != 0 {
		aC = l0
		aD = l1
		aE = bh
		aF = b
		aG = bj
		aH = bk
		aI = bl
		goto g
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	aC = l0
	aD = l1
	aE = bh
	aF = b
	aG = bj
	aH = bk
	aI = bl
	goto g
h:
	if ay == 0 {
		aC = l0
		aD = l1
		aE = ax
		aF = b
		aG = az
		aH = aA
		aI = aB
		goto g
	}
	bh = ax
	bi = ay
	bj = az
	bk = aA
	bl = aB
	goto q
I:
	i4 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < i4 {
		ax = bQ
		ay = bR
		az = bS
		aA = bT
		aB = bU
		goto h
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = i5
	if i5 != 0 {
		ax = bQ
		ay = bR
		az = bS
		aA = bT
		aB = bU
		goto h
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	ax = bQ
	ay = bR
	az = bS
	aA = bT
	aB = bU
	goto h
j:
	dg = 0
	bQ = dg
	bR = bN
	bS = bO
	bT = dg
	bU = dg
	bV = bP
	goto I
J:
	iY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < iY {
		goto K
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = iZ
	if iZ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	i0 = 92
	i1 = 0
	m2 = Fn9464(m)
	a = m.M
	if m2 != 0 {
		J = l0
		K = l1
		L = i1
		N = b
		O = i0
		P = Q
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = iX
	i2 = m.G1
	if Q != 0 {
		goto bt
	}
	i3 = 29282
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i2 + i3
	m3 = m.G34
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	m5 = m.Env.PyErr_Format(m, m4, i2+56102, b+32)
	a = m.M
	J = l0
	K = l1
	L = i1
	N = b
	O = i0
	P = Q
	goto e
L:
	df = 0
	bh = df
	bi = F
	bj = 96
	bk = df
	bl = df
	goto q
k:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+76))
	iT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = iT
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	if 1073741823 < iU {
		goto bv
	}
	m1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(m1))) = iU + 1
bv:
	if bM == 0 {
		q = l0
		z = b
		goto b
	}
	iV = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < iV {
		q = l0
		z = b
		goto b
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = iW
	if iW != 0 {
		q = l0
		z = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	q = l0
	z = b
	goto b
M:
	iP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < iP {
		goto N
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = iQ
	if iQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
N:
	if iO == 0 {
		goto k
	}
	de = *(*int32)(unsafe.Add(a, uint32(c)+40))
	iR = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < iR {
		iS = de
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = iR + 1
	m0 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	iS = m0
bw:
	Fn9319(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	bm = b
	bn = iS
	goto i
r:
	iN = 0
	bW = l0
	bX = l1
	bY = iN
	bZ = b
	b0 = dc
	b1 = iN
	b2 = dd
	goto H
O:
	iJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < iJ {
		goto P
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = iK
	if iK != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
P:
	if iI == 0 {
		goto k
	}
	db = *(*int32)(unsafe.Add(a, uint32(c)+40))
	iL = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < iL {
		iM = db
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = iL + 1
	mZ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	iM = mZ
bx:
	Fn9319(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	bm = b
	bn = iM
	goto i
s:
	if bL == 0 {
		ax = bG
		ay = bH
		az = bI
		aA = bJ
		aB = bK
		goto h
	}
	bQ = bG
	bR = bH
	bS = bI
	bT = bJ
	bU = bK
	bV = bL
	goto I
Q:
	bG = iD
	bH = 0
	bI = iE
	bJ = iF
	bK = iG
	bL = iH
	goto s
f:
	iD = at
	iE = au
	iF = av
	iG = 0
	iH = aw
	goto Q
c:
	at = G
	au = H
	av = 0
	aw = I
	goto f
R:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+8))
	mr = m.G26
	if ba == mr {
		goto S
	}
	ms = m.G14
	if ba == ms {
		goto S
	}
	mt = m.G5
	if ba != mt {
		goto by
	}
S:
	mu = m.G26
	hW = base.B2i32(ba == mu)
bz:
	if hW == 0 {
		goto bA
	}
	mv = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[574])))
	F = Fn9289(m, mw)
	a = m.M
	if F != 0 {
		goto bB
	}
	d = l0
	f = l1
	e = b
	g = 96
	goto a
T:
	if hT == 0 {
		goto R
	}
	mp = m.G12
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	hU = 0
	Fn9332(m, mq, hU, hU)
	a = m.M
	d = l0
	f = l1
	e = b
	g = 94
	goto a
d:
	hR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hR
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	if 1073741823 < hS {
		q = l0
		z = b
		goto b
	}
	mo = m.G5
	*(*int32)(unsafe.Add(a, uint32(mo))) = hS + 1
	q = l0
	z = b
	goto b
U:
	m.Env.X_Py_Dealloc(m, hQ)
	a = m.M
	goto d
V:
	ax = 0
	ay = hM
	az = hN
	aA = hO
	aB = hP
	goto h
W:
	if gT == 0 {
		goto X
	}
	gU = 104
	lS = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[575])))
	aa = Fn9289(m, lT)
	a = m.M
	if aa == 0 {
		d = l0
		f = l1
		e = b
		g = gU
		goto a
	}
	lU = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	lV = m.G32
	if lU == lV {
		goto bC
	}
	gZ = b + 52
	cS = 0
	a7 = aa
	g0 = -2147483647
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cS
	lW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lW
	v = Fn9290(m, a7, gZ, g0)
	a = m.M
	Fn9265(m, cS)
	a = m.M
	g1 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < g1 {
		goto Y
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = g2
	if g2 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
Y:
	if v == 0 {
		d = l0
		f = l1
		e = b
		g = gU
		goto a
	}
	lX = m.G26
	if v == lX {
		goto Z
	}
	lY = m.G14
	if v == lY {
		goto Z
	}
	lZ = m.G5
	if v != lZ {
		goto bE
	}
Z:
	l3 = m.G26
	g5 = base.B2i32(v == l3)
bF:
	g6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < g6 {
		goto aa
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = g7
	if g7 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aa:
	if g5 == 0 {
		goto X
	}
	g8 = 105
	l4 = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[576])))
	ab = Fn9289(m, l5)
	a = m.M
	if ab == 0 {
		d = l0
		f = l1
		e = b
		g = g8
		goto a
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	l7 = m.G32
	if l6 == l7 {
		goto bG
	}
	bE = 0
	ar = ab
	hd = b + 48 | 4
	he = -2147483644
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bE
	l8 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l8
	l9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ma = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ma
	mb = *(*int32)(unsafe.Add(a, uint32(c)+20))
	mc = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mc
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = mb
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l9
	md = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[577])))
	if aj == 0 {
		hl = bE
		hm = ar
		goto bI
	}
	hf = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hf {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = hf + 1
bJ:
	a8 = m.Env.PyObject_Vectorcall(m, ar, hd, he, aj)
	a = m.M
	Fn9265(m, bE)
	a = m.M
	hg = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hg {
		goto ab
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hh
	if hh != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ab:
	hi = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hi {
		goto ac
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hj
	if hj != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ac:
	if a8 != 0 {
		goto bK
	}
	hk = 0
	hl = hk
	hm = hk
bI:
	aC = l0
	aD = l1
	aE = 0
	aF = b
	aG = 105
	aH = hl
	aI = hm
	goto g
t:
	at = 0
	au = 127
	av = cP
	aw = h
	goto f
u:
	at = 0
	au = 129
	av = cN
	aw = cO
	goto f
ad:
	ct = ft
	V = fu
	bt = fv
	ao = fw
	k = fx
ae:
	switch ct {
	case 0:
		goto bL
	default:
	}
	if bt != 0 {
		goto bM
	}
	Y = V
	Z = ao
	bz = k
bN:
	ly = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	lz = m.G11
	gi = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if ly != lz {
		goto bO
	}
	if gi <= Z {
		ai = Y
		bA = Z
		bB = bz
		goto l
	}
	lA = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(lA+Z<<2)))
	gj = *(*int32)(unsafe.Add(a, uint32(cH)))
	if gj < 1073741824 {
		cJ = cH
		gl = gj
		goto af
	}
	cK = cH
ag:
	gv = cK
	aq = Y
	gw = 0
	gx = Z + 1
	gy = bz
bP:
	bC = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = gv
	if bC == 0 {
		goto v
	}
	gz = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gz {
		goto v
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gA
	if gA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
v:
	gB = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[578])))
	cL = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[579])))
	lG = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, lF, cL, lG)
	a = m.M
	if a6 == 0 {
		goto bQ
	}
	gC = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gC {
		E = a6
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = gC + 1
	E = a6
ah:
	lK = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[580])))
	lL = *(*int32)(unsafe.Add(a, uint32(E)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(lL)+72))
	if gG == 0 {
		goto bR
	}
	lM = m.T0[gG].(func(*base.Module, int32, int32) int32)(m, E, gF)
	a = m.M
	p = lM
bS:
	gH = 129
	if p == 0 {
		at = E
		au = gH
		av = aq
		aw = h
		goto f
	}
	gI = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gI {
		goto ai
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gJ
	if gJ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ai:
	gK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gK {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = gK + 1
bT:
	lO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lO
	lP = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lP
	lQ = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[581])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = p
	gL = 0
	gM = m.Env.PyObject_VectorcallMethod(m, lR, b+48, int32(-2147483645), gL)
	a = m.M
	gN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gN {
		goto w
	}
	cM = gN + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cM
	if cM != 0 {
		gP = cM
		goto bU
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	gO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gO {
		goto w
	}
	gP = gO
bU:
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gQ
	if gQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	if gM == 0 {
		at = gL
		au = gH
		av = aq
		aw = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aq
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = gw
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = gx
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bs
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = gy
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bD == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	gR = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gR {
		goto x
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gS
	if gS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	bm = b
	bn = gM
	goto i
y:
	ju = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[580])))
	jv = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(jv)+72))
	if dp == 0 {
		goto bV
	}
	jw = m.T0[dp].(func(*base.Module, int32, int32) int32)(m, A, do)
	a = m.M
	n = jw
bW:
	if n != 0 {
		goto bX
	}
	dc = 92
	dd = A
	goto r
bs:
	dm = *(*int32)(unsafe.Add(a, uint32(c)+56))
	dn = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = 0
	if l2 == 0 {
		cN = dm
		cO = dn
		goto u
	}
	jq = *(*int32)(unsafe.Add(a, uint32(c)+72))
	jr = *(*int32)(unsafe.Add(a, uint32(c)+68))
	js = *(*int32)(unsafe.Add(a, uint32(c)+64))
	jt = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ft = 1
	fu = dm
	h = dn
	fv = jq
	fw = jr
	bs = js
	fx = jt
	goto ad
br:
	if l2 != 0 {
		goto d
	}
	d = l0
	f = l1
	e = b
	g = 108
	goto a
bq:
	if l2 != 0 {
		goto d
	}
	d = l0
	f = l1
	e = b
	g = 105
	goto a
bp:
	if l2 != 0 {
		goto k
	}
	d = l0
	f = l1
	e = b
	g = 101
	goto a
bo:
	if l2 != 0 {
		goto k
	}
	d = l0
	f = l1
	e = b
	g = 97
	goto a
bn:
	jh = m.G5
	if l2 == jh {
		goto bY
	}
	dh = 90
	if l2 == 0 {
		d = l0
		f = l1
		e = b
		g = dh
		goto a
	}
	ji = m.G1
	jj = m.G16
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	m.Env.PyErr_SetString(m, jk, ji+38944)
	a = m.M
	d = l0
	f = l1
	e = b
	g = dh
	goto a
bY:
	di = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[578])))
	b4 = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[579])))
	jm = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	aJ = m.Env.X_PyDict_GetItem_KnownHash(m, jl, b4, jm)
	a = m.M
	if aJ == 0 {
		goto bZ
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dj {
		A = aJ
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dj + 1
	A = aJ
	goto y
bZ:
	dk = m.Env.PyErr_Occurred(m)
	a = m.M
	if dk == 0 {
		goto aj
	}
	jn = m.G20
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	jp = m.Env.PyErr_GivenExceptionMatches(m, dk, jo)
	a = m.M
	if jp != 0 {
		goto b0
	}
	d = l0
	f = l1
	e = b
	g = 92
	goto a
aj:
	dl = Fn9304(m, b4)
	a = m.M
	if dl != 0 {
		A = dl
		goto y
	}
	d = l0
	f = l1
	e = b
	g = 92
	goto a
b0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aj
bV:
	jx = m.Env.PyObject_GetAttr(m, A, do)
	a = m.M
	n = jx
	goto bW
bX:
	dq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dq {
		goto ak
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dr
	if dr != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ak:
	ds = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ds {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ds + 1
b1:
	jy = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jy
	jz = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[582])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n
	i = m.Env.PyObject_VectorcallMethod(m, jA, b+48, int32(-2147483646), int32(0))
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dt {
		goto z
	}
	b5 = dt + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b5
	if b5 != 0 {
		dv = b5
		goto b2
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	du = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < du {
		goto z
	}
	dv = du
b2:
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dw
	if dw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
z:
	if i == 0 {
		d = l0
		f = l1
		e = b
		g = 92
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jB = m.G13
	if dx == jB {
		goto b3
	}
	jC = m.G11
	if dx != jC {
		goto b4
	}
	dy = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if dy != 2 {
		aK = dy
		goto al
	}
	dz = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < dA {
		dB = dz
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = dA + 1
	jD = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dB = jD
b5:
	b6 = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(b6)))
	if dC <= 1073741823 {
		dJ = dC
		b9 = b6
		dK = bp
		goto am
	}
	aL = b6
	aM = bp
an:
	dL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dL {
		aO = aL
		al = aM
		goto m
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dM
	if dM == 0 {
		dS = aL
		dT = aM
		dU = i
		goto ao
	}
	aO = aL
	al = aM
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = al
	dV = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[578])))
	cb = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[583])))
	jP = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, jO, cb, jP)
	a = m.M
	if aP == 0 {
		goto b6
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dW {
		B = aP
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = dW + 1
	B = aP
ap:
	jT = *(*int32)(unsafe.Add(a, uint32(B)+4))
	jU = m.G32
	if jT == jU {
		goto b7
	}
	am = 0
	aQ = B
	d3 = b + 52
	d4 = -2147483647
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = am
	jV = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jV
	r = Fn9290(m, aQ, d3, d4)
	a = m.M
	if am == 0 {
		goto A
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < d5 {
		goto A
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = d6
	if d6 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
A:
	d7 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < d7 {
		goto aq
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = d8
	if d8 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aq:
	if r != 0 {
		goto b9
	}
	d = l0
	f = l1
	e = b
	g = 93
	goto a
ao:
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
	aO = dS
	al = dT
	goto m
ca:
	dN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dN {
		goto ar
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dO
	if dO != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ar:
	jL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(jL)+112))
	Q = m.T0[ca].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if Q != 0 {
		goto cb
	}
	iX = 0
	goto J
as:
	bN = 0
	bO = 92
	bP = i
	goto j
b4:
	j = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if j != 0 {
		goto ca
	}
	goto as
am:
	*(*int32)(unsafe.Add(a, uint32(b9))) = dJ + 1
	aL = b9
	aM = dK
	goto an
cc:
	bq = *(*int32)(unsafe.Add(a, uint32(i)+16))
	dH = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < dH {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = dH + 1
cd:
	b8 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	dI = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741824 <= dI {
		aL = b8
		aM = bq
		goto an
	}
	dJ = dI
	b9 = b8
	dK = bq
	goto am
al:
	if aK < 3 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	jE = m.G1
	jF = m.G34
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	jH = m.Env.PyErr_Format(m, jG, jE+107363, b)
	a = m.M
	goto as
b3:
	dD = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if dD == 2 {
		goto cc
	}
	aK = dD
	goto al
ce:
	b7 = 0
	dE = 92
	if aK < b7 {
		bN = b7
		bO = dE
		bP = i
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aK
	dF = m.G1
	if aK == 1 {
		goto cf
	}
	dG = 29282
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dF + dG
	jI = m.G34
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	jK = m.Env.PyErr_Format(m, jJ, dF+56102, b+16)
	a = m.M
	bN = b7
	bO = dE
	bP = i
	goto j
cf:
	dG = 107899
	goto cg
cb:
	aN = m.T0[ca].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if aN == 0 {
		iX = 1
		goto J
	}
	dP = 0
	jM = m.T0[ca].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	jN = Fn9461(m, jM, 2)
	a = m.M
	if !(dP <= jN) {
		bh = dP
		bi = aN
		bj = 92
		bk = Q
		bl = j
		goto q
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dQ {
		aO = aN
		al = Q
		goto m
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dR
	if dR != 0 {
		aO = aN
		al = Q
		goto m
	}
	dS = aN
	dT = Q
	dU = j
	goto ao
b6:
	dX = m.Env.PyErr_Occurred(m)
	a = m.M
	if dX == 0 {
		goto at
	}
	jQ = m.G20
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	jS = m.Env.PyErr_GivenExceptionMatches(m, dX, jR)
	a = m.M
	if jS != 0 {
		goto ch
	}
	d = l0
	f = l1
	e = b
	g = 93
	goto a
at:
	dY = Fn9304(m, cb)
	a = m.M
	if dY != 0 {
		B = dY
		goto ap
	}
	d = l0
	f = l1
	e = b
	g = 93
	goto a
ch:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto at
b7:
	cc = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(B)+12))
	dZ = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < dZ {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = dZ + 1
ci:
	d0 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < d0 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = d0 + 1
cj:
	d1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d1 {
		goto au
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = d2
	if d2 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
au:
	am = cd
	aQ = cc
	d3 = b + 48
	d4 = 2
	goto b8
b9:
	jW = m.G26
	if r == jW {
		goto av
	}
	jX = m.G14
	if r == jX {
		goto av
	}
	jY = m.G5
	if r != jY {
		goto ck
	}
av:
	jZ = m.G26
	eb = base.B2i32(r == jZ)
cl:
	ec = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ec {
		goto aw
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ed
	if ed != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aw:
	if eb != 0 {
		goto cm
	}
	j0 = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[584])))
	if j1 == 0 {
		goto R
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	j2 = m.G26
	if aR == j2 {
		goto ax
	}
	j3 = m.G14
	if aR == j3 {
		goto ax
	}
	j4 = m.G5
	if aR != j4 {
		goto cn
	}
ax:
	j5 = m.G26
	hT = base.B2i32(aR == j5)
	goto T
ck:
	d9 = 0
	ea = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if d9 <= ea {
		eb = ea
		goto cl
	}
	G = d9
	H = 93
	I = r
	goto c
cm:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j6 = m.G26
	if aS == j6 {
		goto ay
	}
	j7 = m.G14
	if aS == j7 {
		goto ay
	}
	j8 = m.G5
	if aS != j8 {
		goto co
	}
ay:
	j9 = m.G26
	eg = base.B2i32(aS == j9)
cp:
	if eg != 0 {
		goto cq
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ka = m.G26
	if aT == ka {
		goto az
	}
	kb = m.G14
	if aT == kb {
		goto az
	}
	kc = m.G5
	if aT != kc {
		goto cr
	}
az:
	kd = m.G26
	gT = base.B2i32(aT == kd)
	goto W
cn:
	ee = m.Env.PyObject_IsTrue(m, aR)
	a = m.M
	if 0 <= ee {
		hT = ee
		goto T
	}
	d = l0
	f = l1
	e = b
	g = 94
	goto a
co:
	ef = m.Env.PyObject_IsTrue(m, aS)
	a = m.M
	if 0 <= ef {
		eg = ef
		goto cp
	}
	d = l0
	f = l1
	e = b
	g = 103
	goto a
cq:
	ce = 114
	ke = *(*int32)(unsafe.Add(a, uint32(c)+16))
	kf = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ei = Fn9462(m, ke, kf)
	a = m.M
	if ei < 0 {
		d = l0
		f = l1
		e = b
		g = ce
		goto a
	}
	if ei == 0 {
		goto aA
	}
	kg = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[583])))
	R = Fn9289(m, kh)
	a = m.M
	if R == 0 {
		d = l0
		f = l1
		e = b
		g = ce
		goto a
	}
	ki = *(*int32)(unsafe.Add(a, uint32(R)+4))
	kj = m.G32
	if ki == kj {
		goto cs
	}
	ch = 0
	aU = R
	en = b + 52
	eo = -2147483647
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ch
	kk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kk
	s = Fn9290(m, aU, en, eo)
	a = m.M
	Fn9265(m, ch)
	a = m.M
	ep = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ep {
		goto aB
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eq
	if eq != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aB:
	if s == 0 {
		d = l0
		f = l1
		e = b
		g = ce
		goto a
	}
	kl = m.G26
	if s == kl {
		goto aC
	}
	km = m.G14
	if s == km {
		goto aC
	}
	kn = m.G5
	if s != kn {
		goto cu
	}
aC:
	ko = m.G26
	et = base.B2i32(s == ko)
cv:
	eu = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eu {
		goto aD
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ev
	if ev != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aD:
	if et == 0 {
		goto aA
	}
	kp = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[585])))
	S = Fn9289(m, kq)
	a = m.M
	if S != 0 {
		goto cw
	}
	d = l0
	f = l1
	e = b
	g = 115
	goto a
cr:
	eh = m.Env.PyObject_IsTrue(m, aT)
	a = m.M
	if 0 <= eh {
		gT = eh
		goto W
	}
	d = l0
	f = l1
	e = b
	g = 104
	goto a
aE:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = eN
	eP = 119
	kC = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[583])))
	T = Fn9289(m, kD)
	a = m.M
	if T == 0 {
		d = l0
		f = l1
		e = b
		g = eP
		goto a
	}
	kE = *(*int32)(unsafe.Add(a, uint32(T)+4))
	kF = m.G32
	if kE == kF {
		goto cx
	}
	co = 0
	aW = T
	eU = b + 52
	eV = -2147483647
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = co
	kG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kG
	t = Fn9290(m, aW, eU, eV)
	a = m.M
	Fn9265(m, co)
	a = m.M
	eW = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eW {
		goto aF
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eX
	if eX != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aF:
	if t == 0 {
		d = l0
		f = l1
		e = b
		g = eP
		goto a
	}
	kH = m.G26
	if t == kH {
		goto aG
	}
	kI = m.G14
	if t == kI {
		goto aG
	}
	kJ = m.G5
	if t != kJ {
		goto cz
	}
aG:
	kK = m.G26
	e0 = base.B2i32(t == kK)
cA:
	e1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < e1 {
		goto aH
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = e2
	if e2 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aH:
	if e0 == 0 {
		goto cB
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+44))
	kL = m.G26
	if aX == kL {
		goto aI
	}
	kM = m.G14
	if aX == kM {
		goto aI
	}
	kN = m.G5
	if aX != kN {
		goto cC
	}
aI:
	kO = m.G26
	e5 = base.B2i32(aX == kO)
cD:
	if e5 == 0 {
		goto aJ
	}
	e6 = 120
	kR = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[575])))
	U = Fn9289(m, kS)
	a = m.M
	if U == 0 {
		d = l0
		f = l1
		e = b
		g = e6
		goto a
	}
	kT = *(*int32)(unsafe.Add(a, uint32(U)+4))
	kU = m.G32
	if kT == kU {
		goto cE
	}
	cr = 0
	aY = U
	fb = b + 52
	fc = -2147483647
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cr
	kV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kV
	u = Fn9290(m, aY, fb, fc)
	a = m.M
	Fn9265(m, cr)
	a = m.M
	fd = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fd {
		goto aK
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fe
	if fe != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aK:
	if u == 0 {
		d = l0
		f = l1
		e = b
		g = e6
		goto a
	}
	kW = m.G26
	if u == kW {
		goto aL
	}
	kX = m.G14
	if u == kX {
		goto aL
	}
	kY = m.G5
	if u != kY {
		goto cG
	}
aL:
	kZ = m.G26
	fh = base.B2i32(u == kZ)
cH:
	fi = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fi {
		goto aM
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fj
	if fj != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aM:
	if fh == 0 {
		goto aJ
	}
	k0 = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[576])))
	fk = Fn9289(m, k1)
	a = m.M
	if fk != 0 {
		cs = fk
		goto B
	}
	d = l0
	f = l1
	e = b
	g = 121
	goto a
aA:
	ck = m.Env.PyList_New(m, int32(1))
	a = m.M
	if ck != 0 {
		goto cI
	}
	d = l0
	f = l1
	e = b
	g = 118
	goto a
cs:
	cf = *(*int32)(unsafe.Add(a, uint32(R)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(R)+12))
	ej = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ej {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = ej + 1
cJ:
	ek = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < ek {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = ek + 1
cK:
	el = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < el {
		goto aN
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = em
	if em != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aN:
	ch = cg
	aU = cf
	en = b + 48
	eo = 2
	goto ct
cu:
	er = 0
	es = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if er <= es {
		et = es
		goto cv
	}
	G = er
	H = 114
	I = s
	goto c
cw:
	kr = *(*int32)(unsafe.Add(a, uint32(S)+4))
	ks = m.G32
	if kr == ks {
		goto cL
	}
	an = S
	aV = 0
	eA = b + 48 | 4
	eB = -2147483643
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aV
	kt = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ku = *(*int32)(unsafe.Add(a, uint32(c)+16))
	kv = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kv
	kw = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kw
	kx = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = kx
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ku
	ky = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ky
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = kt
	kz = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[577])))
	if af == 0 {
		eJ = an
		eK = aV
		goto cN
	}
	eC = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eC {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = eC + 1
cO:
	eD = m.Env.PyObject_Vectorcall(m, an, eA, eB, af)
	a = m.M
	Fn9265(m, aV)
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eE {
		goto aO
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eF
	if eF != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aO:
	eG = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eG {
		goto aP
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = eH
	if eH != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aP:
	if eD != 0 {
		eN = eD
		eO = aV
		goto aE
	}
	eI = 0
	eJ = eI
	eK = eI
cN:
	hM = eJ
	hN = 115
	hO = eK
	hP = 0
	goto V
cL:
	ci = *(*int32)(unsafe.Add(a, uint32(S)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(S)+12))
	ew = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < ew {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = ew + 1
cP:
	ex = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < ex {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = ex + 1
cQ:
	ey = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ey {
		goto aQ
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ez
	if ez != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aQ:
	an = ci
	aV = cj
	eA = b + 48
	eB = 6
	goto cM
cI:
	cl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eL = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < eL {
		eM = cl
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = eL + 1
	kA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eM = kA
cR:
	kB = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	*(*int32)(unsafe.Add(a, uint32(kB))) = eM
	eN = ck
	eO = al
	goto aE
cx:
	cm = *(*int32)(unsafe.Add(a, uint32(T)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(T)+12))
	eQ = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < eQ {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = eQ + 1
cS:
	eR = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < eR {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = eR + 1
cT:
	eS = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eS {
		goto aR
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eT
	if eT != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aR:
	co = cn
	aW = cm
	eU = b + 48
	eV = 2
	goto cy
cz:
	eY = 0
	eZ = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if eY <= eZ {
		e0 = eZ
		goto cA
	}
	G = eY
	H = 119
	I = t
	goto c
B:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cs
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fm = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	k4 = m.G11
	if fm == k4 {
		goto cU
	}
	k5 = m.G13
	if fm != k5 {
		goto cV
	}
cU:
	fn = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fn {
		fo = 0
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fn + 1
	fo = 0
cW:
	fq = aZ
	fr = fo
	fs = 0
cX:
	ft = 0
	fu = eO
	h = fq
	fv = bo
	fw = bo
	bs = fr
	fx = fs
	goto ad
cB:
	kP = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[586])))
	e4 = Fn9289(m, kQ)
	a = m.M
	if e4 != 0 {
		cs = e4
		goto B
	}
	d = l0
	f = l1
	e = b
	g = 125
	goto a
cC:
	e3 = m.Env.PyObject_IsTrue(m, aX)
	a = m.M
	if 0 <= e3 {
		e5 = e3
		goto cD
	}
	d = l0
	f = l1
	e = b
	g = 120
	goto a
aJ:
	k2 = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[587])))
	fl = Fn9289(m, k3)
	a = m.M
	if fl != 0 {
		cs = fl
		goto B
	}
	d = l0
	f = l1
	e = b
	g = 123
	goto a
cE:
	cp = *(*int32)(unsafe.Add(a, uint32(U)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(U)+12))
	e7 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < e7 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = e7 + 1
cY:
	e8 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < e8 {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = e8 + 1
cZ:
	e9 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < e9 {
		goto aS
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fa
	if fa != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aS:
	cr = cq
	aY = cp
	fb = b + 48
	fc = 2
	goto cF
cG:
	ff = 0
	fg = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if ff <= fg {
		fh = fg
		goto cH
	}
	G = ff
	H = 120
	I = u
	goto c
cV:
	br = m.Env.PyObject_GetIter(m, aZ)
	a = m.M
	if br == 0 {
		d = l0
		f = l1
		e = b
		g = 126
		goto a
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(br)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(k6)+112))
	if fp != 0 {
		fq = br
		fr = fp
		fs = -1
		goto cX
	}
	bN = 0
	bO = 126
	bP = br
	goto j
C:
	ct = 0
	V = ai
	ao = bA
	k = bB
	goto ae
n:
	gr = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gr {
		goto aT
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gs
	if gs != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aT:
	gt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < gu {
		q = l0
		z = b
		goto b
	}
	lE = m.G5
	*(*int32)(unsafe.Add(a, uint32(lE))) = gu + 1
	q = l0
	z = b
	goto b
c0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
l:
	gp = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gp {
		goto C
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gq
	if gq != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto C
bM:
	gm = m.T0[bt].(func(*base.Module, int32) int32)(m, V)
	a = m.M
	if gm != 0 {
		gv = gm
		aq = V
		gw = bt
		gx = ao
		gy = k
		goto bP
	}
	gn = m.Env.PyErr_Occurred(m)
	a = m.M
	if gn == 0 {
		ai = V
		bA = ao
		bB = k
		goto l
	}
	lB = m.G15
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	lD = Fn9321(m, gn, lC)
	a = m.M
	if lD == 0 {
		cP = V
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	ai = V
	bA = ao
	bB = k
	goto l
bL:
	if bs != 0 {
		goto c1
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	k8 = m.G11
	fy = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if k7 != k8 {
		goto c2
	}
	if fy <= k {
		goto n
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(k9+k<<2)))
	fz = *(*int32)(unsafe.Add(a, uint32(cu)))
	if fz < 1073741824 {
		cw = cu
		fB = fz
		goto aU
	}
	cx = cu
aV:
	fD = cx
	cy = k + 1
c3:
	cz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < fE {
		goto aW
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = fF
	if fF != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
aW:
	cA = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fG = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < fG {
		o = cA
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = fG + 1
	la = *(*int32)(unsafe.Add(a, uint32(c)+28))
	o = la
c4:
	fH = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[578])))
	cB = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[588])))
	lc = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	a0 = m.Env.X_PyDict_GetItem_KnownHash(m, lb, cB, lc)
	a = m.M
	if a0 == 0 {
		goto c5
	}
	fI = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fI {
		C = a0
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = fI + 1
	C = a0
aX:
	lj = *(*int32)(unsafe.Add(a, uint32(C)+4))
	lk = m.G32
	if lj == lk {
		goto c6
	}
	bu = -2147483646
	W = 0
	ag = C
	bv = b + 52
D:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = W
	ll = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ll
	lm = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lm
	ap = Fn9290(m, ag, bv, bu)
	a = m.M
	if W == 0 {
		goto E
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fQ {
		goto E
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fR
	if fR != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
E:
	fS = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fS {
		goto aY
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fT
	if fT != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aY:
	a3 = 127
	if ap != 0 {
		goto c7
	}
	at = 0
	au = a3
	av = o
	aw = h
	goto f
c5:
	fK = m.Env.PyErr_Occurred(m)
	a = m.M
	if fK == 0 {
		goto c8
	}
	lg = m.G20
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	li = m.Env.PyErr_GivenExceptionMatches(m, fK, lh)
	a = m.M
	if li == 0 {
		cP = o
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c8:
	fL = Fn9304(m, cB)
	a = m.M
	if fL == 0 {
		cP = o
		goto t
	}
	C = fL
	goto aX
c9:
	fJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if fJ == 0 {
		goto n
	}
	ld = m.G15
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	lf = Fn9321(m, fJ, le)
	a = m.M
	if lf != 0 {
		goto c0
	}
	G = 0
	H = 126
	I = h
	goto c
c1:
	fC = m.T0[bs].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if fC == 0 {
		goto c9
	}
	fD = fC
	cy = k
	goto c3
aU:
	*(*int32)(unsafe.Add(a, uint32(cw))) = fB + 1
	cx = cw
	goto aV
c2:
	if fy <= k {
		goto n
	}
	cv = *(*int32)(unsafe.Add(a, uint32(h+k<<2+16)))
	fA = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < fA {
		cx = cv
		goto aV
	}
	cw = cv
	fB = fA
	goto aU
c6:
	a1 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	fM = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fM {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = fM + 1
da:
	fN = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fN {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = fN + 1
db:
	cC = 3
	cD = b + 48
	fO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fO {
		bu = cC
		W = a2
		ag = a1
		bv = cD
		goto D
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fP
	if fP != 0 {
		bu = cC
		W = a2
		ag = a1
		bv = cD
		goto D
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	bu = cC
	W = a2
	ag = a1
	bv = cD
	goto D
c7:
	ln = *(*int32)(unsafe.Add(a, uint32(o)+4))
	lo = m.G32
	if ln == lo {
		goto dc
	}
	bw = -2147483644
	D = 0
	X = o
	bx = b + 48 | 4
F:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = D
	lp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	lq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = lq
	lr = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ls = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ls
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = lr
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lp
	lt = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[577])))
	if ah != 0 {
		goto dd
	}
	iD = ap
	iE = a3
	iF = X
	iG = D
	iH = h
	goto Q
dc:
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	fU = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fU {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = fU + 1
de:
	fV = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fV {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = fV + 1
df:
	cE = 5
	cF = b + 48
	fW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fW {
		bw = cE
		D = a5
		X = a4
		bx = cF
		goto F
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fX
	if fX != 0 {
		bw = cE
		D = a5
		X = a4
		bx = cF
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	bw = cE
	D = a5
	X = a4
	bx = cF
	goto F
dd:
	fY = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fY {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = fY + 1
dg:
	l = m.Env.PyObject_Vectorcall(m, X, bx, bw, ah)
	a = m.M
	if D == 0 {
		goto G
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fZ {
		goto G
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = f0
	if f0 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
G:
	f1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < f1 {
		goto aZ
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = f2
	if f2 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aZ:
	f3 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < f3 {
		goto a0
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = f4
	if f4 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
a0:
	f5 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < f5 {
		goto a1
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = f6
	if f6 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
a1:
	if l == 0 {
		G = 0
		H = a3
		I = h
		goto c
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	lu = m.G11
	if f7 == lu {
		goto dh
	}
	lv = m.G13
	if f7 != lv {
		goto di
	}
dh:
	f8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if f8 <= 1073741823 {
		goto dj
	}
	Y = l
	Z = 0
	bz = cy
	goto bN
a2:
	if 1073741823 < cG {
		goto a3
	}
	gh = cG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gh
	if gh != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
a3:
	ct = 1
	V = ge
	bt = gf
	ao = gg
	k = cy
	goto ae
di:
	gb = 0
	by = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if by != 0 {
		goto dk
	}
	gc = 0
	bG = gb
	bH = l
	bI = a3
	bJ = gc
	bK = gc
	bL = h
	goto s
dj:
	f9 = f8 + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = f9
	ga = 0
	cG = f9
	ge = l
	gf = ga
	gg = ga
	goto a2
dk:
	lw = *(*int32)(unsafe.Add(a, uint32(by)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(lw)+112))
	if gd == 0 {
		bG = gb
		bH = l
		bI = a3
		bJ = by
		bK = 0
		bL = h
		goto s
	}
	lx = *(*int32)(unsafe.Add(a, uint32(l)))
	cG = lx
	ge = by
	gf = gd
	gg = -1
	goto a2
af:
	*(*int32)(unsafe.Add(a, uint32(cJ))) = gl + 1
	cK = cJ
	goto ag
bO:
	if gi <= Z {
		ai = Y
		bA = Z
		bB = bz
		goto l
	}
	cI = *(*int32)(unsafe.Add(a, uint32(Y+Z<<2+16)))
	gk = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < gk {
		cK = cI
		goto ag
	}
	cJ = cI
	gl = gk
	goto af
bQ:
	gD = m.Env.PyErr_Occurred(m)
	a = m.M
	if gD == 0 {
		goto dl
	}
	lH = m.G20
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	lJ = m.Env.PyErr_GivenExceptionMatches(m, gD, lI)
	a = m.M
	if lJ == 0 {
		cN = aq
		cO = h
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dl:
	gE = Fn9304(m, cL)
	a = m.M
	if gE == 0 {
		cN = aq
		cO = h
		goto u
	}
	E = gE
	goto ah
bR:
	lN = m.Env.PyObject_GetAttr(m, E, gF)
	a = m.M
	p = lN
	goto bS
X:
	hs = 108
	me = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[587])))
	ac = Fn9289(m, mf)
	a = m.M
	if ac == 0 {
		d = l0
		f = l1
		e = b
		g = hs
		goto a
	}
	mg = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	mh = m.G32
	if mg == mh {
		goto dm
	}
	as = ac
	bF = 0
	hx = b + 48 | 4
	hy = -2147483644
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bF
	mi = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mi
	mj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	mk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = mk
	ml = *(*int32)(unsafe.Add(a, uint32(c)+20))
	mm = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mm
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ml
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mj
	mn = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[577])))
	if ak == 0 {
		hF = as
		hG = bF
		goto do
	}
	hz = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hz {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = hz + 1
dp:
	a9 = m.Env.PyObject_Vectorcall(m, as, hx, hy, ak)
	a = m.M
	Fn9265(m, bF)
	a = m.M
	hA = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hA {
		goto a4
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hB
	if hB != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
a4:
	hC = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hC {
		goto a5
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hD
	if hD != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
a5:
	if a9 != 0 {
		goto dq
	}
	hE = 0
	hF = hE
	hG = hE
do:
	hM = hF
	hN = 108
	hO = 0
	hP = hG
	goto V
bC:
	cQ = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	gV = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < gV {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = gV + 1
dr:
	gW = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < gW {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = gW + 1
ds:
	gX = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gX {
		goto a6
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gY
	if gY != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
a6:
	gZ = b + 48
	cS = cR
	a7 = cQ
	g0 = 2
	goto bD
bE:
	g3 = 0
	g4 = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if g3 <= g4 {
		g5 = g4
		goto bF
	}
	G = g3
	H = 104
	I = v
	goto c
bG:
	cT = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	g9 = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < g9 {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = g9 + 1
dt:
	ha = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < ha {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = ha + 1
du:
	hb = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < hb {
		goto a7
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = hc
	if hc != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
a7:
	bE = cU
	ar = cT
	hd = b + 48
	he = 5
	goto bH
bK:
	hn = Fn9463(m, l0, a8, b+76)
	a = m.M
	ho = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ho {
		goto a8
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = hp
	if hp != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
a8:
	if hn == 1 {
		goto dv
	}
	if hn != 0 {
		d = l0
		f = l1
		e = b
		g = g8
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(b)+76))
	hq = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < hq {
		goto d
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = hr
	if hr != 0 {
		goto d
	}
	hQ = cV
	goto U
dv:
	Fn9319(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	b3 = b
	goto o
dm:
	cW = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ht = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < ht {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = ht + 1
dw:
	hu = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < hu {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = hu + 1
dx:
	hv = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < hv {
		goto a9
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = hw
	if hw != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
a9:
	as = cW
	bF = cX
	hx = b + 48
	hy = 5
	goto dn
dq:
	hH = Fn9463(m, l0, a9, b+76)
	a = m.M
	hI = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < hI {
		goto ba
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = hJ
	if hJ != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
ba:
	if hH == 1 {
		goto dy
	}
	if hH != 0 {
		d = l0
		f = l1
		e = b
		g = hs
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b)+76))
	hK = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < hK {
		goto d
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = hL
	if hL == 0 {
		hQ = cY
		goto U
	}
	goto d
dy:
	Fn9319(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	b3 = b
	goto o
by:
	hV = m.Env.PyObject_IsTrue(m, ba)
	a = m.M
	if 0 <= hV {
		hW = hV
		goto bz
	}
	d = l0
	f = l1
	e = b
	g = 95
	goto a
bA:
	mK = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[589])))
	x = Fn9289(m, mL)
	a = m.M
	if x != 0 {
		goto dz
	}
	d = l0
	f = l1
	e = b
	g = 100
	goto a
bB:
	mx = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[588])))
	ad = Fn9289(m, my)
	a = m.M
	if ad == 0 {
		goto L
	}
	mz = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	mA = m.G32
	if mz == mA {
		goto dA
	}
	h1 = b + 52
	bb = ad
	c1 = 0
	h2 = -2147483646
dB:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c1
	mB = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mB
	mC = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mC
	bc = Fn9290(m, bb, h1, h2)
	a = m.M
	Fn9265(m, c1)
	a = m.M
	h3 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < h3 {
		goto bb
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = h4
	if h4 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bb:
	if bc == 0 {
		goto L
	}
	mD = *(*int32)(unsafe.Add(a, uint32(F)+4))
	mE = m.G32
	if mD == mE {
		goto dC
	}
	bd = F
	c4 = 0
	h9 = b + 52
	ia = -2147483646
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c4
	mF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mF
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bc
	w = Fn9290(m, bd, h9, ia)
	a = m.M
	Fn9265(m, c4)
	a = m.M
	ib = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ib {
		goto bc
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = ic
	if ic != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bc:
	id = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < id {
		goto bd
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = ie
	if ie != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bd:
	if w != 0 {
		goto dE
	}
	d = l0
	f = l1
	e = b
	g = 96
	goto a
dA:
	cZ = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	hX = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < hX {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = hX + 1
dF:
	hY = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < hY {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = hY + 1
dG:
	hZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hZ {
		goto be
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = h0
	if h0 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
be:
	h1 = b + 48
	bb = cZ
	c1 = c0
	h2 = 3
	goto dB
dC:
	c2 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	h5 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < h5 {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = h5 + 1
dH:
	h6 = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < h6 {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = h6 + 1
dI:
	h7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < h7 {
		goto bf
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = h8
	if h8 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bf:
	bd = c2
	c4 = c3
	h9 = b + 48
	ia = 3
	goto dD
dE:
	mG = m.G26
	if w == mG {
		goto bg
	}
	mH = m.G14
	if w == mH {
		goto bg
	}
	mI = m.G5
	if w != mI {
		goto dJ
	}
bg:
	mJ = m.G26
	iO = base.B2i32(w == mJ)
	goto M
dJ:
	ig = 0
	ih = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if ig <= ih {
		iO = ih
		goto M
	}
	G = ig
	H = 96
	I = w
	goto c
dz:
	ii = 100
	mM = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[588])))
	ae = Fn9289(m, mN)
	a = m.M
	if ae == 0 {
		dc = ii
		dd = x
		goto r
	}
	mO = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	mP = m.G32
	if mO == mP {
		goto dK
	}
	c7 = 0
	in = b + 52
	be = ae
	io = -2147483646
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c7
	mQ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mQ
	mR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mR
	bf = Fn9290(m, be, in, io)
	a = m.M
	Fn9265(m, c7)
	a = m.M
	ip = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ip {
		goto bh
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = iq
	if iq != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bh:
	if bf == 0 {
		dc = ii
		dd = x
		goto r
	}
	mS = *(*int32)(unsafe.Add(a, uint32(x)+4))
	mT = m.G32
	if mS == mT {
		goto dM
	}
	iv = b + 52
	da = 0
	bg = x
	iw = -2147483646
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = da
	mU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mU
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bf
	y = Fn9290(m, bg, iv, iw)
	a = m.M
	Fn9265(m, da)
	a = m.M
	ix = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ix {
		goto bi
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = iy
	if iy != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bi:
	iz = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < iz {
		goto bj
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = iA
	if iA != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bj:
	if y != 0 {
		goto dO
	}
	d = l0
	f = l1
	e = b
	g = 100
	goto a
dK:
	c5 = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	ij = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < ij {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = ij + 1
dP:
	ik = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < ik {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = ik + 1
dQ:
	il = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < il {
		goto bk
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = im
	if im != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bk:
	c7 = c6
	in = b + 48
	be = c5
	io = 3
	goto dL
dM:
	c8 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	ir = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < ir {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = ir + 1
dR:
	is = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < is {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = is + 1
dS:
	it = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < it {
		goto bl
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = iu
	if iu != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bl:
	iv = b + 48
	da = c9
	bg = c8
	iw = 3
	goto dN
dO:
	mV = m.G26
	if y == mV {
		goto bm
	}
	mW = m.G14
	if y == mW {
		goto bm
	}
	mX = m.G5
	if y != mX {
		goto dT
	}
bm:
	mY = m.G26
	iI = base.B2i32(y == mY)
	goto O
dT:
	iB = 0
	iC = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if iB <= iC {
		iI = iC
		goto O
	}
	G = iB
	H = 100
	I = y
	goto c
bt:
	i3 = 107899
	goto bu
}
func Fn10250(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var db, iF, b, iG, b1, b2, dc, b3, iH, iI, Y, bo, iJ, iK, iL, bp int32
	var dd, j, b4, iM, de, iN, df, iO, bq, iP, iQ, iR, dg, dh, iS, k int32
	var b5, di, dj, dk, dl, iT, b6, iU, aM, dm, dn, iV, iW, iX, do, l int32
	var dp, iY, iZ, ao, b7, dq, dr, ds, i0, i1, i2, i3, i4, i5, i6, i7 int32
	var dt, du, i8, ap, aq, dv, dw, i9, ja, ar, dx, dy, dz, dA, dB, dC int32
	var dD, dE, dF, jb, dG, jc, jd, b8, je, jf, dH, jg, dI, jh, ji, jj int32
	var jk, f, dJ, dK, P, br, aN, dL, as, dM, jl, b9, jm, aO, dN, dO int32
	var jn, jo, jp, dP, ca, aP, dQ, dR, dS, dT, dU, dV, dW, cb, aQ, jq int32
	var jr, Q, js, jt, cc, cd, dX, dY, dZ, d0, d1, aR, ce, d2, ju, jv int32
	var d3, at, d4, d5, au, d6, d7, jw, d8, jx, d9, jy, jz, Z, ea, eb int32
	var jA, jB, ec, ed, ee, cf, av, ef, cg, jC, eg, bs, ch, jD, jE, jF int32
	var eh, ei, jG, jH, aw, ej, ek, el, ci, em, en, jI, cj, aS, jJ, jK int32
	var R, jL, jM, ck, cl, eo, ep, eq, er, es, aT, cm, et, jN, jO, eu int32
	var ax, ev, ew, ay, ex, ey, cn, aU, jP, co, aa, jQ, ez, cp, eA, cq int32
	var eB, jR, ab, o, s, eC, t, eD, jS, eE, jT, jU, jV, jW, aV, jX int32
	var jY, jZ, j0, eF, eG, j1, j2, j3, eH, v, eI, j4, cr, F, eJ, j5 int32
	var eK, w, eL, eM, eN, eO, j6, j7, eP, j8, j9, cs, eQ, eR, eS, eT int32
	var eU, eV, eW, eX, ka, kb, kc, kd, eY, eZ, e0, e1, e2, e3, e4, e5 int32
	var e6, e7, ke, bt, ac, S, kf, e8, kg, kh, ki, kj, kk, ct, e9, cu int32
	var fa, kl, fb, cv, fc, km, kn, cw, fd, ad, ko, cx, ae, kp, fe, cy int32
	var ff, cz, fg, kq, af, p, u, fh, x, fi, kr, fj, ks, kt, ku, kv int32
	var aW, kw, kx, ky, kz, fk, fl, kA, kB, kC, fm, y, fn, kD, fo, G int32
	var fp, fq, fr, fs, kE, kF, kG, cA, ft, kH, kI, aX, fu, fv, fw, fx int32
	var fy, fz, fA, kJ, kK, kL, kM, fB, fC, fD, fE, fF, fG, fH, aY, kN int32
	var ag, T, kO, fI, kP, kQ, kR, kS, kT, cB, fJ, cC, fK, kU, fL, cD int32
	var fM, kV, kW, cE, kX, bu, fN, bv, fO, fP, kY, cF, fQ, kZ, k0, aZ int32
	var fR, bw, fS, fT, fU, fV, fW, fX, fY, bx, fZ, f0, f1, f2, by, f3 int32
	var f4, z, f5, bz, f6, f7, f8, f9, a0, ga, gb, gc, bA, gd, ge, gf int32
	var B, C, D, bB, gg, gh, gi, bC, gj, gk, gl, bD, gm, gn, gp, bE int32
	var gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, c, d, n, e, q, k1 int32
	var gA, k2, k3, k4, k5, k6, cG, k7, k8, k9, la, gB, gC, gD, cH, lb int32
	var lc, a1, gE, gF, gG, gH, bF, ld, le, H, cI, lf, lg, az, a2, gI int32
	var gJ, cJ, cK, gK, gL, a3, ah, bG, bH, gM, aA, gN, gO, cL, bI, gP int32
	var gQ, bJ, lh, cM, ai, li, gR, cN, gS, cO, gT, lj, aB, I, J, gU int32
	var lk, ll, lm, ln, lo, gV, cP, i, gW, gX, lp, lq, gY, gZ, g0, lr int32
	var ls, g1, g2, g3, g4, g5, g6, g7, g8, lt, lu, lv, cQ, g9, ha, lw int32
	var cR, lx, a4, hb, hc, ly, lz, lA, cS, cT, hd, lB, cU, he, lC, cV int32
	var hf, lD, cW, U, lE, lF, aC, aD, hg, hh, cX, cY, hi, hj, V, aj int32
	var bK, bL, hk, aE, hl, hm, hn, ho, hp, cZ, hq, hr, hs, ak, al, bM int32
	var ht, hu, hv, hw, hx, A, E, hy, bN, hz, hA, hB, bO, hC, hD, hE int32
	var hF, lG, am, W, lH, hG, lI, lJ, lK, lL, lM, c0, hH, hI, c1, lN int32
	var hJ, c2, hK, lO, lP, c3, bP, lQ, c4, lR, a5, hL, hM, lS, lT, lU int32
	var hN, K, lV, lW, a6, a7, hO, hP, c5, c6, hQ, hR, X, an, bQ, bR int32
	var hS, a8, hT, hU, hV, hW, bS, c7, hX, hY, r, hZ, bT, h0, h1, h2 int32
	var h3, a9, h4, h5, ba, bb, bc, h6, h7, h8, h9, ia, bd, be, bf, aF int32
	var bg, c8, g, h, c9, ib, ic, id, ie, ig, bU, bV, bW, da, L, N int32
	var O, aG, aH, aI, aJ, aK, bX, ih, ii, bY, ij, ik, il, im, bZ, in int32
	var io, ip, iq, ir, bh, aL, bi, bj, bk, bl, is, it, iu, iv, iw, ix int32
	var iy, iz, b0, iA, iB, iC, bm, bn int32
	var lX, lY, lZ, iD, iE int64
	var l4 float64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = iL, iR, jW, j0, j3, kd, kv, kz, kC, kM, k4, lm, lv
	db = 0
	iF = m.G0
	b = iF - 256
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = db
	iG = m.G1
	lX = *(*int64)(unsafe.Add(a, uint32(iG)+uint32(_consts[590])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = lX
	if l3 == db {
		goto ao
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b1 < 0 {
		goto d
	}
	if b1 == 0 {
		goto ao
	}
	switch l2 {
	case 0:
		goto ap
	case 1:
		goto a9
	default:
	}
ba:
	*(*int32)(unsafe.Add(a, uint32(b+192))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 1
	bq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bq + 15258
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bq + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bq + 107899
	iP = m.G16
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	iR = m.Env.PyErr_Format(m, iQ, bq+107279, b+176)
	a = m.M
d:
	iC = m.G1
	Fn10121(m, iC+15233, 305, iC+1036)
	a = m.M
	bm = 0
	bn = b
k:
	m.G0 = bn + 256
	return bm
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = k
	b5 = 0
	di = 306
	if k != 0 {
		goto bb
	}
	dj = 0
	bU = dj
	bV = dj
	bW = b5
s:
	da = 0
	L = bU
	N = bV
	O = b
	aG = da
	aH = bW
	aI = da
	aJ = di
	aK = da
h:
	bX = *(*int32)(unsafe.Add(a, uint32(O)+252))
	if bX == 0 {
		goto t
	}
	ih = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ih {
		goto t
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = ii
	if ii != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
t:
	bY = *(*int32)(unsafe.Add(a, uint32(O)+248))
	if bY == 0 {
		goto u
	}
	ij = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < ij {
		goto u
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = ik
	if ik != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
u:
	if L == 0 {
		goto v
	}
	il = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < il {
		goto v
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = im
	if im != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
v:
	bZ = *(*int32)(unsafe.Add(a, uint32(O)+244))
	if bZ == 0 {
		goto w
	}
	in = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < in {
		goto w
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = io
	if io != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
w:
	if N == 0 {
		goto x
	}
	ip = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ip {
		goto x
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = iq
	if iq != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
x:
	ir = m.G1
	Fn10121(m, ir+15233, aJ, ir+1036)
	a = m.M
	bh = 0
	aL = O
	bi = aG
	bj = aH
	bk = aI
	bl = aK
bc:
	if bl == 0 {
		goto y
	}
	is = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < is {
		goto y
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = it
	if it != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
y:
	if bk == 0 {
		goto z
	}
	iu = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < iu {
		goto z
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = iv
	if iv != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
z:
	if bi == 0 {
		goto A
	}
	iw = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < iw {
		goto A
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = ix
	if ix != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
A:
	if bj == 0 {
		goto B
	}
	iy = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < iy {
		goto B
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = iz
	if iz != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
B:
	b0 = *(*int32)(unsafe.Add(a, uint32(aL)+228))
	if b0 == 0 {
		bm = bh
		bn = aL
		goto k
	}
	iA = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < iA {
		bm = bh
		bn = aL
		goto k
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = iB
	if iB != 0 {
		bm = bh
		bn = aL
		goto k
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	bm = bh
	bn = aL
	goto k
bd:
	iS = m.Env.PyObject_GetAttr(m, j, de)
	a = m.M
	k = iS
	goto aq
be:
	if Y == 0 {
		goto d
	}
	dg = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dg {
		goto d
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dh
	if dh != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	goto d
C:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b4
	iM = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[591])))
	iN = *(*int32)(unsafe.Add(a, uint32(j)+4))
	df = *(*int32)(unsafe.Add(a, uint32(iN)+72))
	if df == b4 {
		goto bd
	}
	iO = m.T0[df].(func(*base.Module, int32, int32) int32)(m, j, de)
	a = m.M
	k = iO
	goto aq
ao:
	if l2 != 1 {
		goto ba
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l1)))
	dd = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < dd {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = dd + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bp
	j = bp
	goto C
ap:
	b3 = 0
	iH = m.G1
	iI = Fn10222(m, l3, l1+l2<<2, b+232, b3, b+228, l2, b1, iH+15258, b3)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if iI < b3 {
		goto be
	}
	if l2 != 0 {
		j = Y
		goto C
	}
	if Y != 0 {
		j = Y
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b+224))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 1
	bo = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bo + 15258
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bo + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bo + 107899
	iJ = m.G16
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iL = m.Env.PyErr_Format(m, iK, bo+107279, b+208)
	a = m.M
	goto d
a9:
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	dc = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < dc {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = dc + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = b2
	goto ap
bb:
	dk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dk {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dk + 1
bh:
	dl = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[592])))
	b6 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[593])))
	iU = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	aM = m.Env.X_PyDict_GetItem_KnownHash(m, iT, b6, iU)
	a = m.M
	if aM == 0 {
		goto bi
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dm {
		l = aM
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = dm + 1
	l = aM
ar:
	dp = *(*int32)(unsafe.Add(a, uint32(l)+4))
	iY = m.G27
	iZ = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[594])))
	if dp != iY {
		goto bj
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if b7&1 == 0 {
		goto bk
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dq {
		aq = ao
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dq + 1
	aq = ao
as:
	dv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dv {
		goto at
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dw
	if dw != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = aq
	i9 = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[595])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = k
	ar = m.Env.PyObject_VectorcallMethod(m, ja, b+232, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ar
	dx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dx {
		goto au
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dy
	if dy != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
au:
	dz = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dz {
		goto av
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dA
	if dA != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
av:
	dB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dB {
		goto aw
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dC
	if dC != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aw:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dD
	if ar != 0 {
		goto bl
	}
	dE = 0
	bU = dE
	bV = dD
	bW = dE
	goto s
ax:
	bU = k
	bV = 0
	bW = b5
	goto s
bi:
	dn = m.Env.PyErr_Occurred(m)
	a = m.M
	if dn == 0 {
		goto bm
	}
	iV = m.G20
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	iX = m.Env.PyErr_GivenExceptionMatches(m, dn, iW)
	a = m.M
	if iX == 0 {
		goto ax
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bm:
	do = Fn10124(m, b6)
	a = m.M
	if do == 0 {
		goto ax
	}
	l = do
	goto ar
i:
	if ap == 0 {
		bU = k
		bV = l
		bW = b5
		goto s
	}
	aq = ap
	goto as
bn:
	dt = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if dr != 0 {
		goto bo
	}
	du = dt
bp:
	i8 = m.Env.PyLong_FromLong(m, du+1)
	a = m.M
	ap = i8
	goto i
bj:
	i5 = m.G25
	if dp != i5 {
		goto bq
	}
	l4 = *(*float64)(unsafe.Add(a, uint32(l)+8))
	i6 = m.Env.PyFloat_FromDouble(m, base.F64_add(l4, float64(1)))
	a = m.M
	ap = i6
	goto i
bk:
	dr = b7 & 2
	ds = int32(uint32(b7) >> 3)
	if ds == 1 {
		goto bn
	}
	if ds != 2 {
		goto br
	}
	lY = int64(*(*uint32)(unsafe.Add(a, uint32(l)+16)))
	lZ = int64(*(*uint32)(unsafe.Add(a, uint32(l)+12)))
	iD = lY<<30 | lZ
	if dr != 0 {
		goto bs
	}
	iE = iD
bt:
	i0 = m.Env.PyLong_FromLongLong(m, iE+1)
	a = m.M
	ap = i0
	goto i
br:
	i1 = m.G27
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+48))
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	i4 = m.T0[i3].(func(*base.Module, int32, int32) int32)(m, l, ao)
	a = m.M
	ap = i4
	goto i
bs:
	iE = 0 - iD
	goto bt
bq:
	i7 = m.Env.PyNumber_Add(m, l, ao)
	a = m.M
	ap = i7
	goto i
bo:
	du = 0 - dt
	goto bp
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	dF = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[596])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = jb
	dG = b + 236
	jc = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[597])))
	jd = m.G33
	b8 = *(*int32)(unsafe.Add(a, uint32(jd)+4))
	if jc != b8 {
		goto bu
	}
	dH = 24
bv:
	jg = m.G33
	dI = *(*int32)(unsafe.Add(a, uint32(jg+dH)))
	if dI == 0 {
		goto ay
	}
	jh = m.G33
	ji = m.T0[dI].(func(*base.Module, int32, int32, int32, int32) int32)(m, jh, dG, -2147483646, 0)
	a = m.M
	f = ji
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = f
	dJ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dJ {
		goto az
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dK
	if dK != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
az:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = P
	if f == P {
		L = P
		N = P
		O = b
		aG = P
		aH = P
		aI = P
		aJ = di
		aK = P
		goto h
	}
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = br
	aN = 307
	dL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dL == -1 {
		g = br
		h = aN
		goto a
	}
	as = m.Env.PyLong_FromSsize_t(m, dL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = as
	if as == 0 {
		g = br
		h = aN
		goto a
	}
	dM = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[592])))
	b9 = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[593])))
	jm = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, jl, b9, jm)
	a = m.M
	if aO == 0 {
		goto bx
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dN {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = dN + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aO
	aP = aO
bz:
	dQ = 0
	dR = Fn10243(m, as, aP)
	a = m.M
	if dR < dQ {
		g = dQ
		h = aN
		goto a
	}
	dS = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dS {
		goto aA
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dT
	if dT != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	dU = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dU {
		goto aB
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dV
	if dV != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aB:
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dW
	if dR == dW {
		goto bA
	}
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cb
	aQ = 308
	jq = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[598])))
	Q = Fn10102(m, jr)
	a = m.M
	if Q == cb {
		g = cb
		h = aQ
		goto a
	}
	js = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	jt = m.G32
	if js == jt {
		goto bB
	}
	d1 = b + 236
	aR = Q
	ce = 0
	d2 = -2147483647
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ce
	ju = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[599])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = jv
	d3 = 0
	at = Fn10105(m, aR, d1, d2, d3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = at
	Fn10088(m, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < d4 {
		goto aC
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = d5
	if d5 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aC:
	if at == 0 {
		c8 = aQ
		goto D
	}
	au = 0
	Fn10158(m, at, au, au, au)
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < d6 {
		aF = au
		bg = aQ
		goto l
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = d7
	if d7 != 0 {
		aF = au
		bg = aQ
		goto l
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	aF = au
	bg = aQ
l:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aF
	g = aF
	h = bg
a:
	c9 = 0
	ib = c9
	ic = g
	id = c9
	ie = c9
	ig = h
bD:
	L = ib
	N = ic
	O = b
	aG = id
	aH = ie
	aI = 0
	aJ = ig
	aK = f
	goto h
ay:
	jj = m.G33
	jk = m.Env.PyObject_VectorcallDict(m, jj, dG, int32(-2147483646), int32(0))
	a = m.M
	f = jk
	goto bw
bu:
	je = int32(*(*uint8)(unsafe.Add(a, uint32(b8)+85)))
	if je&8 == 0 {
		goto ay
	}
	jf = *(*int32)(unsafe.Add(a, uint32(b8)+28))
	dH = jf
	goto bv
bx:
	dO = m.Env.PyErr_Occurred(m)
	a = m.M
	if dO == 0 {
		goto aD
	}
	jn = m.G20
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	jp = m.Env.PyErr_GivenExceptionMatches(m, dO, jo)
	a = m.M
	if jp != 0 {
		goto bE
	}
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dP
	g = dP
	h = aN
	goto a
aD:
	ca = Fn10124(m, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ca
	if ca == 0 {
		g = br
		h = aN
		goto a
	}
	aP = ca
	goto bz
bE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aD
D:
	g = 0
	h = c8
	goto a
bA:
	jw = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[600])))
	jx = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(jx)+72))
	if d9 == 0 {
		goto bF
	}
	jy = m.T0[d9].(func(*base.Module, int32, int32) int32)(m, j, d8)
	a = m.M
	Z = jy
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = Z
	ea = 309
	if Z == 0 {
		c8 = ea
		goto D
	}
	eb = 0
	jA = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[601])))
	ec = Fn10251(m, Z, jB)
	a = m.M
	if ec < eb {
		g = eb
		h = ea
		goto a
	}
	ed = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ed {
		goto aE
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ee
	if ee != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aE:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cf
	if ec == cf {
		goto aF
	}
	av = m.Env.PyObject_Repr(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = av
	ef = 310
	if av == 0 {
		g = cf
		h = ef
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = av
	cg = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[602])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = jC
	eg = b + 236
	bs = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[603])))
	ch = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	jD = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[597])))
	if ch != jD {
		goto bH
	}
	eh = 24
bI:
	ei = *(*int32)(unsafe.Add(a, uint32(bs+eh)))
	if ei == 0 {
		goto aG
	}
	jG = m.T0[ei].(func(*base.Module, int32, int32, int32, int32) int32)(m, bs, eg, -2147483646, 0)
	a = m.M
	aw = jG
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aw
	ej = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ej {
		goto aH
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ek
	if ek != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aH:
	el = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = el
	if aw != 0 {
		goto bK
	}
	ci = 0
	ib = ci
	ic = ci
	id = el
	ie = ci
	ig = ef
	goto bD
bB:
	cc = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	dX = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < dX {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = dX + 1
bL:
	dY = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < dY {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = dY + 1
bM:
	dZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dZ {
		goto aI
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = d0
	if d0 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aI:
	d1 = b + 232
	aR = cc
	ce = cd
	d2 = 2
	goto bC
bF:
	jz = m.Env.PyObject_GetAttr(m, j, d8)
	a = m.M
	Z = jz
	goto bG
aF:
	jI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if jI != 0 {
		goto bN
	}
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cj
	aS = 314
	jJ = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[604])))
	R = Fn10102(m, jK)
	a = m.M
	if R == cj {
		g = cj
		h = aS
		goto a
	}
	jL = *(*int32)(unsafe.Add(a, uint32(R)+4))
	jM = m.G32
	if jL == jM {
		goto bO
	}
	es = b + 236
	aT = R
	cm = 0
	et = -2147483647
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cm
	jN = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[605])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = jO
	eu = 0
	ax = Fn10105(m, aT, es, et, eu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ax
	Fn10088(m, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ev {
		goto aJ
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ew
	if ew != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aJ:
	if ax == 0 {
		c8 = aS
		goto D
	}
	ay = 0
	Fn10158(m, ax, ay, ay, ay)
	a = m.M
	ex = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ex {
		aF = ay
		bg = aS
		goto l
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ey
	if ey != 0 {
		aF = ay
		bg = aS
		goto l
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	g = ay
	h = aS
	goto a
aG:
	jH = m.Env.PyObject_VectorcallDict(m, bs, eg, int32(-2147483646), int32(0))
	a = m.M
	aw = jH
	goto bJ
bH:
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(ch)+85)))
	if jE&8 == 0 {
		goto aG
	}
	jF = *(*int32)(unsafe.Add(a, uint32(ch)+28))
	eh = jF
	goto bI
bK:
	em = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < em {
		goto aK
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = en
	if en != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	goto aF
bN:
	cn = b + 236
	aU = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jP = *(*int32)(unsafe.Add(a, uint32(aU)+92))
	co = jP
bQ:
	aa = *(*int32)(unsafe.Add(a, uint32(co)))
	if aa == 0 {
		goto bR
	}
	jQ = m.G5
	if aa != jQ {
		goto bS
	}
bR:
	ez = *(*int32)(unsafe.Add(a, uint32(co)+4))
	if ez != 0 {
		co = ez
		goto bQ
	}
	cp = 0
	ab = cp
	o = cp
	s = cp
bT:
	eC = 0
	t = m.Env.PyUnicode_Split(m, f, eC, int32(2))
	a = m.M
	if t == eC {
		goto bU
	}
	eD = *(*int32)(unsafe.Add(a, uint32(t)+4))
	jS = m.G11
	if eD == jS {
		goto bV
	}
	eE = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(eD)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eE + 8167
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = jT
	jU = m.G16
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	jW = m.Env.PyErr_Format(m, jV, eE+29047, b+160)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	e4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < e4 {
		goto F
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = e5
	if e5 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
G:
	e6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(aU)+88))
	ke = m.G34
	bt = 317
	if e7 == e6 {
		z = bt
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e7)+4))
	S = *(*int32)(unsafe.Add(a, uint32(ke)))
	if ac == S {
		goto H
	}
	kf = *(*int32)(unsafe.Add(a, uint32(S)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(kf)+84))
	if e8&67108864 == 0 {
		goto bW
	}
	kg = Fn10132(m, ac, S)
	a = m.M
	cw = kg
aL:
	if cw == 0 {
		z = bt
		goto c
	}
H:
	fd = m.G1
	Fn10121(m, fd+15233, 317, fd+1036)
	a = m.M
	Fn10223(m, aU, b+248, b+244, b+252)
	a = m.M
	ad = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ko = *(*int32)(unsafe.Add(a, uint32(ad)+92))
	cx = ko
bX:
	ae = *(*int32)(unsafe.Add(a, uint32(cx)))
	if ae == 0 {
		goto bY
	}
	kp = m.G5
	if ae != kp {
		goto bZ
	}
bY:
	fe = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	if fe != 0 {
		cx = fe
		goto bX
	}
	cy = 0
	af = cy
	p = cy
	u = cy
b0:
	fh = 0
	x = m.Env.PyUnicode_Split(m, f, fh, int32(1))
	a = m.M
	if x == fh {
		goto j
	}
	fi = *(*int32)(unsafe.Add(a, uint32(x)+4))
	kr = m.G11
	if fi == kr {
		goto b1
	}
	fj = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(fi)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fj + 8167
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ks
	kt = m.G16
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	kv = m.Env.PyErr_Format(m, ku, fj+29047, b+96)
	a = m.M
I:
	fF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fF {
		goto j
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fG
	if fG != 0 {
		goto j
	}
	fH = x
b2:
	m.Env.X_Py_Dealloc(m, fH)
	a = m.M
j:
	aY = *(*int32)(unsafe.Add(a, uint32(ad)+88))
	kN = m.G34
	if aY == 0 {
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	T = *(*int32)(unsafe.Add(a, uint32(kN)))
	if ag != T {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+88)) = 0
	bv = aY
b4:
	fO = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fO {
		goto J
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = fP
	if fP != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
J:
	kY = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[606])))
	fQ = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < fQ {
		aZ = cF
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = fQ + 1
	kZ = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[606])))
	aZ = k0
b5:
	fR = *(*int32)(unsafe.Add(a, uint32(ad)+92))
	bw = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = af
	if bw == 0 {
		goto K
	}
	fS = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fS {
		goto K
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = fT
	if fT != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
K:
	if p == 0 {
		goto L
	}
	fU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fU {
		goto L
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fV
	if fV != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
L:
	fW = 0
	if u != 0 {
		goto b6
	}
	B = 0
	C = fW
	D = aZ
e:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if bB == 0 {
		goto M
	}
	gg = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gg {
		goto M
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gh
	if gh != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
M:
	gi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = gi
	bC = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if bC == gi {
		goto N
	}
	gj = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gj {
		goto N
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gk
	if gk != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
N:
	gl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = gl
	bD = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if bD == gl {
		goto O
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gm {
		goto O
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gn
	if gn != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
O:
	gp = *(*int32)(unsafe.Add(a, uint32(aU)+92))
	bE = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = ab
	gq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = gq
	if bE == gq {
		goto P
	}
	gr = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gr {
		goto P
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = gs
	if gs != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
P:
	if o == 0 {
		goto Q
	}
	gt = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gt {
		goto Q
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gu
	if gu != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Q:
	if s == 0 {
		c = b
		d = B
		n = C
		e = D
		q = f
		goto f
	}
	gv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gv {
		c = b
		d = B
		n = C
		e = D
		q = f
		goto f
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gw
	if gw != 0 {
		c = b
		d = B
		n = C
		e = D
		q = f
		goto f
	}
	gx = B
	gy = C
	gz = D
b7:
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	c = b
	d = gx
	n = gy
	e = gz
	q = f
f:
	k1 = m.G5
	if e != k1 {
		goto b8
	}
	gA = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = gA + 56684
	k2 = m.G4
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	k4 = m.Env.PyErr_Format(m, k3, gA+107539, c)
	a = m.M
	k5 = m.G5
	bd = 0
	be = k5
	bf = 325
n:
	L = 0
	N = bd
	O = c
	aG = d
	aH = n
	aI = be
	aJ = bf
	aK = q
	goto h
bO:
	ck = *(*int32)(unsafe.Add(a, uint32(R)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(R)+12))
	eo = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < eo {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = eo + 1
b9:
	ep = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < ep {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = ep + 1
ca:
	eq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eq {
		goto aM
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = er
	if er != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aM:
	es = b + 232
	aT = ck
	cm = cl
	et = 2
	goto bP
bS:
	eA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eA {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = eA + 1
cb:
	cq = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < eB {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = eB + 1
cc:
	jR = m.Env.PyException_GetTraceback(m, aa)
	a = m.M
	ab = aa
	o = cq
	s = jR
	goto bT
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	goto F
bV:
	aV = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if aV == 3 {
		goto cd
	}
	if aV < 4 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 3
	jX = m.G1
	jY = m.G34
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	j0 = m.Env.PyErr_Format(m, jZ, jX+107363, b+128)
	a = m.M
	goto E
cd:
	eH = *(*int32)(unsafe.Add(a, uint32(t)+12))
	v = *(*int32)(unsafe.Add(a, uint32(eH)))
	eI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eI {
		cr = eH
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = eI + 1
	j4 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cr = j4
cf:
	F = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eJ {
		eK = cr
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = eJ + 1
	j5 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	eK = j5
cg:
	w = *(*int32)(unsafe.Add(a, uint32(eK)+8))
	eL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eL {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = eL + 1
ch:
	eM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eM {
		goto aN
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eN
	if eN != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	eO = *(*int32)(unsafe.Add(a, uint32(v)+4))
	j6 = m.G33
	if eO == j6 {
		goto ci
	}
	j7 = m.G5
	if v != j7 {
		eW = eO
		goto aO
	}
ci:
	eP = *(*int32)(unsafe.Add(a, uint32(w)+4))
	j8 = m.G33
	if eP == j8 {
		goto cj
	}
	j9 = m.G5
	if w != j9 {
		eW = eP
		goto aO
	}
cj:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cs
	if o == cs {
		goto R
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eQ {
		goto R
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eR
	if eR != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
R:
	if ab == 0 {
		goto S
	}
	eS = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eS {
		goto S
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eT
	if eT != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
S:
	if s == 0 {
		c = b
		d = F
		n = w
		e = v
		q = f
		goto f
	}
	eU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eU {
		c = b
		d = F
		n = w
		e = v
		q = f
		goto f
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eV
	if eV == 0 {
		gx = F
		gy = w
		gz = v
		goto b7
	}
	c = b
	d = F
	n = w
	e = v
	q = f
	goto f
ce:
	if aV < 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aV
	eF = m.G1
	if aV == 1 {
		goto ck
	}
	eG = 29282
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eF + eG
	j1 = m.G34
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	j3 = m.Env.PyErr_Format(m, j2, eF+56102, b+144)
	a = m.M
	goto E
ck:
	eG = 107899
	goto cl
aO:
	eX = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(eW)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eX + 29556
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ka
	kb = m.G16
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	kd = m.Env.PyErr_Format(m, kc, eX+29047, b+112)
	a = m.M
	eY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eY {
		goto aP
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eZ
	if eZ != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	e0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < e0 {
		goto aQ
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = e1
	if e1 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	e2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < e2 {
		goto G
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = e3
	if e3 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto G
aR:
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	B = gd
	C = ge
	D = gf
	goto e
cm:
	gc = fX + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gc
	bA = 0
	if gc != 0 {
		B = bA
		C = bA
		D = aZ
		goto e
	}
	gd = bA
	ge = bA
	gf = aZ
	goto aR
c:
	f5 = *(*int32)(unsafe.Add(a, uint32(aU)+92))
	bz = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = ab
	if bz == 0 {
		goto T
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < f6 {
		goto T
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = f7
	if f7 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
T:
	if o == 0 {
		goto U
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < f8 {
		goto U
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = f9
	if f9 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
U:
	a0 = 0
	if s == a0 {
		g = a0
		h = z
		goto a
	}
	ga = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ga {
		g = a0
		h = z
		goto a
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gb
	if gb != 0 {
		g = a0
		h = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	g = a0
	h = z
	goto a
bW:
	kh = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	ki = *(*int32)(unsafe.Add(a, uint32(kh)+84))
	if -1 < ki {
		goto o
	}
	if -1 < e8 {
		goto o
	}
	kj = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	if kj&1073741824 == 0 {
		goto o
	}
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(S)+87)))
	if kk&64 == 0 {
		goto o
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ac)+172))
	if ct == 0 {
		goto cn
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	if e9 < 1 {
		z = bt
		goto c
	}
	cu = ct + 16
	fa = e9
co:
	kl = *(*int32)(unsafe.Add(a, uint32(cu)))
	if kl == S {
		goto H
	}
	fb = fa + -1
	if fb == 0 {
		z = bt
		goto c
	}
	cu = cu + 4
	fa = fb
	goto co
o:
	kn = m.Env.PyErr_GivenExceptionMatches(m, ac, S)
	a = m.M
	cw = kn
	goto aL
cn:
	cv = ac
cp:
	if cv == 0 {
		goto cq
	}
	fc = *(*int32)(unsafe.Add(a, uint32(cv)+128))
	if fc != S {
		cv = fc
		goto cp
	}
	goto H
cq:
	km = m.G23
	cw = base.B2i32(S == km)
	goto aL
bZ:
	ff = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ff {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ff + 1
cr:
	cz = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < fg {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = fg + 1
cs:
	kq = m.Env.PyException_GetTraceback(m, ae)
	a = m.M
	af = ae
	p = cz
	u = kq
	goto b0
b1:
	aW = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if aW == 2 {
		goto ct
	}
	if aW < 3 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	kw = m.G1
	kx = m.G34
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	kz = m.Env.PyErr_Format(m, ky, kw+107363, b+64)
	a = m.M
	goto I
ct:
	fm = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = *(*int32)(unsafe.Add(a, uint32(fm)))
	fn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fn {
		fo = fm
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = fn + 1
	kD = *(*int32)(unsafe.Add(a, uint32(x)+12))
	fo = kD
cv:
	G = *(*int32)(unsafe.Add(a, uint32(fo)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fp {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = fp + 1
cw:
	fq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fq {
		goto aS
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fr
	if fr != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aS:
	fs = *(*int32)(unsafe.Add(a, uint32(y)+4))
	kE = m.G33
	if fs == kE {
		goto cx
	}
	kF = m.G5
	if y != kF {
		goto cy
	}
cx:
	kG = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[606])))
	ft = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < ft {
		aX = cA
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = ft + 1
	kH = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[606])))
	aX = kI
cz:
	if p == 0 {
		goto V
	}
	fu = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fu {
		goto V
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fv
	if fv != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
V:
	if af == 0 {
		goto W
	}
	fw = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fw {
		goto W
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fx
	if fx != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
W:
	if u == 0 {
		B = G
		C = aX
		D = y
		goto e
	}
	fy = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fy {
		B = G
		C = aX
		D = y
		goto e
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fz
	if fz == 0 {
		gd = G
		ge = aX
		gf = y
		goto aR
	}
	B = G
	C = aX
	D = y
	goto e
cu:
	if aW < 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aW
	fk = m.G1
	if aW == 1 {
		goto cA
	}
	fl = 29282
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fk + fl
	kA = m.G34
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	kC = m.Env.PyErr_Format(m, kB, fk+56102, b+80)
	a = m.M
	goto I
cA:
	fl = 107899
	goto cB
cy:
	fA = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(fs)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fA + 29556
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kJ
	kK = m.G16
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	kM = m.Env.PyErr_Format(m, kL, fA+29047, b+48)
	a = m.M
	fB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fB {
		goto aT
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fC
	if fC != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aT:
	fD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fD {
		goto j
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fE
	if fE != 0 {
		goto j
	}
	fH = y
	goto b2
m:
	fY = *(*int32)(unsafe.Add(a, uint32(ad)+92))
	bx = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = af
	if bx == 0 {
		goto X
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fZ {
		goto X
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = f0
	if f0 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
X:
	if p == 0 {
		goto Y
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < f1 {
		goto Y
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = f2
	if f2 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Y:
	by = 320
	if u == 0 {
		z = by
		goto c
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < f3 {
		z = by
		goto c
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = f4
	if f4 != 0 {
		z = by
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	z = by
	goto c
b3:
	kO = *(*int32)(unsafe.Add(a, uint32(T)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(kO)+84))
	if fI&67108864 == 0 {
		goto cC
	}
	kP = Fn10132(m, ag, T)
	a = m.M
	cE = kP
aU:
	if cE == 0 {
		goto m
	}
	kX = *(*int32)(unsafe.Add(a, uint32(ad)+88))
	bu = kX
aV:
	fN = 0
	*(*int32)(unsafe.Add(a, uint32(ad)+88)) = fN
	if bu == fN {
		goto J
	}
	bv = bu
	goto b4
cC:
	kQ = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+84))
	if -1 < kR {
		goto p
	}
	if -1 < fI {
		goto p
	}
	kS = *(*int32)(unsafe.Add(a, uint32(ag)+84))
	if kS&1073741824 == 0 {
		goto p
	}
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(T)+87)))
	if kT&64 == 0 {
		goto p
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ag)+172))
	if cB == 0 {
		goto cD
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(cB)+8))
	if fJ < 1 {
		goto m
	}
	cC = cB + 16
	fK = fJ
cE:
	kU = *(*int32)(unsafe.Add(a, uint32(cC)))
	if kU == T {
		bu = aY
		goto aV
	}
	fL = fK + -1
	if fL == 0 {
		goto m
	}
	cC = cC + 4
	fK = fL
	goto cE
p:
	kW = m.Env.PyErr_GivenExceptionMatches(m, ag, T)
	a = m.M
	cE = kW
	goto aU
cD:
	cD = ag
cF:
	if cD == 0 {
		goto cG
	}
	fM = *(*int32)(unsafe.Add(a, uint32(cD)+128))
	if fM != T {
		cD = fM
		goto cF
	}
	bu = aY
	goto aV
cG:
	kV = m.G23
	cE = base.B2i32(T == kV)
	goto aU
b6:
	fX = *(*int32)(unsafe.Add(a, uint32(u)))
	if fX <= 1073741823 {
		goto cm
	}
	B = 0
	C = fW
	D = aZ
	goto e
b8:
	k6 = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[607])))
	k7 = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(k7)+87)))
	if k8&4 == 0 {
		goto cH
	}
	k9 = Fn10252(m, e, cG)
	a = m.M
	gB = k9
cI:
	gC = 0
	switch gB + 1 {
	case 0:
		L = gC
		N = gC
		O = c
		aG = d
		aH = n
		aI = e
		aJ = 325
		aK = q
		goto h
	case 1:
		goto cJ
	default:
	}
	bJ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	lh = *(*int32)(unsafe.Add(a, uint32(bJ)+92))
	cM = lh
cK:
	ai = *(*int32)(unsafe.Add(a, uint32(cM)))
	if ai == 0 {
		goto cL
	}
	li = m.G5
	if ai != li {
		goto cM
	}
cL:
	gR = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	if gR != 0 {
		cM = gR
		goto cK
	}
	cN = 0
	aB = cN
	I = cN
	J = cN
cN:
	if d != 0 {
		goto cO
	}
	gU = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = gU + 15264
	lk = m.G43
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	lm = m.Env.PyErr_Format(m, ll, gU+10711, c+16)
	a = m.M
	ak = 331
	al = 0
Z:
	bM = *(*int32)(unsafe.Add(a, uint32(c)+252))
	if bM == 0 {
		A = ak
		E = al
		goto g
	}
	ht = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < ht {
		A = ak
		E = al
		goto g
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hu
	if hu != 0 {
		A = ak
		E = al
		goto g
	}
	hv = bM
	hw = ak
	hx = al
cP:
	m.Env.X_Py_Dealloc(m, hv)
	a = m.M
	A = hw
	E = hx
g:
	hy = 0
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = hy
	bN = *(*int32)(unsafe.Add(a, uint32(c)+248))
	if bN == hy {
		goto aa
	}
	hz = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < hz {
		goto aa
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = hA
	if hA != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
aa:
	hB = 0
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = hB
	bO = *(*int32)(unsafe.Add(a, uint32(c)+244))
	if bO == hB {
		goto ab
	}
	hC = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hC {
		goto ab
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = hD
	if hD != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
ab:
	hE = 0
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = hE
	hF = *(*int32)(unsafe.Add(a, uint32(bJ)+88))
	lG = m.G34
	if hF == hE {
		r = A
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(hF)+4))
	W = *(*int32)(unsafe.Add(a, uint32(lG)))
	if am == W {
		goto ac
	}
	lH = *(*int32)(unsafe.Add(a, uint32(W)+4))
	hG = *(*int32)(unsafe.Add(a, uint32(lH)+84))
	if hG&67108864 == 0 {
		goto cQ
	}
	lI = Fn10132(m, am, W)
	a = m.M
	c3 = lI
aW:
	if c3 == 0 {
		r = A
		goto b
	}
ac:
	bP = m.G1
	Fn10121(m, bP+15233, A, bP+1036)
	a = m.M
	Fn10223(m, bJ, c+252, c+244, c+248)
	a = m.M
	lQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[592])))
	c4 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[608])))
	lR = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	a5 = m.Env.X_PyDict_GetItem_KnownHash(m, lQ, c4, lR)
	a = m.M
	if a5 == 0 {
		goto cR
	}
	hL = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < hL {
		K = a5
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = hL + 1
	K = a5
aX:
	lV = *(*int32)(unsafe.Add(a, uint32(K)+4))
	lW = m.G32
	if lV == lW {
		goto cS
	}
	X = 0
	an = K
	bQ = -2147483647
	bR = cn
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = X
	hS = 0
	a8 = Fn10105(m, an, bR, bQ, hS)
	a = m.M
	if X == hS {
		goto ae
	}
	hT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hT {
		goto ae
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hU
	if hU != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ae:
	hV = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hV {
		goto aY
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = hW
	if hW != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aY:
	bS = 335
	if a8 == 0 {
		r = bS
		goto b
	}
	c7 = 0
	Fn10158(m, a8, c7, c7, c7)
	a = m.M
	hX = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < hX {
		r = bS
		goto b
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = hY
	if hY != 0 {
		r = bS
		goto b
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	r = bS
b:
	hZ = *(*int32)(unsafe.Add(a, uint32(bJ)+92))
	bT = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = aB
	if bT == 0 {
		goto af
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < h0 {
		goto af
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = h1
	if h1 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
af:
	if J == 0 {
		goto ag
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < h2 {
		goto ag
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = h3
	if h3 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ag:
	a9 = 0
	if I == a9 {
		ba = a9
		bb = r
		bc = E
		goto q
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < h4 {
		ba = a9
		bb = r
		bc = E
		goto q
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = h5
	if h5 != 0 {
		ba = a9
		bb = r
		bc = E
		goto q
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	ba = a9
	bb = r
	bc = E
q:
	h6 = 0
	h7 = ba
	h8 = n
	h9 = bb
	ia = bc
cT:
	L = h6
	N = h7
	O = c
	aG = ia
	aH = h8
	aI = e
	aJ = h9
	aK = q
	goto h
cH:
	la = m.Env.PyUnicode_Tailmatch(m, e, cG, int32(0), int32(2147483647), int32(-1))
	a = m.M
	gB = la
	goto cI
cJ:
	gD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gD {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = gD + 1
cU:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = cH
	lb = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[609])))
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = j
	a1 = m.Env.PyObject_VectorcallMethod(m, lc, c+232, int32(-2147483647), cH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = a1
	gE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gE {
		goto aZ
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gF
	if gF != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aZ:
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = 0
	if a1 == 0 {
		bd = cH
		be = e
		bf = 326
		goto n
	}
	gG = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gG {
		goto a0
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = gH
	if gH != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
a0:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = bF
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = bF
	ld = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[608])))
	H = Fn10102(m, le)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = H
	cI = 327
	if H == bF {
		bd = bF
		be = e
		bf = cI
		goto n
	}
	lf = *(*int32)(unsafe.Add(a, uint32(H)+4))
	lg = m.G32
	if lf == lg {
		goto cV
	}
	a3 = 0
	ah = H
	bG = -2147483647
	bH = cn
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = a3
	gM = 0
	aA = Fn10105(m, ah, bH, bG, gM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = aA
	Fn10088(m, a3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gN {
		goto a1
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gO
	if gO != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
a1:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = cL
	if aA == cL {
		bd = cL
		be = e
		bf = cI
		goto n
	}
	bI = 0
	Fn10158(m, aA, bI, bI, bI)
	a = m.M
	gP = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gP {
		goto a2
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = gQ
	if gQ != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = 0
	bd = bI
	be = e
	bf = cI
	goto n
cV:
	az = *(*int32)(unsafe.Add(a, uint32(H)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	gI = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gI {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = gI + 1
cW:
	gJ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gJ {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = gJ + 1
cX:
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = az
	cJ = 2
	cK = c + 232
	gK = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gK {
		a3 = a2
		ah = az
		bG = cJ
		bH = cK
		goto ah
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gL
	if gL != 0 {
		a3 = a2
		ah = az
		bG = cJ
		bH = cK
		goto ah
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	a3 = a2
	ah = az
	bG = cJ
	bH = cK
	goto ah
cM:
	gS = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gS {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = gS + 1
cY:
	cO = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < gT {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = gT + 1
cZ:
	lj = m.Env.PyException_GetTraceback(m, ai)
	a = m.M
	aB = ai
	I = lj
	J = cO
	goto cN
cO:
	ln = *(*int32)(unsafe.Add(a, uint32(d)+4))
	lo = m.G27
	if ln != lo {
		goto c0
	}
	gV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gV {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gV + 1
c1:
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = d
	i = d
c2:
	gW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gW {
		goto a3
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gX
	if gX != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a3:
	lp = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[610])))
	gY = 0
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = gY
	gZ = 332
	g0 = Fn10253(m, i, lq)
	a = m.M
	if g0 < gY {
		ak = gZ
		al = i
		goto Z
	}
	if g0 != 0 {
		goto a4
	}
	lr = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[611])))
	g1 = Fn10251(m, i, ls)
	a = m.M
	if g1 < 0 {
		ak = gZ
		al = i
		goto Z
	}
	if g1 != 0 {
		goto a4
	}
	if J == 0 {
		goto ai
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < g2 {
		goto ai
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = g3
	if g3 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ai:
	if aB == 0 {
		goto aj
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < g4 {
		goto aj
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = g5
	if g5 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aj:
	if I == 0 {
		goto ak
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < g6 {
		goto ak
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = g7
	if g7 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ak:
	if n != 0 {
		goto c3
	}
	g8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g8 + 48169
	lt = m.G43
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	lv = m.Env.PyErr_Format(m, lu, g8+10711, c+32)
	a = m.M
	cQ = 0
	h6 = cQ
	h7 = cQ
	h8 = cQ
	h9 = 336
	ia = i
	goto cT
c0:
	cP = m.Env.PyNumber_Long(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = cP
	if cP != 0 {
		i = cP
		goto c2
	}
	A = 331
	E = d
	goto g
al:
	ak = 333
	al = i
	goto Z
a5:
	lE = *(*int32)(unsafe.Add(a, uint32(U)+4))
	lF = m.G32
	if lE == lF {
		goto c4
	}
	V = 0
	aj = U
	bK = -2147483647
	bL = cn
am:
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = V
	hk = 0
	aE = Fn10105(m, aj, bL, bK, hk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = aE
	if V == hk {
		goto an
	}
	hl = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hl {
		goto an
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hm
	if hm != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = 0
	hn = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hn {
		goto a6
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ho
	if ho != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
a6:
	hp = 0
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = hp
	if aE == hp {
		goto al
	}
	cZ = 0
	Fn10158(m, aE, cZ, cZ, cZ)
	a = m.M
	hq = *(*int32)(unsafe.Add(a, uint32(aE)))
	if hq <= 1073741823 {
		goto c5
	}
	A = 333
	E = i
	goto g
c3:
	cT = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = cT
	if cT != 0 {
		goto c6
	}
	ba = 0
	bb = 336
	bc = i
	goto q
a4:
	g9 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = g9
	ha = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[592])))
	cR = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[608])))
	lx = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	a4 = m.Env.X_PyDict_GetItem_KnownHash(m, lw, cR, lx)
	a = m.M
	if a4 == g9 {
		goto c7
	}
	hb = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < hb {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = hb + 1
c8:
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = a4
	U = a4
	goto a5
c7:
	hc = m.Env.PyErr_Occurred(m)
	a = m.M
	if hc == 0 {
		goto a7
	}
	ly = m.G20
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	lA = m.Env.PyErr_GivenExceptionMatches(m, hc, lz)
	a = m.M
	if lA != 0 {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = 0
	goto al
a7:
	cS = Fn10124(m, cR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = cS
	if cS != 0 {
		U = cS
		goto a5
	}
	goto al
c9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a7
c6:
	hd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hd {
		cU = cT
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = hd + 1
	lB = *(*int32)(unsafe.Add(a, uint32(c)+248))
	cU = lB
da:
	*(*int32)(unsafe.Add(a, uint32(cU)+16)) = e
	he = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < he {
		cV = cU
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = he + 1
	lC = *(*int32)(unsafe.Add(a, uint32(c)+248))
	cV = lC
db:
	*(*int32)(unsafe.Add(a, uint32(cV)+20)) = i
	hf = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hf {
		cW = cV
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = hf + 1
	lD = *(*int32)(unsafe.Add(a, uint32(c)+248))
	cW = lD
dc:
	*(*int32)(unsafe.Add(a, uint32(cW)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = 0
	bh = cW
	aL = c
	bi = i
	bj = n
	bk = e
	bl = q
	goto bc
c4:
	aC = *(*int32)(unsafe.Add(a, uint32(U)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(U)+8))
	hg = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < hg {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = hg + 1
dd:
	hh = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < hh {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = hh + 1
de:
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = aD
	cX = 2
	cY = c + 232
	hi = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hi {
		V = aC
		aj = aD
		bK = cX
		bL = cY
		goto am
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hj
	if hj != 0 {
		V = aC
		aj = aD
		bK = cX
		bL = cY
		goto am
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	V = aC
	aj = aD
	bK = cX
	bL = cY
	goto am
c5:
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = hr
	hs = 333
	if hr != 0 {
		A = hs
		E = i
		goto g
	}
	hv = aE
	hw = hs
	hx = i
	goto cP
cQ:
	lJ = *(*int32)(unsafe.Add(a, uint32(am)+4))
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)+84))
	if -1 < lK {
		goto r
	}
	if -1 < hG {
		goto r
	}
	lL = *(*int32)(unsafe.Add(a, uint32(am)+84))
	if lL&1073741824 == 0 {
		goto r
	}
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(W)+87)))
	if lM&64 == 0 {
		goto r
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(am)+172))
	if c0 == 0 {
		goto df
	}
	hH = *(*int32)(unsafe.Add(a, uint32(c0)+8))
	if hH < 1 {
		r = A
		goto b
	}
	hI = hH
	c1 = c0 + 16
dg:
	lN = *(*int32)(unsafe.Add(a, uint32(c1)))
	if lN == W {
		goto ac
	}
	hJ = hI + -1
	if hJ == 0 {
		r = A
		goto b
	}
	hI = hJ
	c1 = c1 + 4
	goto dg
r:
	lP = m.Env.PyErr_GivenExceptionMatches(m, am, W)
	a = m.M
	c3 = lP
	goto aW
df:
	c2 = am
dh:
	if c2 == 0 {
		goto di
	}
	hK = *(*int32)(unsafe.Add(a, uint32(c2)+128))
	if hK != W {
		c2 = hK
		goto dh
	}
	goto ac
di:
	lO = m.G23
	c3 = base.B2i32(W == lO)
	goto aW
cR:
	hM = m.Env.PyErr_Occurred(m)
	a = m.M
	if hM == 0 {
		goto a8
	}
	lS = m.G20
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	lU = m.Env.PyErr_GivenExceptionMatches(m, hM, lT)
	a = m.M
	if lU != 0 {
		goto dj
	}
	r = 335
	goto b
a8:
	hN = Fn10124(m, c4)
	a = m.M
	if hN != 0 {
		K = hN
		goto aX
	}
	r = 335
	goto b
dj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a8
cS:
	a6 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	hO = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < hO {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = hO + 1
dk:
	hP = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < hP {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = hP + 1
dl:
	c5 = 2
	c6 = c + 232
	hQ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < hQ {
		X = a7
		an = a6
		bQ = c5
		bR = c6
		goto ad
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = hR
	if hR != 0 {
		X = a7
		an = a6
		bQ = c5
		bR = c6
		goto ad
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	X = a7
	an = a6
	bQ = c5
	bR = c6
	goto ad
}
