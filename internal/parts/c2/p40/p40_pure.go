//go:build !arm64 && !amd64

package p40

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p39"
	"unsafe"
)

func Fn2055(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	oL = *(*int64)(unsafe.Add(a, uint32(d8)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = oL
	oM = *(*int64)(unsafe.Add(a, uint32(d8)+uint32(_consts[1])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = bl + 63423
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bl + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bl + 21106
	kF = m.G13
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	kH = m.Env.PyErr_Format(m, kG, bl+104387, b)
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
	Fn1960(m, kB+63355, 453, kB+2131)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cr + 63423
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cr + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cr + 21106
	oI = m.G13
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	oK = m.Env.PyErr_Format(m, oJ, cr+104387, b+32)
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
	kP = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = kP
	kQ = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[3])))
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
	eo = Fn2056(m, c, b+80, 2, b+68)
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
	aG = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[4])))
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
	kJ = Fn2001(m, l3, d9, b+80, b+56, l2, bk, kI+63423)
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
	kE = Fn2001(m, l3, d9, b+80, b+56, l2, bk, kD+63423)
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
	Fn1960(m, jX+63355, a6, jX+2131)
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
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[2])))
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
	lo = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = lo
	lp = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[5])))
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
	eN = Fn2056(m, c, b+80, 2, b+68)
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
	aK = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[6])))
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
	k1 = m.G12
	if t == k1 {
		goto a9
	}
	k2 = m.G11
	if t == k2 {
		goto a9
	}
	k3 = m.G5
	if t != k3 {
		goto cD
	}
a9:
	k4 = m.G12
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
	kX = m.G23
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
	kZ = m.G25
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
	eB = Fn2056(m, c, b+80, 1, b+68)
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
	aI = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[7])))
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
	lj = m.G12
	if u == lj {
		goto bd
	}
	lk = m.G11
	if u == lk {
		goto bd
	}
	ll = m.G5
	if u != ll {
		goto cJ
	}
bd:
	lm = m.G12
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
	lf = m.G23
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
	lh = m.G25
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
	lF = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = lF
	lG = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[8])))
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
	e1 = Fn2056(m, c, b+80, 2, b+68)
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
	aM = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[9])))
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
	on = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[10])))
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
	lA = m.G12
	if v == lA {
		goto bj
	}
	lB = m.G11
	if v == lB {
		goto bj
	}
	lC = m.G5
	if v != lC {
		goto cT
	}
bj:
	lD = m.G12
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
	lw = m.G23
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
	ly = m.G25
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
	lW = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = lW
	lX = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[8])))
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
	fg = Fn2056(m, c, b+80, 2, b+68)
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
	aO = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[11])))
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
	ok = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[10])))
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
	lR = m.G12
	if w == lR {
		goto bo
	}
	lS = m.G11
	if w == lS {
		goto bo
	}
	lT = m.G5
	if w != lT {
		goto c3
	}
bo:
	lU = m.G12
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
	lN = m.G23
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
	lP = m.G25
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
	mh = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = mh
	oN = *(*int64)(unsafe.Add(a, uint32(fs)+uint32(_consts[12])))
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
	fu = Fn2056(m, c, b+80, 3, b+68)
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
	aQ = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[13])))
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
	mx = m.G12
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
	mA = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[2])))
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
	fL = Fn2056(m, c, b+80, 1, b+68)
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
	aS = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[14])))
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
	nD = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = nD
	nE = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[16])))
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
	g7 = Fn2021(m, dh, 1, dj)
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
	nI = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[17])))
	hd = Fn1953(m, nI)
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
	nL = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[18])))
	i = nL
df:
	hf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hf {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = hf + 1
dg:
	nM = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[19])))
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
	mc = m.G12
	if x == mc {
		goto bx
	}
	md = m.G11
	if x == md {
		goto bx
	}
	me = m.G5
	if x != me {
		goto dl
	}
bx:
	mf = m.G12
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
	l8 = m.G23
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
	ma = m.G25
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
	m3 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[20])))
	da = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[17])))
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
	m8 = m.G25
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
	f7 = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[19])))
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
	np = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[21])))
	nq = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	nr = m.G25
	if nq == nr {
		H = bJ
		goto ds
	}
	gb = Fn2002(m, bJ, np)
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
	ns = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ns
	nt = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[23])))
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
	gm = Fn2039(m, b+80, 4, nu+nv+37, gh<<(uint(gi)%32)>>(uint(gj)%32)+int32(uint32(gh)>>(uint(gk)%32))&gl|(gg<<(uint(gi)%32)>>(uint(gj)%32)+int32(uint32(gg)>>(uint(gk)%32))&gl))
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
	mZ = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[24])))
	fY = Fn2022(m, mY, mZ)
	a = m.M
	if fY < 0 {
		goto g
	}
	if fY != 0 {
		goto h
	}
	m0 = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	m2 = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[25])))
	fZ = Fn2022(m, m1, m2)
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
	mS = m.G12
	if z == mS {
		goto bD
	}
	mT = m.G11
	if z == mT {
		goto bD
	}
	mU = m.G5
	if z != mU {
		goto dv
	}
bD:
	mV = m.G12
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
	mO = m.G23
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
	Fn1944(m, mH)
	a = m.M
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bE
	mI = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn1944(m, mI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bE
	mJ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn1944(m, mJ)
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
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[10])))
	fR = 0
	mM = m.Env.PyObject_VectorcallMethod(m, mL, b+80, int32(-2147483645), fR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = mM
	mN = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn1944(m, mN)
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
	mo = m.G23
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
	mq = m.G25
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
	ms = m.G12
	if y == ms {
		goto bG
	}
	mt = m.G11
	if y == mt {
		goto bG
	}
	mu = m.G5
	if y != mu {
		goto dD
	}
bG:
	mv = m.G12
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
	mQ = m.G25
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
	m5 = m.G17
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	m7 = m.Env.PyErr_GivenExceptionMatches(m, f4, m6)
	a = m.M
	if m7 == 0 {
		goto dG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dF:
	f5 = Fn1962(m, da)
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
	nd = m.G23
	if db == nd {
		ne = m.G23
		nf = *(*int32)(unsafe.Add(a, uint32(ne)+44))
		ng = m.T0[nf].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		bH = ng
		goto bJ
	}
	nh = m.G1
	ni = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[21])))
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
	nx = m.G22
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
	nA = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = nA
	S = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[27])))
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
	Fn2011(m, gI)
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
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[21])))
	nS = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	nT = m.G25
	if nS == nT {
		C = bN
		goto dQ
	}
	hi = Fn2002(m, bN, nR)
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
	nU = m.G25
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
	n6 = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = n6
	n7 = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n7
	n8 = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[30])))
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
	ax = Fn2039(m, b+80, 6, n9+oa+ob+60, hn<<(uint(dp)%32)>>(uint(dq)%32)+int32(uint32(hn)>>(uint(dr)%32))&ds|(hm<<(uint(dp)%32)>>(uint(dq)%32)+int32(uint32(hm)>>(uint(dr)%32))&ds)|(ho<<(uint(dp)%32)>>(uint(dq)%32)+int32(uint32(ho)>>(uint(dr)%32))&ds))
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
	nZ = m.G23
	if dn == nZ {
		n0 = m.G23
		n1 = *(*int32)(unsafe.Add(a, uint32(n0)+44))
		n2 = m.T0[n1].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		bO = n2
		goto bU
	}
	n3 = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[21])))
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
	od = m.G22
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
	of = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = of
	W = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[27])))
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
	Fn1944(m, oi)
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
	Fn2011(m, hI)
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
	op = m.G37
	if iv == op {
		goto d0
	}
	oq = m.G32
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
	ot = m.G37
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
	b5 = Fn2021(m, l, dW, dW)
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
	ov = m.G27
	ow = *(*int32)(unsafe.Add(a, uint32(ov)))
	ox = Fn2017(m, iE, ow)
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
	oB = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[10])))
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
func Fn2821(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h8, b, cZ, h9, bt, c0, b9, c1, ca, c2, ia, ib, cb, c3, cc, c4 int32
	var bu, ic, id, ie, ig, ih, c5, cd, ce, c6, ii, c7, c8, cf, am, an int32
	var ij, ik, il, im, c9, Y, c, e, da, in, cg, io, aI, db, dc, ip int32
	var iq, ir, dd, ch, de, Z, is, df, it, dg, iu, iv, s, dh, di, dj int32
	var dk, iw, ix, bv, ci, dl, dm, dn, do, aJ, dp, ao, dq, N, dr, ds int32
	var dt, du, E, dv, iy, dw, iz, dx, iA, iB, i, cj, ck, dy, iC, O int32
	var dz, iD, iE, F, dA, dB, dC, dD, dE, dF, iF, dG, dH, aa, iG, dI int32
	var dJ, iH, iI, dK, dL, dM, d, dN, iJ, dO, dP, ab, dQ, dR, dS, bw int32
	var iK, ac, dT, iL, bx, by, dU, dV, dW, dX, ap, aK, dY, dZ, d0, G int32
	var d1, d2, d3, d4, d5, d6, d7, aL, aM, iM, cl, ad, iN, d8, cm, d9 int32
	var cn, ea, iO, bz, j, k, eb, iP, ec, ed, iQ, co, iR, aN, ee, ef int32
	var iS, iT, iU, eg, cp, iV, iW, eh, ei, ej, P, iX, iY, bA, cq, ek int32
	var el, em, en, aq, aO, eo, ep, g, eq, er, es, et, eu, ev, cr, cs int32
	var bB, iZ, i0, i1, i2, ar, ew, ex, ae, ey, ez, f, ct, eA, i3, cu int32
	var i4, aP, eB, eC, i5, i6, i7, eD, cv, Q, i8, i9, bC, bD, eE, eF int32
	var eG, eH, as, aQ, eI, eJ, n, eK, eL, eM, eN, eO, eP, eQ, eR, cw int32
	var eS, ja, eT, jb, eU, jc, jd, p, eV, eW, eX, je, jf, af, eY, cx int32
	var eZ, e0, e1, e2, cy, jg, jh, o, cz, ji, jj, R, jk, jl, cA, cB int32
	var e3, e4, e5, e6, cC, aR, e7, e8, e9, aS, fa, fb, fc, fd, at, fe int32
	var ff, bE, bF, jm, jn, H, jo, fg, jp, fh, jq, jr, ag, fi, fj, js int32
	var fk, jt, fl, ju, jv, aT, I, jw, fm, jx, fn, jy, jz, l, jA, jB int32
	var cD, fo, fp, cE, jC, cF, aU, fq, fr, au, jD, fs, ft, fu, fv, ah int32
	var jE, fw, fx, fy, fz, fA, jF, bG, jG, jH, jI, jJ, J, fB, jK, jL int32
	var av, aV, fC, fD, cG, cH, fE, fF, ai, aW, bH, bI, K, fG, fH, fI int32
	var fJ, fK, fL, jM, jN, fM, q, fN, fO, fP, jO, jP, fQ, jQ, jR, fR int32
	var jS, jT, jU, S, cI, jV, jW, fS, fT, fU, fV, jX, jY, cJ, jZ, j0 int32
	var j1, fW, j2, cK, j3, j4, j5, j6, aX, fX, fY, fZ, f0, cL, f1, f2 int32
	var bJ, f3, bK, bL, bM, bN, bO, j7, bP, j8, j9, ka, f4, aj, f5, f6 int32
	var kb, kc, T, kd, f7, ke, f8, kf, kg, L, f9, ga, kh, ki, cM, cN int32
	var gb, gc, gd, ge, aY, gf, gg, cO, aZ, gh, gi, a0, gj, gk, gl, aw int32
	var bQ, gm, gn, kj, kk, kl, km, kn, ko, ax, gp, kp, kq, kr, ks, U int32
	var V, ak, al, kt, ku, gq, cP, ay, cQ, a1, t, gr, gs, gt, gu, kv int32
	var kw, kx, ky, kz, cR, gv, gw, gx, kA, bR, bS, kB, kC, kD, gy, kE int32
	var kF, kG, az, a2, kH, gz, kI, gA, kJ, kK, h, gB, gC, gD, kL, kM int32
	var kN, u, v, w, x, y, z, bT, gE, gF, gG, gH, gI, kO, kP, cS int32
	var gJ, cT, gK, gL, gM, gN, A, B, C, D, W, bU, gO, gP, gQ, aA int32
	var aB, aC, aD, kQ, gR, kR, kS, kT, gS, kU, kV, kW, kX, r, gT, gU int32
	var gV, gW, kY, kZ, k0, k1, k2, cU, gX, gY, k3, cV, gZ, g0, g1, g2 int32
	var g3, g4, g5, g6, g7, bV, g8, g9, ha, hb, hc, hd, he, cW, hf, cX int32
	var hg, bW, hh, hi, hj, hk, k4, hl, hm, k5, hn, k6, k7, bX, cY, a3 int32
	var bY, a4, a5, a6, ho, bZ, hp, hq, hr, hs, ht, hu, k8, hv, k9, hw int32
	var la, lb, lc, hx, ld, le, lf, lg, aE, hy, hz, hA, hB, a7, a8, a9 int32
	var ba, bb, bc, aF, aG, b0, hC, hD, aH, bd, be, X, bf, bg, bh, bi int32
	var bj, b1, hE, hF, hG, hH, b2, hI, hJ, b3, hK, hL, hM, bk, bl, bm int32
	var bn, bo, bp, bq, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY int32
	var b4, hZ, h0, b5, h1, h2, br, b6, lh, li, lj, b7, h3, h4, b8, h5 int32
	var h6, h7, bs int32
	var lk int64
	_, _, _ = ie, kN, lj
	h8 = m.G0
	b = h8 - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	cZ = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = h9
	lk = *(*int64)(unsafe.Add(a, uint32(cZ)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = lk
	if l3 == 0 {
		goto ab
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bt < 0 {
		goto h
	}
	if bt == 0 {
		goto ab
	}
	c0 = l1 + l2<<2
	switch l2 {
	case 0:
		goto bc
	case 1:
		goto ac
	case 2:
		goto bd
	default:
	}
be:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	bu = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bu + 68094
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bu + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bu + 21106
	ic = m.G13
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = m.Env.PyErr_Format(m, id, bu+104387, b+16)
	a = m.M
i:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if b8 == 0 {
		goto o
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < h5 {
		goto o
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = h6
	if h6 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
o:
	h7 = m.G1
	Fn2460(m, h7+68043, 1457, h7+2690)
	a = m.M
	bs = 0
j:
	m.G0 = b + 160
	return bs
h:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if b7 == 0 {
		goto i
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < h3 {
		goto i
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = h4
	if h4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
	goto i
d:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = br
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	b6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b6 + 68094
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b6 + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b6 + 21106
	lh = m.G13
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	lj = m.Env.PyErr_Format(m, li, b6+104387, b+48)
	a = m.M
	goto h
bf:
	br = am + 2
	goto d
bg:
	br = am + 3
	goto d
k:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	da = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[34])))
	cg = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[35])))
	io = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, in, cg, io)
	a = m.M
	if aI == e {
		goto bh
	}
	db = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < db {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = db + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aI
	Z = aI
bj:
	is = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[36])))
	it = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(it)+72))
	if dg == 0 {
		goto bk
	}
	iu = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, Z, df)
	a = m.M
	s = iu
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = s
	dh = 1458
	if s != 0 {
		goto bm
	}
	hC = 0
	hD = dh
bn:
	aH = 0
	bd = aH
	be = aH
	X = hC
	bf = aH
	bg = aH
	bh = aH
	bi = hD
	bj = aH
l:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if b1 == 0 {
		goto p
	}
	hE = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < hE {
		goto p
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = hF
	if hF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
p:
	if X == 0 {
		goto q
	}
	hG = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hG {
		goto q
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hH
	if hH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
q:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if b2 == 0 {
		goto r
	}
	hI = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < hI {
		goto r
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = hJ
	if hJ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
r:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if b3 == 0 {
		goto s
	}
	hK = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < hK {
		goto s
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = hL
	if hL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
s:
	hM = m.G1
	Fn2460(m, hM+68043, bi, hM+2690)
	a = m.M
	bk = bd
	bl = be
	bm = 0
	bn = bf
	bo = bg
	bp = bh
	bq = bj
bo:
	if bk == 0 {
		goto t
	}
	hN = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < hN {
		goto t
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = hO
	if hO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
t:
	if bn == 0 {
		goto u
	}
	hP = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < hP {
		goto u
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = hQ
	if hQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
u:
	if bp == 0 {
		goto v
	}
	hR = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < hR {
		goto v
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = hS
	if hS != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
v:
	if bo == 0 {
		goto w
	}
	hT = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < hT {
		goto w
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = hU
	if hU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
w:
	if bq == 0 {
		goto x
	}
	hV = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < hV {
		goto x
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = hW
	if hW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
x:
	if bl == 0 {
		goto y
	}
	hX = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < hX {
		goto y
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = hY
	if hY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
y:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if b4 == 0 {
		goto z
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < hZ {
		goto z
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = h0
	if h0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
z:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if b5 == 0 {
		bs = bm
		goto j
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < h1 {
		bs = bm
		goto j
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = h2
	if h2 != 0 {
		bs = bm
		goto j
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
	bs = bm
	goto j
ad:
	c5 = (2 - l2) & 3
	if c5 == 0 {
		cf = l2
		goto bp
	}
	cd = l2
	ce = b + 80 + l2<<2
	c6 = c5
bq:
	ii = *(*int32)(unsafe.Add(a, uint32(ce)))
	if ii == 0 {
		br = cd
		goto d
	}
	c7 = cd + 1
	c8 = c6 + -1
	if c8 != 0 {
		cd = c7
		ce = ce + 4
		c6 = c8
		goto bq
	}
	cf = c7
bp:
	if uint32(l2+1) < 3 {
		goto k
	}
	am = cf
	an = b + 80 + cf<<2
br:
	ij = *(*int32)(unsafe.Add(a, uint32(an)))
	if ij == 0 {
		br = am
		goto d
	}
	ik = *(*int32)(unsafe.Add(a, uint32(an+4)))
	if ik != 0 {
		goto bs
	}
	br = am + 1
	goto d
bc:
	ig = m.G1
	ih = Fn2662(m, l3, c0, b+88, b+80, l2, bt, ig+68094)
	a = m.M
	if ih < 0 {
		goto h
	}
	goto ad
ab:
	if l2 != 2 {
		goto be
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < c3 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = c3 + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < c4 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = c4 + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cc
	goto k
ac:
	ca = *(*int32)(unsafe.Add(a, uint32(l1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < c2 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = c2 + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ca
	ia = m.G1
	ib = Fn2662(m, l3, c0, b+88, b+80, l2, bt, ia+68094)
	a = m.M
	if ib < 0 {
		goto h
	}
	if 1 < uint32(l2) {
		goto k
	}
	goto ad
bd:
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < c1 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = c1 + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b9
	goto ac
bs:
	il = *(*int32)(unsafe.Add(a, uint32(an+8)))
	if il == 0 {
		goto bf
	}
	im = *(*int32)(unsafe.Add(a, uint32(an+12)))
	if im == 0 {
		goto bg
	}
	c9 = am + 4
	if c9 != 2 {
		am = c9
		an = an + 16
		goto br
	}
	goto k
bh:
	dc = m.Env.PyErr_Occurred(m)
	a = m.M
	if dc == 0 {
		goto ae
	}
	ip = m.G17
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = m.Env.PyErr_GivenExceptionMatches(m, dc, iq)
	a = m.M
	if ir != 0 {
		goto bx
	}
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dd
	de = dd
by:
	hC = de
	hD = 1458
	goto bn
ae:
	ch = Fn2463(m, cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ch
	if ch != 0 {
		Z = ch
		goto bj
	}
	de = 0
	goto by
bx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ae
bk:
	iv = m.Env.PyObject_GetAttr(m, Z, df)
	a = m.M
	s = iv
	goto bl
bm:
	di = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < di {
		goto af
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dj
	if dj != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
af:
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dk
	iw = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ix = m.G22
	if iw == ix {
		goto bz
	}
	aJ = s
	dp = -2147483647
	ao = dk
	dq = b + 92
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ao
	N = Fn2447(m, aJ, dq, dp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = N
	if ao == 0 {
		goto A
	}
	dr = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dr {
		goto A
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ds
	if ds != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
A:
	dt = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dt {
		goto ag
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = du
	if du != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ag:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = E
	if N == E {
		bd = E
		be = E
		X = E
		bf = E
		bg = E
		bh = E
		bi = dh
		bj = E
		goto l
	}
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dv
	iy = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[37])))
	iz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(iz)+72))
	if dx == dv {
		goto bB
	}
	iA = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, c, dw)
	a = m.M
	i = iA
bC:
	cj = 0
	ck = 1459
	if i == cj {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = i
	dy = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dy {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dy + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	iC = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = O
	if O == 0 {
		aF = cj
		aG = i
		goto e
	}
	dz = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dz {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = dz + 1
bF:
	iD = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[39])))
	F = m.Env.PyObject_VectorcallMethod(m, iE, b+88, int32(-2147483647), O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = F
	dA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dA {
		goto ah
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dB
	if dB != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	dC = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dC {
		goto ai
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dD
	if dD != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	dE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dE {
		goto aj
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dF
	if dF != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aj:
	if F != 0 {
		goto bG
	}
bD:
	aF = cj
	aG = 0
e:
	b0 = 0
	bd = N
	be = aF
	X = aG
	bf = b0
	bg = b0
	bh = b0
	bi = ck
	bj = b0
	goto l
bz:
	bv = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < dl {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = dl + 1
bH:
	dm = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < dm {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = dm + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bv
	dn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dn {
		goto ak
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = do
	if do != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ak:
	aJ = bv
	dp = 2
	ao = ci
	dq = b + 88
	goto bA
bB:
	iB = m.Env.PyObject_GetAttr(m, c, dw)
	a = m.M
	i = iB
	goto bC
bG:
	iF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[40])))
	aa = m.Env.X_PyType_Lookup(m, dG, dH)
	a = m.M
	if aa == 0 {
		goto bJ
	}
	iG = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(iG)+136))
	if dI != 0 {
		goto bK
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dJ {
		d = aa
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = dJ + 1
	d = aa
al:
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dN
	iJ = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[41])))
	ab = m.Env.X_PyType_Lookup(m, dO, dP)
	a = m.M
	if ab == dN {
		goto bL
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+136))
	if dR != 0 {
		goto bM
	}
	dS = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dS {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = dS + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ab
	ac = ab
	dT = dQ
bO:
	iL = m.G22
	if dT == iL {
		goto bP
	}
	ap = 0
	aK = ac
	dY = b + 92
	dZ = -2147483648
bQ:
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ap
	G = Fn2447(m, aK, dY, dZ)
	a = m.M
	if ap == d0 {
		goto B
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < d1 {
		goto B
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = d2
	if d2 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	d3 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < d3 {
		goto am
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = d4
	if d4 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
am:
	d5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d5
	if G == d5 {
		goto C
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < d6 {
		goto an
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = d7
	if d7 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
an:
	aL = b + 92
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	aM = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	iM = *(*int32)(unsafe.Add(a, uint32(aM)+92))
	cl = iM
bR:
	ad = *(*int32)(unsafe.Add(a, uint32(cl)))
	if ad == 0 {
		goto bS
	}
	iN = m.G5
	if ad != iN {
		goto bT
	}
bS:
	d8 = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	if d8 != 0 {
		cl = d8
		goto bR
	}
	cm = 0
	bz = cm
	j = cm
	k = cm
bU:
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eb
	iP = m.G5
	if G == iP {
		goto bV
	}
	ec = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ec {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ec + 1
bW:
	cY = 0
	a3 = eb
	bY = G
	a4 = cY
	a5 = cY
	a6 = cY
bX:
	ho = *(*int32)(unsafe.Add(a, uint32(aM)+92))
	bZ = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = bz
	if bZ == 0 {
		goto D
	}
	hp = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < hp {
		goto D
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = hq
	if hq != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
D:
	if j == 0 {
		goto E
	}
	hr = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hr {
		goto E
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = hs
	if hs != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	if k == 0 {
		goto F
	}
	ht = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ht {
		goto F
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hu
	if hu != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
F:
	k8 = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[42])))
	k9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(k9)+64))
	if hw != 0 {
		goto bY
	}
	la = m.Env.PyObject_Call(m, d, hv, int32(0))
	a = m.M
	aE = la
ao:
	hy = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hy {
		goto ap
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hz
	if hz != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ap:
	if aE != 0 {
		goto bZ
	}
	bd = N
	be = a3
	X = 0
	bf = G
	bg = a4
	bh = a5
	bi = ck
	bj = a6
	goto l
bK:
	dL = m.T0[dI].(func(*base.Module, int32, int32, int32) int32)(m, aa, F, dG)
	a = m.M
	if dL != 0 {
		d = dL
		goto al
	}
	dM = 0
	aF = dM
	aG = dM
	goto e
bJ:
	iH = m.G4
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	m.Env.PyErr_SetObject(m, iI, dH)
	a = m.M
	dK = 0
	aF = dK
	aG = dK
	goto e
f:
	bk = N
	bl = a7
	bm = a8
	bn = a9
	bo = ba
	bp = bb
	bq = bc
	goto bo
a:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bU == 0 {
		goto G
	}
	gO = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < gO {
		goto G
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = gP
	if gP != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
G:
	gQ = m.G1
	Fn2460(m, gQ+68043, W, gQ+2690)
	a = m.M
	Fn2770(m, aM, b+148, b+156, b+152)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aC
	aD = m.Env.PyTuple_FromArray(m, b+88, int32(3))
	a = m.M
	if aD == 0 {
		goto H
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(kQ)+64))
	if gR != 0 {
		goto b0
	}
	kR = m.Env.PyObject_Call(m, d, aD, int32(0))
	a = m.M
	r = kR
aq:
	gT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gT {
		goto ar
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gU
	if gU != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ar:
	gV = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gV {
		goto as
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gW
	if gW != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
as:
	if r == 0 {
		goto H
	}
	kY = m.G12
	if r == kY {
		goto at
	}
	kZ = m.G11
	if r == kZ {
		goto at
	}
	k0 = m.G5
	if r != k0 {
		goto b1
	}
at:
	k1 = m.G12
	cU = base.B2i32(r == k1)
b2:
	gX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gX {
		goto au
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gY
	if gY != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
au:
	if cU < 0 {
		goto H
	}
	if cU != 0 {
		goto b3
	}
	k3 = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn2485(m, k3, aA, aB, aC)
	a = m.M
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cV
H:
	hg = *(*int32)(unsafe.Add(a, uint32(aM)+92))
	bW = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = bz
	if bW == 0 {
		goto I
	}
	hh = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < hh {
		goto I
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = hi
	if hi != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
I:
	if j == 0 {
		goto J
	}
	hj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hj {
		goto J
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = hk
	if hk != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
J:
	k4 = m.G5
	hl = 0
	if k == hl {
		bX = k4
		goto K
	}
	hm = *(*int32)(unsafe.Add(a, uint32(k)))
	k5 = m.G5
	if 1073741823 < hm {
		bX = k5
		goto K
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hn
	k6 = m.G5
	if hn != 0 {
		bX = k6
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	k7 = m.G5
	bX = k7
K:
	bd = N
	be = A
	X = hl
	bf = bX
	bg = B
	bh = C
	bi = ck
	bj = D
	goto l
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = az
	kO = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	cS = m.Env.PyObject_VectorcallMethod(m, kP, b+88, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cS
	gJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if gJ < 1073741824 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
L:
	gN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gN
	if cS == gN {
		A = az
		B = n
		C = f
		D = a2
		W = gB
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	a3 = az
	bY = cS
	a4 = n
	a5 = f
	a6 = a2
	goto bX
b:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bT == 0 {
		goto M
	}
	gE = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < gE {
		goto M
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = gF
	if gF != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
M:
	gG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gG
	if y == gG {
		A = u
		B = v
		C = w
		D = x
		W = z
		goto a
	}
	gH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gH {
		A = u
		B = v
		C = w
		D = x
		W = z
		goto a
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gI
	if gI != 0 {
		A = u
		B = v
		C = w
		D = x
		W = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	A = u
	B = v
	C = w
	D = x
	W = z
	goto a
b6:
	iZ = m.G12
	if g == iZ {
		goto av
	}
	i0 = m.G11
	if g == i0 {
		goto av
	}
	i1 = m.G5
	if g != i1 {
		goto b7
	}
av:
	i2 = m.G12
	ex = base.B2i32(g == i2)
b8:
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if ex != 0 {
		goto b9
	}
	if 1073741823 < ae {
		goto aw
	}
	ey = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ey
	if ey != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aw:
	ez = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ez {
		f = Y
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ez + 1
	f = Y
ax:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ct
	eA = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[34])))
	cu = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[44])))
	i4 = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, i3, cu, i4)
	a = m.M
	if aP == ct {
		goto ca
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eB {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = eB + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aP
	Q = aP
cc:
	i8 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	i9 = m.G22
	if i8 == i9 {
		goto cd
	}
	as = 0
	aQ = Q
	eI = -2147483647
	eJ = aL
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = as
	n = Fn2447(m, aQ, eJ, eI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = n
	if as == 0 {
		goto N
	}
	eK = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eK {
		goto N
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eL
	if eL != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
N:
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eN {
		goto ay
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eO
	if eO != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	if n != 0 {
		goto cf
	}
	eP = eM
cg:
	eQ = eP
	eR = 1464
ch:
	cw = 0
	u = cw
	v = cw
	w = f
	x = cw
	y = eQ
	z = eR
	goto b
O:
	bB = 0
	u = bB
	v = bB
	w = bB
	x = bB
	y = cr
	z = cs
	goto b
az:
	iX = *(*int32)(unsafe.Add(a, uint32(P)+4))
	iY = m.G22
	if iX == iY {
		goto ci
	}
	aq = 0
	aO = P
	eo = aL
	ep = -2147483647
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aq
	g = Fn2447(m, aO, eo, ep)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = g
	if aq == 0 {
		goto P
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eq {
		goto P
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = er
	if er != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
P:
	es = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < es {
		goto aA
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = et
	if et != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aA:
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eu
	ev = 1463
	if g != 0 {
		goto b6
	}
	cr = eu
	cs = ev
	goto O
C:
	eh = 0
	ei = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ei {
		goto aB
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ej
	if ej != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aF = 0
	aG = eh
	goto e
bL:
	iV = m.G4
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	m.Env.PyErr_SetObject(m, iW, dP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	goto C
bM:
	bw = m.T0[dR].(func(*base.Module, int32, int32, int32) int32)(m, ab, F, dO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bw
	if bw == 0 {
		goto C
	}
	iK = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	ac = bw
	dT = iK
	goto bO
bP:
	bx = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	dU = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < dU {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = dU + 1
ck:
	dV = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dV {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = dV + 1
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = by
	dW = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dW {
		goto aC
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dX
	if dX != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aC:
	ap = bx
	aK = by
	dY = b + 88
	dZ = 1
	goto bQ
bT:
	d9 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < d9 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = d9 + 1
cm:
	cn = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < ea {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = ea + 1
cn:
	iO = m.Env.PyException_GetTraceback(m, ad)
	a = m.M
	bz = ad
	j = cn
	k = iO
	goto bU
bV:
	ed = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[34])))
	co = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[45])))
	iR = *(*int32)(unsafe.Add(a, uint32(co)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, iQ, co, iR)
	a = m.M
	if aN == 0 {
		goto co
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ee {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = ee + 1
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aN
	P = aN
	goto az
co:
	ef = m.Env.PyErr_Occurred(m)
	a = m.M
	if ef == 0 {
		goto aD
	}
	iS = m.G17
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	iU = m.Env.PyErr_GivenExceptionMatches(m, ef, iT)
	a = m.M
	if iU != 0 {
		goto cq
	}
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eg
	cr = eg
	cs = 1463
	goto O
aD:
	cp = Fn2463(m, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cp
	if cp != 0 {
		P = cp
		goto az
	}
	cr = 0
	cs = 1463
	goto O
cq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aD
aB:
	aF = 0
	aG = eh
	goto e
ci:
	bA = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(P)+12))
	ek = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < ek {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = ek + 1
cr:
	el = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < el {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = el + 1
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bA
	em = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < em {
		goto aE
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = en
	if en != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aE:
	aq = cq
	aO = bA
	eo = b + 88
	ep = 2
	goto cj
b7:
	ar = 0
	ew = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if ew < ar {
		u = ar
		v = ar
		w = ar
		x = ar
		y = ar
		z = ev
		goto b
	}
	ex = ew
	goto b8
b9:
	if 1073741823 < ae {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ae + 1
	if ae == 1073741823 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ae
	if ae != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Q:
	f = g
	goto ax
cf:
	eS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eS
	ja = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[46])))
	jb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(jb)+72))
	if eU == eS {
		goto ct
	}
	jc = m.T0[eU].(func(*base.Module, int32, int32) int32)(m, c, eT)
	a = m.M
	p = jc
cu:
	eV = 1466
	if p != 0 {
		goto cv
	}
	eW = 0
	A = eW
	B = n
	C = f
	D = eW
	W = eV
	goto a
ca:
	eC = m.Env.PyErr_Occurred(m)
	a = m.M
	if eC == 0 {
		goto aF
	}
	i5 = m.G17
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	i7 = m.Env.PyErr_GivenExceptionMatches(m, eC, i6)
	a = m.M
	if i7 != 0 {
		goto cw
	}
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eD
	eP = eD
	goto cg
aF:
	cv = Fn2463(m, cu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cv
	if cv != 0 {
		Q = cv
		goto cc
	}
	eQ = 0
	eR = 1464
	goto ch
cw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aF
cd:
	bC = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	eE = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < eE {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = eE + 1
cx:
	eF = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < eF {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = eF + 1
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bD
	eG = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eG {
		goto aG
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eH
	if eH != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aG:
	as = bC
	aQ = bD
	eI = 2
	eJ = b + 88
	goto ce
ct:
	jd = m.Env.PyObject_GetAttr(m, c, eT)
	a = m.M
	p = jd
	goto cu
cv:
	eX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eX {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = eX + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	je = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	af = m.Env.PyObject_VectorcallMethod(m, jf, b+88, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = af
	eY = *(*int32)(unsafe.Add(a, uint32(p)))
	if eY < 1073741824 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
R:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e2
	if af != 0 {
		goto cB
	}
	A = e2
	B = n
	C = f
	D = 0
	W = eV
	goto a
cA:
	cx = eY + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cx
	if cx == 0 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	e0 = cx
cD:
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = e1
	if e1 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto R
cC:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	eZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eZ {
		goto R
	}
	e0 = eZ
	goto cD
cB:
	cy = 1466
	jg = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[40])))
	o = Fn2780(m, af, jh)
	a = m.M
	if o != 0 {
		goto cE
	}
	bJ = 0
S:
	f3 = 0
	u = f3
	v = n
	w = f
	x = f3
	y = bJ
	z = cy
	goto b
aH:
	kH = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[37])))
	kI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gA = *(*int32)(unsafe.Add(a, uint32(kI)+72))
	if gA == 0 {
		goto cF
	}
	kJ = m.T0[gA].(func(*base.Module, int32, int32) int32)(m, c, gz)
	a = m.M
	h = kJ
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = h
	gB = 1475
	if h == 0 {
		A = az
		B = n
		C = f
		D = a2
		W = gB
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = h
	gC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gC {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = gC + 1
cH:
	if az != 0 {
		goto b4
	}
	gD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = gD + 70777
	kL = m.G35
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	kN = m.Env.PyErr_Format(m, kM, gD+5851, b)
	a = m.M
	u = 0
	v = n
	w = f
	x = a2
	y = h
	z = 1475
	goto b
c:
	Fn2410(m, ak)
	a = m.M
	kt = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn2410(m, kt)
	a = m.M
	ku = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn2410(m, ku)
	a = m.M
	gq = m.G1
	Fn2460(m, gq+68043, al, gq+2690)
	a = m.M
	Fn2770(m, bE, b+156, b+152, b+148)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cP
	ay = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ay
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cQ
	a1 = m.Env.PyTuple_FromArray(m, b+88, int32(3))
	a = m.M
	if a1 == 0 {
		bS = ay
		goto T
	}
	t = Fn2496(m, o, a1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = t
	gr = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gr {
		goto aI
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gs
	if gs != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aI:
	gt = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gt {
		goto aJ
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = gu
	if gu != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aJ:
	if t == 0 {
		bS = ay
		goto T
	}
	kv = m.G12
	if t == kv {
		goto aK
	}
	kw = m.G11
	if t == kw {
		goto aK
	}
	kx = m.G5
	if t != kx {
		goto cI
	}
aK:
	ky = m.G12
	cR = base.B2i32(t == ky)
cJ:
	gv = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gv {
		goto aL
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gw
	if gw != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aL:
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gx
	if cR < gx {
		bS = ay
		goto T
	}
	if cR != 0 {
		goto cK
	}
	kA = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn2485(m, kA, cP, ay, cQ)
	a = m.M
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bR
	bS = bR
T:
	kB = *(*int32)(unsafe.Add(a, uint32(b)+144))
	kC = *(*int32)(unsafe.Add(a, uint32(b)+140))
	kD = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn2774(m, bE, kB, kC, kD)
	a = m.M
	u = U
	v = n
	w = f
	x = V
	y = bS
	z = cy
	goto b
m:
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn2410(m, j7)
	a = m.M
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bP
	Fn2410(m, bN)
	a = m.M
	Fn2410(m, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bP
	Fn2410(m, bM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bP
	j8 = m.G14
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	ka = Fn2772(m, bF, j9)
	a = m.M
	if ka != 0 {
		goto cL
	}
	gp = 1468
cM:
	kp = *(*int32)(unsafe.Add(a, uint32(b)+132))
	kq = *(*int32)(unsafe.Add(a, uint32(b)+128))
	kr = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn2774(m, bF, kp, kq, kr)
	a = m.M
	ks = *(*int32)(unsafe.Add(a, uint32(b)+156))
	U = bP
	V = 0
	ak = ks
	al = gp
	goto c
n:
	bM = bK
	bN = 0
	bO = bL
	goto m
aM:
	bK = 0
	bL = at
	goto n
cE:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cz
	ji = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[41])))
	R = Fn2780(m, af, jj)
	a = m.M
	if R == cz {
		goto aN
	}
	jk = *(*int32)(unsafe.Add(a, uint32(R)+4))
	jl = m.G22
	if jk == jl {
		goto cN
	}
	cC = cz
	aR = R
	e7 = aL
	e8 = -2147483648
cO:
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e9
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cC
	aS = Fn2447(m, aR, e7, e8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aS
	Fn2410(m, cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fa {
		goto aO
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fb
	if fb != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aO:
	if aS == 0 {
		goto aN
	}
	fc = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fc {
		goto aP
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fd
	if fd != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aP:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = at
	fe = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fe {
		goto aQ
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ff
	if ff != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aQ:
	bE = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn2771(m, bE, b+144, b+140, b+136)
	a = m.M
	bF = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn2771(m, bF, b+132, b+128, b+124)
	a = m.M
	jm = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[48])))
	H = Fn2441(m, jn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = H
	if H == 0 {
		goto aM
	}
	jo = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[49])))
	jp = *(*int32)(unsafe.Add(a, uint32(H)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(jp)+72))
	if fh == 0 {
		goto cP
	}
	jq = m.T0[fh].(func(*base.Module, int32, int32) int32)(m, H, fg)
	a = m.M
	ag = jq
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ag
	if ag == 0 {
		bK = H
		bL = at
		goto n
	}
	fi = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fi {
		goto aR
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fj
	if fj != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aR:
	js = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[50])))
	jt = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(jt)+72))
	if fl == 0 {
		goto cR
	}
	ju = m.T0[fl].(func(*base.Module, int32, int32) int32)(m, f, fk)
	a = m.M
	aT = ju
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aT
	if aT == 0 {
		goto aM
	}
	I = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if I == 0 {
		bK = aT
		bL = at
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = aT
	jw = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[51])))
	jx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(jx)+72))
	if fn == 0 {
		goto cT
	}
	jy = m.T0[fn].(func(*base.Module, int32, int32) int32)(m, c, fm)
	a = m.M
	l = jy
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = l
	if l != 0 {
		goto cV
	}
	bM = 0
	bN = I
	bO = at
	goto m
aN:
	cL = 0
	f1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < f1 {
		bJ = cL
		goto S
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = f2
	if f2 != 0 {
		bJ = cL
		goto S
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	bJ = cL
	goto S
cN:
	cA = *(*int32)(unsafe.Add(a, uint32(R)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(R)+12))
	e3 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < e3 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = e3 + 1
cW:
	e4 = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < e4 {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = e4 + 1
cX:
	e5 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < e5 {
		goto aS
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = e6
	if e6 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aS:
	cC = cB
	aR = cA
	e7 = b + 88
	e8 = 1
	goto cO
cP:
	jr = m.Env.PyObject_GetAttr(m, H, fg)
	a = m.M
	ag = jr
	goto cQ
cR:
	jv = m.Env.PyObject_GetAttr(m, f, fk)
	a = m.M
	aT = jv
	goto cS
cT:
	jz = m.Env.PyObject_GetAttr(m, c, fm)
	a = m.M
	l = jz
	goto cU
cV:
	jA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	jB = m.G32
	if jA != jB {
		goto cY
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cD {
		fp = cD
		goto cZ
	}
	fo = cD + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = fo
	fp = fo
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = l
	cF = fp
	aU = l
c0:
	if 1073741823 < cF {
		goto aT
	}
	fq = cF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fq
	if fq != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aT:
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fr
	au = m.Env.PyNumber_Add(m, I, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = au
	if au != 0 {
		goto c1
	}
	jD = *(*int32)(unsafe.Add(a, uint32(b)+152))
	bM = fr
	bN = I
	bO = jD
	goto m
cY:
	cE = m.Env.PySequence_Tuple(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cE
	if cE == 0 {
		bM = l
		bN = I
		bO = at
		goto m
	}
	jC = *(*int32)(unsafe.Add(a, uint32(l)))
	cF = jC
	aU = cE
	goto c0
c1:
	fs = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fs {
		goto aU
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ft
	if ft != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aU:
	fu = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fu {
		goto aV
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fv
	if fv != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aV:
	ah = Fn2496(m, ag, au)
	a = m.M
	if ah == 0 {
		jE = *(*int32)(unsafe.Add(a, uint32(b)+148))
		bK = jE
		bL = 0
		goto n
	}
	fw = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fw {
		goto aW
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fx
	if fx != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aW:
	fy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fz {
		goto aX
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fA
	if fA != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aX:
	jF = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn2410(m, jF)
	a = m.M
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bG
	jG = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn2410(m, jG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bG
	jH = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn2410(m, jH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bG
	jI = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[52])))
	J = Fn2441(m, jJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = J
	fB = 1471
	if J == 0 {
		U = 0
		V = ah
		ak = fy
		al = fB
		goto c
	}
	jK = *(*int32)(unsafe.Add(a, uint32(J)+4))
	jL = m.G22
	if jK == jL {
		goto c2
	}
	ai = J
	aW = 0
	bH = -2147483646
	bI = aL
U:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aW
	K = Fn2447(m, ai, bI, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = K
	Fn2410(m, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	fG = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fG {
		goto aY
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fH
	if fH != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aY:
	fI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fI
	if K != 0 {
		goto c3
	}
	U = fI
	V = ah
	ak = 0
	al = fB
	goto c
c2:
	av = *(*int32)(unsafe.Add(a, uint32(J)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(J)+12))
	fC = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fC {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = fC + 1
c4:
	fD = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fD {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = fD + 1
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = av
	cG = 3
	cH = b + 88
	fE = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fE {
		ai = av
		aW = aV
		bH = cG
		bI = cH
		goto U
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fF
	if fF != 0 {
		ai = av
		aW = aV
		bH = cG
		bI = cH
		goto U
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	ai = av
	aW = aV
	bH = cG
	bI = cH
	goto U
c3:
	fJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fJ {
		goto aZ
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fK
	if fK != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aZ:
	fL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fL {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fL + 1
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = K
	jM = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	fM = 0
	q = m.Env.PyObject_VectorcallMethod(m, jN, b+88, int32(-2147483646), fM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = q
	fN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fN {
		goto a0
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fO
	if fO != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	if q == 0 {
		U = 0
		V = K
		ak = fM
		al = 1472
		goto c
	}
	fP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fP
	jO = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[54])))
	if jP == fP {
		goto a1
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	jQ = m.G10
	jR = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[55])))
	if fQ == jQ {
		goto c7
	}
	jS = m.G38
	if fQ != jS {
		goto c8
	}
c7:
	jT = Fn2446(m, q, fR)
	a = m.M
	S = jT
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = S
	cI = 1473
	if S == 0 {
		fW = cI
		goto a2
	}
	jV = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[56])))
	fS = Fn2822(m, S, jW)
	a = m.M
	if fS < 0 {
		U = q
		V = K
		ak = S
		al = cI
		goto c
	}
	fT = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fT {
		goto a3
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fU
	if fU != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
a3:
	fV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fV
	if fS != 0 {
		goto a1
	}
	jX = m.G52
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	cJ = 0
	Fn2495(m, jY, cJ, cJ, cJ)
	a = m.M
	U = q
	V = K
	ak = fV
	al = cI
	goto c
da:
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn2410(m, j2)
	a = m.M
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cK
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn2410(m, j3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cK
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn2410(m, j4)
	a = m.M
	j5 = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[42])))
	aX = Fn2496(m, o, j6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aX
	fX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fX {
		goto a4
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fY
	if fY != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
a4:
	if aX == 0 {
		u = q
		v = n
		w = f
		x = K
		y = cK
		z = cy
		goto b
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fZ {
		goto a5
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = f0
	if f0 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	az = q
	a2 = K
	goto aH
a2:
	U = q
	V = K
	ak = 0
	al = fW
	goto c
a1:
	jZ = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[57])))
	j1 = m.Env.PyObject_SetItem(m, q, j0, N)
	a = m.M
	if -1 < j1 {
		goto da
	}
	fW = 1474
	goto a2
c8:
	jU = m.Env.PyObject_GetItem(m, q, fR)
	a = m.M
	S = jU
	goto c9
cL:
	f4 = m.G1
	Fn2460(m, f4+68043, 1468, f4+2690)
	a = m.M
	Fn2770(m, bF, b+152, b+148, b+156)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(b)+148))
	f5 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < f5 {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = f5 + 1
db:
	f6 = 0
	kb = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[58])))
	T = Fn2441(m, kc)
	a = m.M
	if T == f6 {
		aw = f6
		goto g
	}
	kd = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[59])))
	ke = *(*int32)(unsafe.Add(a, uint32(T)+4))
	f8 = *(*int32)(unsafe.Add(a, uint32(ke)+72))
	if f8 == 0 {
		goto dc
	}
	kf = m.T0[f8].(func(*base.Module, int32, int32) int32)(m, T, f7)
	a = m.M
	L = kf
dd:
	if L != 0 {
		goto de
	}
	aw = T
g:
	bQ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	Fn2410(m, aw)
	a = m.M
	Fn2773(m, bQ, b+108, b+104, b+100)
	a = m.M
	Fn2770(m, bQ, b+120, b+116, b+112)
	a = m.M
	gm = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gm {
		goto a6
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gn
	if gn != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
a6:
	kj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	kk = *(*int32)(unsafe.Add(a, uint32(b)+104))
	kl = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn2774(m, bQ, kj, kk, kl)
	a = m.M
	km = *(*int32)(unsafe.Add(a, uint32(b)+120))
	kn = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ko = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn2485(m, bQ, km, kn, ko)
	a = m.M
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ax
	gp = 1470
	goto cM
dc:
	kg = m.Env.PyObject_GetAttr(m, T, f7)
	a = m.M
	L = kg
	goto dd
de:
	f9 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < f9 {
		goto a7
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ga
	if ga != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
a7:
	kh = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ki = m.G22
	if kh == ki {
		goto df
	}
	aY = L
	gf = -2147483647
	gg = aL
	cO = 0
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cO
	aZ = Fn2447(m, aY, gg, gf)
	a = m.M
	Fn2410(m, cO)
	a = m.M
	gh = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < gh {
		goto a8
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = gi
	if gi != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
a8:
	a0 = 0
	if aZ == a0 {
		aw = a0
		goto g
	}
	gj = 0
	Fn2495(m, aZ, gj, gj, aj)
	a = m.M
	gk = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gk {
		aw = a0
		goto g
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gl
	if gl != 0 {
		aw = a0
		goto g
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	aw = a0
	goto g
df:
	cM = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(L)+12))
	gb = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < gb {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = gb + 1
dh:
	gc = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < gc {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = gc + 1
di:
	gd = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gd {
		goto a9
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ge
	if ge != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
a9:
	aY = cM
	gf = 2
	gg = b + 88
	cO = cN
	goto dg
cK:
	Fn2410(m, cP)
	a = m.M
	Fn2410(m, ay)
	a = m.M
	gy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = gy
	Fn2410(m, cQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gy
	kE = *(*int32)(unsafe.Add(a, uint32(b)+144))
	kF = *(*int32)(unsafe.Add(a, uint32(b)+140))
	kG = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn2774(m, bE, kE, kF, kG)
	a = m.M
	az = U
	a2 = V
	goto aH
cI:
	kz = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	cR = kz
	goto cJ
cF:
	kK = m.Env.PyObject_GetAttr(m, c, gz)
	a = m.M
	h = kK
	goto cG
b5:
	cT = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cT
	if cT == 0 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	gL = cT
dk:
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gM
	if gM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto L
dj:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	gK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gK {
		goto L
	}
	gL = gK
	goto dk
b0:
	kS = m.G1
	kT = m.Env.Py_EnterRecursiveCall(m, kS+8445)
	a = m.M
	if kT != 0 {
		goto ba
	}
	gS = m.T0[gR].(func(*base.Module, int32, int32, int32) int32)(m, d, aD, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gS != 0 {
		r = gS
		goto aq
	}
	kU = m.Env.PyErr_Occurred(m)
	a = m.M
	if kU != 0 {
		goto ba
	}
	kV = m.G1
	kW = m.G18
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	m.Env.PyErr_SetString(m, kX, kV+40250)
	a = m.M
ba:
	r = 0
	goto aq
b1:
	k2 = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	cU = k2
	goto b2
b3:
	if aA == 0 {
		goto V
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gZ {
		goto V
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = g0
	if g0 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
V:
	g1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = g1
	if aB == g1 {
		goto W
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < g2 {
		goto W
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = g3
	if g3 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
W:
	g4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = g4
	if aC == g4 {
		goto X
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < g5 {
		goto X
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = g6
	if g6 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
X:
	g7 = *(*int32)(unsafe.Add(a, uint32(aM)+92))
	bV = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = bz
	g8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = g8
	if bV == g8 {
		goto Y
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < g9 {
		goto Y
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = ha
	if ha != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
Y:
	if j == 0 {
		goto Z
	}
	hb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hb {
		goto Z
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = hc
	if hc != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Z:
	if k == 0 {
		goto aa
	}
	hd = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hd {
		goto aa
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = he
	if he != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aa:
	cW = m.G5
	hf = *(*int32)(unsafe.Add(a, uint32(cW)))
	if !(hf <= 1073741823) {
		a7 = A
		a8 = cW
		a9 = cW
		ba = B
		bb = C
		bc = D
		goto f
	}
	cX = m.G5
	*(*int32)(unsafe.Add(a, uint32(cX))) = hf + 1
	a7 = A
	a8 = cX
	a9 = cX
	ba = B
	bb = C
	bc = D
	goto f
bY:
	lb = m.G1
	lc = m.Env.Py_EnterRecursiveCall(m, lb+8445)
	a = m.M
	if lc != 0 {
		goto bb
	}
	hx = m.T0[hw].(func(*base.Module, int32, int32, int32) int32)(m, d, hv, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if hx != 0 {
		aE = hx
		goto ao
	}
	ld = m.Env.PyErr_Occurred(m)
	a = m.M
	if ld != 0 {
		goto bb
	}
	le = m.G1
	lf = m.G18
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	m.Env.PyErr_SetString(m, lg, le+40250)
	a = m.M
bb:
	aE = 0
	goto ao
bZ:
	hA = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < hA {
		a7 = a3
		a8 = bY
		a9 = G
		ba = a4
		bb = a5
		bc = a6
		goto f
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = hB
	if hB != 0 {
		a7 = a3
		a8 = bY
		a9 = G
		ba = a4
		bb = a5
		bc = a6
		goto f
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	a7 = a3
	a8 = bY
	a9 = G
	ba = a4
	bb = a5
	bc = a6
	goto f
}
func Fn3986(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a8, lL, b, es, lM, et, lN, aW, s, j, lO, lP, aC, cK, lQ, eu int32
	var cL, b5, ev, d, ew, ex, ey, ez, lR, cM, lS, a9, eA, eB, lT, lU int32
	var lV, eC, Z, lW, lX, cN, cO, eD, eE, eF, eG, ba, aX, eH, eI, lY int32
	var eJ, eK, eL, eM, cP, cQ, aD, lZ, eN, l4, eO, l5, l6, O, eP, eQ int32
	var eR, eS, l7, l8, h, eT, cR, eU, eV, eW, cS, e, H, l9, eX, ma int32
	var eY, mb, mc, bb, bc, eZ, e0, cT, cU, e1, e2, am, aE, b6, b7, md int32
	var me, mf, mg, e3, e4, e5, e6, aa, mh, e7, e8, mi, mj, e9, fa, mk int32
	var b8, ml, fb, mm, b9, I, cV, fc, fd, fe, cW, ff, mn, ca, c, t int32
	var mo, mp, fg, cb, mq, cX, fh, cY, fi, cZ, fj, cc, mr, c0, fk, ms int32
	var mt, mu, cd, fl, fm, mv, mw, mx, fn, my, fo, fp, fq, bd, c1, mz int32
	var fr, mA, mB, mC, mD, mE, an, fs, c2, c3, be, aY, ft, ao, fu, fv int32
	var fw, fx, bf, fy, fz, P, R, S, ab, mF, mG, mH, aF, fA, fB, i int32
	var fC, fD, c4, fE, mI, c5, mJ, bg, fF, fG, mK, mL, mM, fH, ac, mN int32
	var mO, ce, c6, fI, fJ, fK, fL, fM, fN, bh, fO, mP, cf, fP, fQ, fR int32
	var fS, T, fT, fU, c7, fV, c8, fW, fX, mQ, c9, mR, bi, fY, fZ, mS int32
	var mT, mU, f0, da, f1, f2, ap, mV, mW, cg, db, f3, f4, f5, f6, aZ int32
	var f7, bj, f8, U, f9, ga, gb, gc, dc, mX, mY, mZ, m0, gd, ge, gf int32
	var gg, gh, gi, gj, aq, m1, m2, V, m3, m4, m5, m6, gk, gl, gm, gn int32
	var gp, gq, m7, m8, ar, m9, gr, na, gs, nb, nc, ch, gt, gu, nd, gv int32
	var ne, gw, nf, ng, aG, gx, gy, nh, ni, nj, dd, nk, gz, nl, gA, nm int32
	var nn, ci, bk, bl, no, np, W, nq, nr, as, ns, gB, nt, gC, nu, nv int32
	var at, gD, gE, gF, de, nw, nx, a0, gG, gH, gI, gJ, ny, nz, cj, df int32
	var gK, gL, gM, gN, dg, a1, gO, gP, nA, aH, gQ, a2, gR, gS, gT, gU int32
	var gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, nB, g9 int32
	var ha, ad, ae, af, ag, ck, nC, nD, hb, nE, hc, hd, he, hf, hg, bm int32
	var dh, nF, nG, au, nH, hh, nI, hi, nJ, nK, cl, hj, hk, av, nL, di int32
	var hl, nM, nN, hm, nO, nP, aw, dj, nQ, hn, nR, ho, nS, nT, cm, hp int32
	var hq, bn, dk, nU, dl, hr, nV, nW, hs, X, ht, ax, J, hu, nX, nY int32
	var hv, hw, dm, bo, bp, nZ, hx, dn, aI, ay, n0, n1, hy, bq, n2, do int32
	var hz, dp, hA, dq, hB, dr, hC, hD, n3, n4, n5, ds, hE, hF, dt, n6 int32
	var hG, cn, hH, hI, n7, du, hJ, n8, n9, oa, hK, ob, hL, oc, od, dv int32
	var a3, br, dw, hM, K, hN, oe, of, co, hO, hP, hQ, hR, hS, og, dx int32
	var oh, aJ, hT, oi, oj, a4, hU, hV, hW, ok, cp, hX, hY, hZ, bs, h0 int32
	var h1, h2, cq, Q, h3, h4, ol, h5, om, h6, on, oo, cr, h7, h8, op int32
	var h9, oq, ia, or, os, cs, ah, ib, ot, dy, ou, dz, ic, id, ct, ie int32
	var aK, aL, aM, aN, dA, dB, dC, dD, dE, dF, dG, bt, bu, ig, cu, cv int32
	var cw, cx, cy, bv, dH, dI, dJ, dK, dL, dM, dN, ih, ii, ij, ik, dO int32
	var dP, dQ, dR, dS, dT, dU, il, cz, im, aO, aP, in, io, ip, bw, iq int32
	var ir, is, it, iu, iv, iw, ix, iy, dV, a5, iz, iA, iB, iC, iD, iE int32
	var iF, iG, iH, iI, f, iJ, iK, iL, ov, iM, ow, iN, ox, oy, aQ, dW int32
	var cA, oz, oA, Y, iO, iP, iQ, iR, ai, oB, oC, oD, oE, iS, iT, iU int32
	var iV, iW, oF, iX, oG, iY, oH, oI, aj, dX, iZ, i0, i1, i2, oJ, oK int32
	var oL, oM, az, i3, i4, oN, oO, oP, oQ, i5, oR, oS, dY, bx, i6, i7 int32
	var i8, i9, oT, ja, jb, oU, dZ, oV, by, jc, jd, oW, oX, oY, je, L int32
	var oZ, jf, o0, jg, o1, o2, aA, bz, cB, o3, jh, o4, ji, o5, o6, ak int32
	var d0, jj, jk, jl, jm, o7, o8, o9, pa, aR, jn, jo, jp, pb, pc, d1 int32
	var d2, jq, jr, js, jt, ju, bA, jv, a6, a7, jw, jx, jy, jz, jA, jB int32
	var jC, jD, jE, jF, jG, cC, bB, pd, aS, jH, pe, pf, d3, jI, jJ, jK int32
	var jL, jM, jN, jO, d4, d5, d6, d7, d8, d9, ea, jP, jQ, r, pg, jR int32
	var ph, jS, pi, pj, N, jT, pk, bC, pl, pm, eb, pn, po, pp, al, pq int32
	var pr, ps, pt, pu, ec, jU, jV, jW, bD, pv, bE, jX, jY, jZ, j0, pw int32
	var ed, px, bF, j1, j2, py, pz, pA, j3, aT, pB, aB, j4, pC, pD, j5 int32
	var j6, j7, j8, j9, ka, kb, ee, kc, kd, ef, pE, ke, kf, g, pF, kg int32
	var pG, kh, pH, pI, eg, ki, pJ, kj, pK, kk, pL, pM, aU, cD, kl, km int32
	var kn, ko, kp, kq, kr, pN, ks, pO, kt, pP, pQ, cE, ku, kv, pR, eh int32
	var kw, kx, ky, kz, kA, kB, kC, kD, kE, kF, kG, kH, kI, kJ, ei, kK int32
	var kL, ej, bG, kM, kN, kO, kP, kQ, kR, kS, kT, kU, bH, ek, cF, kV int32
	var kW, kX, kY, kZ, el, em, en, eo, ep, eq, er, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, k0, bT, k1, k2, k3, k4, k5, k6, aV, cG int32
	var cH, u, k, v, w, l, n, o, p, q, x, y, z, A, B, C int32
	var D, E, F, G, cI, k7, k8, k9, la, cJ, lb, lc, ld, le, lf, lg int32
	var lh, li, lj, lk, ll, lm, ln, bU, lo, bV, bW, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, lp, lq, lr, ls, lt, lu, lv, lw, lx, ly, lz, lA, lB int32
	var lC, lD, lE, lF, lG, lH, lI, lJ, lK int32
	_ = mC
	a8 = 0
	lL = m.G0
	b = lL - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a8
	es = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = lM
	et = 94
	lN = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[61])))
	aW = Fn3929(m, lN, b+16, 1, a8, a8)
	a = m.M
	if aW != 0 {
		goto bL
	}
	s = 0
	k = a8
	v = s
	w = et
	l = s
	n = s
	o = s
	p = s
	q = s
	x = s
	y = s
	z = s
	A = s
	B = s
	C = s
	D = s
	E = s
	F = s
	G = s
a:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cI == 0 {
		goto n
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < k7 {
		goto n
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = k8
	if k8 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
n:
	if q == 0 {
		goto o
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < k9 {
		goto o
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = la
	if la != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cJ == 0 {
		goto p
	}
	lb = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < lb {
		goto p
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = lc
	if lc != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
p:
	if p == 0 {
		goto q
	}
	ld = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ld {
		goto q
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = le
	if le != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	if o == 0 {
		goto r
	}
	lf = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < lf {
		goto r
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = lg
	if lg != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	if n == 0 {
		goto s
	}
	lh = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < lh {
		goto s
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = li
	if li != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	if l == 0 {
		goto t
	}
	lj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < lj {
		goto t
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = lk
	if lk != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	if k == 0 {
		goto u
	}
	ll = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ll {
		goto u
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = lm
	if lm != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	ln = m.G1
	Fn3936(m, ln+13384, w, ln+2407)
	a = m.M
	bU = v
	lo = 0
	bV = x
	bW = y
	bX = z
	bY = A
	bZ = B
	b0 = C
	b1 = D
	b2 = E
	b3 = F
	b4 = G
bM:
	if b4 == 0 {
		goto v
	}
	lp = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < lp {
		goto v
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = lq
	if lq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
v:
	if b3 == 0 {
		goto w
	}
	lr = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < lr {
		goto w
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = ls
	if ls != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
w:
	if b2 == 0 {
		goto x
	}
	lt = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < lt {
		goto x
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = lu
	if lu != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
x:
	if b1 == 0 {
		goto y
	}
	lv = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < lv {
		goto y
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = lw
	if lw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
y:
	if bU == 0 {
		goto z
	}
	lx = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < lx {
		goto z
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = ly
	if ly != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
z:
	if b0 == 0 {
		goto A
	}
	lz = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < lz {
		goto A
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = lA
	if lA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
A:
	if bZ == 0 {
		goto B
	}
	lB = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < lB {
		goto B
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = lC
	if lC != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
B:
	if bY == 0 {
		goto C
	}
	lD = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < lD {
		goto C
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = lE
	if lE != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
C:
	if bX == 0 {
		goto D
	}
	lF = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < lF {
		goto D
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = lG
	if lG != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
D:
	if bW == 0 {
		goto E
	}
	lH = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < lH {
		goto E
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = lI
	if lI != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
E:
	if bV == 0 {
		goto F
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < lJ {
		goto F
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = lK
	if lK != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
F:
	m.G0 = b + 64
	return lo
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aW
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	lO = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[60])))
	aC = Fn3930(m, aW, lP)
	a = m.M
	if aC == j {
		k = j
		v = j
		w = et
		l = j
		n = j
		o = j
		p = j
		q = j
		x = j
		y = j
		z = j
		A = j
		B = j
		C = j
		D = j
		E = j
		F = j
		G = j
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(aC)))
	lQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if lQ != 0 {
		cL = cK
		b5 = 0
		goto ad
	}
	if cK <= 1073741823 {
		goto bN
	}
	d = aC
G:
	ew = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ew {
		goto ae
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ex
	if ex != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ae:
	ey = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ey
	ez = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[62])))
	cM = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[63])))
	lS = *(*int32)(unsafe.Add(a, uint32(cM)+12))
	a9 = m.Env.X_PyDict_GetItem_KnownHash(m, lR, cM, lS)
	a = m.M
	if a9 == ey {
		goto bO
	}
	eA = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < eA {
		Z = a9
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = eA + 1
	Z = a9
af:
	lW = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	lX = m.G22
	if lW == lX {
		goto bP
	}
	ba = Z
	aX = 0
	eH = -2147483647
	eI = b + 20
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aX
	lY = Fn3935(m, ba, eI, eH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lY
	if aX == 0 {
		goto H
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eJ {
		goto H
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eK
	if eK != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
H:
	eL = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < eL {
		goto ag
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = eM
	if eM != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
ag:
	cP = 0
	cQ = 96
	aD = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aD == cP {
		cG = cP
		cH = cQ
		goto e
	}
	lZ = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[64])))
	l4 = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(l4)+72))
	if eO == 0 {
		goto bR
	}
	l5 = m.T0[eO].(func(*base.Module, int32, int32) int32)(m, aD, eN)
	a = m.M
	O = l5
bS:
	if O == 0 {
		cG = cP
		cH = cQ
		goto e
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eP {
		goto ah
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eQ
	if eQ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	eR = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eR {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = eR + 1
bT:
	eS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eS
	l7 = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O
	h = m.Env.PyObject_VectorcallMethod(m, l8, b+16, int32(-2147483647), eS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	eT = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eT {
		goto I
	}
	cR = eT + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cR
	if cR != 0 {
		eV = cR
		goto bU
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eU {
		goto I
	}
	eV = eU
bU:
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eW
	if eW != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
I:
	cS = 0
	if h == cS {
		cG = cS
		cH = cQ
		goto e
	}
	e = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	if e != 0 {
		goto bV
	}
	H = 0
	k = cS
	v = H
	w = 97
	l = H
	n = H
	o = H
	p = H
	q = H
	x = H
	y = H
	z = H
	A = H
	B = H
	C = H
	D = H
	E = H
	F = h
	G = d
	goto a
ad:
	if 1073741823 < cL {
		d = b5
		goto G
	}
	ev = cL + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ev
	if ev != 0 {
		d = b5
		goto G
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	d = b5
	goto G
bN:
	eu = cK + 1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eu
	cL = eu
	b5 = aC
	goto ad
e:
	u = 0
	k = cG
	v = u
	w = cH
	l = u
	n = u
	o = u
	p = u
	q = u
	x = u
	y = u
	z = u
	A = u
	B = u
	C = u
	D = u
	E = u
	F = u
	G = d
	goto a
ai:
	cG = 0
	cH = 96
	goto e
bO:
	eB = m.Env.PyErr_Occurred(m)
	a = m.M
	if eB == 0 {
		goto bW
	}
	lT = m.G17
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	lV = m.Env.PyErr_GivenExceptionMatches(m, eB, lU)
	a = m.M
	if lV == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bW:
	eC = Fn3938(m, cM)
	a = m.M
	if eC == 0 {
		goto ai
	}
	Z = eC
	goto af
bP:
	cN = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	eD = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < eD {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = eD + 1
bX:
	eE = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < eE {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = eE + 1
bY:
	eF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eF {
		goto aj
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eG
	if eG != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aj:
	ba = cN
	aX = cO
	eH = 2
	eI = b + 16
	goto bQ
bR:
	l6 = m.Env.PyObject_GetAttr(m, aD, eN)
	a = m.M
	O = l6
	goto bS
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	l9 = m.G5
	eX = *(*int32)(unsafe.Add(a, uint32(l9)))
	if 1073741823 < eX {
		goto bZ
	}
	ma = m.G5
	*(*int32)(unsafe.Add(a, uint32(ma))) = eX + 1
bZ:
	eY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eY {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eY + 1
b0:
	mb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mc = m.G22
	if mb == mc {
		goto b1
	}
	am = 0
	aE = d
	b6 = -2147483645
	b7 = b + 16 | 4
J:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = am
	md = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = md
	me = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = mf
	mg = Fn3935(m, aE, b7, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = mg
	if am == 0 {
		goto K
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < e3 {
		goto K
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = e4
	if e4 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
K:
	e5 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < e5 {
		goto ak
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = e6
	if e6 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
ak:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+60))
	mh = m.G5
	e7 = 0
	if aa == e7 {
		k0 = mh
		goto al
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	mi = m.G37
	if e8 == mi {
		goto b2
	}
	mj = m.G32
	if e8 != mj {
		goto b3
	}
b2:
	e9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < e9 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = e9 + 1
b4:
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fa
	I = aa
	cV = fa
b5:
	fc = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fc {
		goto am
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fd
	if fd != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
am:
	fe = 16
	cW = b + fe | 4
	ff = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ff
	mn = m.G5
	ca = ff
	c = mn
L:
	t = ca
an:
	if cV != 0 {
		goto b6
	}
	mo = *(*int32)(unsafe.Add(a, uint32(I)+4))
	mp = m.G37
	fg = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if mo != mp {
		goto b7
	}
	if fg <= cb {
		goto f
	}
	mq = *(*int32)(unsafe.Add(a, uint32(I)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(mq+cb<<2)))
	fh = *(*int32)(unsafe.Add(a, uint32(cX)))
	if fh < 1073741824 {
		cZ = cX
		fj = fh
		goto ao
	}
	cc = cX
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cc
	mr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mr + 1
	f = cc
b8:
	if t == 0 {
		goto M
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < iJ {
		goto M
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = iK
	if iK != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	iL = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < iL {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = iL + 1
b9:
	ov = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[67])))
	ow = *(*int32)(unsafe.Add(a, uint32(f)+4))
	iN = *(*int32)(unsafe.Add(a, uint32(ow)+72))
	if iN == 0 {
		goto ca
	}
	ox = m.T0[iN].(func(*base.Module, int32, int32) int32)(m, f, iM)
	a = m.M
	aQ = ox
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aQ
	dW = 104
	if aQ != 0 {
		goto cc
	}
	cA = 0
	d5 = cA
	d6 = dW
	d7 = cA
	d8 = cA
	d9 = cA
	ea = l1
aq:
	bL = d5
	bM = d6
	bN = d7
	bO = d8
	bP = d9
	bQ = ea
	bR = 0
g:
	bS = 0
	k = bL
	v = f
	w = bM
	l = bN
	n = bO
	o = bP
	p = bQ
	q = I
	x = bR
	y = bS
	z = bS
	A = bS
	B = bS
	C = bS
	D = c
	E = e
	F = h
	G = d
	goto a
b1:
	bb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eZ = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < eZ {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = eZ + 1
cd:
	e0 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < e0 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = e0 + 1
ce:
	cT = 4
	cU = b + 16
	e1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e1 {
		am = bc
		aE = bb
		b6 = cT
		b7 = cU
		goto J
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e2
	if e2 != 0 {
		am = bc
		aE = bb
		b6 = cT
		b7 = cU
		goto J
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	am = bc
	aE = bb
	b6 = cT
	b7 = cU
	goto J
ar:
	aV = 0
	k = e7
	v = aV
	w = 101
	l = k1
	n = k2
	o = k3
	p = k4
	q = k5
	x = aV
	y = aV
	z = aV
	A = aV
	B = aV
	C = aV
	D = k6
	E = e
	F = h
	G = d
	goto a
al:
	bT = 0
	k1 = bT
	k2 = bT
	k3 = bT
	k4 = bT
	k5 = bT
	k6 = k0
	goto ar
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = -1
	mk = m.G5
	b8 = m.Env.PyObject_GetIter(m, aa)
	a = m.M
	if b8 == 0 {
		k0 = mk
		goto al
	}
	ml = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(ml)+112))
	mm = m.G5
	if fb != 0 {
		I = b8
		cV = fb
		goto b5
	}
	b9 = 0
	k1 = b9
	k2 = b9
	k3 = b9
	k4 = b9
	k5 = b8
	k6 = mm
	goto ar
d:
	bK = 0
	bL = bK
	bM = bJ
	bN = bK
	bO = bK
	bP = bK
	bQ = bK
	bR = ai
	goto g
as:
	bJ = 108
	goto d
N:
	bI = 0
	k = el
	v = r
	w = em
	l = en
	n = eo
	o = ep
	p = eq
	q = I
	x = er
	y = bI
	z = bI
	A = bI
	B = bI
	C = bI
	D = c
	E = e
	F = h
	G = d
	goto a
at:
	el = kV
	em = kW
	en = kX
	eo = kY
	ep = kZ
	eq = 0
	er = ai
	goto N
au:
	cF = 0
	kV = cF
	kW = jT
	kX = cF
	kY = cF
	kZ = cF
	goto at
av:
	ek = 0
	kV = ek
	kW = 110
	kX = ek
	kY = ek
	kZ = r
	goto at
aw:
	bH = 0
	k = kM
	v = kN
	w = kO
	l = kP
	n = kQ
	o = kR
	p = kS
	q = kT
	x = kU
	y = bH
	z = bH
	A = bH
	B = bH
	C = bH
	D = c
	E = e
	F = h
	G = d
	goto a
cf:
	bG = 0
	kM = bG
	kN = g
	kO = ej
	kP = bG
	kQ = bG
	kR = bG
	kS = bG
	kT = I
	kU = ai
	goto aw
O:
	goto cf
cg:
	ei = *(*int32)(unsafe.Add(a, uint32(b)+52))
	kK = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < kK {
		goto ax
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = kL
	if kL != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	t = g
	goto an
ay:
	kM = kC
	kN = kD
	kO = kE
	kP = kF
	kQ = kG
	kR = kH
	kS = kI
	kT = kJ
	kU = 0
	goto aw
az:
	kC = kw
	kD = kx
	kE = ky
	kF = kz
	kG = kA
	kH = kB
	kI = 0
	kJ = I
	goto ay
f:
	fl = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fl {
		goto aA
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fm
	if fm != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aA:
	mv = m.G5
	mw = m.G11
	mx = m.G12
	fn = base.B2i32(c == mx) | (base.B2i32(c == mw) | base.B2i32(c == mv))
	if fn != 1 {
		goto ch
	}
	my = m.G12
	fq = base.B2i32(c == my)
ci:
	if fq != 0 {
		goto cj
	}
	bd = 0
	ad = bd
	ae = bd
	af = bd
	ag = bd
	ck = bd
P:
	nC = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[68])))
	hb = Fn3983(m, l2, nD)
	a = m.M
	if 0 <= hb {
		goto ck
	}
	cx = 0
	cy = 143
Q:
	bv = 0
	dH = cx
	dI = cy
	dJ = bv
	dK = bv
	dL = bv
	dM = bv
	dN = bv
aB:
	ih = 0
	k = dH
	v = t
	w = dI
	l = dJ
	n = dK
	o = dL
	p = dM
	q = dN
	x = ih
	y = ih
	z = ad
	A = ae
	B = af
	C = ag
	D = c
	E = e
	F = h
	G = d
	goto a
b6:
	c0 = m.T0[cV].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c0
	if c0 != 0 {
		f = c0
		goto b8
	}
	fk = m.Env.PyErr_Occurred(m)
	a = m.M
	if fk == 0 {
		goto f
	}
	ms = m.G27
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	mu = Fn3987(m, fk, mt)
	a = m.M
	if mu != 0 {
		goto cl
	}
	cd = 0
	kw = cd
	kx = t
	ky = 101
	kz = cd
	kA = cd
	kB = cd
	goto az
ao:
	*(*int32)(unsafe.Add(a, uint32(cZ))) = fj + 1
	cc = cZ
	goto ap
b7:
	if fg <= cb {
		goto f
	}
	cY = *(*int32)(unsafe.Add(a, uint32(I+fe+cb<<2)))
	fi = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < fi {
		cc = cY
		goto ap
	}
	cZ = cY
	fj = fi
	goto ao
cl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
aC:
	k = iz
	v = t
	w = iA
	l = iB
	n = iC
	o = iD
	p = iE
	q = an
	x = iF
	y = iG
	z = iH
	A = iI
	B = i
	C = aF
	D = c
	E = e
	F = h
	G = d
	goto a
R:
	a5 = 0
	iz = dV
	iA = 119
	iB = a5
	iC = a5
	iD = a5
	iE = a5
	iF = a5
	iG = a5
	iH = ao
	iI = P
	goto aC
aD:
	iz = iq
	iA = ir
	iB = is
	iC = it
	iD = iu
	iE = iv
	iF = iw
	iG = ix
	iH = iy
	iI = T
	goto aC
aE:
	bw = 0
	iq = in
	ir = io
	is = ip
	it = bw
	iu = bw
	iv = bw
	iw = bw
	ix = bw
	iy = ao
	goto aD
b:
	in = aO
	io = aP
	ip = 0
	goto aE
aF:
	aO = im
	aP = 121
	goto b
h:
	aO = cz
	aP = 124
	goto b
aG:
	aO = aq
	aP = 130
	goto b
S:
	il = 0
	iq = dP
	ir = dQ
	is = dR
	it = dS
	iu = dT
	iv = dU
	iw = il
	ix = il
	iy = bk
	goto aD
aH:
	dO = 0
	dP = ii
	dQ = ij
	dR = ik
	dS = dO
	dT = dO
	dU = dO
	goto S
cm:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aY
	ft = aY
	ao = aY
	fu = aY
	fv = aY
	fw = aY
cn:
	fx = ft
	bf = fv
	fy = fu
	fz = fw
co:
	P = fz
	R = fy
	S = fx
aI:
	ab = 0
	mF = *(*int32)(unsafe.Add(a, uint32(b)+48))
	mG = *(*int32)(unsafe.Add(a, uint32(b)+44))
	mH = Fn3989(m, an, mF, b+56, b+52, b+60, mG)
	a = m.M
	switch mH + 1 {
	case 0:
		k = ab
		v = t
		w = fs
		l = ab
		n = ab
		o = ab
		p = ab
		q = an
		x = ab
		y = ab
		z = ao
		A = P
		B = R
		C = S
		D = c
		E = e
		F = h
		G = d
		goto a
	case 1:
		goto cp
	default:
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if S == 0 {
		goto T
	}
	fA = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fA {
		goto T
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fB
	if fB != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
T:
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if R == 0 {
		goto U
	}
	fC = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fC {
		goto U
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fD
	if fD != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
U:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c4
	fE = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[62])))
	c5 = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[69])))
	mJ = *(*int32)(unsafe.Add(a, uint32(c5)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, mI, c5, mJ)
	a = m.M
	if bg == c4 {
		goto cq
	}
	fF = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fF {
		ac = bg
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = fF + 1
	ac = bg
aJ:
	mN = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	mO = m.G22
	if mN == mO {
		goto cr
	}
	fM = -2147483645
	fN = 0
	bh = ac
	fO = cW
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fN
	mP = Fn3935(m, bh, fO, fM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = mP
	cf = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cf == 0 {
		goto V
	}
	fP = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < fP {
		goto V
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = fQ
	if fQ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	fR = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fR {
		goto aK
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fS
	if fS != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
aK:
	T = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if T != 0 {
		goto ct
	}
	dV = 0
	goto R
W:
	be = 0
	kC = c2
	kD = t
	kE = c3
	kF = be
	kG = be
	kH = be
	kI = be
	kJ = be
	goto ay
ch:
	fo = 0
	fp = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if fo <= fp {
		fq = fp
		goto ci
	}
	c2 = fo
	c3 = 116
	goto W
cj:
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c1
	mz = m.G5
	if l1 == mz {
		fr = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = fr + 14935
		mA = m.G4
		mB = *(*int32)(unsafe.Add(a, uint32(mA)))
		mC = m.Env.PyErr_Format(m, mB, fr+104551, b)
		a = m.M
		c2 = c1
		c3 = 117
		goto W
	}
	mD = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[70])))
	an = Fn3988(m, l1, mE, b+48, b+44)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an
	fs = 117
	if an != 0 {
		goto cm
	}
	c2 = c1
	c3 = fs
	goto W
cu:
	gj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gj {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = gj + 1
cv:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	m1 = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[71])))
	V = m.Env.PyObject_VectorcallMethod(m, m2, b+16, int32(-2147483647), aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	Fn3923(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aq
	if V != 0 {
		goto cw
	}
	aO = aq
	aP = 129
	goto b
aL:
	mV = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	mW = m.G22
	if mV == mW {
		goto cx
	}
	aZ = 0
	f7 = -2147483647
	bj = ap
	f8 = b + 20
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aZ
	U = Fn3935(m, bj, f8, f7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	if aZ == 0 {
		goto X
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < f9 {
		goto X
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ga
	if ga != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
X:
	gb = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gb {
		goto aM
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gc
	if gc != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aM:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dc
	if U == dc {
		cz = dc
		goto h
	}
	mX = m.G12
	if U == mX {
		goto aN
	}
	mY = m.G11
	if U == mY {
		goto aN
	}
	mZ = m.G5
	if U != mZ {
		goto cz
	}
aN:
	m0 = m.G12
	gf = base.B2i32(U == m0)
cA:
	gg = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gg {
		goto aO
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gh
	if gh != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aO:
	gi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gi
	if gf == gi {
		fx = aF
		bf = 1
		fy = i
		fz = T
		goto co
	}
	goto cu
cp:
	f1 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < f1 {
		ad = ao
		ae = P
		af = R
		ag = S
		ck = bf
		goto P
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = f2
	if f2 != 0 {
		ad = ao
		ae = P
		af = R
		ag = S
		ck = bf
		goto P
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	ad = ao
	ae = P
	af = R
	ag = S
	ck = bf
	goto P
cB:
	fX = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[62])))
	c9 = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[72])))
	mR = *(*int32)(unsafe.Add(a, uint32(c9)+12))
	bi = m.Env.X_PyDict_GetItem_KnownHash(m, mQ, c9, mR)
	a = m.M
	if bi == 0 {
		goto cC
	}
	fY = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fY {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = fY + 1
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bi
	ap = bi
	goto aL
cq:
	fG = m.Env.PyErr_Occurred(m)
	a = m.M
	if fG == 0 {
		goto cE
	}
	mK = m.G17
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	mM = m.Env.PyErr_GivenExceptionMatches(m, fG, mL)
	a = m.M
	if mM == 0 {
		dV = ab
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cE:
	fH = Fn3938(m, c5)
	a = m.M
	if fH == 0 {
		dV = ab
		goto R
	}
	ac = fH
	goto aJ
cr:
	ce = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ce
	c6 = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	fI = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < fI {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = fI + 1
cF:
	fJ = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < fJ {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = fJ + 1
cG:
	fK = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fK {
		goto aP
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fL
	if fL != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aP:
	fM = 4
	fN = ce
	bh = c6
	fO = b + 16
	goto cs
ct:
	if P == 0 {
		goto Y
	}
	fT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fT {
		goto Y
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fU
	if fU != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
Y:
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c7
	fV = m.Env.PyDict_Contains(m, e, aF)
	a = m.M
	if fV < c7 {
		im = c7
		goto aF
	}
	if fV == 1 {
		P = T
		R = i
		S = aF
		goto aI
	}
	c8 = 0
	fW = m.Env.PyDict_Contains(m, e, T)
	a = m.M
	if fW < c8 {
		im = c8
		goto aF
	}
	if fW == 1 {
		P = T
		R = i
		S = aF
		goto aI
	}
	goto cB
cC:
	fZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if fZ == 0 {
		goto aQ
	}
	mS = m.G17
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	mU = m.Env.PyErr_GivenExceptionMatches(m, fZ, mT)
	a = m.M
	if mU != 0 {
		goto cH
	}
	f0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f0
	cz = f0
	goto h
aQ:
	da = Fn3938(m, c9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = da
	if da != 0 {
		ap = da
		goto aL
	}
	cz = c8
	goto h
cH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aQ
cx:
	cg = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	db = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	f3 = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < f3 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = f3 + 1
cI:
	f4 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < f4 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = f4 + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cg
	f5 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < f5 {
		goto aR
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = f6
	if f6 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aR:
	aZ = db
	f7 = 2
	bj = cg
	f8 = b + 16
	goto cy
cz:
	gd = 0
	ge = m.Env.PyObject_IsTrue(m, U)
	a = m.M
	if ge < gd {
		cz = gd
		goto h
	}
	gf = ge
	goto cA
cw:
	m3 = m.G12
	if V == m3 {
		goto aS
	}
	m4 = m.G11
	if V == m4 {
		goto aS
	}
	m5 = m.G5
	if V != m5 {
		goto cK
	}
aS:
	m6 = m.G12
	gm = base.B2i32(V == m6)
cL:
	gn = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gn {
		goto aT
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gp
	if gp != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aT:
	gq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gq
	if gm == gq {
		goto cM
	}
	m7 = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[73])))
	ar = Fn3931(m, m8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ar
	if ar == 0 {
		goto aG
	}
	m9 = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[74])))
	na = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	gs = *(*int32)(unsafe.Add(a, uint32(na)+72))
	if gs == 0 {
		goto cN
	}
	nb = m.T0[gs].(func(*base.Module, int32, int32) int32)(m, ar, gr)
	a = m.M
	ch = nb
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ch
	if ch == 0 {
		goto aG
	}
	gt = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gt {
		goto aU
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = gu
	if gu != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	bk = ch
aV:
	Fn3923(m, ao)
	a = m.M
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bl
	no = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[73])))
	W = Fn3931(m, np)
	a = m.M
	if W != 0 {
		goto cP
	}
	ii = 0
	ij = 136
	ik = bl
	goto aH
cK:
	gk = 0
	gl = m.Env.PyObject_IsTrue(m, V)
	a = m.M
	if gk <= gl {
		gm = gl
		goto cL
	}
	in = 0
	io = 129
	ip = gk
	goto aE
cM:
	nd = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[75])))
	ne = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(ne)+72))
	if gw == 0 {
		goto cQ
	}
	nf = m.T0[gw].(func(*base.Module, int32, int32) int32)(m, i, gv)
	a = m.M
	aG = nf
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aG
	if aG != 0 {
		goto cS
	}
	aO = aq
	aP = 131
	goto b
cN:
	nc = m.Env.PyObject_GetAttr(m, ar, gr)
	a = m.M
	ch = nc
	goto cO
cQ:
	ng = m.Env.PyObject_GetAttr(m, i, gv)
	a = m.M
	aG = ng
	goto cR
cS:
	gx = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gx {
		goto aW
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = gy
	if gy != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aW:
	nh = m.G5
	if aG == nh {
		goto cT
	}
	ni = m.G1
	nj = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[76])))
	dd = Fn3931(m, nj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dd
	if dd != 0 {
		bk = dd
		goto aV
	}
	aO = aq
	aP = 133
	goto b
cT:
	nk = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[77])))
	nl = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gA = *(*int32)(unsafe.Add(a, uint32(nl)+72))
	if gA == 0 {
		goto cU
	}
	nm = m.T0[gA].(func(*base.Module, int32, int32) int32)(m, i, gz)
	a = m.M
	ci = nm
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ci
	if ci != 0 {
		bk = ci
		goto aV
	}
	aO = aq
	aP = 135
	goto b
cU:
	nn = m.Env.PyObject_GetAttr(m, i, gz)
	a = m.M
	ci = nn
	goto cV
cP:
	nq = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[73])))
	as = Fn3931(m, nr)
	a = m.M
	if as != 0 {
		goto cW
	}
	gG = 0
	gH = 138
	gI = bl
cX:
	gJ = 0
	dP = gG
	dQ = gH
	dR = gI
	dS = gJ
	dT = gJ
	dU = W
	goto S
cY:
	nB = m.Env.PyDict_SetItem(m, e, T, a2)
	a = m.M
	if 0 <= nB {
		goto cZ
	}
	ii = gZ
	ij = 136
	ik = 0
	goto aH
aX:
	dP = g4
	dQ = g5
	dR = g6
	dS = 0
	dT = g7
	dU = g8
	goto S
c0:
	ny = *(*int32)(unsafe.Add(a, uint32(W)+4))
	nz = m.G22
	if ny == nz {
		goto c1
	}
	dg = 0
	a1 = W
	gO = -2147483646
	gP = cW
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dg
	nA = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[78])))
	if aH == 0 {
		g1 = at
		g2 = a0
		g3 = a1
		goto c3
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gQ {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = gQ + 1
c4:
	a2 = m.Env.PyObject_Vectorcall(m, a1, gP, gO, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a2
	Fn3923(m, dg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	gR = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gR {
		goto aY
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gS
	if gS != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aY:
	gT = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gT {
		goto aZ
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gU
	if gU != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aZ:
	gV = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gV {
		goto a0
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gW
	if gW != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
a0:
	gX = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gX {
		goto a1
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = gY
	if gY != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
a1:
	gZ = 0
	if a2 != 0 {
		goto cY
	}
	g0 = 0
	g1 = gZ
	g2 = g0
	g3 = g0
c3:
	g4 = g1
	g5 = 136
	g6 = 0
	g7 = g2
	g8 = g3
	goto aX
cW:
	ns = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[79])))
	nt = *(*int32)(unsafe.Add(a, uint32(as)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(nt)+72))
	if gC == 0 {
		goto c5
	}
	nu = m.T0[gC].(func(*base.Module, int32, int32) int32)(m, as, gB)
	a = m.M
	at = nu
c6:
	if at != 0 {
		goto c7
	}
	g4 = 0
	g5 = 138
	g6 = bl
	g7 = as
	g8 = W
	goto aX
c5:
	nv = m.Env.PyObject_GetAttr(m, as, gB)
	a = m.M
	at = nv
	goto c6
c7:
	gD = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gD {
		goto a2
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gE
	if gE != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
a2:
	gF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gF {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = gF + 1
c8:
	de = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = de
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	nw = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[80])))
	a0 = m.Env.PyObject_VectorcallMethod(m, nx, b+16, int32(-2147483647), de)
	a = m.M
	Fn3923(m, i)
	a = m.M
	if a0 != 0 {
		goto c0
	}
	gG = at
	gH = 139
	gI = de
	goto cX
c1:
	cj = *(*int32)(unsafe.Add(a, uint32(W)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cj
	df = *(*int32)(unsafe.Add(a, uint32(W)+8))
	gK = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < gK {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = gK + 1
c9:
	gL = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < gL {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = gL + 1
da:
	gM = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gM {
		goto a3
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gN
	if gN != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
a3:
	dg = cj
	a1 = df
	gO = 3
	gP = b + 16
	goto c2
cZ:
	g9 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < g9 {
		goto a4
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ha
	if ha != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	ft = aF
	ao = bk
	fu = i
	fv = bf
	fw = T
	goto cn
ck:
	if fn == 0 {
		goto db
	}
	nE = m.G12
	he = base.B2i32(c == nE)
dc:
	hf = 0
	if he != 0 {
		goto dd
	}
	bt = hf
	bu = 0
i:
	ig = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ig {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ig + 1
de:
	bU = t
	lo = e
	bV = bt
	bW = bu
	bX = ad
	bY = ae
	bZ = af
	b0 = ag
	b1 = c
	b2 = e
	b3 = h
	b4 = d
	goto bM
db:
	hc = 0
	hd = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if hc <= hd {
		he = hd
		goto dc
	}
	cx = hc
	cy = 146
	goto Q
j:
	cw = 0
	dH = bm
	dI = cu
	dJ = cw
	dK = cw
	dL = cw
	dM = cw
	dN = cv
	goto aB
dd:
	hg = 0
	if hb|ck == hg {
		bt = hf
		bu = hg
		goto i
	}
	bm = 0
	dh = 150
	nF = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[73])))
	au = Fn3931(m, nG)
	a = m.M
	if au == bm {
		cx = bm
		cy = dh
		goto Q
	}
	nH = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[81])))
	nI = *(*int32)(unsafe.Add(a, uint32(au)+4))
	hi = *(*int32)(unsafe.Add(a, uint32(nI)+72))
	if hi == 0 {
		goto df
	}
	nJ = m.T0[hi].(func(*base.Module, int32, int32) int32)(m, au, hh)
	a = m.M
	cl = nJ
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cl
	if cl == 0 {
		cu = dh
		cv = au
		goto j
	}
	hj = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hj {
		goto a5
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hk
	if hk != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
a5:
	av = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if av == 0 {
		cx = bm
		cy = dh
		goto Q
	}
	nL = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[82])))
	hl = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < hl {
		hm = di
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = hl + 1
	nM = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[82])))
	hm = nN
dh:
	*(*int32)(unsafe.Add(a, uint32(av)+20)) = cl
	*(*int32)(unsafe.Add(a, uint32(av)+16)) = hm
	nO = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[73])))
	aw = Fn3931(m, nP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aw
	dj = 151
	if aw == 0 {
		cu = dj
		cv = av
		goto j
	}
	nQ = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[83])))
	nR = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ho = *(*int32)(unsafe.Add(a, uint32(nR)+72))
	if ho == 0 {
		goto di
	}
	nS = m.T0[ho].(func(*base.Module, int32, int32) int32)(m, aw, hn)
	a = m.M
	cm = nS
dj:
	if cm == 0 {
		cu = dj
		cv = av
		goto j
	}
	hp = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hp {
		goto a6
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hq
	if hq != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
a6:
	bn = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bn
	if bn != 0 {
		goto dk
	}
	dk = 0
	dH = bm
	dI = dj
	dJ = dk
	dK = dk
	dL = dk
	dM = cm
	dN = av
	goto aB
df:
	nK = m.Env.PyObject_GetAttr(m, au, hh)
	a = m.M
	cl = nK
	goto dg
di:
	nT = m.Env.PyObject_GetAttr(m, aw, hn)
	a = m.M
	cm = nT
	goto dj
dk:
	nU = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[84])))
	hr = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < hr {
		hs = dl
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = hr + 1
	nV = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[84])))
	hs = nW
dl:
	*(*int32)(unsafe.Add(a, uint32(bn)+20)) = cm
	*(*int32)(unsafe.Add(a, uint32(bn)+16)) = hs
	X = m.Env.PyList_New(m, int32(2))
	a = m.M
	if X == 0 {
		cu = 149
		cv = av
		goto j
	}
	ht = *(*int32)(unsafe.Add(a, uint32(X)+12))
	*(*int32)(unsafe.Add(a, uint32(ht)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(ht))) = av
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ax
	J = m.Env.PyList_New(m, ax)
	a = m.M
	if J == ax {
		aK = ax
		aL = ax
		aM = ax
		aN = ax
		goto c
	}
	hu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	nX = m.G37
	if hu == nX {
		goto dm
	}
	nY = m.G32
	if hu != nY {
		goto dn
	}
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h
	hv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hv {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = hv + 1
do:
	hw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hw
	dn = hw
dp:
	aI = 0
dq:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if dn != 0 {
		goto dr
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	n1 = m.G37
	hy = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if n0 != n1 {
		goto ds
	}
	if hy <= bq {
		goto k
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	do = *(*int32)(unsafe.Add(a, uint32(n2+bq<<2)))
	hz = *(*int32)(unsafe.Add(a, uint32(do)))
	if hz < 1073741824 {
		dq = do
		hB = hz
		goto a7
	}
	dr = do
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bq + 1
	Q = dr
dt:
	if aI == 0 {
		goto Z
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < h3 {
		goto Z
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = h4
	if h4 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
Z:
	ol = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[67])))
	om = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	h6 = *(*int32)(unsafe.Add(a, uint32(om)+72))
	if h6 == 0 {
		goto du
	}
	on = m.T0[h6].(func(*base.Module, int32, int32) int32)(m, Q, h5)
	a = m.M
	cr = on
dv:
	h7 = 0
	if cr != 0 {
		goto dw
	}
	h8 = 0
	aK = Q
	aL = h8
	aM = h8
	aN = h7
c:
	Fn3923(m, aK)
	a = m.M
	dA = ax
	dB = 153
	dC = 0
	dD = aL
	dE = aM
	dF = J
	dG = aN
a9:
	k = dA
	v = t
	w = dB
	l = dC
	n = dD
	o = dE
	p = dF
	q = dG
	x = 0
	y = X
	z = ad
	A = ae
	B = af
	C = ag
	D = c
	E = e
	F = h
	G = d
	goto a
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = -1
	dm = m.Env.PyObject_GetIter(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dm
	bo = 0
	if dm == bo {
		aK = bo
		aL = bo
		aM = bo
		aN = bo
		goto c
	}
	bp = 0
	nZ = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	hx = *(*int32)(unsafe.Add(a, uint32(nZ)+112))
	if hx == bp {
		aK = bp
		aL = bp
		aM = bp
		aN = bp
		goto c
	}
	dn = hx
	goto dp
dx:
	aK = Q
	aL = ie
	aM = ah
	aN = h7
	goto c
k:
	hE = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < hE {
		goto ba
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = hF
	if hF != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ba:
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dt
	Fn3923(m, aI)
	a = m.M
	n6 = m.Env.PyObject_RichCompare(m, J, X, int32(2))
	a = m.M
	hG = Fn3984(m, n6)
	a = m.M
	if dt <= hG {
		goto dy
	}
	cn = 0
	dA = dt
	dB = 153
	dC = cn
	dD = cn
	dE = cn
	dF = J
	dG = cn
	goto a9
dr:
	hC = m.T0[dn].(func(*base.Module, int32) int32)(m, ay)
	a = m.M
	if hC != 0 {
		Q = hC
		goto dt
	}
	hD = m.Env.PyErr_Occurred(m)
	a = m.M
	if hD == 0 {
		goto k
	}
	n3 = m.G27
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	n5 = Fn3987(m, hD, n4)
	a = m.M
	if n5 != 0 {
		goto dz
	}
	ds = 0
	aK = aI
	aL = ds
	aM = ds
	aN = ds
	goto c
a7:
	*(*int32)(unsafe.Add(a, uint32(dq))) = hB + 1
	dr = dq
	goto a8
ds:
	if hy <= bq {
		goto k
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ay+bq<<2+16)))
	hA = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < hA {
		dr = dp
		goto a8
	}
	dq = dp
	hB = hA
	goto a7
dz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
dy:
	hH = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hH {
		goto bb
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hI
	if hI != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bb:
	if hG == 0 {
		goto dA
	}
	n7 = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[85])))
	hJ = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < hJ {
		br = du
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = hJ + 1
	n8 = m.G1
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[85])))
	br = n9
bc:
	dw = 0
	hM = m.Env.PySequence_Contains(m, l1, br)
	a = m.M
	if dw <= hM {
		goto dB
	}
	h0 = dw
	h1 = br
	h2 = 0
dC:
	cq = 0
	k = h0
	v = t
	w = 161
	l = h2
	n = cq
	o = cq
	p = cq
	q = cq
	x = h1
	y = X
	z = ad
	A = ae
	B = af
	C = ag
	D = c
	E = e
	F = h
	G = d
	goto a
dA:
	oa = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[67])))
	ob = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hL = *(*int32)(unsafe.Add(a, uint32(ob)+72))
	if hL == 0 {
		goto dD
	}
	oc = m.T0[hL].(func(*base.Module, int32, int32) int32)(m, c, hK)
	a = m.M
	dv = oc
dE:
	if dv != 0 {
		br = dv
		goto bc
	}
	a3 = 0
	dA = a3
	dB = 158
	dC = a3
	dD = a3
	dE = a3
	dF = a3
	dG = a3
	goto a9
dD:
	od = m.Env.PyObject_GetAttr(m, c, hK)
	a = m.M
	dv = od
	goto dE
dB:
	K = br
	hN = hM
dF:
	if hN != 1 {
		goto dG
	}
	oe = m.G1
	of = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[86])))
	co = m.Env.PyNumber_InPlaceAdd(m, K, of)
	a = m.M
	if co != 0 {
		goto dH
	}
	hZ = 162
dI:
	bs = 0
	k = dw
	v = t
	w = hZ
	l = bs
	n = bs
	o = bs
	p = bs
	q = bs
	x = K
	y = X
	z = ad
	A = ae
	B = af
	C = ag
	D = c
	E = e
	F = h
	G = d
	goto a
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	hS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hS {
		dx = c
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hS + 1
	og = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dx = og
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dx
	oh = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[87])))
	if aJ == 0 {
		goto dK
	}
	hT = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < hT {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = hT + 1
dL:
	oi = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[88])))
	a4 = m.Env.PyObject_VectorcallMethod(m, oj, b+16, int32(-2147483647), aJ)
	a = m.M
	Fn3923(m, dx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	hU = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < hU {
		goto bd
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = hV
	if hV != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bd:
	if a4 != 0 {
		goto dM
	}
dK:
	hZ = 163
	goto dI
dN:
	h0 = 0
	h1 = co
	h2 = hQ
	goto dC
dH:
	hO = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < hO {
		goto be
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = hP
	if hP != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
be:
	hQ = 0
	hR = m.Env.PySequence_Contains(m, l1, co)
	a = m.M
	if hQ <= hR {
		K = co
		hN = hR
		goto dF
	}
	goto dN
dM:
	hW = 0
	ok = m.Env.PyDict_SetItem(m, e, K, a4)
	a = m.M
	if !(hW <= ok) {
		cp = 0
		k = hW
		v = t
		w = 163
		l = cp
		n = cp
		o = cp
		p = a4
		q = cp
		x = K
		y = X
		z = ad
		A = ae
		B = af
		C = ag
		D = c
		E = e
		F = h
		G = d
		goto a
	}
	hX = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < hX {
		bt = K
		bu = X
		goto i
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = hY
	if hY != 0 {
		bt = K
		bu = X
		goto i
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	bt = K
	bu = X
	goto i
du:
	oo = m.Env.PyObject_GetAttr(m, Q, h5)
	a = m.M
	cr = oo
	goto dv
dw:
	op = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[89])))
	oq = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	ia = *(*int32)(unsafe.Add(a, uint32(oq)+72))
	if ia == 0 {
		goto dO
	}
	or = m.T0[ia].(func(*base.Module, int32, int32) int32)(m, Q, h9)
	a = m.M
	cs = or
dP:
	if cs != 0 {
		goto dQ
	}
	ib = 0
dR:
	aK = Q
	aL = ib
	aM = 0
	aN = cr
	goto c
dO:
	os = m.Env.PyObject_GetAttr(m, Q, h9)
	a = m.M
	cs = os
	goto dP
dS:
	*(*int32)(unsafe.Add(a, uint32(ah)+20)) = cs
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = cr
	ot = *(*int32)(unsafe.Add(a, uint32(J)+16))
	dy = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if ot <= dy {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = dy + 1
	ou = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(ou+dy<<2))) = ah
	ct = 0
aa:
	ie = 0
	if ct == ie {
		aI = Q
		goto dq
	}
	goto dx
dQ:
	ah = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if ah != 0 {
		goto dS
	}
	ib = cs
	goto dR
dT:
	dz = m.Env.PyList_Append(m, J, ah)
	a = m.M
	ic = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ic {
		ct = dz
		goto aa
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = id
	if id != 0 {
		ct = dz
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	ct = dz
	goto aa
ca:
	oy = m.Env.PyObject_GetAttr(m, f, iM)
	a = m.M
	aQ = oy
	goto cb
bf:
	pg = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[90])))
	ph = *(*int32)(unsafe.Add(a, uint32(r)+4))
	jS = *(*int32)(unsafe.Add(a, uint32(ph)+72))
	if jS == 0 {
		goto dU
	}
	pi = m.T0[jS].(func(*base.Module, int32, int32) int32)(m, r, jR)
	a = m.M
	N = pi
dV:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	jT = 109
	if N == 0 {
		goto au
	}
	pk = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[91])))
	pl = m.G5
	if bC != pl {
		goto dW
	}
	pm = m.G5
	if N != pm {
		goto l
	}
	bE = 1
m:
	jX = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < jX {
		goto bg
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = jY
	if jY != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	if bE != 0 {
		goto dX
	}
	g = r
dY:
	pF = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[89])))
	pG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	kh = *(*int32)(unsafe.Add(a, uint32(pG)+72))
	if kh == 0 {
		goto dZ
	}
	pH = m.T0[kh].(func(*base.Module, int32, int32) int32)(m, g, kg)
	a = m.M
	eg = pH
d0:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eg
	ki = 111
	if eg == 0 {
		ej = ki
		goto O
	}
	pJ = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[83])))
	pK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	kk = *(*int32)(unsafe.Add(a, uint32(pK)+72))
	if kk == 0 {
		goto d1
	}
	pL = m.T0[kk].(func(*base.Module, int32, int32) int32)(m, g, kj)
	a = m.M
	aU = pL
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aU
	if aU == 0 {
		ej = ki
		goto O
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b)+60))
	kl = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < kl {
		goto bh
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = km
	if km != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	kn = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < kn {
		goto bi
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ko
	if ko != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	if cD != aU {
		goto d3
	}
	kp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < kp {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = kp + 1
d4:
	kq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < kq {
		ca = g
		c = g
		goto L
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = kr
	if kr != 0 {
		ca = g
		c = g
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ca = g
	c = g
	goto L
d5:
	jP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < jP {
		goto bj
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = jQ
	if jQ != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	r = d3
	goto bf
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aQ
	oz = m.G1
	oA = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	Y = m.Env.PyObject_VectorcallMethod(m, oA, b+16, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	iO = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < iO {
		goto bk
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = iP
	if iP != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
bk:
	iQ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < iQ {
		goto bl
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = iR
	if iR != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bl:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ai
	if Y == ai {
		bJ = dW
		goto d
	}
	oB = m.G12
	if Y == oB {
		goto bm
	}
	oC = m.G11
	if Y == oC {
		goto bm
	}
	oD = m.G5
	if Y != oD {
		goto d6
	}
bm:
	oE = m.G12
	iU = base.B2i32(Y == oE)
d7:
	iV = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < iV {
		goto bn
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = iW
	if iW != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	if iU != 0 {
		goto d8
	}
	r = f
	goto bf
d9:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a7
	bB = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bB
	pd = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[87])))
	if aS == 0 {
		jO = a7
		goto ea
	}
	jH = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < jH {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = jH + 1
eb:
	pe = m.G1
	pf = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[88])))
	d3 = m.Env.PyObject_VectorcallMethod(m, pf, b+16, int32(-2147483647), aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d3
	if bB == 0 {
		goto ab
	}
	jI = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < jI {
		goto ab
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = jJ
	if jJ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	jK = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < jK {
		goto bo
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = jL
	if jL != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bo:
	jM = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < jM {
		goto bp
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = jN
	if jN != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bp:
	if d3 != 0 {
		goto d5
	}
	jO = 0
ea:
	d4 = 0
	d5 = jE
	d6 = bz
	d7 = d4
	d8 = d4
	d9 = d4
	ea = jO
	goto aq
bq:
	cC = 0
	d5 = jF
	d6 = jG
	d7 = cC
	d8 = cC
	d9 = cC
	ea = cC
	goto aq
d6:
	iS = 0
	iT = m.Env.PyObject_IsTrue(m, Y)
	a = m.M
	if iT < iS {
		jF = iS
		jG = dW
		goto bq
	}
	iU = iT
	goto d7
d8:
	oF = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[67])))
	oG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	iY = *(*int32)(unsafe.Add(a, uint32(oG)+72))
	if iY == 0 {
		goto ec
	}
	oH = m.T0[iY].(func(*base.Module, int32, int32) int32)(m, f, iX)
	a = m.M
	aj = oH
ed:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	dX = 106
	if aj == 0 {
		bJ = dX
		goto d
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)+52))
	i1 = *(*int32)(unsafe.Add(a, uint32(iZ)+56))
	if i1 == 0 {
		goto br
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+4))
	if i2 == 0 {
		goto br
	}
	oJ = m.T0[i2].(func(*base.Module, int32, int32) int32)(m, l1, aj)
	a = m.M
	az = oJ
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = az
	if az == 0 {
		bJ = dX
		goto d
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < i3 {
		goto bt
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = i4
	if i4 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bt:
	oN = m.G1
	oO = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[93])))
	oP = m.Env.PyObject_GetOptionalAttr(m, az, oO, b+16)
	a = m.M
	if oP != 0 {
		goto ee
	}
	oQ = m.G12
	i5 = *(*int32)(unsafe.Add(a, uint32(oQ)))
	if 1073741823 < i5 {
		goto ef
	}
	oR = m.G12
	*(*int32)(unsafe.Add(a, uint32(oR))) = i5 + 1
ef:
	oS = m.G12
	bx = oS
eg:
	i6 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < i6 {
		goto bu
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = i7
	if i7 != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	i8 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < i8 {
		goto bv
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = i9
	if i9 != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	oT = m.G11
	if bx == oT {
		t = f
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	ja = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ja {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ja + 1
eh:
	jb = m.G1
	oU = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[62])))
	dZ = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[69])))
	oV = *(*int32)(unsafe.Add(a, uint32(dZ)+12))
	by = m.Env.X_PyDict_GetItem_KnownHash(m, oU, dZ, oV)
	a = m.M
	if by == 0 {
		goto ei
	}
	jc = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < jc {
		L = by
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = jc + 1
	L = by
bw:
	oZ = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[67])))
	o0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	jg = *(*int32)(unsafe.Add(a, uint32(o0)+72))
	if jg == 0 {
		goto ej
	}
	o1 = m.T0[jg].(func(*base.Module, int32, int32) int32)(m, f, jf)
	a = m.M
	aA = o1
ek:
	bz = 108
	if aA != 0 {
		goto el
	}
	cB = 0
	bL = cB
	bM = bz
	bN = cB
	bO = cB
	bP = L
	bQ = cB
	bR = ai
	goto g
ec:
	oI = m.Env.PyObject_GetAttr(m, f, iX)
	a = m.M
	aj = oI
	goto ed
br:
	if i0 == 0 {
		goto em
	}
	oK = *(*int32)(unsafe.Add(a, uint32(i0)+12))
	if oK != 0 {
		oL = Fn3990(m, l1, aj)
		a = m.M
		az = oL
		goto bs
	}
em:
	oM = Fn3991(m, l1, aj)
	a = m.M
	az = oM
	goto bs
ee:
	dY = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dY
	if dY == 0 {
		bJ = dX
		goto d
	}
	bx = dY
	goto eg
ei:
	jd = m.Env.PyErr_Occurred(m)
	a = m.M
	if jd == 0 {
		goto en
	}
	oW = m.G17
	oX = *(*int32)(unsafe.Add(a, uint32(oW)))
	oY = m.Env.PyErr_GivenExceptionMatches(m, jd, oX)
	a = m.M
	if oY == 0 {
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
en:
	je = Fn3938(m, dZ)
	a = m.M
	if je == 0 {
		goto as
	}
	L = je
	goto bw
ej:
	o2 = m.Env.PyObject_GetAttr(m, f, jf)
	a = m.M
	aA = o2
	goto ek
el:
	o3 = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[67])))
	o4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ji = *(*int32)(unsafe.Add(a, uint32(o4)+72))
	if ji == 0 {
		goto eo
	}
	o5 = m.T0[ji].(func(*base.Module, int32, int32) int32)(m, f, jh)
	a = m.M
	ak = o5
ep:
	if ak != 0 {
		goto eq
	}
	d0 = 0
	bL = d0
	bM = bz
	bN = d0
	bO = aA
	bP = L
	bQ = d0
	bR = ai
	goto g
eo:
	o6 = m.Env.PyObject_GetAttr(m, f, jh)
	a = m.M
	ak = o6
	goto ep
eq:
	jj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jk = *(*int32)(unsafe.Add(a, uint32(jj)+52))
	jl = *(*int32)(unsafe.Add(a, uint32(jj)+56))
	if jl == 0 {
		goto bx
	}
	jm = *(*int32)(unsafe.Add(a, uint32(jl)+4))
	if jm == 0 {
		goto bx
	}
	o7 = m.T0[jm].(func(*base.Module, int32, int32) int32)(m, l1, ak)
	a = m.M
	aR = o7
by:
	if aR != 0 {
		goto er
	}
	jn = 0
	bL = jn
	bM = bz
	bN = ak
	bO = aA
	bP = L
	bQ = jn
	bR = ai
	goto g
bx:
	if jk == 0 {
		goto es
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(jk)+12))
	if o8 != 0 {
		o9 = Fn3990(m, l1, ak)
		a = m.M
		aR = o9
		goto by
	}
es:
	pa = Fn3991(m, l1, ak)
	a = m.M
	aR = pa
	goto by
er:
	jo = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < jo {
		goto bz
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = jp
	if jp != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bz:
	pb = *(*int32)(unsafe.Add(a, uint32(L)+4))
	pc = m.G22
	if pb == pc {
		goto et
	}
	ju = cW
	bA = L
	jv = -2147483645
	a6 = 0
eu:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a6
	a7 = Fn3935(m, bA, ju, jv)
	a = m.M
	if a6 == 0 {
		goto ac
	}
	jw = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < jw {
		goto ac
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = jx
	if jx != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
ac:
	jy = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < jy {
		goto bA
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = jz
	if jz != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bA:
	jA = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < jA {
		goto bB
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = jB
	if jB != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bB:
	jC = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < jC {
		goto bC
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = jD
	if jD != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
bC:
	jE = 0
	if a7 != 0 {
		goto d9
	}
	jF = jE
	jG = bz
	goto bq
et:
	d1 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	jq = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < jq {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(d2))) = jq + 1
ev:
	jr = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < jr {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = jr + 1
ew:
	js = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < js {
		goto bD
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = jt
	if jt != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bD:
	ju = b + 16
	bA = d1
	jv = 4
	a6 = d2
	goto eu
dU:
	pj = m.Env.PyObject_GetAttr(m, r, jR)
	a = m.M
	N = pj
	goto dV
ex:
	pv = m.Env.PyUnicode_Equal(m, N, bC)
	a = m.M
	bE = base.B2i32(pv != 0)
	goto m
l:
	al = m.Env.PyObject_RichCompare(m, N, bC, int32(2))
	a = m.M
	if al == 0 {
		goto au
	}
	pq = m.G12
	if al == pq {
		goto bE
	}
	pr = m.G11
	if al == pr {
		goto bE
	}
	ps = m.G5
	if al != ps {
		goto ey
	}
bE:
	pt = m.G12
	ec = base.B2i32(al == pt)
ez:
	jU = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < jU {
		goto bF
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = jV
	if jV != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bF:
	jW = 0
	if jW <= ec {
		bE = ec
		goto m
	}
	bD = 0
	el = jW
	em = jT
	en = bD
	eo = bD
	ep = bD
	eq = bD
	er = bD
	goto N
dW:
	eb = *(*int32)(unsafe.Add(a, uint32(N)+4))
	pn = m.G23
	if eb == pn {
		goto l
	}
	po = m.G24
	if eb != po {
		goto eA
	}
	if N != bC {
		goto l
	}
	bE = 1
	goto m
eA:
	pp = m.G25
	if eb != pp {
		goto l
	}
	if N != bC {
		goto ex
	}
	bE = 1
	goto m
ey:
	pu = m.Env.PyObject_IsTrue(m, al)
	a = m.M
	ec = pu
	goto ez
dX:
	jZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < jZ {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = jZ + 1
eB:
	j0 = m.G1
	pw = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[62])))
	ed = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[91])))
	px = *(*int32)(unsafe.Add(a, uint32(ed)+12))
	bF = m.Env.X_PyDict_GetItem_KnownHash(m, pw, ed, px)
	a = m.M
	if bF == 0 {
		goto eC
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < j1 {
		aT = bF
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = j1 + 1
	aT = bF
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	pB = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aB
	if aB != 0 {
		goto eD
	}
	kc = r
	kd = aT
eE:
	ef = 0
	el = ef
	em = 110
	en = ef
	eo = ef
	ep = kc
	eq = kd
	er = ai
	goto N
eC:
	j2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j2 == 0 {
		goto eF
	}
	py = m.G17
	pz = *(*int32)(unsafe.Add(a, uint32(py)))
	pA = m.Env.PyErr_GivenExceptionMatches(m, j2, pz)
	a = m.M
	if pA == 0 {
		goto av
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eF:
	j3 = Fn3938(m, ed)
	a = m.M
	if j3 == 0 {
		goto av
	}
	aT = j3
	goto bG
eG:
	pE = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ke = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ke {
		goto bH
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = kf
	if kf != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	g = pE
	goto dY
eD:
	j4 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < j4 {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = j4 + 1
eH:
	pC = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[88])))
	j5 = m.Env.PyObject_VectorcallMethod(m, pD, b+16, int32(-2147483647), aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j5
	j6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < j6 {
		goto bI
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = j7
	if j7 != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bI:
	j8 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < j8 {
		goto bJ
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = j9
	if j9 != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bJ:
	ka = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ka {
		goto bK
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = kb
	if kb != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bK:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ee
	if j5 != 0 {
		goto eG
	}
	kc = ee
	kd = ee
	goto eE
dZ:
	pI = m.Env.PyObject_GetAttr(m, g, kg)
	a = m.M
	eg = pI
	goto d0
d1:
	pM = m.Env.PyObject_GetAttr(m, g, kj)
	a = m.M
	aU = pM
	goto d2
d3:
	pN = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[67])))
	pO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	kt = *(*int32)(unsafe.Add(a, uint32(pO)+72))
	if kt == 0 {
		goto eI
	}
	pP = m.T0[kt].(func(*base.Module, int32, int32) int32)(m, g, ks)
	a = m.M
	cE = pP
eJ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cE
	ku = 114
	if cE == 0 {
		ej = ku
		goto O
	}
	kv = 0
	pR = m.Env.PyDict_SetItem(m, e, cE, g)
	a = m.M
	if kv <= pR {
		goto cg
	}
	eh = 0
	kw = eh
	kx = g
	ky = ku
	kz = eh
	kA = eh
	kB = kv
	goto az
eI:
	pQ = m.Env.PyObject_GetAttr(m, g, ks)
	a = m.M
	cE = pQ
	goto eJ
}
func Fn5123(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn7947(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn7795(m, lM+85668, c9, lM+1337)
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
	mS = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[95])))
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
	mi = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[96])))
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
	mk = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[97])))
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
	fa = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[98])))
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
	l6 = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[99])))
	dt = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[100])))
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
	fl = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[98])))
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
	l8 = m.G17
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
	du = Fn7798(m, dt)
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
	mg = m.G22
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
	s = Fn7783(m, a7, fr, fs)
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
	ml = m.G12
	if w == ml {
		goto aH
	}
	mm = m.G11
	if w == mm {
		goto aH
	}
	mn = m.G5
	if w != mn {
		goto co
	}
aH:
	mo = m.G12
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
	mp = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[99])))
	dz = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[101])))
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
	fS = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[102])))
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
	my = m.G25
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
	mK = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = mK
	mL = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = mL
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
	mM = *(*int32)(unsafe.Add(a, uint32(N)+8))
	fZ = mM + 27
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(N)+16))
	a9 = Fn7913(m, b+16, 3, fZ, f0<<25>>31+int32(uint32(f0)>>2)&7)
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
	mO = m.G22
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
	bQ = Fn7783(m, al, bO, bP)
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
	mr = m.G17
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	mt = m.Env.PyErr_GivenExceptionMatches(m, fQ, ms)
	a = m.M
	if mt == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cw:
	fR = Fn7798(m, dz)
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
	mD = m.G23
	if dA == mD {
		mE = m.G23
		mF = *(*int32)(unsafe.Add(a, uint32(mE)+44))
		mG = m.T0[mF].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		bN = mG
		goto aP
	}
	mH = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[105])))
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
	mT = m.G12
	if x == mT {
		goto aR
	}
	mU = m.G11
	if x == mU {
		goto aR
	}
	mV = m.G5
	if x != mV {
		goto cA
	}
aR:
	mW = m.G12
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
	mY = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[106])))
	p = Fn7784(m, mY)
	a = m.M
	if p == bS {
		I = bS
		J = O
		goto a
	}
	mZ = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[107])))
	P = Fn7784(m, m0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	if P == 0 {
		av = p
		aw = bS
		ax = O
		goto c
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	m2 = m.G22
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
	j = Fn7783(m, ba, gx, gy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	Fn7769(m, dG)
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
	m3 = m.G25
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
	nh = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[108])))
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
	nj = m.G22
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
	be = Fn7783(m, bd, gK, gL)
	a = m.M
	Fn7769(m, dM)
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
	Fn7830(m, be, dN, dN, dN)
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
	gT = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[109])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = gV + 17717
	nq = m.G4
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	ns = m.Env.PyErr_Format(m, nr, gV+104551, b)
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
	m8 = m.G23
	if dH == m8 {
		m9 = m.G23
		na = *(*int32)(unsafe.Add(a, uint32(m9)+44))
		nb = m.T0[na].(func(*base.Module, int32) int32)(m, j)
		a = m.M
		bb = nb
		goto aZ
	}
	nc = m.G1
	nd = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[105])))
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
	nu = m.G10
	nv = m.G1
	if gW == nu {
		goto cS
	}
	gX = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[110])))
	nw = m.G38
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
	nA = Fn7926(m, Q, g6, b+64, bh, b+76, g7)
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
	hd = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[111])))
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
	hf = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[112])))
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
	nJ = m.G10
	nK = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[113])))
	if hj == nJ {
		goto c1
	}
	nL = m.G38
	if hj != nL {
		goto c2
	}
c1:
	nM = Fn7927(m, S, hk)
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
	nO = m.G37
	if hn == nO {
		goto c4
	}
	nP = m.G32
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
	nT = m.G37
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
	nY = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[99])))
	dZ = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[114])))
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
	hG = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[115])))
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
	nx = m.G32
	if g3 == nx {
		goto bb
	}
	ny = m.G37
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
	Fn7917(m, bu, b+60, b+56, b+52)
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
	p3 = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p3
	p4 = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = W
	p5 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	kn = *(*int32)(unsafe.Add(a, uint32(W)+16))
	bq = Fn7913(m, b+16, 3, p5+24, kn<<25>>31+int32(uint32(kn)>>2)&7)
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
	p7 = m.G22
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
	bs = Fn7783(m, br, kv, ku)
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
	Fn7830(m, bs, bt, bt, aZ)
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
	nV = m.G27
	nW = *(*int32)(unsafe.Add(a, uint32(nV)))
	nX = Fn7819(m, hx, nW)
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
	hI = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[118])))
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
	n0 = m.G17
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
	d0 = Fn7798(m, dZ)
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
	oc = m.G22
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
	d = Fn7783(m, bk, hS, hR)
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
	od = m.G12
	if d == od {
		goto bp
	}
	oe = m.G11
	if d == oe {
		goto bp
	}
	of = m.G5
	if d != of {
		goto dy
	}
bp:
	og = m.G12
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
	oi = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[119])))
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
	oj = m.G12
	if D == oj {
		goto br
	}
	ok = m.G11
	if D == ok {
		goto br
	}
	ol = m.G5
	if D != ol {
		goto dB
	}
br:
	om = m.G12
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
	oo = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[120])))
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
	oq = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[121])))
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
	os = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[122])))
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
	jP = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[123])))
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
	ox = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[99])))
	d5 = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[101])))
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
	iG = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[102])))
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
	oG = m.G25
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
	oS = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[99])))
	d9 = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[107])))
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
	o = Fn7783(m, ap, ha, -2147483647)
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
	ot = m.G12
	if F == ot {
		goto bA
	}
	ou = m.G11
	if F == ou {
		goto bA
	}
	ov = m.G5
	if F != ov {
		goto dZ
	}
bA:
	ow = m.G12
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
	oz = m.G17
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
	d6 = Fn7798(m, d5)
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
	oL = m.G23
	if d8 == oL {
		oM = m.G23
		oN = *(*int32)(unsafe.Add(a, uint32(oM)+44))
		oO = m.T0[oN].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		bm = oO
		goto bC
	}
	oP = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[105])))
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
	oU = m.G17
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	oW = m.Env.PyErr_GivenExceptionMatches(m, iN, oV)
	a = m.M
	if oW == 0 {
		goto ak
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d2:
	iO = Fn7798(m, d9)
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
	oX = m.G25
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
	pa = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pa
	pb = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = pb
	pc = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[126])))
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
	aV = Fn7913(m, b+32, 5, pd+pe+54, iV<<(uint(iW)%32)>>(uint(iX)%32)+int32(uint32(iV)>>(uint(iY)%32))&iZ|(iU<<(uint(iW)%32)>>(uint(iX)%32)+int32(uint32(iU)>>(uint(iY)%32))&iZ))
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
	o2 = m.G23
	if eb == o2 {
		o3 = m.G23
		o4 = *(*int32)(unsafe.Add(a, uint32(o3)+44))
		o5 = m.T0[o4].(func(*base.Module, int32) int32)(m, o)
		a = m.M
		b9 = o5
		goto bF
	}
	o6 = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[105])))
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
	pg = m.G22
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
	pi = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = pi
	aq = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[128])))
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
	pA = m.G26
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
	pC = Fn7930(m, at, af)
	a = m.M
	ep = pC
bM:
	if ep == 0 {
		a4 = cg
		goto f
	}
ap:
	j5 = m.G1
	Fn7795(m, j5+85668, 310, j5+1337)
	a = m.M
	Fn7917(m, ce, b+76, b+72, b+68)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	j6 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < j6 {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = j6 + 1
ef:
	j7 = m.G1
	pK = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[99])))
	eq = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[106])))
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
	pP = m.G25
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
	ju = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[115])))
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
	jx = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[129])))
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
	pw = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[130])))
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
	pI = m.G19
	ep = base.B2i32(af == pI)
	goto bM
eg:
	j9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j9 == 0 {
		goto eA
	}
	pM = m.G17
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	pO = m.Env.PyErr_GivenExceptionMatches(m, j9, pN)
	a = m.M
	if pO == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eA:
	ka = Fn7798(m, eq)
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
	pU = m.G23
	if er == pU {
		pV = m.G23
		pW = *(*int32)(unsafe.Add(a, uint32(pV)+44))
		pX = m.T0[pW].(func(*base.Module, int32) int32)(m, l)
		a = m.M
		ch = pX
		goto bU
	}
	pY = m.G1
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[105])))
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
func Fn8875(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var as, kV, b, ed, ee, kW, ef, eg, kX, c1, kY, aY, eh, ei, kZ, k0 int32
	var k1, ej, c2, at, k2, ek, k3, el, k4, k5, G, em, en, eo, k6, k7 int32
	var bW, c3, ep, eq, er, es, et, aZ, eu, ev, k8, k9, la, lb, ew, lc int32
	var bX, ex, ey, ez, eA, eB, bY, eC, eD, ld, le, lf, lg, H, c4, lh int32
	var li, bZ, c5, eE, eF, eG, eH, a0, c6, eI, eJ, lj, lk, aI, eK, eL int32
	var c7, b0, eM, eN, ll, lm, b1, eO, eP, eQ, eR, eS, ln, c8, lo, a1 int32
	var eT, eU, lp, lq, lr, ls, lt, eV, j, eW, lu, c9, lv, a2, eX, eY int32
	var lw, lx, ly, eZ, lz, da, lA, e0, e1, au, e2, lB, lC, e3, lD, lE int32
	var lF, ai, lG, e4, a3, e5, e6, e7, lH, db, lI, a4, e8, e9, lJ, lK int32
	var lL, fa, lM, dc, lN, fb, lO, lP, b2, dd, fc, fd, fe, ff, fg, a5 int32
	var fh, fi, fj, lQ, b3, fk, fl, fm, fn, de, fo, fp, df, fq, fr, fs int32
	var lR, lS, a6, o, lT, ft, lU, fu, lV, d, lW, lX, lY, lZ, fv, fw int32
	var fx, fy, fz, av, a7, l8, fA, dg, fB, y, fC, z, D, A, l9, fD int32
	var a8, fE, a9, e, B, C, f, aw, fF, ma, k, fG, fH, h, fI, fJ int32
	var dh, fK, mb, di, mc, ba, fL, fM, md, me, mf, fN, I, mg, mh, b4 int32
	var dj, fO, fP, fQ, fR, fS, bb, fT, fU, fV, mi, b5, fW, fX, fY, fZ int32
	var aJ, f0, J, mj, mk, ml, mm, f1, f2, f3, f4, l, f5, f6, mn, mo int32
	var mp, f7, mq, mr, ms, mt, mu, mv, mw, f8, f9, ga, mx, b6, gb, gc int32
	var gd, my, b7, ge, gf, gg, mz, mA, mB, mC, gh, gi, gj, b8, mD, mE int32
	var K, b9, mF, mG, aK, mH, mI, aL, aM, gk, gl, dk, dl, gm, gn, bc int32
	var ca, ax, cb, gp, aN, gq, gr, gs, gt, gu, gv, gw, mJ, mK, mL, gx int32
	var gy, dm, mM, mN, L, gz, mO, mP, aO, bd, gA, gB, dn, do, gC, gD int32
	var ay, be, cc, cd, gE, az, gF, gG, dp, dq, mQ, mR, N, mS, mT, ce int32
	var cf, gH, gI, gJ, gK, gL, bf, dr, gM, mU, aj, gN, c, gO, gP, gQ int32
	var gR, gS, gT, mV, mW, gU, gV, cg, gW, mX, ds, ch, gX, mY, gY, ci int32
	var gZ, g0, bg, mZ, m0, m1, m2, dt, g1, g2, m3, m4, m5, bh, g3, bi int32
	var g4, bj, g5, bk, bl, bm, g6, g7, n, g8, g9, m6, cj, bn, m7, bo int32
	var m8, bp, m9, ha, na, nb, hb, hc, hd, he, hf, hg, i, ak, g, bq int32
	var nc, nd, ne, nf, ck, hh, hi, hj, ng, nh, ni, nj, nk, nl, nm, hk int32
	var cl, nn, hl, no, np, du, dv, hm, hn, dw, dx, ho, hp, cm, cn, hq int32
	var co, cp, hr, hs, ht, hu, hv, hw, cq, cr, dy, dz, dA, dB, dC, hx int32
	var hy, hz, nq, nr, ns, nt, nu, hA, al, am, dD, aP, aQ, br, bs, bt int32
	var cs, hB, hC, hD, bu, hE, hF, hG, hH, nv, dE, nw, bv, hI, hJ, nx int32
	var ny, nz, hK, dF, aA, nA, hL, nB, hM, nC, nD, O, ct, hN, hO, dG int32
	var nE, hP, nF, nG, nH, nI, nJ, nK, nL, nM, nN, nO, nP, bw, aB, hQ int32
	var nQ, nR, nS, hR, aR, hS, hT, nT, nU, nV, aS, bx, hU, hV, dH, dI int32
	var hW, hX, an, aC, cu, cv, nW, nX, hY, by, hZ, h0, h1, h2, h3, h4 int32
	var dJ, h5, h6, nY, nZ, aD, n0, dK, aE, n1, h7, dL, h8, dM, h9, n2 int32
	var P, aT, Q, ia, n3, n4, ib, ic, cw, id, n5, ie, dN, ig, ih, bz int32
	var dO, n6, n7, n8, n9, dP, ii, ij, oa, ob, oc, bA, ik, dQ, il, p int32
	var od, dR, aF, im, oe, of, in, io, E, ip, iq, ir, is, it, iu, iv int32
	var iw, ix, iy, iz, iA, iB, iC, dS, og, oh, iD, iE, cx, iF, iG, oi int32
	var iH, iI, iJ, iK, oj, iL, iM, iN, ok, iO, cy, cz, iP, ol, iQ, om int32
	var bB, iR, iS, bC, iT, iU, iV, iW, on, iX, iY, oo, op, oq, ao, ap int32
	var cA, iZ, i0, R, aU, i1, cB, i2, i3, i4, cC, i5, i6, i7, i8, i9 int32
	var ja, jb, or, cD, aG, aq, os, jc, ot, ou, ov, ow, ox, dT, jd, dU int32
	var je, oy, jf, dV, jg, oz, oA, dW, jh, aV, ji, jj, jk, oB, dX, oC int32
	var bD, jl, jm, oD, oE, oF, jn, S, oG, oH, aW, bE, jo, jp, dY, dZ int32
	var jq, jr, aH, cE, cF, cG, oI, oJ, js, bF, cH, jt, ju, jv, jw, jx int32
	var jy, jz, bG, jA, cI, jB, jC, jD, T, d0, oK, jE, jF, jG, d1, jH int32
	var bH, jI, d2, jJ, jK, bI, bJ, jL, jM, jN, cJ, jO, jP, jQ, jR, jS int32
	var jT, aX, cK, cL, oL, oM, cM, jU, jV, jW, jX, jY, jZ, d3, ar, j0 int32
	var cN, j1, j2, j3, j4, bK, j5, j6, q, r, j7, j8, j9, cO, d4, d5 int32
	var d6, d7, d8, d9, ea, eb, ec, ka, kb, s, t, u, v, kc, kd, ke int32
	var kf, kg, cP, cQ, cR, cS, cT, cU, F, U, V, w, x, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, cV, kh, ki, cW, kj, kk, cX int32
	var kl, km, kn, ko, kp, kq, cY, kr, ks, kt, cZ, c0, ku, bL, bM, bN int32
	var bO, bP, bQ, bR, bS, bT, bU, bV, kv, kw, kx, ky, kz, kA, kB, kC int32
	var kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, kP, kQ, kR, kS int32
	var kT, kU int32
	_, _, _, _, _, _, _ = m2, m5, nu, n9, oc, oq, oM
	as = 0
	kV = m.G0
	b = kV - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = as
	ed = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ed {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ed + 1
bC:
	ee = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < ee {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = ee + 1
bD:
	kW = m.G5
	if l6 == kW {
		goto bE
	}
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ef
	eg = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[131])))
	c1 = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[132])))
	kY = *(*int32)(unsafe.Add(a, uint32(c1)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, kX, c1, kY)
	a = m.M
	if aY == ef {
		goto bF
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eh {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = eh + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aY
	at = aY
bH:
	k2 = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[133])))
	k3 = *(*int32)(unsafe.Add(a, uint32(at)+4))
	el = *(*int32)(unsafe.Add(a, uint32(k3)+72))
	if el == 0 {
		goto bI
	}
	k4 = m.T0[el].(func(*base.Module, int32, int32) int32)(m, at, ek)
	a = m.M
	G = k4
bJ:
	em = 1002
	if G == 0 {
		kb = em
		goto at
	}
	en = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < en {
		goto au
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eo
	if eo != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	k6 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	k7 = m.G22
	if k6 == k7 {
		goto bK
	}
	et = 0
	aZ = G
	eu = b + 100
	ev = -2147483646
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = et
	k8 = m.G30
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = k9
	la = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lb
	ew = 0
	lc = Fn8623(m, aZ, eu, ev, ew)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = lc
	bX = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bX == ew {
		goto o
	}
	ex = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ex {
		goto o
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = ey
	if ey != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
o:
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eA {
		goto av
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eB
	if eB != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
av:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bY == 0 {
		s = l2
		t = l5
		u = ez
		v = em
		goto b
	}
	eC = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < eC {
		goto aw
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = eD
	if eD != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
bE:
	ld = m.G5
	if l2 == ld {
		goto bM
	}
	le = m.G5
	if l1 == le {
		goto bN
	}
	lf = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[135])))
	H = Fn8622(m, lg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = H
	c4 = 1006
	if H == 0 {
		kb = c4
		goto at
	}
	lh = *(*int32)(unsafe.Add(a, uint32(H)+4))
	li = m.G22
	if lh == li {
		goto bO
	}
	a0 = H
	c6 = 0
	eI = b + 100
	eJ = -2147483647
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c6
	lj = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lk
	aI = Fn8623(m, a0, eI, eJ, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aI
	Fn8603(m, c6)
	a = m.M
	eK = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eK {
		goto ax
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eL
	if eL != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
ax:
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c7
	if aI == c7 {
		s = l2
		t = l5
		u = c7
		v = c4
		goto b
	}
	b0 = 0
	Fn8672(m, aI, b0, b0, b0)
	a = m.M
	eM = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eM {
		goto ay
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eN
	if eN != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	s = l2
	t = l5
	u = b0
	v = c4
b:
	kc = s
	kd = t
	ke = u
	kf = 0
	kg = v
bQ:
	cP = kc
	cQ = kd
	cR = ke
	cS = kf
	cT = kg
	cU = 0
p:
	F = 0
	U = cP
	V = cQ
	w = cR
	x = cS
	W = F
	X = cT
	Y = F
	Z = F
	aa = F
	ab = F
	ac = cU
	ad = F
	ae = F
	af = F
	ag = F
	ah = F
c:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cV == 0 {
		goto q
	}
	kh = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < kh {
		goto q
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = ki
	if ki != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
q:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cW == 0 {
		goto r
	}
	kj = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < kj {
		goto r
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = kk
	if kk != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
r:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cX == 0 {
		goto s
	}
	kl = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < kl {
		goto s
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = km
	if km != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
s:
	if x == 0 {
		goto t
	}
	kn = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < kn {
		goto t
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ko
	if ko != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
t:
	if w == 0 {
		goto u
	}
	kp = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < kp {
		goto u
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = kq
	if kq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
u:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if cY == 0 {
		goto v
	}
	kr = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < kr {
		goto v
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = ks
	if ks != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
v:
	kt = m.G1
	Fn8637(m, kt+40642, X, kt+2181)
	a = m.M
	cZ = U
	c0 = V
	ku = 0
	bL = W
	bM = Y
	bN = Z
	bO = aa
	bP = ab
	bQ = ac
	bR = ad
	bS = ae
	bT = af
	bU = ag
	bV = ah
bR:
	if bV == 0 {
		goto w
	}
	kv = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < kv {
		goto w
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = kw
	if kw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
w:
	if bU == 0 {
		goto x
	}
	kx = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < kx {
		goto x
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = ky
	if ky != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
x:
	if bO == 0 {
		goto y
	}
	kz = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < kz {
		goto y
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = kA
	if kA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
y:
	if bN == 0 {
		goto z
	}
	kB = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < kB {
		goto z
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = kC
	if kC != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
z:
	if bM == 0 {
		goto A
	}
	kD = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < kD {
		goto A
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = kE
	if kE != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
A:
	if bP == 0 {
		goto B
	}
	kF = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < kF {
		goto B
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = kG
	if kG != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
B:
	if bL == 0 {
		goto C
	}
	kH = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < kH {
		goto C
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = kI
	if kI != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
C:
	if bT == 0 {
		goto D
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < kJ {
		goto D
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = kK
	if kK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
D:
	if bS == 0 {
		goto E
	}
	kL = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < kL {
		goto E
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = kM
	if kM != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
E:
	if bR == 0 {
		goto F
	}
	kN = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < kN {
		goto F
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = kO
	if kO != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
F:
	if bQ == 0 {
		goto G
	}
	kP = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < kP {
		goto G
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = kQ
	if kQ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
G:
	kR = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < kR {
		goto az
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = kS
	if kS != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
az:
	kT = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < kT {
		goto aA
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = kU
	if kU != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
aA:
	m.G0 = b + 160
	return ku
at:
	s = l2
	t = l5
	u = 0
	v = kb
	goto b
bF:
	ei = m.Env.PyErr_Occurred(m)
	a = m.M
	if ei == 0 {
		goto aB
	}
	kZ = m.G17
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	k1 = m.Env.PyErr_GivenExceptionMatches(m, ei, k0)
	a = m.M
	if k1 != 0 {
		goto bS
	}
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ej
	s = l2
	t = l5
	u = ej
	v = 1002
	goto b
aB:
	c2 = Fn8640(m, c1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c2
	if c2 != 0 {
		at = c2
		goto bH
	}
	s = l2
	t = l5
	u = 0
	v = 1002
	goto b
bS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aB
bI:
	k5 = m.Env.PyObject_GetAttr(m, at, ek)
	a = m.M
	G = k5
	goto bJ
bK:
	bW = *(*int32)(unsafe.Add(a, uint32(G)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bW
	c3 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	ep = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < ep {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = ep + 1
bT:
	eq = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < eq {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = eq + 1
bU:
	er = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < er {
		goto aC
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = es
	if es != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aC:
	et = bW
	aZ = c3
	eu = b + 96
	ev = 3
	goto bL
aD:
	s = ka
	t = l5
	u = 0
	v = 1010
	goto b
g:
	lW = m.G12
	if l5 == lW {
		goto aE
	}
	lX = m.G11
	if l5 == lX {
		goto aE
	}
	lY = m.G5
	if l5 != lY {
		goto bV
	}
aE:
	lZ = m.G12
	fx = base.B2i32(l5 == lZ)
bW:
	if fx == 0 {
		goto bX
	}
	fy = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < fy {
		y = l5
		goto bY
	}
	fz = fy + 1
	*(*int32)(unsafe.Add(a, uint32(l5))) = fz
	fA = l5
	dg = fz
bZ:
	if 1073741823 < dg {
		goto aF
	}
	fB = dg + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = fB
	if fB != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, l5)
	a = m.M
aF:
	y = fA
bY:
	fC = 0
	z = m.Env.PyDict_New(m)
	a = m.M
	if z != 0 {
		goto b0
	}
	s = d
	t = y
	u = fC
	v = 1014
	goto b
bM:
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eR
	eS = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[131])))
	c8 = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[137])))
	lo = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	a1 = m.Env.X_PyDict_GetItem_KnownHash(m, ln, c8, lo)
	a = m.M
	if a1 == eR {
		goto b1
	}
	eT = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < eT {
		j = a1
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = eT + 1
	j = a1
aG:
	eW = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[131])))
	c9 = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[138])))
	lv = *(*int32)(unsafe.Add(a, uint32(c9)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, lu, c9, lv)
	a = m.M
	if a2 == 0 {
		goto b2
	}
	eX = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < eX {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = eX + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a2
	au = a2
b4:
	e2 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	lB = m.G10
	lC = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[139])))
	if e2 == lB {
		goto b5
	}
	lD = m.G38
	if e2 != lD {
		goto b6
	}
b5:
	lE = Fn8782(m, au, e3)
	a = m.M
	ai = lE
b7:
	lG = m.G5
	e4 = 0
	a3 = 1010
	if ai != 0 {
		goto b8
	}
	cP = lG
	cQ = l5
	cR = 0
	cS = j
	cT = a3
	cU = e4
	goto p
bN:
	ll = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(ll)+87)))
	if lm&4 != 0 {
		d = l2
		goto g
	}
	b1 = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b1
	if b1 != 0 {
		goto b9
	}
	s = l2
	t = l5
	u = 0
	v = 1008
	goto b
bO:
	bZ = *(*int32)(unsafe.Add(a, uint32(H)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	eE = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < eE {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = eE + 1
ca:
	eF = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < eF {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = eF + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bZ
	eG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eG {
		goto aH
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eH
	if eH != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aH:
	a0 = bZ
	c6 = c5
	eI = b + 96
	eJ = 2
	goto bP
b9:
	eO = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < eO {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = eO + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b1)+16)) = l2
	eP = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < eP {
		goto aI
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = eQ
	if eQ != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	d = b1
	goto g
b1:
	eU = m.Env.PyErr_Occurred(m)
	a = m.M
	if eU == 0 {
		goto cd
	}
	lp = m.G17
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	lr = m.G5
	ls = m.Env.PyErr_GivenExceptionMatches(m, eU, lq)
	a = m.M
	if ls == 0 {
		ka = lr
		goto aD
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cd:
	lt = m.G5
	eV = Fn8640(m, c8)
	a = m.M
	if eV == 0 {
		ka = lt
		goto aD
	}
	j = eV
	goto aG
b2:
	eY = m.Env.PyErr_Occurred(m)
	a = m.M
	if eY == 0 {
		goto aJ
	}
	lw = m.G17
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	ly = m.Env.PyErr_GivenExceptionMatches(m, eY, lx)
	a = m.M
	if ly != 0 {
		goto ce
	}
	eZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eZ
	lz = m.G5
	e0 = lz
	e1 = eZ
cf:
	kc = e0
	kd = l5
	ke = e1
	kf = j
	kg = 1010
	goto bQ
aJ:
	da = Fn8640(m, c9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = da
	lA = m.G5
	if da != 0 {
		au = da
		goto b4
	}
	e0 = lA
	e1 = 0
	goto cf
ce:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aJ
b6:
	lF = m.Env.PyObject_GetItem(m, au, e3)
	a = m.M
	ai = lF
	goto b7
b8:
	e5 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < e5 {
		goto aK
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = e6
	if e6 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aK:
	e7 = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[131])))
	db = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[140])))
	lI = *(*int32)(unsafe.Add(a, uint32(db)+12))
	a4 = m.Env.X_PyDict_GetItem_KnownHash(m, lH, db, lI)
	a = m.M
	if a4 == 0 {
		goto cg
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < e8 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = e8 + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a4
	fb = a4
ci:
	lO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	lP = m.G22
	if lO == lP {
		goto cj
	}
	fg = 0
	a5 = j
	fh = b + 100
	fi = -2147483646
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fb
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fg
	fj = 0
	lQ = Fn8623(m, a5, fh, fi, fj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = lQ
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if b3 == fj {
		goto H
	}
	fk = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < fk {
		goto H
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = fl
	if fl != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	fm = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fm {
		goto aL
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fn
	if fn != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aL:
	de = *(*int32)(unsafe.Add(a, uint32(b)+148))
	fo = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < fo {
		goto aM
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = fp
	if fp != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
aM:
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = df
	fq = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fq {
		goto aN
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fr
	if fr != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aN:
	fs = *(*int32)(unsafe.Add(a, uint32(b)+156))
	lR = m.G5
	if fs == 0 {
		s = lR
		t = l5
		u = df
		v = a3
		goto b
	}
	lS = m.G5
	a6 = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if a6 != 0 {
		goto cl
	}
	o = 0
	U = lS
	V = l5
	w = df
	x = o
	W = o
	X = a3
	Y = o
	Z = o
	aa = o
	ab = o
	ac = o
	ad = o
	ae = o
	af = o
	ag = o
	ah = o
	goto c
cg:
	e9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e9 == 0 {
		goto aO
	}
	lJ = m.G17
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	lL = m.Env.PyErr_GivenExceptionMatches(m, e9, lK)
	a = m.M
	if lL != 0 {
		goto cm
	}
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fa
	lM = m.G5
	cP = lM
	cQ = l5
	cR = ai
	cS = j
	cT = a3
	cU = fa
	goto p
aO:
	dc = Fn8640(m, db)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dc
	lN = m.G5
	if dc != 0 {
		fb = dc
		goto ci
	}
	cP = lN
	cQ = l5
	cR = ai
	cS = j
	cT = a3
	cU = e4
	goto p
cm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aO
cj:
	b2 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b2
	dd = *(*int32)(unsafe.Add(a, uint32(j)+8))
	fc = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < fc {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = fc + 1
cn:
	fd = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < fd {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = fd + 1
co:
	fe = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fe {
		goto aP
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ff
	if ff != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aP:
	fg = b2
	a5 = dd
	fh = b + 96
	fi = 3
	goto ck
cl:
	*(*int32)(unsafe.Add(a, uint32(a6)+16)) = fs
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	lT = m.G5
	ft = *(*int32)(unsafe.Add(a, uint32(lT)))
	if 1073741823 < ft {
		d = a6
		goto g
	}
	lU = m.G5
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(lU))) = fu
	if fu != 0 {
		d = a6
		goto g
	}
	lV = m.G5
	m.Env.X_Py_Dealloc(m, lV)
	a = m.M
	d = a6
	goto g
bV:
	fv = 0
	fw = m.Env.PyObject_IsTrue(m, l5)
	a = m.M
	if fv <= fw {
		fx = fw
		goto bW
	}
	s = d
	t = l5
	u = fv
	v = 1012
	goto b
bX:
	av = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = av
	if av == 0 {
		s = d
		t = l5
		u = 0
		v = 1012
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a7 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a7 + 1
	if a7 == 1073741823 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a7
	if a7 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	l8 = *(*int32)(unsafe.Add(a, uint32(l5)))
	fA = av
	dg = l8
	goto bZ
b0:
	D = m.Env.PyDict_New(m)
	a = m.M
	if D == 0 {
		A = 0
		U = d
		V = y
		w = fC
		x = A
		W = A
		X = 1015
		Y = A
		Z = A
		aa = A
		ab = A
		ac = A
		ad = A
		ae = A
		af = A
		ag = A
		ah = z
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	l9 = m.Env.PyDict_Size(m, l7)
	a = m.M
	fD = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 1073741823 < fD {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = fD + 1
cp:
	a8 = b + 100
	fE = b + 96 | 4
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a9
	e = a9
	B = a9
	C = a9
	f = a9
cq:
	aw = 0
	fF = 1
	ma = Fn8780(m, l7, l9, b+144, b+156, b+148, fF)
	a = m.M
	switch ma + fF {
	case 0:
		U = d
		V = y
		w = aw
		x = l7
		W = aw
		X = 1017
		Y = e
		Z = B
		aa = C
		ab = f
		ac = aw
		ad = aw
		ae = aw
		af = aw
		ag = D
		ah = z
		goto c
	case 1:
		goto cr
	default:
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if C == 0 {
		goto J
	}
	fG = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fG {
		goto J
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fH
	if fH != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
J:
	h = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if B == 0 {
		goto K
	}
	fI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fI {
		goto K
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fJ
	if fJ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
K:
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dh
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dh
	fK = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[131])))
	di = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[141])))
	mc = *(*int32)(unsafe.Add(a, uint32(di)+12))
	ba = m.Env.X_PyDict_GetItem_KnownHash(m, mb, di, mc)
	a = m.M
	if ba == dh {
		goto cs
	}
	fL = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fL {
		I = ba
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = fL + 1
	I = ba
aQ:
	mg = *(*int32)(unsafe.Add(a, uint32(I)+4))
	mh = m.G22
	if mg == mh {
		goto ct
	}
	fS = 0
	bb = I
	fT = -2147483647
	fU = a8
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fS
	fV = 0
	mi = Fn8623(m, bb, fU, fT, fV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = mi
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if b5 == fV {
		goto L
	}
	fW = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < fW {
		goto L
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = fX
	if fX != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	fY = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fY {
		goto aR
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fZ
	if fZ != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aR:
	aJ = 0
	f0 = 1018
	J = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if J == aJ {
		q = aJ
		r = f0
		goto a
	}
	mj = m.G12
	if J == mj {
		goto aS
	}
	mk = m.G11
	if J == mk {
		goto aS
	}
	ml = m.G5
	if J != ml {
		goto cv
	}
aS:
	mm = m.G12
	hE = base.B2i32(J == mm)
cw:
	hF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hF {
		goto aT
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hG
	if hG != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	if hE != 0 {
		goto cx
	}
	hH = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[131])))
	dE = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[132])))
	nw = *(*int32)(unsafe.Add(a, uint32(dE)+12))
	bv = m.Env.X_PyDict_GetItem_KnownHash(m, nv, dE, nw)
	a = m.M
	if bv == 0 {
		goto cy
	}
	hI = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < hI {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = hI + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bv
	aA = bv
cA:
	nA = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[133])))
	nB = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	hM = *(*int32)(unsafe.Add(a, uint32(nB)+72))
	if hM == 0 {
		goto cB
	}
	nC = m.T0[hM].(func(*base.Module, int32, int32) int32)(m, aA, hL)
	a = m.M
	O = nC
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = O
	ct = 1019
	if O == 0 {
		q = aJ
		r = ct
		goto a
	}
	hN = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < hN {
		goto aU
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = hO
	if hO != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aU:
	dG = *(*int32)(unsafe.Add(a, uint32(k)+4))
	nE = m.G25
	if dG != nE {
		goto cD
	}
	hP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hP {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = hP + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = k
	aB = k
cF:
	hQ = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = nQ
	nR = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = nR
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aB
	nS = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	hR = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	aR = Fn8790(m, b+132, 3, nS+52, hR<<25>>31+int32(uint32(hR)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aR
	if aR == 0 {
		q = aJ
		r = ct
		goto a
	}
	hS = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < hS {
		goto aV
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = hT
	if hT != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	nT = *(*int32)(unsafe.Add(a, uint32(O)+4))
	nU = m.G22
	if nT == nU {
		goto cG
	}
	nV = *(*int32)(unsafe.Add(a, uint32(b)+152))
	an = 0
	aC = nV
	cu = -2147483646
	cv = a8
M:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = an
	nW = m.G30
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = nX
	hY = 0
	by = Fn8623(m, aC, cv, cu, hY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = by
	if an == hY {
		goto N
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hZ {
		goto N
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = h0
	if h0 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
N:
	h1 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < h1 {
		goto aW
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = h2
	if h2 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	h3 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < h3 {
		goto aX
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = h4
	if h4 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aX:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dJ
	if by == dJ {
		q = dJ
		r = ct
		goto a
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < h5 {
		goto aY
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = h6
	if h6 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
cx:
	nY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(nY)+87)))
	if nZ&4 == 0 {
		goto cH
	}
	aD = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	n0 = *(*int32)(unsafe.Add(a, uint32(aD)+92))
	dK = n0
cI:
	aE = *(*int32)(unsafe.Add(a, uint32(dK)))
	if aE == 0 {
		goto cJ
	}
	n1 = m.G5
	if aE != n1 {
		goto cK
	}
cJ:
	h7 = *(*int32)(unsafe.Add(a, uint32(dK)+4))
	if h7 != 0 {
		dK = h7
		goto cI
	}
	dL = 0
	P = dL
	aT = dL
	Q = dL
cL:
	ia = *(*int32)(unsafe.Add(a, uint32(h)+4))
	n3 = m.G32
	if ia == n3 {
		goto cM
	}
	n4 = m.G37
	if ia != n4 {
		goto cN
	}
	ib = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ib != 2 {
		bz = ib
		goto aZ
	}
	ic = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(ic)))
	id = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < id {
		ie = ic
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = id + 1
	n5 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ie = n5
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cw
	dN = *(*int32)(unsafe.Add(a, uint32(ie)+4))
	ig = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < ig {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(dN))) = ig + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dN
	E = cw
O:
	if e == 0 {
		goto P
	}
	ip = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ip {
		goto P
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = iq
	if iq != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
P:
	ir = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ir
	is = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if f == ir {
		goto Q
	}
	it = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < it {
		goto Q
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = iu
	if iu != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Q:
	iv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = iv
	if P == iv {
		goto R
	}
	iw = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < iw {
		goto R
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ix
	if ix != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
R:
	if aT == 0 {
		goto S
	}
	iy = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < iy {
		goto S
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = iz
	if iz != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
S:
	if Q == 0 {
		goto T
	}
	iA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < iA {
		goto T
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = iB
	if iB != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
T:
	iC = m.G12
	dS = base.B2i32(E == iC)
	if E == iC {
		cx = dS
		goto U
	}
	og = m.G11
	if E == og {
		cx = dS
		goto U
	}
	oh = m.G5
	if E == oh {
		cx = dS
		goto U
	}
	iD = 0
	iE = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if iE < iD {
		goto cQ
	}
	cx = iE
U:
	iO = cx
	cy = E
	cz = is
cR:
	if iO == 0 {
		goto a0
	}
	iP = 0
	ol = m.Env.PyDict_SetItem(m, D, k, cy)
	a = m.M
	if iP <= ol {
		goto a0
	}
	iR = iP
	iS = 1033
cS:
	bC = 0
	d4 = iR
	d5 = bC
	d6 = iS
	d7 = cy
	d8 = cz
	d9 = bC
	ea = bC
	eb = bC
	ec = bC
a1:
	U = d
	V = y
	w = d4
	x = l7
	W = d5
	X = d6
	Y = d7
	Z = h
	aa = k
	ab = d8
	ac = d9
	ad = ea
	ae = eb
	af = ec
	ag = D
	ah = z
	goto c
a2:
	cO = 0
	d4 = j7
	d5 = cO
	d6 = j8
	d7 = e
	d8 = f
	d9 = j9
	ea = cO
	eb = cO
	ec = cO
	goto a1
a:
	j7 = q
	j8 = r
	j9 = 0
	goto a2
a3:
	q = aw
	r = 1018
	goto a
e:
	i1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = i1
	cB = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cB == i1 {
		goto V
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < i2 {
		goto V
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = i3
	if i3 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
V:
	i4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = i4
	cC = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cC == i4 {
		goto W
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < i5 {
		goto W
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = i6
	if i6 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
W:
	i7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = i7
	if R == i7 {
		goto X
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < i8 {
		goto X
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = i9
	if i9 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
X:
	ja = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ja
	jb = *(*int32)(unsafe.Add(a, uint32(aD)+88))
	or = m.G26
	cD = 1022
	if jb == ja {
		ar = cD
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(jb)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(or)))
	if aG == aq {
		goto Y
	}
	os = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	jc = *(*int32)(unsafe.Add(a, uint32(os)+84))
	if jc&67108864 == 0 {
		goto cT
	}
	ot = Fn8819(m, aG, aq)
	a = m.M
	dW = ot
a4:
	if dW == 0 {
		ar = cD
		goto j
	}
Y:
	jh = m.G1
	Fn8637(m, jh+40642, 1022, jh+2181)
	a = m.M
	Fn8809(m, aD, b+152, b+148, b+128)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ji = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ji {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = ji + 1
cU:
	jj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = jj
	jk = m.G1
	oB = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[131])))
	dX = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[135])))
	oC = *(*int32)(unsafe.Add(a, uint32(dX)+12))
	bD = m.Env.X_PyDict_GetItem_KnownHash(m, oB, dX, oC)
	a = m.M
	if bD == jj {
		goto cV
	}
	jl = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < jl {
		S = bD
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = jl + 1
	S = bD
a5:
	oG = *(*int32)(unsafe.Add(a, uint32(S)+4))
	oH = m.G22
	if oG == oH {
		goto cW
	}
	aH = S
	cE = -2147483647
	cF = 0
	cG = a8
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cF
	oI = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = oJ
	js = 0
	bF = Fn8623(m, aH, cG, cE, js)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cH == js {
		goto aa
	}
	jt = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < jt {
		goto aa
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = ju
	if ju != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	jv = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < jv {
		goto a6
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = jw
	if jw != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
a6:
	if bF == 0 {
		goto h
	}
	jx = 0
	Fn8672(m, bF, jx, jx, aV)
	a = m.M
	jy = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < jy {
		goto h
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = jz
	if jz != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
h:
	bG = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = jA
	cI = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cI == jA {
		goto ab
	}
	jB = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < jB {
		goto ab
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = jC
	if jC != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
ab:
	jD = *(*int32)(unsafe.Add(a, uint32(bG)+92))
	T = *(*int32)(unsafe.Add(a, uint32(jD)))
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(jD))) = d0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d0
	if T == d0 {
		goto cX
	}
	oK = m.G5
	if T != oK {
		goto cY
	}
cX:
	jE = 0
	if T == jE {
		goto ac
	}
	jF = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < jF {
		goto ac
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = jG
	if jG != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ac:
	jJ = 0
	jK = jE
	bI = jJ
	bJ = jJ
cZ:
	Fn8809(m, bG, b+124, b+120, b+116)
	a = m.M
	jL = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < jL {
		goto a7
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = jM
	if jM != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
a7:
	jN = *(*int32)(unsafe.Add(a, uint32(bG)+92))
	cJ = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = jK
	if cJ == 0 {
		goto ad
	}
	jO = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < jO {
		goto ad
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = jP
	if jP != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
ad:
	if bI == 0 {
		goto ae
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < jQ {
		goto ae
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = jR
	if jR != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
ae:
	if bJ == 0 {
		goto af
	}
	jS = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < jS {
		goto af
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = jT
	if jT != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
af:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+116))
	cK = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cL = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if cL == 0 {
		goto a8
	}
	oL = *(*int32)(unsafe.Add(a, uint32(cL)+20))
	if oL == aX {
		goto a8
	}
	oM = m.Env.PyException_SetTraceback(m, cL, aX)
	a = m.M
a8:
	cM = *(*int32)(unsafe.Add(a, uint32(bG)+88))
	*(*int32)(unsafe.Add(a, uint32(bG)+88)) = cL
	if cM == 0 {
		goto ag
	}
	jU = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < jU {
		goto ag
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = jV
	if jV != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
ag:
	if cK == 0 {
		goto ah
	}
	jW = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < jW {
		goto ah
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = jX
	if jX != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
ah:
	if aX == 0 {
		goto ai
	}
	jY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < jY {
		goto ai
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = jZ
	if jZ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ai:
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d3
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d3
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d3
	ar = 1024
j:
	j0 = *(*int32)(unsafe.Add(a, uint32(aU)))
	cN = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = aT
	if cN == 0 {
		goto aj
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < j1 {
		goto aj
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = j2
	if j2 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
aj:
	if P == 0 {
		goto ak
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < j3 {
		goto ak
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = j4
	if j4 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ak:
	bK = 0
	if Q == bK {
		q = bK
		r = ar
		goto a
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < j5 {
		q = bK
		r = ar
		goto a
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = j6
	if j6 != 0 {
		q = bK
		r = ar
		goto a
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	q = bK
	r = ar
	goto a
i:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if cA == 0 {
		R = ao
		aU = ap
		goto e
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < iZ {
		R = ao
		aU = ap
		goto e
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = i0
	if i0 != 0 {
		R = ao
		aU = ap
		goto e
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
	R = ao
	aU = ap
	goto e
a9:
	iU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < iU {
		goto ba
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = iV
	if iV != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ba:
	iW = aD + 92
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	on = Fn8791(m)
	a = m.M
	if on != 0 {
		R = aF
		aU = iW
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = iT
	iX = m.G1
	if aF != 0 {
		goto c0
	}
	iY = 21106
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = iX + iY
	oo = m.G26
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	oq = m.Env.PyErr_Format(m, op, iX+41674, b+32)
	a = m.M
	ao = aF
	ap = iW
	goto i
cQ:
	bB = 0
	d4 = iD
	d5 = bB
	d6 = 1032
	d7 = E
	d8 = is
	d9 = bB
	ea = bB
	eb = bB
	ec = bB
	goto a1
c2:
	iR = iQ
	iS = 1034
	goto cS
cr:
	f3 = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 1073741823 < f3 {
		goto bb
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(l7))) = f4
	if f4 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, l7)
	a = m.M
bb:
	l = m.Env.PyDict_New(m)
	a = m.M
	if l != 0 {
		goto c3
	}
	f5 = 0
	hC = f5
	hD = f5
c4:
	bu = 0
	U = d
	V = y
	w = hC
	x = hD
	W = bu
	X = 1036
	Y = e
	Z = B
	aa = C
	ab = f
	ac = bu
	ad = bu
	ae = bu
	af = bu
	ag = D
	ah = z
	goto c
cs:
	fM = m.Env.PyErr_Occurred(m)
	a = m.M
	if fM == 0 {
		goto c5
	}
	md = m.G17
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	mf = m.Env.PyErr_GivenExceptionMatches(m, fM, me)
	a = m.M
	if mf == 0 {
		goto a3
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c5:
	fN = Fn8640(m, di)
	a = m.M
	if fN == 0 {
		goto a3
	}
	I = fN
	goto aQ
ct:
	b4 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b4
	dj = *(*int32)(unsafe.Add(a, uint32(I)+8))
	fO = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < fO {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = fO + 1
c6:
	fP = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < fP {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = fP + 1
c7:
	fQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fQ {
		goto bc
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fR
	if fR != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bc:
	fS = b4
	bb = dj
	fT = 2
	fU = b + 96
	goto cu
cv:
	f1 = 0
	f2 = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	if f1 <= f2 {
		hE = f2
		goto cw
	}
	j7 = 0
	j8 = f0
	j9 = f1
	goto a2
c3:
	f6 = 0
	mn = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[145])))
	mp = m.Env.PyDict_SetItem(m, l, mo, D)
	a = m.M
	if mp < f6 {
		hB = f6
		goto bd
	}
	f7 = 0
	mq = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[146])))
	ms = m.Env.PyDict_SetItem(m, l, mr, l3)
	a = m.M
	if ms < f7 {
		hB = f7
		goto bd
	}
	mt = m.G12
	if l4 == mt {
		goto be
	}
	mu = m.G11
	if l4 == mu {
		goto be
	}
	mv = m.G5
	if l4 != mv {
		goto c8
	}
be:
	mw = m.G12
	ga = base.B2i32(l4 == mw)
c9:
	if ga == 0 {
		goto k
	}
	mx = m.G1
	b6 = Fn8795(m, mx+873244, l, l4)
	a = m.M
	if b6 != 0 {
		goto da
	}
	gb = 0
	br = gb
	bs = gb
	bt = 1038
l:
	cs = 0
	U = d
	V = y
	w = br
	x = bs
	W = l
	X = bt
	Y = e
	Z = B
	aa = C
	ab = f
	ac = cs
	ad = cs
	ae = cs
	af = cs
	ag = D
	ah = z
	goto c
bd:
	hC = hB
	hD = l
	goto c4
c8:
	f8 = 0
	f9 = m.Env.PyObject_IsTrue(m, l4)
	a = m.M
	if f8 <= f9 {
		ga = f9
		goto c9
	}
	br = f8
	bs = 0
	bt = 1037
	goto l
k:
	my = m.G1
	b7 = Fn8795(m, my+873244, l, z)
	a = m.M
	if b7 != 0 {
		goto db
	}
	ge = 0
	br = ge
	bs = ge
	bt = 1039
	goto l
da:
	gc = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < gc {
		goto k
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = gd
	if gd != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
	goto k
db:
	gf = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < gf {
		goto bf
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = gg
	if gg != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
bf:
	mz = m.G12
	if l1 == mz {
		goto bg
	}
	mA = m.G11
	if l1 == mA {
		goto bg
	}
	mB = m.G5
	if l1 != mB {
		goto dc
	}
bg:
	mC = m.G12
	gj = base.B2i32(l1 == mC)
dd:
	if gj == 0 {
		goto al
	}
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b8
	mD = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[147])))
	K = Fn8622(m, mE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = K
	b9 = 1041
	if K == b8 {
		aP = b8
		aQ = b9
		goto f
	}
	mF = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[148])))
	aK = Fn8622(m, mG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aK
	if aK == 0 {
		aP = b8
		aQ = b9
		goto f
	}
	mH = *(*int32)(unsafe.Add(a, uint32(K)+4))
	mI = m.G22
	if mH == mI {
		goto de
	}
	bc = 0
	ca = -2147483646
	ax = K
	cb = a8
am:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aK
	gp = 0
	aN = Fn8623(m, ax, cb, ca, gp)
	a = m.M
	Fn8603(m, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gq {
		goto bh
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gr
	if gr != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bh:
	gs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gt {
		goto bi
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gu
	if gu != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bi:
	gv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = gv
	if aN == gv {
		aP = gs
		aQ = b9
		goto f
	}
	gw = 0
	mJ = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[149])))
	mL = m.Env.PyDict_SetItem(m, l, mK, aN)
	a = m.M
	if mL < gw {
		br = gw
		bs = aN
		bt = b9
		goto l
	}
	gx = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gx {
		goto al
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gy
	if gy != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
al:
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dm
	mM = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[150])))
	L = Fn8622(m, mN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = L
	gz = 1042
	if L == dm {
		aP = dm
		aQ = gz
		goto f
	}
	mO = *(*int32)(unsafe.Add(a, uint32(L)+4))
	mP = m.G22
	if mO == mP {
		goto df
	}
	ay = L
	be = 0
	cc = -2147483647
	cd = a8
an:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = be
	gE = 0
	az = Fn8623(m, ay, cd, cc, gE)
	a = m.M
	Fn8603(m, be)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = gE
	gF = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gF {
		goto bj
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gG
	if gG != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bj:
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dp
	if az == dp {
		aP = dp
		aQ = gz
		goto f
	}
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dq
	mQ = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[151])))
	N = Fn8622(m, mR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = N
	if N == dq {
		hA = dq
		goto bk
	}
	mS = *(*int32)(unsafe.Add(a, uint32(N)+4))
	mT = m.G22
	if mS == mT {
		goto dg
	}
	gL = -2147483646
	bf = N
	dr = 0
	gM = fE
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dr
	mU = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aj
	if aj == 0 {
		goto di
	}
	gN = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gN {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = gN + 1
dj:
	c = m.Env.PyObject_Vectorcall(m, bf, gM, gL, aj)
	a = m.M
	Fn8603(m, dr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	gO = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gO {
		goto bl
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gP
	if gP != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	gQ = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gQ {
		goto bm
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gR
	if gR != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	if c != 0 {
		goto dk
	}
di:
	gS = 0
	al = gS
	am = gS
d:
	dD = 0
	U = d
	V = y
	w = al
	x = am
	W = l
	X = 1043
	Y = e
	Z = B
	aa = C
	ab = f
	ac = dD
	ad = dD
	ae = dD
	af = az
	ag = D
	ah = z
	goto c
f:
	br = aP
	bs = 0
	bt = aQ
	goto l
dc:
	gh = 0
	gi = m.Env.PyObject_IsTrue(m, l1)
	a = m.M
	if gh <= gi {
		gj = gi
		goto dd
	}
	aP = gh
	aQ = 1040
	goto f
de:
	aL = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(K)+8))
	gk = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gk {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = gk + 1
dl:
	gl = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gl {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = gl + 1
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aM
	dk = 3
	dl = b + 96
	gm = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gm {
		bc = aL
		ca = dk
		ax = aM
		cb = dl
		goto am
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gn
	if gn != 0 {
		bc = aL
		ca = dk
		ax = aM
		cb = dl
		goto am
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	bc = aL
	ca = dk
	ax = aM
	cb = dl
	goto am
df:
	aO = *(*int32)(unsafe.Add(a, uint32(L)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(L)+12))
	gA = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gA {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = gA + 1
dn:
	gB = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gB {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = gB + 1
do:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aO
	dn = 2
	do = b + 96
	gC = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gC {
		ay = aO
		be = bd
		cc = dn
		cd = do
		goto an
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gD
	if gD != 0 {
		ay = aO
		be = bd
		cc = dn
		cd = do
		goto an
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	ay = aO
	be = bd
	cc = dn
	cd = do
	goto an
bk:
	al = hA
	am = 0
	goto d
dg:
	ce = *(*int32)(unsafe.Add(a, uint32(N)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(N)+8))
	gH = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < gH {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = gH + 1
dp:
	gI = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < gI {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = gI + 1
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cf
	gJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gJ {
		goto bn
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gK
	if gK != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bn:
	gL = 3
	bf = cf
	dr = ce
	gM = b + 96
	goto dh
dk:
	gT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mV = m.G32
	if gT == mV {
		goto dr
	}
	mW = m.G37
	if gT != mW {
		goto ds
	}
	gU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gU != 3 {
		bg = gU
		goto bo
	}
	gV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(gV)))
	gW = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < gW {
		ds = gV
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = gW + 1
	mX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ds = mX
dt:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	gX = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < gX {
		gY = ds
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = gX + 1
	mY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gY = mY
du:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(gY)+8))
	gZ = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < gZ {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = gZ + 1
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ci
	bk = ci
	bl = ch
	bm = cg
bp:
	g6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g6 {
		i = bk
		ak = bl
		g = bm
		goto m
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g7
	if g7 == 0 {
		hd = c
		he = bk
		hf = bl
		hg = bm
		goto bq
	}
	i = bk
	ak = bl
	g = bm
m:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bq
	if az == d {
		goto br
	}
	nc = m.G1
	nd = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[153])))
	ne = m.Env.PyObject_SetItem(m, ak, nd, d)
	a = m.M
	if 0 <= ne {
		goto br
	}
	dy = bq
	dz = 1045
	dA = i
bs:
	U = d
	V = y
	w = dy
	x = 0
	W = l
	X = dz
	Y = e
	Z = B
	aa = C
	ab = f
	ac = dA
	ad = ak
	ae = g
	af = az
	ag = D
	ah = z
	goto c
ao:
	hx = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hx {
		goto bt
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = hy
	if hy != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bt:
	hz = 0
	nq = Fn8791(m)
	a = m.M
	if nq != 0 {
		hA = hz
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dC
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dB
	nr = m.G1
	ns = m.G26
	nt = *(*int32)(unsafe.Add(a, uint32(ns)))
	nu = m.Env.PyErr_Format(m, nt, nr+41674, b+80)
	a = m.M
	al = hz
	am = 0
	goto d
bq:
	m.Env.X_Py_Dealloc(m, hd)
	a = m.M
	i = he
	ak = hf
	g = hg
	goto m
ds:
	n = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if n != 0 {
		goto dw
	}
	al = 0
	am = c
	goto d
dx:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bh
	g3 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < g3 {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = g3 + 1
dy:
	bi = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bi
	g4 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < g4 {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = g4 + 1
dz:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bj
	g5 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < g5 {
		bk = bj
		bl = bi
		bm = bh
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = g5 + 1
	bk = bj
	bl = bi
	bm = bh
	goto bp
bo:
	if bg < 4 {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 3
	mZ = m.G1
	m0 = m.G26
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	m2 = m.Env.PyErr_Format(m, m1, mZ+104471, b+48)
	a = m.M
	al = 0
	am = c
	goto d
dr:
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g0 == 3 {
		goto dx
	}
	bg = g0
	goto bo
dA:
	dt = 0
	if bg < dt {
		al = dt
		am = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bg
	g1 = m.G1
	if bg == 1 {
		goto dB
	}
	g2 = 21106
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g1 + g2
	m3 = m.G26
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	m5 = m.Env.PyErr_Format(m, m4, g1+41674, b+64)
	a = m.M
	al = dt
	am = c
	goto d
dB:
	g2 = 104795
	goto dC
dw:
	g8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g8 {
		goto bu
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g9
	if g9 != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bu:
	m6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(m6)+112))
	bn = m.T0[cj].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bn
	m7 = m.G1
	if bn == 0 {
		dB = m7 + 21106
		dC = 0
		goto ao
	}
	bo = m.T0[cj].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bo
	m8 = m.G1
	if bo == 0 {
		dB = m8 + 104795
		dC = 1
		goto ao
	}
	bp = m.T0[cj].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bp
	m9 = m.G1
	if bp == 0 {
		dB = m9 + 21106
		dC = 2
		goto ao
	}
	ha = 0
	na = m.T0[cj].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	nb = Fn8792(m, na, 3)
	a = m.M
	if nb < ha {
		al = n
		am = ha
		goto d
	}
	hb = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hb {
		i = bp
		ak = bo
		g = bn
		goto m
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = hc
	if hc != 0 {
		i = bp
		ak = bo
		g = bn
		goto m
	}
	hd = n
	he = bp
	hf = bo
	hg = bn
	goto bq
br:
	nf = m.G1
	ck = Fn8795(m, nf+873244, l, ak)
	a = m.M
	if ck == 0 {
		dy = bq
		dz = 1046
		dA = i
		goto bs
	}
	hh = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < hh {
		goto bv
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = hi
	if hi != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	hj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hj {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = hj + 1
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = g
	ng = m.G5
	if i != ng {
		goto dE
	}
	nh = m.G1
	ni = m.G13
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	m.Env.PyErr_SetString(m, nj, nh+49899)
	a = m.M
	nk = m.G5
	cq = 0
	cr = nk
ap:
	dy = cq
	dz = 1047
	dA = cr
	goto bs
dE:
	nl = *(*int32)(unsafe.Add(a, uint32(i)+4))
	nm = m.G10
	if nl != nm {
		goto dF
	}
	hk = m.Env.PyDict_Copy(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = hk
	if hk == 0 {
		cq = 0
		cr = i
		goto ap
	}
dG:
	no = *(*int32)(unsafe.Add(a, uint32(g)+4))
	np = m.G22
	if no != np {
		cm = -2147483645
		cn = fE
		goto aq
	}
	du = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(g)+8))
	hm = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < hm {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = hm + 1
dH:
	hn = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < hn {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = hn + 1
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dv
	dw = 4
	dx = b + 96
	ho = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ho {
		cm = dw
		cn = dx
		goto aq
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hp
	if hp != 0 {
		cm = dw
		cn = dx
		goto aq
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	cm = dw
	cn = dx
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l0
	hq = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = hq
	co = *(*int32)(unsafe.Add(a, uint32(b)+148))
	cp = *(*int32)(unsafe.Add(a, uint32(b)+128))
	hr = Fn8623(m, co, cn, cm, cp)
	a = m.M
	Fn8603(m, hq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	hs = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < hs {
		goto bw
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = ht
	if ht != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	hu = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < hu {
		goto bx
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = hv
	if hv != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
bx:
	hw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = hw
	if hr != 0 {
		cZ = d
		c0 = y
		ku = hr
		bL = l
		bM = e
		bN = B
		bO = C
		bP = f
		bQ = i
		bR = ak
		bS = g
		bT = az
		bU = D
		bV = z
		goto bR
	}
	cq = hw
	cr = i
	goto ap
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = i
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cl
	nn = m.G10
	hl = Fn8623(m, nn, b+100, -2147483647, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = hl
	if hl == cl {
		cq = cl
		cr = i
		goto ap
	}
	goto dG
cy:
	hJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if hJ == 0 {
		goto by
	}
	nx = m.G17
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	nz = m.Env.PyErr_GivenExceptionMatches(m, hJ, ny)
	a = m.M
	if nz != 0 {
		goto dJ
	}
	hK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hK
	q = hK
	r = 1019
	goto a
by:
	dF = Fn8640(m, dE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dF
	if dF != 0 {
		aA = dF
		goto cA
	}
	q = aJ
	r = 1019
	goto a
dJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto by
cB:
	nD = m.Env.PyObject_GetAttr(m, aA, hL)
	a = m.M
	O = nD
	goto cC
cD:
	nF = m.G24
	if dG != nF {
		goto dK
	}
	nG = m.G24
	nH = *(*int32)(unsafe.Add(a, uint32(nG)+44))
	nI = m.T0[nH].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	bw = nI
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bw
	if bw == 0 {
		q = aJ
		r = ct
		goto a
	}
	aB = bw
	goto cF
dK:
	nJ = m.G23
	if dG == nJ {
		nK = m.G23
		nL = *(*int32)(unsafe.Add(a, uint32(nK)+44))
		nM = m.T0[nL].(func(*base.Module, int32) int32)(m, k)
		a = m.M
		bw = nM
		goto bz
	}
	nN = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[154])))
	nP = m.Env.PyObject_Format(m, k, nO)
	a = m.M
	bw = nP
	goto bz
cG:
	aS = *(*int32)(unsafe.Add(a, uint32(O)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(O)+12))
	hU = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hU {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = hU + 1
dL:
	hV = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hV {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = hV + 1
dM:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aS
	dH = 3
	dI = b + 96
	hW = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < hW {
		an = bx
		aC = aS
		cu = dH
		cv = dI
		goto M
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hX
	if hX != 0 {
		an = bx
		aC = aS
		cu = dH
		cv = dI
		goto M
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	an = bx
	aC = aS
	cu = dH
	cv = dI
	goto M
cH:
	iF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = iF
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	if 1073741823 < iG {
		goto dN
	}
	oi = m.G5
	*(*int32)(unsafe.Add(a, uint32(oi))) = iG + 1
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = h
	iH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < iH {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = iH + 1
dO:
	if e == 0 {
		goto ar
	}
	iI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < iI {
		goto ar
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = iJ
	if iJ != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ar:
	iK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = iK
	oj = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if f == iK {
		goto as
	}
	iL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < iL {
		goto as
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = iM
	if iM != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
as:
	iN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = iN
	ok = m.G5
	iO = iN
	cy = ok
	cz = oj
	goto cR
cK:
	h8 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < h8 {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = h8 + 1
dP:
	dM = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	h9 = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < h9 {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = h9 + 1
dQ:
	n2 = m.Env.PyException_GetTraceback(m, aE)
	a = m.M
	P = dM
	aT = aE
	Q = n2
	goto cL
dR:
	R = 0
	aU = aD + 92
	goto e
dS:
	ao = aF
	ap = aD + 92
	goto i
cN:
	p = m.Env.PyObject_GetIter(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = p
	if p == 0 {
		goto dR
	}
	od = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(od)+112))
	aF = m.T0[dR].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aF
	if aF != 0 {
		goto dT
	}
	iT = 0
	goto a9
dU:
	bA = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bA
	ik = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ik {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = ik + 1
dV:
	dQ = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dQ
	il = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < il {
		E = bA
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = il + 1
	E = bA
	goto O
aZ:
	dO = aD + 92
	if bz < 3 {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	n6 = m.G1
	n7 = m.G26
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	n9 = m.Env.PyErr_Format(m, n8, n6+104471, b)
	a = m.M
	ao = 0
	ap = dO
	goto i
cM:
	ih = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ih == 2 {
		goto dU
	}
	bz = ih
	goto aZ
dW:
	dP = 0
	if bz < dP {
		ao = dP
		ap = dO
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bz
	ii = m.G1
	if bz == 1 {
		goto dX
	}
	ij = 21106
dY:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ii + ij
	oa = m.G26
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	oc = m.Env.PyErr_Format(m, ob, ii+41674, b+16)
	a = m.M
	ao = dP
	ap = dO
	goto i
dX:
	ij = 104795
	goto dY
dT:
	im = m.T0[dR].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = im
	if im == 0 {
		iT = 1
		goto a9
	}
	oe = m.T0[dR].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	of = Fn8792(m, oe, 2)
	a = m.M
	if of < 0 {
		goto dS
	}
	in = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < in {
		goto bA
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = io
	if io != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	E = aF
	goto O
a0:
	iQ = 0
	om = m.Env.PyDict_SetItem(m, z, k, cz)
	a = m.M
	if iQ <= om {
		e = cy
		B = h
		C = k
		f = cz
		goto cq
	}
	goto c2
c0:
	iY = 104795
	goto c1
cT:
	ou = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	ov = *(*int32)(unsafe.Add(a, uint32(ou)+84))
	if -1 < ov {
		goto n
	}
	if -1 < jc {
		goto n
	}
	ow = *(*int32)(unsafe.Add(a, uint32(aG)+84))
	if ow&1073741824 == 0 {
		goto n
	}
	ox = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+87)))
	if ox&64 == 0 {
		goto n
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aG)+172))
	if dT == 0 {
		goto dZ
	}
	jd = *(*int32)(unsafe.Add(a, uint32(dT)+8))
	if jd < 1 {
		ar = cD
		goto j
	}
	dU = dT + 16
	je = jd
d0:
	oy = *(*int32)(unsafe.Add(a, uint32(dU)))
	if oy == aq {
		goto Y
	}
	jf = je + -1
	if jf == 0 {
		ar = cD
		goto j
	}
	dU = dU + 4
	je = jf
	goto d0
n:
	oA = m.Env.PyErr_GivenExceptionMatches(m, aG, aq)
	a = m.M
	dW = oA
	goto a4
dZ:
	dV = aG
d1:
	if dV == 0 {
		goto d2
	}
	jg = *(*int32)(unsafe.Add(a, uint32(dV)+128))
	if jg != aq {
		dV = jg
		goto d1
	}
	goto Y
d2:
	oz = m.G19
	dW = base.B2i32(aq == oz)
	goto a4
cV:
	jm = m.Env.PyErr_Occurred(m)
	a = m.M
	if jm == 0 {
		goto d3
	}
	oD = m.G17
	oE = *(*int32)(unsafe.Add(a, uint32(oD)))
	oF = m.Env.PyErr_GivenExceptionMatches(m, jm, oE)
	a = m.M
	if oF == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d3:
	jn = Fn8640(m, dX)
	a = m.M
	if jn == 0 {
		goto h
	}
	S = jn
	goto a5
cW:
	aW = *(*int32)(unsafe.Add(a, uint32(S)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aW
	bE = *(*int32)(unsafe.Add(a, uint32(S)+8))
	jo = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < jo {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = jo + 1
d4:
	jp = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < jp {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = jp + 1
d5:
	dY = 2
	dZ = b + 96
	jq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < jq {
		aH = bE
		cE = dY
		cF = aW
		cG = dZ
		goto Z
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = jr
	if jr != 0 {
		aH = bE
		cE = dY
		cF = aW
		cG = dZ
		goto Z
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	aH = bE
	cE = dY
	cF = aW
	cG = dZ
	goto Z
cY:
	d1 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	jH = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < jH {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = jH + 1
d6:
	bH = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if bH != 0 {
		goto d7
	}
	d2 = 0
bB:
	jK = T
	bI = d1
	bJ = d2
	goto cZ
d7:
	jI = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < jI {
		d2 = bH
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = jI + 1
	d2 = bH
	goto bB
}
