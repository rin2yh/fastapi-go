//go:build !arm64 && !amd64

package p41

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p40"
	"unsafe"
)

func Fn300(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn2332(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bk, kt, b, C, ku, dI, kv, dJ, kw, kx, K, dK, dL, ap, dM, ky int32
	var kz, dN, kA, kB, kC, x, Y, dO, dP, dQ, kD, kE, bK, L, dR, dS int32
	var dT, dU, kF, dV, dW, aq, kG, dX, dY, kH, kI, dZ, q, d0, kJ, d1 int32
	var d2, ar, d3, d4, d5, bL, kK, as, d6, kL, bM, bN, d7, d8, d9, ea int32
	var eb, bl, aS, ec, ed, bm, ee, ef, eg, eh, ei, ej, ek, el, em, cG int32
	var en, bO, kM, cH, at, kN, eo, cI, ep, cJ, eq, kO, bP, G, H, er int32
	var kP, es, kQ, et, kR, kS, r, bQ, eu, kT, ev, kU, kV, kW, ew, kX int32
	var kY, ex, kZ, ey, ez, eA, eB, au, eC, eD, k0, k1, cK, cL, eE, eF int32
	var k2, bR, bS, bn, cM, cN, k3, k4, cO, eG, eH, cP, eI, eJ, eK, eL int32
	var s, d, bo, c, e, f, g, k5, aT, eM, eN, eO, I, eP, eQ, k6 int32
	var eR, k7, eS, k8, k9, D, la, lb, lc, ld, eT, eU, eV, eW, le, eX int32
	var lf, eY, lg, lh, av, bT, eZ, e0, li, lj, e1, lk, e2, ll, lm, N int32
	var ln, e3, lo, e4, lp, lq, E, e5, e6, lr, ls, lt, lu, e7, e8, e9 int32
	var fa, fb, Z, lv, lw, aa, aU, lx, fc, ly, fd, lz, lA, cQ, fe, ff int32
	var lB, fg, lC, fh, lD, lE, O, lF, fi, lG, fj, lH, lI, bU, fk, fl int32
	var bV, lJ, fm, lK, fn, lL, lM, y, lN, lO, cR, fo, fp, cS, lP, cT int32
	var fq, fr, aV, cU, fs, ft, cV, fu, fv, bW, P, fw, fx, fy, fz, bX int32
	var lQ, lR, ab, cW, lS, fA, lT, fB, lU, lV, J, fC, fD, fE, lW, lX int32
	var aW, bp, fF, fG, cX, cY, fH, fI, bY, aw, bZ, bq, t, fJ, fK, ac int32
	var fL, fM, lY, lZ, ad, aX, l4, fN, l5, fO, l6, l7, cZ, fP, fQ, b0 int32
	var fR, l8, fS, l9, fT, ma, mb, z, mc, md, c0, fU, fV, c1, me, fW int32
	var c2, fX, aY, c3, fY, fZ, c4, f0, f1, b1, ax, f2, f3, f4, f5, f6 int32
	var f7, c5, mf, mg, Q, c6, mh, mi, b2, c7, f8, f9, ga, gb, gc, br int32
	var gd, b3, mj, mk, ae, ge, c8, gf, gg, gh, gi, gj, ml, gk, mm, gl int32
	var mn, mo, b4, gm, ay, b5, gn, mp, gp, mq, gq, mr, aZ, a0, ms, mt int32
	var gr, mu, mv, mw, mx, az, gs, gt, gu, gv, b6, gw, gx, my, c9, gy int32
	var gz, gA, gB, gC, mz, gD, gE, mA, gF, mB, gG, mC, mD, w, gH, gI int32
	var mE, mF, gJ, mG, gK, mH, mI, A, gL, mJ, mK, u, gM, da, gN, gO int32
	var gP, gQ, gR, gS, gT, b7, gU, gV, mL, gW, mM, mN, a1, gX, gY, db int32
	var mO, gZ, g0, aA, mP, g1, g2, mQ, mR, g3, v, g4, mS, g5, g6, aB int32
	var dc, g7, g8, dd, mT, af, de, mU, b8, df, g9, ha, hb, hc, bs, hd int32
	var he, hf, hg, mV, b9, hh, hi, hj, hk, ca, hl, hm, dg, hn, ho, cb int32
	var mW, dh, aC, mX, hp, di, hq, dj, hr, mY, aD, aE, aF, hs, mZ, dk int32
	var m0, bt, ht, hu, m1, m2, m3, hv, dl, m4, m5, hw, hx, hy, hz, aG int32
	var m6, hA, m7, hB, m8, m9, aH, a2, dm, hC, hD, na, hE, nb, hF, nc int32
	var nd, cc, R, ne, hG, nf, hH, ng, nh, B, ni, nj, dn, hI, hJ, do int32
	var nk, dp, bu, hK, aI, nl, hL, hM, hN, hO, ag, nm, hP, nn, no, hQ int32
	var dq, np, nq, nr, ns, hR, dr, ds, bv, hS, hT, hU, hV, hW, hX, hY int32
	var hZ, h0, h1, h2, h3, h4, nt, h5, nu, h6, nv, nw, nx, h7, ny, nz int32
	var nA, nB, a3, h8, h9, ia, ib, ic, S, T, U, nC, id, nD, ie, dt int32
	var du, dv, bw, V, ig, ih, ii, ij, nE, nF, nG, nH, nI, dw, ik, il int32
	var nJ, dx, ah, W, im, in, nK, dy, nL, bx, io, ip, nM, nN, nO, iq int32
	var dz, ai, nP, nQ, cd, ce, ir, is, it, iu, a4, by, iv, iw, nR, nS int32
	var aJ, ix, iy, iz, iA, iB, iC, iD, iE, cf, iF, iG, dA, iH, nT, dB int32
	var nU, bz, iI, iJ, nV, nW, nX, iK, X, nY, nZ, cg, dC, iL, iM, iN int32
	var iO, iP, bA, iQ, iR, n0, ch, iS, iT, iU, iV, ci, iW, iX, dD, n1 int32
	var iY, iZ, i0, n2, i1, i2, i3, i4, dE, i5, i6, i7, i8, i9, ja, jb int32
	var jc, aj, ak, al, am, an, ao, cj, a5, h, i, j, k, l, n, o int32
	var p, ck, jd, je, jf, jg, jh, cl, ji, jj, cm, jk, jl, cn, jm, jn int32
	var jo, a6, a7, a8, a9, n3, jp, n4, n5, n6, jq, n7, n8, n9, oa, F int32
	var jr, js, jt, ju, ob, oc, od, oe, of, dF, jv, jw, og, dG, jx, co int32
	var jy, jz, jA, jB, bB, jC, jD, bC, bD, bE, bF, bG, bH, bI, jE, jF int32
	var jG, jH, jI, jJ, jK, jL, jM, cp, jN, jO, jP, jQ, jR, jS, jT, jU int32
	var oh, oi, oj, jV, jW, jX, jY, jZ, j0, j1, ba, bb, bc, bJ, bd, be int32
	var bf, bg, bh, bi, bj, cq, j2, j3, cr, j4, j5, cs, j6, j7, ct, j8 int32
	var j9, ka, dH, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, kb, kc, cE int32
	var aK, cF, aL, aM, aN, aO, aP, aQ, aR, kd, ke, kf, kg, kh, ki, kj int32
	var kk, kl, km, kn, ko, kp, kq, kr, ks int32
	_, _ = kW, oj
	bk = 0
	kt = m.G0
	b = kt - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bk
	C = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	if C != 0 {
		goto bH
	}
	dL = 605
bI:
	ap = 0
	bc = bk
	bJ = dL
	bd = ap
	be = ap
	bf = ap
	bg = ap
	bh = ap
	bi = ap
	bj = ap
h:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cq == 0 {
		goto l
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < j2 {
		goto l
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = j3
	if j3 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
l:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cr == 0 {
		goto m
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < j4 {
		goto m
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = j5
	if j5 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
m:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cs == 0 {
		goto n
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < j6 {
		goto n
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = j7
	if j7 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
n:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ct == 0 {
		goto o
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < j8 {
		goto o
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = j9
	if j9 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
o:
	ka = m.G1
	Fn2171(m, ka+20289, bJ, ka+1602)
	a = m.M
	dH = 0
	if C == dH {
		cE = b
		aK = bc
		cF = dH
		aL = bd
		aM = be
		aN = bf
		aO = bg
		aP = bh
		aQ = bi
		aR = bj
		goto p
	}
	cu = b
	cv = bc
	cw = dH
	cx = bd
	cy = be
	cz = bf
	cA = bg
	cB = bh
	cC = bi
	cD = bj
bJ:
	kb = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < kb {
		cE = cu
		aK = cv
		cF = cw
		aL = cx
		aM = cy
		aN = cz
		aO = cA
		aP = cB
		aQ = cC
		aR = cD
		goto p
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = kc
	if kc != 0 {
		cE = cu
		aK = cv
		cF = cw
		aL = cx
		aM = cy
		aN = cz
		aO = cA
		aP = cB
		aQ = cC
		aR = cD
		goto p
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	cE = cu
	aK = cv
	cF = cw
	aL = cx
	aM = cy
	aN = cz
	aO = cA
	aP = cB
	aQ = cC
	aR = cD
p:
	if aL == 0 {
		goto q
	}
	kd = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < kd {
		goto q
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ke
	if ke != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
q:
	if aR == 0 {
		goto r
	}
	kf = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < kf {
		goto r
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = kg
	if kg != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
r:
	if aQ == 0 {
		goto s
	}
	kh = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < kh {
		goto s
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ki
	if ki != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
s:
	if aP == 0 {
		goto t
	}
	kj = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < kj {
		goto t
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = kk
	if kk != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
t:
	if aO == 0 {
		goto u
	}
	kl = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < kl {
		goto u
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = km
	if km != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
u:
	if aN == 0 {
		goto v
	}
	kn = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < kn {
		goto v
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ko
	if ko != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
v:
	if aM == 0 {
		goto w
	}
	kp = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < kp {
		goto w
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = kq
	if kq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
w:
	if aK == 0 {
		goto x
	}
	kr = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < kr {
		goto x
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ks
	if ks != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
x:
	m.G0 = cE + 80
	return cF
bK:
	dM = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ky = m.G10
	kz = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[0])))
	if dM == ky {
		goto bL
	}
	kA = m.G38
	if dM != kA {
		goto bM
	}
bL:
	kB = Fn2317(m, K, dN)
	a = m.M
	x = kB
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	Y = 0
	if x == Y {
		bc = bk
		bJ = dK
		bd = Y
		be = Y
		bf = Y
		bg = Y
		bh = Y
		bi = Y
		bj = Y
		goto h
	}
	dO = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dO {
		goto ah
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dP
	if dP != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l2
	dQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < dQ {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = dQ + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0
	kD = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	bK = 0
	L = m.Env.PyObject_VectorcallMethod(m, kE, b+32, int32(-2147483646), bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	dR = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < dR {
		goto ai
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = dS
	if dS != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
ai:
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dT
	dU = 607
	if L == dT {
		ba = bK
		goto d
	}
	kF = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(L)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[2])))
	aq = m.Env.X_PyType_Lookup(m, dV, dW)
	a = m.M
	if aq == 0 {
		goto bP
	}
	kG = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(kG)+136))
	if dX != 0 {
		goto bQ
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dY {
		q = aq
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dY + 1
	q = aq
aj:
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d0
	kJ = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[3])))
	ar = m.Env.X_PyType_Lookup(m, d1, d2)
	a = m.M
	if ar == d0 {
		goto bR
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+136))
	if d4 != 0 {
		goto bS
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < d5 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = d5 + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	as = ar
	d6 = d3
bU:
	kL = m.G22
	if d6 == kL {
		goto bV
	}
	eb = -2147483648
	bl = as
	aS = 0
	ec = b + 36
bW:
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aS
	bm = Fn2168(m, bl, ec, eb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bm
	if aS == ed {
		goto y
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ee {
		goto y
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ef
	if ef != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	eg = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < eg {
		goto ak
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = eh
	if eh != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
ak:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ei
	if bm == ei {
		goto z
	}
	ej = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ej {
		goto al
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = ek
	if ek != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
al:
	el = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < el {
		goto am
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = em
	if em != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
am:
	cG = b + 36
	en = b + 32 | 4
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	bO = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	kM = *(*int32)(unsafe.Add(a, uint32(bO)+92))
	cH = kM
bX:
	at = *(*int32)(unsafe.Add(a, uint32(cH)))
	if at == 0 {
		goto bY
	}
	kN = m.G5
	if at != kN {
		goto bZ
	}
bY:
	eo = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	if eo != 0 {
		cH = eo
		goto bX
	}
	cI = 0
	bP = cI
	G = cI
	H = cI
b0:
	er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = er
	kP = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[4])))
	kQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	et = *(*int32)(unsafe.Add(a, uint32(kQ)+72))
	if et == er {
		goto b1
	}
	kR = m.T0[et].(func(*base.Module, int32, int32) int32)(m, l0, es)
	a = m.M
	r = kR
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	bQ = 0
	eu = 608
	if r == bQ {
		cj = bQ
		goto A
	}
	kT = m.G5
	if r != kT {
		goto b3
	}
	ev = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ev + 14935
	kU = m.G4
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	kW = m.Env.PyErr_Format(m, kV, ev+104551, b+16)
	a = m.M
	cj = bQ
A:
	a5 = 0
	h = a5
	i = a5
	j = a5
	k = a5
	l = a5
	n = a5
	o = cj
	p = eu
a:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ck == 0 {
		goto B
	}
	jd = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < jd {
		goto B
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = je
	if je != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
B:
	jf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = jf
	if o == jf {
		goto C
	}
	jg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jg {
		goto C
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = jh
	if jh != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cl == 0 {
		goto D
	}
	ji = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < ji {
		goto D
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = jj
	if jj != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
D:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cm == 0 {
		goto E
	}
	jk = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < jk {
		goto E
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = jl
	if jl != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
E:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cn == 0 {
		goto F
	}
	jm = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < jm {
		goto F
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = jn
	if jn != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
F:
	jo = m.G1
	Fn2171(m, jo+20289, p, jo+1602)
	a = m.M
	Fn2314(m, bO, b+72, b+68, b+64)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a8
	a9 = m.Env.PyTuple_FromArray(m, b+32, int32(3))
	a = m.M
	if a9 == 0 {
		goto G
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	jp = *(*int32)(unsafe.Add(a, uint32(n3)+64))
	if jp != 0 {
		goto b4
	}
	n4 = m.Env.PyObject_Call(m, q, a9, int32(0))
	a = m.M
	F = n4
an:
	jr = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < jr {
		goto ao
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = js
	if js != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ao:
	jt = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < jt {
		goto ap
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ju
	if ju != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
ap:
	if F == 0 {
		goto G
	}
	ob = m.G12
	if F == ob {
		goto aq
	}
	oc = m.G11
	if F == oc {
		goto aq
	}
	od = m.G5
	if F != od {
		goto b5
	}
aq:
	oe = m.G12
	dF = base.B2i32(F == oe)
b6:
	jv = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < jv {
		goto ar
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = jw
	if jw != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ar:
	if dF < 0 {
		goto G
	}
	if dF != 0 {
		goto b7
	}
	og = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn2194(m, og, a6, a7, a8)
	a = m.M
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dG
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dG
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dG
G:
	jx = *(*int32)(unsafe.Add(a, uint32(bO)+92))
	co = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = bP
	if co == 0 {
		goto H
	}
	jy = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < jy {
		goto H
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = jz
	if jz != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
H:
	if G == 0 {
		goto I
	}
	jA = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < jA {
		goto I
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = jB
	if jB != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
I:
	bB = 0
	if H == bB {
		bC = h
		bD = bB
		bE = i
		bF = j
		bG = k
		bH = l
		bI = n
		goto i
	}
	jC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < jC {
		bC = h
		bD = bB
		bE = i
		bF = j
		bG = k
		bH = l
		bI = n
		goto i
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = jD
	if jD != 0 {
		bC = h
		bD = bB
		bE = i
		bF = j
		bG = k
		bH = l
		bI = n
		goto i
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	bC = h
	bD = bB
	bE = i
	bF = j
	bG = k
	bH = l
	bI = n
i:
	bc = bC
	bJ = dU
	bd = x
	be = bD
	bf = bE
	bg = bF
	bh = bG
	bi = bH
	bj = bI
	goto h
bH:
	ku = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[5])))
	kv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(kv)+72))
	if dJ == 0 {
		goto b8
	}
	kw = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, l0, dI)
	a = m.M
	K = kw
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	dK = 606
	if K != 0 {
		goto bK
	}
	dL = dK
	goto bI
b8:
	kx = m.Env.PyObject_GetAttr(m, l0, dI)
	a = m.M
	K = kx
	goto b9
bM:
	kC = m.Env.PyObject_GetItem(m, K, dN)
	a = m.M
	x = kC
	goto bN
d:
	bb = 0
	bc = ba
	bJ = dU
	bd = x
	be = bb
	bf = bb
	bg = bb
	bh = bb
	bi = bb
	bj = bb
	goto h
bQ:
	dZ = m.T0[dX].(func(*base.Module, int32, int32, int32) int32)(m, aq, L, dV)
	a = m.M
	if dZ == 0 {
		ba = bK
		goto d
	}
	q = dZ
	goto aj
bP:
	kH = m.G4
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	m.Env.PyErr_SetObject(m, kI, dW)
	a = m.M
	ba = bK
	goto d
as:
	bc = jV
	bJ = 658
	bd = x
	be = jW
	bf = jX
	bg = jY
	bh = jZ
	bi = j0
	bj = j1
	goto h
b7:
	if a6 == 0 {
		goto J
	}
	jE = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < jE {
		goto J
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = jF
	if jF != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
J:
	jG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jG
	if a7 == jG {
		goto K
	}
	jH = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < jH {
		goto K
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = jI
	if jI != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
K:
	jJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jJ
	if a8 == jJ {
		goto L
	}
	jK = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < jK {
		goto L
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = jL
	if jL != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
L:
	jM = *(*int32)(unsafe.Add(a, uint32(bO)+92))
	cp = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = bP
	jN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jN
	if cp == jN {
		goto M
	}
	jO = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < jO {
		goto M
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = jP
	if jP != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
M:
	if G == 0 {
		goto N
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < jQ {
		goto N
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = jR
	if jR != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
N:
	if H == 0 {
		goto O
	}
	jS = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < jS {
		goto O
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = jT
	if jT != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
O:
	jU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = jU + 36773
	oh = m.G35
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	oj = m.Env.PyErr_Format(m, oi, jU+5851, b)
	a = m.M
	jV = h
	jW = 0
	jX = i
	jY = j
	jZ = k
	j0 = l
	j1 = n
	goto as
at:
	eK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eK {
		goto au
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eL
	if eL != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cP
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	d = s
	bo = cP
	c = s
	e = s
	f = s
	g = s
ca:
	k5 = Fn2290(m, bo, eI, b+60, b+64, b+76, eJ)
	a = m.M
	switch k5 + 1 {
	case 0:
		h = d
		i = 0
		j = c
		k = e
		l = f
		n = g
		o = s
		p = eu
		goto a
	case 1:
		goto cb
	default:
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if g == 0 {
		goto P
	}
	eM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eM {
		goto P
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eN
	if eN != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
P:
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eO
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if f == eO {
		goto Q
	}
	eP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eP {
		goto Q
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eQ
	if eQ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Q:
	k6 = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[6])))
	k7 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(k7)+72))
	if eS == 0 {
		goto cc
	}
	k8 = m.T0[eS].(func(*base.Module, int32, int32) int32)(m, I, eR)
	a = m.M
	D = k8
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	if D != 0 {
		goto ce
	}
	aj = d
	ak = 0
	al = c
	am = e
	an = s
	ao = 609
c:
	h = aj
	i = ak
	j = al
	k = am
	l = I
	n = aT
	o = an
	p = ao
	goto a
av:
	cP = au
	eI = 0
	eJ = eB
	goto at
z:
	cO = 0
	eG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eG {
		ba = cO
		goto d
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eH
	if eH != 0 {
		ba = cO
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	ba = cO
	goto d
bR:
	k3 = m.G4
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	m.Env.PyErr_SetObject(m, k4, d2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	goto z
bS:
	bL = m.T0[d4].(func(*base.Module, int32, int32, int32) int32)(m, ar, L, d1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bL
	if bL == 0 {
		goto z
	}
	kK = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	as = bL
	d6 = kK
	goto bU
bV:
	bM = *(*int32)(unsafe.Add(a, uint32(as)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(as)+8))
	d7 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < d7 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = d7 + 1
cf:
	d8 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < d8 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = d8 + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bN
	d9 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < d9 {
		goto aw
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ea
	if ea != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aw:
	eb = 1
	bl = bN
	aS = bM
	ec = b + 32
	goto bW
bZ:
	ep = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ep {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = ep + 1
ch:
	cJ = *(*int32)(unsafe.Add(a, uint32(at)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < eq {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = eq + 1
ci:
	kO = m.Env.PyException_GetTraceback(m, at)
	a = m.M
	bP = at
	G = cJ
	H = kO
	goto b0
b1:
	kS = m.Env.PyObject_GetAttr(m, l0, es)
	a = m.M
	r = kS
	goto b2
b3:
	ew = *(*int32)(unsafe.Add(a, uint32(r)+4))
	kX = m.G10
	kY = m.G1
	if ew == kX {
		goto cj
	}
	ex = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[7])))
	kZ = m.G38
	if ew != kZ {
		goto ck
	}
cj:
	ey = m.Env.PyDict_Size(m, r)
	a = m.M
	ez = *(*int32)(unsafe.Add(a, uint32(r)))
	if ez <= 1073741823 {
		goto cl
	}
	bn = r
	cM = ey
	cN = 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bn
	if bn == 0 {
		cj = bQ
		goto A
	}
	cP = bn
	eI = cM
	eJ = cN
	goto at
ck:
	if ex == 0 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	eB = 0
	au = m.Env.PyObject_VectorcallMethod(m, ex, b+32, int32(-2147483647), eB)
	a = m.M
	if au != 0 {
		goto cn
	}
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eC
	cj = eC
	goto A
cl:
	eA = 1
	*(*int32)(unsafe.Add(a, uint32(r))) = ez + eA
	bn = r
	cM = ey
	cN = eA
	goto ax
j:
	bn = bR
	cM = bS
	cN = 0
	goto ax
cm:
	k2 = m.Env.PyObject_GetIter(m, r)
	a = m.M
	bR = k2
	bS = 0
	goto j
cn:
	eD = *(*int32)(unsafe.Add(a, uint32(au)+4))
	k0 = m.G32
	if eD == k0 {
		goto av
	}
	k1 = m.G37
	if eD == k1 {
		goto av
	}
	cK = m.Env.PyObject_GetIter(m, au)
	a = m.M
	cL = 0
	eE = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eE {
		bR = cK
		bS = cL
		goto j
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eF
	if eF != 0 {
		bR = cK
		bS = cL
		goto j
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	bR = cK
	bS = cL
	goto j
e:
	aj = u
	ak = db
	al = c
	am = w
	an = 0
	ao = 625
	goto c
ay:
	aj = i9
	ak = 0
	al = c
	am = ja
	an = jb
	ao = jc
	goto c
az:
	i9 = i5
	ja = i6
	jb = i7
	jc = i8
	goto ay
R:
	i5 = ah
	i6 = W
	i7 = dE
	i8 = 630
	goto az
aA:
	aj = ah
	ak = i2
	al = cf
	am = W
	an = i3
	ao = i4
	goto c
S:
	i1 = 0
	i2 = i1
	i3 = i1
	i4 = 637
	goto aA
co:
	i2 = dD
	i3 = 0
	i4 = 638
	goto aA
aB:
	n2 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	d = iY
	bo = n2
	c = iZ
	e = i0
	f = I
	g = aT
	goto ca
cp:
	mA = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[8])))
	mB = *(*int32)(unsafe.Add(a, uint32(I)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(mB)+72))
	if gG == 0 {
		goto cq
	}
	mC = m.T0[gG].(func(*base.Module, int32, int32) int32)(m, I, gF)
	a = m.M
	w = mC
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	if w != 0 {
		goto cs
	}
	aj = d
	ak = 0
	al = c
	am = e
	an = s
	ao = 612
	goto c
aC:
	aj = d
	ak = gD
	al = c
	am = e
	an = 0
	ao = gE
	goto c
aD:
	gz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gz {
		goto aE
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gA
	if gA != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aE:
	gB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gB
	if gy == gB {
		goto cp
	}
	gC = 0
	mz = m.Env.PyDict_SetItem(m, C, aT, I)
	a = m.M
	if gC <= mz {
		iY = d
		iZ = c
		i0 = e
		goto aB
	}
	gD = gC
	gE = 610
	goto aC
cb:
	eV = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < eV {
		goto aF
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = eW
	if eW != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
aF:
	le = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[9])))
	lf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(lf)+72))
	if eY == 0 {
		goto ct
	}
	lg = m.T0[eY].(func(*base.Module, int32, int32) int32)(m, l0, eX)
	a = m.M
	av = lg
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = av
	bT = 640
	if av == 0 {
		aZ = s
		a0 = bT
		goto f
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eZ {
		goto aG
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = e0
	if e0 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aG:
	li = m.G5
	if av == li {
		goto aH
	}
	lj = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[9])))
	lk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(lk)+72))
	if e2 == 0 {
		goto cv
	}
	ll = m.T0[e2].(func(*base.Module, int32, int32) int32)(m, l0, e1)
	a = m.M
	N = ll
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	if N == 0 {
		aZ = s
		a0 = bT
		goto f
	}
	ln = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[10])))
	lo = *(*int32)(unsafe.Add(a, uint32(N)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(lo)+72))
	if e4 == 0 {
		goto cx
	}
	lp = m.T0[e4].(func(*base.Module, int32, int32) int32)(m, N, e3)
	a = m.M
	E = lp
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	if E == 0 {
		aZ = s
		a0 = bT
		goto f
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < e5 {
		goto aI
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = e6
	if e6 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	lr = m.G12
	if E == lr {
		goto aJ
	}
	ls = m.G11
	if E == ls {
		goto aJ
	}
	lt = m.G5
	if E != lt {
		goto cz
	}
aJ:
	lu = m.G12
	e9 = base.B2i32(E == lu)
cA:
	fa = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fa {
		goto aK
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fb
	if fb != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aK:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	if e9 != 0 {
		goto aH
	}
	lv = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[11])))
	aa = Fn2163(m, lw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	aU = 642
	if aa != 0 {
		goto cB
	}
	h = d
	i = Z
	j = c
	k = e
	l = f
	n = g
	o = 0
	p = aU
	goto a
cc:
	k9 = m.Env.PyObject_GetAttr(m, I, eR)
	a = m.M
	D = k9
	goto cd
ce:
	la = m.G12
	if D == la {
		goto aL
	}
	lb = m.G11
	if D == lb {
		goto aL
	}
	lc = m.G5
	if D != lc {
		goto cC
	}
aL:
	ld = m.G12
	gy = base.B2i32(D == ld)
	goto aD
cC:
	eT = 0
	eU = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if eT <= eU {
		gy = eU
		goto aD
	}
	gD = eT
	gE = 609
	goto aC
ct:
	lh = m.Env.PyObject_GetAttr(m, l0, eX)
	a = m.M
	av = lh
	goto cu
aM:
	h = d
	i = Z
	j = c
	k = e
	l = f
	n = g
	o = 0
	p = 643
	goto a
k:
	gs = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gs {
		goto aN
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gt
	if gt != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aN:
	if az == 0 {
		bC = d
		bD = ay
		bE = b5
		bF = c
		bG = e
		bH = f
		bI = g
		goto i
	}
	gu = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gu {
		goto aO
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = gv
	if gv != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aO:
	b6 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b6
	if b6 == 0 {
		jV = d
		jW = ay
		jX = b5
		jY = c
		jZ = e
		j0 = f
		j1 = g
		goto as
	}
	gw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gw {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = gw + 1
cD:
	*(*int32)(unsafe.Add(a, uint32(b6)+16)) = C
	gx = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gx {
		c9 = b6
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = gx + 1
	my = *(*int32)(unsafe.Add(a, uint32(b)+64))
	c9 = my
cE:
	*(*int32)(unsafe.Add(a, uint32(c9)+20)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	cu = b
	cv = d
	cw = c9
	cx = x
	cy = ay
	cz = b5
	cA = c
	cB = e
	cC = f
	cD = g
	goto bJ
cF:
	ms = m.G1
	mt = m.Env.Py_EnterRecursiveCall(m, ms+8445)
	a = m.M
	if mt != 0 {
		az = gn
		goto k
	}
	gr = m.T0[gq].(func(*base.Module, int32, int32, int32) int32)(m, q, gp, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gr != 0 {
		az = gr
		goto k
	}
	mu = m.Env.PyErr_Occurred(m)
	a = m.M
	if mu != 0 {
		goto cG
	}
	mv = m.G1
	mw = m.G18
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	m.Env.PyErr_SetString(m, mx, mv+40250)
	a = m.M
cG:
	az = 0
	goto k
f:
	h = d
	i = 0
	j = c
	k = e
	l = f
	n = g
	o = aZ
	p = a0
	goto a
cH:
	aZ = gm
	a0 = 656
	goto f
aP:
	gn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gn
	Fn2148(m, G)
	a = m.M
	Fn2148(m, bP)
	a = m.M
	Fn2148(m, H)
	a = m.M
	mp = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[12])))
	mq = *(*int32)(unsafe.Add(a, uint32(q)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(mq)+64))
	if gq != 0 {
		goto cF
	}
	mr = m.Env.PyObject_Call(m, q, gp, int32(0))
	a = m.M
	az = mr
	goto k
aH:
	ml = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[9])))
	mm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(mm)+72))
	if gl == 0 {
		goto cI
	}
	mn = m.T0[gl].(func(*base.Module, int32, int32) int32)(m, l0, gk)
	a = m.M
	b4 = mn
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b4
	gm = 0
	if b4 == gm {
		goto cH
	}
	ay = b4
	b5 = 0
	goto aP
cv:
	lm = m.Env.PyObject_GetAttr(m, l0, e1)
	a = m.M
	N = lm
	goto cw
cx:
	lq = m.Env.PyObject_GetAttr(m, N, e3)
	a = m.M
	E = lq
	goto cy
cz:
	e7 = 0
	e8 = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if e8 < e7 {
		aZ = e7
		a0 = bT
		goto f
	}
	e9 = e8
	goto cA
cB:
	lx = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[13])))
	ly = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(ly)+72))
	if fd == 0 {
		goto cK
	}
	lz = m.T0[fd].(func(*base.Module, int32, int32) int32)(m, aa, fc)
	a = m.M
	cQ = lz
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cQ
	if cQ != 0 {
		goto cM
	}
	h = d
	i = Z
	j = c
	k = e
	l = f
	n = g
	o = 0
	p = aU
	goto a
cK:
	lA = m.Env.PyObject_GetAttr(m, aa, fc)
	a = m.M
	cQ = lA
	goto cL
cM:
	fe = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fe {
		goto aQ
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ff
	if ff != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aQ:
	lB = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[9])))
	lC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(lC)+72))
	if fh == 0 {
		goto cN
	}
	lD = m.T0[fh].(func(*base.Module, int32, int32) int32)(m, l0, fg)
	a = m.M
	O = lD
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	if O == 0 {
		goto aM
	}
	lF = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[14])))
	lG = *(*int32)(unsafe.Add(a, uint32(O)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(lG)+72))
	if fj == 0 {
		goto cP
	}
	lH = m.T0[fj].(func(*base.Module, int32, int32) int32)(m, O, fi)
	a = m.M
	bU = lH
cQ:
	if bU == 0 {
		goto aM
	}
	fk = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fk {
		goto aR
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fl
	if fl != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aR:
	bV = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bV
	if bV == 0 {
		h = d
		i = Z
		j = c
		k = e
		l = f
		n = g
		o = bU
		p = aU
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bV)+16)) = bU
	lJ = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[15])))
	lK = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(lK)+72))
	if fn == 0 {
		goto cR
	}
	lL = m.T0[fn].(func(*base.Module, int32, int32) int32)(m, l2, fm)
	a = m.M
	y = lL
cS:
	if y != 0 {
		goto cT
	}
	h = d
	i = Z
	j = c
	k = e
	l = f
	n = g
	o = 0
	p = 644
	goto a
cN:
	lE = m.Env.PyObject_GetAttr(m, l0, fg)
	a = m.M
	O = lE
	goto cO
cP:
	lI = m.Env.PyObject_GetAttr(m, O, fi)
	a = m.M
	bU = lI
	goto cQ
cR:
	lM = m.Env.PyObject_GetAttr(m, l2, fm)
	a = m.M
	y = lM
	goto cS
cT:
	lN = *(*int32)(unsafe.Add(a, uint32(y)+4))
	lO = m.G32
	if lN != lO {
		goto cU
	}
	cR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cR {
		fp = cR
		goto cV
	}
	fo = cR + 1
	*(*int32)(unsafe.Add(a, uint32(y))) = fo
	fp = fo
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	cT = fp
	fq = y
cW:
	if 1073741823 < cT {
		goto aS
	}
	fr = cT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fr
	if fr != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aS:
	aV = m.Env.PyNumber_Add(m, bV, fq)
	a = m.M
	if aV != 0 {
		goto cX
	}
	h = d
	i = Z
	j = c
	k = e
	l = f
	n = g
	o = 0
	p = aU
	goto a
cU:
	cS = m.Env.PySequence_Tuple(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cS
	if cS == 0 {
		h = d
		i = Z
		j = c
		k = e
		l = f
		n = g
		o = y
		p = aU
		goto a
	}
	lP = *(*int32)(unsafe.Add(a, uint32(y)))
	cT = lP
	fq = cS
	goto cW
cX:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+68))
	fs = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < fs {
		goto aT
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = ft
	if ft != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	cV = *(*int32)(unsafe.Add(a, uint32(b)+64))
	fu = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < fu {
		goto aU
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = fv
	if fv != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
aU:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+72))
	P = Fn2205(m, bW, aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	if P == 0 {
		aZ = aV
		a0 = aU
		goto f
	}
	fw = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < fw {
		goto aV
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = fx
	if fx != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
aV:
	fy = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fy {
		goto aW
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fz
	if fz != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aW:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bX
	lQ = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[16])))
	ab = Fn2163(m, lR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	cW = 646
	if ab == bX {
		h = d
		i = P
		j = c
		k = e
		l = f
		n = g
		o = bX
		p = cW
		goto a
	}
	lS = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[17])))
	lT = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(lT)+72))
	if fB == 0 {
		goto cY
	}
	lU = m.T0[fB].(func(*base.Module, int32, int32) int32)(m, ab, fA)
	a = m.M
	J = lU
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	if J == 0 {
		h = d
		i = P
		j = c
		k = e
		l = f
		n = g
		o = bX
		p = cW
		goto a
	}
	fC = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fC {
		goto aX
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fD
	if fD != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aX:
	fE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fE
	lW = *(*int32)(unsafe.Add(a, uint32(J)+4))
	lX = m.G22
	if lW == lX {
		goto c0
	}
	bY = -2147483646
	aw = J
	bZ = cG
	bq = fE
T:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bq
	t = Fn2168(m, aw, bZ, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	Fn2148(m, bq)
	a = m.M
	fJ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fJ {
		goto aY
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fK
	if fK != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aY:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	if t == ac {
		h = d
		i = P
		j = c
		k = e
		l = f
		n = g
		o = ac
		p = cW
		goto a
	}
	fL = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fL {
		goto aZ
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fM
	if fM != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aZ:
	lY = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[11])))
	ad = Fn2163(m, lZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	aX = 647
	if ad != 0 {
		goto c1
	}
	h = d
	i = t
	j = c
	k = e
	l = f
	n = g
	o = ac
	p = aX
	goto a
cY:
	lV = m.Env.PyObject_GetAttr(m, ab, fA)
	a = m.M
	J = lV
	goto cZ
c0:
	aW = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(J)+12))
	fF = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fF {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = fF + 1
c2:
	fG = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fG {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = fG + 1
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aW
	cX = 3
	cY = b + 32
	fH = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fH {
		bY = cX
		aw = aW
		bZ = cY
		bq = bp
		goto T
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fI
	if fI != 0 {
		bY = cX
		aw = aW
		bZ = cY
		bq = bp
		goto T
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	bY = cX
	aw = aW
	bZ = cY
	bq = bp
	goto T
c1:
	l4 = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[13])))
	l5 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(l5)+72))
	if fO == 0 {
		goto c4
	}
	l6 = m.T0[fO].(func(*base.Module, int32, int32) int32)(m, ad, fN)
	a = m.M
	cZ = l6
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cZ
	if cZ != 0 {
		goto c6
	}
	h = d
	i = t
	j = c
	k = e
	l = f
	n = g
	o = ac
	p = aX
	goto a
c4:
	l7 = m.Env.PyObject_GetAttr(m, ad, fN)
	a = m.M
	cZ = l7
	goto c5
c6:
	fP = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fP {
		goto a0
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fQ
	if fQ != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
a0:
	b0 = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b0
	if b0 == 0 {
		h = d
		i = t
		j = c
		k = e
		l = f
		n = g
		o = ac
		p = aX
		goto a
	}
	fR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fR {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = fR + 1
c7:
	*(*int32)(unsafe.Add(a, uint32(b0)+16)) = t
	l8 = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[15])))
	l9 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	fT = *(*int32)(unsafe.Add(a, uint32(l9)+72))
	if fT == 0 {
		goto c8
	}
	ma = m.T0[fT].(func(*base.Module, int32, int32) int32)(m, l2, fS)
	a = m.M
	z = ma
c9:
	if z != 0 {
		goto da
	}
	h = d
	i = t
	j = c
	k = e
	l = f
	n = g
	o = ac
	p = 649
	goto a
c8:
	mb = m.Env.PyObject_GetAttr(m, l2, fS)
	a = m.M
	z = mb
	goto c9
da:
	mc = *(*int32)(unsafe.Add(a, uint32(z)+4))
	md = m.G32
	if mc != md {
		goto db
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c0 {
		fV = c0
		goto dc
	}
	fU = c0 + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = fU
	fV = fU
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	fW = z
	c2 = fV
dd:
	if 1073741823 < c2 {
		goto a1
	}
	fX = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fX
	if fX != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
a1:
	aY = m.Env.PyNumber_Add(m, b0, fW)
	a = m.M
	if aY != 0 {
		goto de
	}
	h = d
	i = t
	j = c
	k = e
	l = f
	n = g
	o = ac
	p = aX
	goto a
db:
	c1 = m.Env.PySequence_Tuple(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c1
	if c1 == 0 {
		h = d
		i = t
		j = c
		k = e
		l = f
		n = g
		o = z
		p = aX
		goto a
	}
	me = *(*int32)(unsafe.Add(a, uint32(z)))
	fW = c1
	c2 = me
	goto dd
de:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	fY = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < fY {
		goto a2
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = fZ
	if fZ != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f0 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < f0 {
		goto a3
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = f1
	if f1 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
a3:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ax = Fn2205(m, b1, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ax
	if ax == 0 {
		h = d
		i = t
		j = c
		k = e
		l = f
		n = g
		o = aY
		p = aX
		goto a
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < f2 {
		goto a4
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = f3
	if f3 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
a4:
	f4 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < f4 {
		goto a5
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = f5
	if f5 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
a5:
	f6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < f6 {
		goto a6
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = f7
	if f7 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
a6:
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c5
	mf = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[18])))
	Q = Fn2163(m, mg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	c6 = 651
	if Q == c5 {
		h = d
		i = ax
		j = c
		k = e
		l = f
		n = g
		o = c5
		p = c6
		goto a
	}
	mh = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	mi = m.G22
	if mh == mi {
		goto df
	}
	gc = -2147483648
	br = Q
	gd = cG
	b3 = 0
dg:
	mj = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = mj
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b3
	mk = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	if ae == 0 {
		h = d
		i = ax
		j = c
		k = e
		l = f
		n = g
		o = b3
		p = c6
		goto a
	}
	ge = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ge {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ge + 1
dh:
	c8 = m.Env.PyObject_Vectorcall(m, br, gd, gc, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c8
	Fn2148(m, b3)
	a = m.M
	gf = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gf {
		goto a7
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gg
	if gg != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
a7:
	gh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gi {
		goto a8
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = gj
	if gj != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if c8 != 0 {
		ay = c8
		b5 = ax
		goto aP
	}
	h = d
	i = ax
	j = c
	k = e
	l = f
	n = g
	o = gh
	p = c6
	goto a
df:
	b2 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	f8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < f8 {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = f8 + 1
di:
	f9 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < f9 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = f9 + 1
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b2
	ga = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ga {
		goto a9
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gb
	if gb != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
a9:
	gc = 1
	br = b2
	gd = b + 32
	b3 = c7
	goto dg
cI:
	mo = m.Env.PyObject_GetAttr(m, l0, gk)
	a = m.M
	b4 = mo
	goto cJ
cq:
	mD = m.Env.PyObject_GetAttr(m, I, gF)
	a = m.M
	w = mD
	goto cr
cs:
	if e == 0 {
		goto U
	}
	gH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gH {
		goto U
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gI
	if gI != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	mE = m.G5
	if x != mE {
		goto dk
	}
	ah = d
	W = w
g:
	im = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = im
	in = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[20])))
	dy = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[21])))
	nL = *(*int32)(unsafe.Add(a, uint32(dy)+12))
	bx = m.Env.X_PyDict_GetItem_KnownHash(m, nK, dy, nL)
	a = m.M
	if bx == im {
		goto dl
	}
	io = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < io {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = io + 1
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bx
	ai = bx
dn:
	nP = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	nQ = m.G22
	if nP == nQ {
		goto do
	}
	a4 = 0
	by = ai
	iv = -2147483647
	iw = en
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W
	nR = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nR
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a4
	nS = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[22])))
	if aJ == 0 {
		goto dq
	}
	ix = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ix {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ix + 1
dr:
	iy = m.Env.PyObject_Vectorcall(m, by, iw, iv, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iy
	if a4 == 0 {
		goto V
	}
	iz = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < iz {
		goto V
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = iA
	if iA != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	iB = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < iB {
		goto ba
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = iC
	if iC != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ba:
	iD = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < iD {
		goto bb
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = iE
	if iE != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	if iy != 0 {
		goto ds
	}
dq:
	dE = 0
	goto R
dk:
	mF = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[4])))
	mG = *(*int32)(unsafe.Add(a, uint32(x)+4))
	gK = *(*int32)(unsafe.Add(a, uint32(mG)+72))
	if gK == 0 {
		goto dt
	}
	mH = m.T0[gK].(func(*base.Module, int32, int32) int32)(m, x, gJ)
	a = m.M
	A = mH
du:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	if A != 0 {
		goto dv
	}
	i9 = d
	ja = w
	jb = s
	jc = 613
	goto ay
dt:
	mI = m.Env.PyObject_GetAttr(m, x, gJ)
	a = m.M
	A = mI
	goto du
dv:
	gL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gL {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = gL + 1
dw:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aT
	mJ = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	u = m.Env.PyObject_VectorcallMethod(m, mK, b+32, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	gM = *(*int32)(unsafe.Add(a, uint32(A)))
	if gM < 1073741824 {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
W:
	gQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gQ
	if u != 0 {
		goto dy
	}
	aj = d
	ak = gQ
	al = c
	am = w
	an = 0
	ao = 613
	goto c
dx:
	da = gM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = da
	if da == 0 {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	gO = da
dA:
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gP
	if gP != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto W
dz:
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	gN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gN {
		goto W
	}
	gO = gN
	goto dA
dy:
	gR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gR {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = gR + 1
dB:
	if d == 0 {
		goto X
	}
	gS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gS {
		goto X
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gT
	if gT != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
X:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	gU = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < gU {
		goto bc
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = gV
	if gV != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
bc:
	mL = m.G5
	if b7 == mL {
		ah = u
		W = w
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l2
	gW = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < gW {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = gW + 1
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x
	mM = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	a1 = m.Env.PyObject_VectorcallMethod(m, mN, b+32, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a1
	gX = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < gX {
		goto bd
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = gY
	if gY != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
bd:
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = db
	if a1 == db {
		goto e
	}
	mO = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[2])))
	aA = m.Env.X_PyType_Lookup(m, gZ, g0)
	a = m.M
	if aA == 0 {
		goto dD
	}
	mP = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(mP)+136))
	if g1 != 0 {
		goto dE
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < g2 {
		v = aA
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = g2 + 1
	v = aA
be:
	g4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g4
	mS = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	g6 = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[3])))
	aB = m.Env.X_PyType_Lookup(m, g5, g6)
	a = m.M
	if aB == g4 {
		goto dF
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	g7 = *(*int32)(unsafe.Add(a, uint32(dc)+136))
	if g7 != 0 {
		goto dG
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < g8 {
		af = aB
		de = dc
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = g8 + 1
	af = aB
	de = dc
bf:
	mU = m.G22
	if de == mU {
		goto dH
	}
	bs = af
	hd = 0
	he = -2147483648
	hf = cG
dI:
	hg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hg
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hd
	mV = Fn2168(m, bs, hf, he)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mV
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if b9 == hg {
		goto Y
	}
	hh = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < hh {
		goto Y
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = hi
	if hi != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	hj = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < hj {
		goto bg
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = hk
	if hk != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
bg:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ca == 0 {
		goto Z
	}
	hl = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < hl {
		goto bh
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = hm
	if hm != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	dg = *(*int32)(unsafe.Add(a, uint32(b)+76))
	hn = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < hn {
		goto bi
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = ho
	if ho != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
bi:
	cb = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	mW = *(*int32)(unsafe.Add(a, uint32(cb)+92))
	dh = mW
dJ:
	aC = *(*int32)(unsafe.Add(a, uint32(dh)))
	if aC == 0 {
		goto dK
	}
	mX = m.G5
	if aC != mX {
		goto dL
	}
dK:
	hp = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	if hp != 0 {
		dh = hp
		goto dJ
	}
	di = 0
	aD = di
	aE = di
	aF = di
dM:
	hs = m.G1
	mZ = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[20])))
	dk = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[11])))
	m0 = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	bt = m.Env.X_PyDict_GetItem_KnownHash(m, mZ, dk, m0)
	a = m.M
	if bt == 0 {
		goto dN
	}
	ht = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ht {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = ht + 1
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bt
	aG = bt
dP:
	m6 = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[13])))
	m7 = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	hB = *(*int32)(unsafe.Add(a, uint32(m7)+72))
	if hB == 0 {
		goto dQ
	}
	m8 = m.T0[hB].(func(*base.Module, int32, int32) int32)(m, aG, hA)
	a = m.M
	aH = m8
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aH
	a2 = 626
	dm = 0
	if aH != 0 {
		goto dS
	}
	S = 0
	T = dm
	U = a2
b:
	nC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn2148(m, nC)
	a = m.M
	id = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = id
	Fn2148(m, T)
	a = m.M
	Fn2148(m, S)
	a = m.M
	nD = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn2148(m, nD)
	a = m.M
	ie = m.G1
	Fn2171(m, ie+20289, U, ie+1602)
	a = m.M
	Fn2314(m, cb, b+64, b+76, b+68)
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dv
	bw = m.Env.PyTuple_FromArray(m, b+32, int32(3))
	a = m.M
	if bw == id {
		goto aa
	}
	V = Fn2205(m, v, bw)
	a = m.M
	ig = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ig {
		goto bj
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ih
	if ih != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bj:
	ii = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ii {
		goto bk
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = ij
	if ij != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
bk:
	if V == 0 {
		goto aa
	}
	nE = m.G12
	if V == nE {
		goto bl
	}
	nF = m.G11
	if V == nF {
		goto bl
	}
	nG = m.G5
	if V != nG {
		goto dT
	}
bl:
	nH = m.G12
	dw = base.B2i32(V == nH)
dU:
	ik = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ik {
		goto bm
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = il
	if il != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bm:
	if dw < 0 {
		goto aa
	}
	if dw != 0 {
		goto dV
	}
	nJ = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn2194(m, nJ, dt, du, dv)
	a = m.M
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dx
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dx
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dx
aa:
	Fn2323(m, cb, aE, aD, aF)
	a = m.M
	i5 = u
	i6 = w
	i7 = 0
	i8 = 625
	goto az
dE:
	g3 = m.T0[g1].(func(*base.Module, int32, int32, int32) int32)(m, aA, a1, gZ)
	a = m.M
	if g3 == 0 {
		goto e
	}
	v = g3
	goto be
dD:
	mQ = m.G4
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	m.Env.PyErr_SetObject(m, mR, g0)
	a = m.M
	goto e
bn:
	S = hy
	T = 0
	U = hz
	goto b
Z:
	hw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hw {
		goto e
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hx
	if hx != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto e
dF:
	m4 = m.G4
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	m.Env.PyErr_SetObject(m, m5, g6)
	a = m.M
	goto Z
dG:
	dd = m.T0[g7].(func(*base.Module, int32, int32, int32) int32)(m, aB, a1, g5)
	a = m.M
	if dd == 0 {
		goto Z
	}
	mT = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	af = dd
	de = mT
	goto bf
dH:
	b8 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b8
	df = *(*int32)(unsafe.Add(a, uint32(af)+8))
	g9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < g9 {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = g9 + 1
dW:
	ha = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < ha {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = ha + 1
dX:
	hb = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hb {
		goto bo
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hc
	if hc != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bo:
	bs = df
	hd = b8
	he = 1
	hf = b + 32
	goto dI
dL:
	hq = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < hq {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = hq + 1
dY:
	dj = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	hr = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < hr {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = hr + 1
dZ:
	mY = m.Env.PyException_GetTraceback(m, aC)
	a = m.M
	aD = aC
	aE = dj
	aF = mY
	goto dM
dN:
	hu = m.Env.PyErr_Occurred(m)
	a = m.M
	if hu == 0 {
		goto bp
	}
	m1 = m.G17
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	m3 = m.Env.PyErr_GivenExceptionMatches(m, hu, m2)
	a = m.M
	if m3 != 0 {
		goto d0
	}
	hv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hv
	hy = hv
	hz = 626
	goto bn
bp:
	dl = Fn2174(m, dk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dl
	if dl != 0 {
		aG = dl
		goto dP
	}
	hy = 0
	hz = 626
	goto bn
d0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bp
dQ:
	m9 = m.Env.PyObject_GetAttr(m, aG, hA)
	a = m.M
	aH = m9
	goto dR
dS:
	hC = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < hC {
		goto bq
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = hD
	if hD != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bq:
	na = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[8])))
	nb = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hF = *(*int32)(unsafe.Add(a, uint32(nb)+72))
	if hF == 0 {
		goto d1
	}
	nc = m.T0[hF].(func(*base.Module, int32, int32) int32)(m, u, hE)
	a = m.M
	cc = nc
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cc
	if cc != 0 {
		goto d3
	}
	S = aH
	T = dm
	U = 627
	goto b
d1:
	nd = m.Env.PyObject_GetAttr(m, u, hE)
	a = m.M
	cc = nd
	goto d2
d3:
	R = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if R == 0 {
		S = aH
		T = dm
		U = a2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = cc
	ne = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[15])))
	nf = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	hH = *(*int32)(unsafe.Add(a, uint32(nf)+72))
	if hH == 0 {
		goto d4
	}
	ng = m.T0[hH].(func(*base.Module, int32, int32) int32)(m, l2, hG)
	a = m.M
	B = ng
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	if B != 0 {
		goto d6
	}
	S = aH
	T = R
	U = 628
	goto b
d4:
	nh = m.Env.PyObject_GetAttr(m, l2, hG)
	a = m.M
	B = nh
	goto d5
d6:
	ni = *(*int32)(unsafe.Add(a, uint32(B)+4))
	nj = m.G32
	if ni != nj {
		goto d7
	}
	dn = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dn {
		hJ = dn
		goto d8
	}
	hI = dn + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = hI
	hJ = hI
d8:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	dp = hJ
	bu = B
d9:
	if 1073741823 < dp {
		goto br
	}
	hK = dp + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hK
	if hK != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
br:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	aI = m.Env.PyNumber_Add(m, R, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aI
	if aI != 0 {
		goto ea
	}
	nl = *(*int32)(unsafe.Add(a, uint32(b)+68))
	S = nl
	T = R
	U = a2
	goto b
d7:
	do = m.Env.PySequence_Tuple(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = do
	if do == 0 {
		S = aH
		T = R
		U = a2
		goto b
	}
	nk = *(*int32)(unsafe.Add(a, uint32(B)))
	dp = nk
	bu = do
	goto d9
ea:
	hL = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hL {
		goto bs
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hM
	if hM != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bs:
	hN = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < hN {
		goto bt
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = hO
	if hO != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
bt:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+68))
	nm = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	hP = *(*int32)(unsafe.Add(a, uint32(nm)+64))
	if hP == 0 {
		goto eb
	}
	nn = m.G1
	no = m.Env.Py_EnterRecursiveCall(m, nn+8445)
	a = m.M
	if no != 0 {
		goto ab
	}
	hQ = 0
	dq = m.T0[hP].(func(*base.Module, int32, int32, int32) int32)(m, ag, aI, hQ)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dq == hQ {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dq
	bv = dq
ed:
	hS = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hS {
		goto bu
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hT
	if hT != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	hU = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hU {
		goto bv
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = hV
	if hV != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	hW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hW {
		goto bw
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hX
	if hX != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bw:
	hY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hY
	if aE == hY {
		goto ac
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < hZ {
		goto ac
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = h0
	if h0 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
ac:
	if aD == 0 {
		goto ad
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < h1 {
		goto ad
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = h2
	if h2 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ad:
	if aF == 0 {
		goto ae
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < h3 {
		goto ae
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = h4
	if h4 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
ae:
	nt = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[12])))
	nu = *(*int32)(unsafe.Add(a, uint32(v)+4))
	h6 = *(*int32)(unsafe.Add(a, uint32(nu)+64))
	if h6 != 0 {
		goto ee
	}
	nv = m.Env.PyObject_Call(m, v, h5, int32(0))
	a = m.M
	a3 = nv
bx:
	h8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < h8 {
		goto by
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = h9
	if h9 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
by:
	if a3 != 0 {
		goto ef
	}
	ia = 0
	aj = u
	ak = ia
	al = c
	am = bv
	an = ia
	ao = 625
	goto c
eb:
	dr = 0
	ds = m.Env.PyObject_Call(m, ag, aI, dr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ds
	if ds == dr {
		S = ag
		T = dr
		U = a2
		goto b
	}
	bv = ds
	goto ed
ab:
	hR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hR
	S = ag
	T = hR
	U = a2
	goto b
ec:
	np = m.Env.PyErr_Occurred(m)
	a = m.M
	if np != 0 {
		goto ab
	}
	nq = m.G1
	nr = m.G18
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	m.Env.PyErr_SetString(m, ns, nq+40250)
	a = m.M
	goto ab
ee:
	nw = m.G1
	nx = m.Env.Py_EnterRecursiveCall(m, nw+8445)
	a = m.M
	if nx != 0 {
		goto bz
	}
	h7 = m.T0[h6].(func(*base.Module, int32, int32, int32) int32)(m, v, h5, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if h7 != 0 {
		a3 = h7
		goto bx
	}
	ny = m.Env.PyErr_Occurred(m)
	a = m.M
	if ny != 0 {
		goto bz
	}
	nz = m.G1
	nA = m.G18
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	m.Env.PyErr_SetString(m, nB, nz+40250)
	a = m.M
bz:
	a3 = 0
	goto bx
ef:
	ib = *(*int32)(unsafe.Add(a, uint32(a3)))
	if !(ib <= 1073741823) {
		ah = u
		W = bv
		goto g
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = ic
	if ic != 0 {
		ah = u
		W = bv
		goto g
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	ah = u
	W = bv
	goto g
dV:
	Fn2148(m, dt)
	a = m.M
	Fn2148(m, du)
	a = m.M
	Fn2148(m, dv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	Fn2323(m, cb, aE, aD, aF)
	a = m.M
	ah = u
	W = w
	goto g
dT:
	nI = m.Env.PyObject_IsTrue(m, V)
	a = m.M
	dw = nI
	goto dU
dl:
	ip = m.Env.PyErr_Occurred(m)
	a = m.M
	if ip == 0 {
		goto bA
	}
	nM = m.G17
	nN = *(*int32)(unsafe.Add(a, uint32(nM)))
	nO = m.Env.PyErr_GivenExceptionMatches(m, ip, nN)
	a = m.M
	if nO != 0 {
		goto eg
	}
	iq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = iq
	dE = iq
	goto R
bA:
	dz = Fn2174(m, dy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dz
	if dz == 0 {
		dE = s
		goto R
	}
	ai = dz
	goto dn
eg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bA
do:
	cd = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	ir = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ir {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = ir + 1
eh:
	is = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < is {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = is + 1
ei:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ce
	it = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < it {
		goto bB
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = iu
	if iu != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bB:
	a4 = cd
	by = ce
	iv = 2
	iw = b + 32
	goto dp
ds:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if c == 0 {
		goto af
	}
	iF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iF {
		goto af
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = iG
	if iG != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dA
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dA
	iH = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[20])))
	dB = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[24])))
	nU = *(*int32)(unsafe.Add(a, uint32(dB)+12))
	bz = m.Env.X_PyDict_GetItem_KnownHash(m, nT, dB, nU)
	a = m.M
	if bz == dA {
		goto ej
	}
	iI = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < iI {
		X = bz
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = iI + 1
	X = bz
bC:
	nY = *(*int32)(unsafe.Add(a, uint32(X)+4))
	nZ = m.G22
	if nY == nZ {
		goto ek
	}
	iP = -2147483645
	bA = X
	iQ = 0
	iR = en
el:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = iQ
	n0 = Fn2168(m, bA, iR, iP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n0
	ch = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ch == 0 {
		goto ag
	}
	iS = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < iS {
		goto ag
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = iT
	if iT != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	iU = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < iU {
		goto bD
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = iV
	if iV != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
bD:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ci == 0 {
		goto S
	}
	iW = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < iW {
		goto bE
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = iX
	if iX != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
bE:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dD
	n1 = m.Env.PyDict_SetItem(m, C, aT, cf)
	a = m.M
	if n1 < dD {
		goto co
	}
	iY = ah
	iZ = cf
	i0 = W
	goto aB
ej:
	iJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if iJ == 0 {
		goto em
	}
	nV = m.G17
	nW = *(*int32)(unsafe.Add(a, uint32(nV)))
	nX = m.Env.PyErr_GivenExceptionMatches(m, iJ, nW)
	a = m.M
	if nX == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
em:
	iK = Fn2174(m, dB)
	a = m.M
	if iK == 0 {
		goto S
	}
	X = iK
	goto bC
ek:
	cg = *(*int32)(unsafe.Add(a, uint32(X)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cg
	dC = *(*int32)(unsafe.Add(a, uint32(X)+8))
	iL = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < iL {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = iL + 1
en:
	iM = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < iM {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = iM + 1
eo:
	iN = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < iN {
		goto bF
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = iO
	if iO != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bF:
	iP = 4
	bA = dC
	iQ = cg
	iR = b + 32
	goto el
b4:
	n5 = m.G1
	n6 = m.Env.Py_EnterRecursiveCall(m, n5+8445)
	a = m.M
	if n6 != 0 {
		goto bG
	}
	jq = m.T0[jp].(func(*base.Module, int32, int32, int32) int32)(m, q, a9, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if jq != 0 {
		F = jq
		goto an
	}
	n7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if n7 != 0 {
		goto bG
	}
	n8 = m.G1
	n9 = m.G18
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	m.Env.PyErr_SetString(m, oa, n8+40250)
	a = m.M
bG:
	F = 0
	goto an
b5:
	of = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	dF = of
	goto b6
}
func Fn2799(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gu, nC, b, gv, de, gw, ep, gx, eq, gy, er, gz, nD, nE, es, gA int32
	var et, gB, eu, gC, df, nF, nG, nH, nI, nJ, gD, gE, ev, ew, nK, ex int32
	var ey, aJ, aK, nL, nM, nN, nO, gF, gG, gH, z, k, nP, ez, nQ, bc int32
	var gI, gJ, nR, nS, nT, gK, A, nU, nV, eA, eB, gL, gM, gN, gO, bd int32
	var gP, aL, gQ, gR, d, gS, gT, gU, gV, nW, nX, nY, nZ, gW, n0, c int32
	var n1, n2, n3, n4, n5, gX, n6, n7, gY, af, n8, gZ, n9, g0, oa, ob int32
	var B, g1, g2, be, oc, g3, od, g4, oe, of, aM, dg, g5, g6, g7, g8 int32
	var g9, ha, og, hb, oh, hc, oi, oj, f, hd, he, ok, eC, ol, bf, hf int32
	var hg, om, on, oo, hh, C, op, hi, oq, hj, or, os, v, eD, N, hk int32
	var hl, hm, ot, eE, ou, bg, hn, ho, ov, ow, ox, hp, D, oy, oz, eF int32
	var eG, hq, hr, hs, ht, aN, bh, hu, hv, bi, hw, hx, hy, hz, oA, oB int32
	var eH, eI, hA, hB, hC, hD, hE, aO, hF, bj, aP, hG, hH, hI, hJ, hK int32
	var hL, oC, ag, hM, oD, oE, E, hN, hO, hP, hQ, hR, hS, hT, hU, eJ int32
	var hV, hW, hX, bk, oF, hY, hZ, ah, oG, h0, h1, oH, oI, h2, l, oJ int32
	var h3, h4, ai, eK, h5, h6, eL, oK, O, eM, oL, eN, eO, h7, h8, h9 int32
	var ia, bl, aQ, ib, ic, id, aj, ie, ig, ih, ii, ij, ik, oM, il, oN int32
	var oO, dh, im, in, oP, oQ, di, io, ip, oR, iq, ir, is, eP, it, iu int32
	var iv, oS, oT, eQ, eR, iw, ix, iy, eS, iz, iA, iB, iC, oU, g, iD int32
	var oV, oW, iE, iF, oX, F, oY, iG, oZ, iH, o0, o1, ak, o2, dj, o3 int32
	var o4, eT, eU, iI, iJ, iK, iL, dk, iM, aR, iN, o5, al, iO, bm, iP int32
	var iQ, iR, iS, iT, iU, eV, iV, iW, iX, o6, dl, o7, o8, bn, bo, iY int32
	var iZ, eW, eX, i0, i1, dm, am, bp, dn, n, i2, i3, i4, i5, i6, o9 int32
	var i7, pa, pb, i8, pc, pd, pe, an, pf, i9, pg, ph, ja, pi, do, jb int32
	var jc, pj, jd, pk, je, pl, pm, q, jf, pn, jg, po, pp, jh, ji, jj int32
	var eY, jk, jl, jm, pq, jn, jo, o, pr, ps, jp, pt, P, pu, pv, eZ int32
	var e0, jq, jr, js, jt, bq, ju, e1, jv, r, jw, jx, e2, pw, px, py int32
	var pz, pA, jy, jz, pB, jA, pC, jB, pD, jC, pE, pF, s, jD, pG, jE int32
	var pH, pI, e3, jF, jG, e4, jH, jI, jJ, jK, jL, jM, pJ, pK, jN, jO int32
	var jP, jQ, dp, dq, aS, dr, jR, Q, jS, br, e5, e6, e7, e8, e9, fa int32
	var fb, fc, ds, pL, pM, pN, pO, fd, bs, fe, bt, pP, jT, ff, bu, jU int32
	var dt, bv, R, fg, fh, e, jV, pQ, fi, pR, aT, pS, jW, pT, pU, pV int32
	var i, ao, bw, jX, jY, pW, S, pX, jZ, pY, fj, pZ, bx, j0, j1, p0 int32
	var p1, p2, p3, p4, j2, G, p5, j3, p6, j4, p7, p8, t, p9, j5, j6 int32
	var qa, j7, qb, j8, qc, qd, j, qe, j9, ka, fk, qf, kb, kc, qg, qh int32
	var qi, qj, qk, ql, qm, qn, qo, qp, qq, du, qr, fl, qs, fm, dv, kd int32
	var w, ke, qt, qu, kf, qv, qw, by, kg, kh, fn, ki, kj, qx, qy, fo int32
	var fp, kk, kl, km, kn, aU, ko, kp, bz, qz, qA, dw, kq, kr, ks, kt int32
	var ku, kv, qB, kw, kx, ky, qC, fq, qD, bA, kz, kA, qE, qF, qG, qH int32
	var qI, kB, H, qJ, kC, qK, kD, qL, qM, x, qN, kE, kF, kG, qO, fr int32
	var qP, bB, kH, kI, qQ, qR, qS, qT, qU, kJ, aV, qV, qW, fs, ft, kK int32
	var kL, kM, kN, kO, aW, kP, bC, qX, qY, dx, kQ, kR, kS, kT, kU, kV int32
	var qZ, kW, kX, kY, kZ, q0, fu, q1, bD, k0, k1, q2, q3, q4, q5, q6 int32
	var k2, I, q7, k3, q8, k4, q9, ra, y, rb, k5, k6, ap, u, k7, rc int32
	var rd, bE, bF, k8, k9, fv, fw, la, lb, T, aq, dy, dz, lc, p, ld int32
	var le, lf, lg, lh, li, re, rf, lj, lk, ll, dA, lm, ln, rg, lo, rh int32
	var fx, dB, dC, dD, lp, dE, h, bG, lq, ar, as, ri, rj, lr, rk, fy int32
	var ls, fz, lt, lu, fA, fB, lv, lw, rl, rm, rn, lx, ly, lz, ro, rp int32
	var fC, fD, lA, lB, lC, lD, fE, lE, lF, bH, lG, lH, lI, lJ, lK, fF int32
	var lL, fG, lM, aX, lN, lO, lP, rq, fH, rr, bI, lQ, lR, rs, rt, ru int32
	var lS, J, rv, lT, rw, lU, rx, ry, K, lV, lW, rz, rA, fI, fJ, lX int32
	var lY, lZ, l4, aY, bJ, l5, l6, at, l7, l8, l9, ma, fK, rB, fL, rC int32
	var fM, mb, mc, dF, md, me, au, av, aw, ax, rD, fN, fO, mf, fP, mg int32
	var fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, mh, f0, f1, f2, mi, mj int32
	var mk, ml, mm, mn, mo, mp, dG, mq, bK, bL, bM, f3, dH, dI, mr, ms int32
	var mt, mu, dJ, mv, mw, mx, my, mz, mA, mB, mC, mD, mE, mF, mG, mH int32
	var mI, mJ, mK, mL, mM, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge int32
	var gf, gg, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, mN int32
	var mO, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, dK, dL, dM int32
	var dN, dO, dP, dQ, dR, dS, dT, dU, dV, mP, mQ, bZ, b0, b1, b2, b3 int32
	var b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj int32
	var ck, cl, cm, mR, mS, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx int32
	var cy, gh, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, mT int32
	var mU, cM, cN, cO, cP, cQ, ay, cR, az, cS, cT, cU, cV, mV, mW, mX int32
	var mY, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, mZ, m0, d6, d7, d8 int32
	var d9, ea, eb, ec, ed, ee, m1, m2, ef, eg, eh, m3, m4, m5, m6, gi int32
	var cW, cX, cY, cZ, c0, c1, c2, m7, U, V, W, X, Y, Z, aa, ab int32
	var ac, ad, m8, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, aA, aB, aC int32
	var aD, L, aE, aF, aG, aH, aI, m9, na, c3, c4, c5, ae, c6, c7, c8 int32
	var c9, da, nb, nc, nd, ne, nf, ng, nh, ni, nj, nk, nl, nm, nn, no int32
	var ei, np, nq, ej, nr, ns, ek, nt, nu, db, el, rE, rF, rG, em, nv int32
	var nw, en, nx, ny, eo, nz, nA, nB, dc, dd int32
	var rH, rI int64
	_, _ = nH, rG
	gu = 0
	nC = m.G0
	b = nC - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gu
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	gv = m.G1
	rH = *(*int64)(unsafe.Add(a, uint32(gv)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = rH
	rI = *(*int64)(unsafe.Add(a, uint32(gv)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = rI
	if l3 == gu {
		goto ak
	}
	de = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if de < 0 {
		goto h
	}
	if de == 0 {
		goto ak
	}
	gw = l1 + l2<<2
	switch l2 {
	case 0:
		goto bR
	case 1:
		goto al
	case 2:
		goto am
	case 3:
		goto bS
	default:
	}
bT:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	df = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = df + 55080
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = df + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = df + 21106
	nF = m.G13
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	nH = m.Env.PyErr_Format(m, nG, df+104387, b)
	a = m.M
i:
	en = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if en == 0 {
		goto w
	}
	nx = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < nx {
		goto w
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = ny
	if ny != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
w:
	eo = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if eo == 0 {
		goto x
	}
	nz = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < nz {
		goto x
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = nA
	if nA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
x:
	nB = m.G1
	Fn2460(m, nB+55029, 1031, nB+2690)
	a = m.M
	dc = b
	dd = 0
j:
	m.G0 = dc + 96
	return dd
h:
	em = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if em == 0 {
		goto i
	}
	nv = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < nv {
		goto i
	}
	nw = nv + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = nw
	if nw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
	goto i
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = db
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	el = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = el + 55080
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = el + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = el + 21106
	rE = m.G13
	rF = *(*int32)(unsafe.Add(a, uint32(rE)))
	rG = m.Env.PyErr_Format(m, rF, el+104387, b+32)
	a = m.M
	goto h
bU:
	db = aK + 2
	goto d
bV:
	db = aK + 3
	goto d
bW:
	db = l2 + ew
	goto d
k:
	gG = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(b)+64))
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	k = *(*int32)(unsafe.Add(a, uint32(b)+56))
	nP = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[27])))
	ez = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[28])))
	nQ = *(*int32)(unsafe.Add(a, uint32(ez)+12))
	bc = m.Env.X_PyDict_GetItem_KnownHash(m, nP, ez, nQ)
	a = m.M
	if bc == 0 {
		goto bX
	}
	gI = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gI {
		A = bc
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = gI + 1
	A = bc
an:
	nU = *(*int32)(unsafe.Add(a, uint32(A)+4))
	nV = m.G22
	if nU == nV {
		goto bY
	}
	bd = A
	gP = b + 84
	aL = 0
	gQ = -2147483648
bZ:
	gR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gR
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aL
	d = Fn2447(m, bd, gP, gQ)
	a = m.M
	if aL == gR {
		goto y
	}
	gS = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gS {
		goto y
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = gT
	if gT != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
y:
	gU = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gU {
		goto ao
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gV
	if gV != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
ao:
	if d == 0 {
		goto z
	}
	nW = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[29])))
	nY = m.Env.PyObject_GetOptionalAttr(m, z, nX, b+80)
	a = m.M
	if nY != 0 {
		goto b0
	}
	nZ = m.G5
	gW = *(*int32)(unsafe.Add(a, uint32(nZ)))
	if 1073741823 < gW {
		goto ap
	}
	n0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(n0))) = gW + 1
ap:
	pL = m.G1
	pM = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[30])))
	pN = m.Env.PyObject_GetOptionalAttr(m, z, pM, b+80)
	a = m.M
	if pN != 0 {
		goto b1
	}
	pO = m.G5
	fd = *(*int32)(unsafe.Add(a, uint32(pO)))
	if fd < 1073741824 {
		goto b2
	}
	bs = 0
	fe = m.G5
	aA = bs
	aB = bs
	aC = b
	aD = fe
	L = d
	aE = fe
	aF = bs
	aG = bs
	aH = bs
	aI = fe
b:
	m9 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < m9 {
		goto aq
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = na
	if na != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aq:
	c3 = aA
	c4 = aI
	c5 = aB
	ae = aC
	c6 = aD
	c7 = aE
	c8 = aF
	c9 = aG
	da = aH
b3:
	if c6 == 0 {
		goto A
	}
	nb = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < nb {
		goto A
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = nc
	if nc != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
A:
	if c8 == 0 {
		goto B
	}
	nd = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < nd {
		goto B
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = ne
	if ne != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
B:
	if c9 == 0 {
		goto C
	}
	nf = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < nf {
		goto C
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = ng
	if ng != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
C:
	if c3 == 0 {
		goto D
	}
	nh = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < nh {
		goto D
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = ni
	if ni != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
D:
	if c5 == 0 {
		goto E
	}
	nj = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < nj {
		goto E
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = nk
	if nk != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
E:
	if da == 0 {
		goto F
	}
	nl = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < nl {
		goto F
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = nm
	if nm != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
F:
	if c4 == 0 {
		goto G
	}
	nn = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < nn {
		goto G
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = no
	if no != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
G:
	ei = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	if ei == 0 {
		goto H
	}
	np = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < np {
		goto H
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = nq
	if nq != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
H:
	ej = *(*int32)(unsafe.Add(a, uint32(ae)+60))
	if ej == 0 {
		goto I
	}
	nr = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < nr {
		goto I
	}
	ns = nr + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = ns
	if ns != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
I:
	ek = *(*int32)(unsafe.Add(a, uint32(ae)+64))
	if ek == 0 {
		dc = ae
		dd = c7
		goto j
	}
	nt = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < nt {
		dc = ae
		dd = c7
		goto j
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = nu
	if nu != 0 {
		dc = ae
		dd = c7
		goto j
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
	dc = ae
	dd = c7
	goto j
ar:
	gD = 3
	gE = l2 & gD
	if gE == gD {
		ey = l2
		goto b4
	}
	ev = b + 56 + l2<<2
	ew = 0
b5:
	nK = *(*int32)(unsafe.Add(a, uint32(ev)))
	if nK == 0 {
		goto bW
	}
	ex = ew + 1
	if gE^ex != 3 {
		ev = ev + 4
		ew = ex
		goto b5
	}
	ey = l2 + ex
b4:
	if uint32(l2) < 3 {
		goto k
	}
	aJ = b + 56 + ey<<2
	aK = ey
b6:
	nL = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if nL == 0 {
		db = aK
		goto d
	}
	nM = *(*int32)(unsafe.Add(a, uint32(aJ+4)))
	if nM != 0 {
		goto b7
	}
	db = aK + 1
	goto d
bR:
	nI = m.G1
	nJ = Fn2662(m, l3, gw, b+80, b+56, l2, de, nI+55080)
	a = m.M
	if nJ < 0 {
		goto h
	}
	goto ar
ak:
	if l2 != 3 {
		goto bT
	}
	es = *(*int32)(unsafe.Add(a, uint32(l1)))
	gA = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < gA {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = gA + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = es
	et = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gB = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < gB {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(et))) = gB + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gC = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < gC {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(eu))) = gC + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eu
	goto k
al:
	er = *(*int32)(unsafe.Add(a, uint32(l1)))
	gz = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < gz {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(er))) = gz + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = er
	nD = m.G1
	nE = Fn2662(m, l3, gw, b+80, b+56, l2, de, nD+55080)
	a = m.M
	if nE < 0 {
		goto h
	}
	if 2 < uint32(l2) {
		goto k
	}
	goto ar
am:
	eq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gy = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < gy {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(eq))) = gy + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eq
	goto al
bS:
	ep = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gx = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < gx {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(ep))) = gx + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ep
	goto am
b7:
	nN = *(*int32)(unsafe.Add(a, uint32(aJ+8)))
	if nN == 0 {
		goto bU
	}
	nO = *(*int32)(unsafe.Add(a, uint32(aJ+12)))
	if nO == 0 {
		goto bV
	}
	gF = aK + 4
	if gF != 3 {
		aJ = aJ + 16
		aK = gF
		goto b6
	}
	goto k
as:
	if gp == 0 {
		c3 = gj
		c4 = gk
		c5 = gl
		ae = gm
		c6 = gn
		c7 = gq
		c8 = gr
		c9 = gs
		da = gt
		goto b3
	}
	aA = gj
	aB = gl
	aC = gm
	aD = gn
	L = gp
	aE = gq
	aF = gr
	aG = gs
	aH = gt
	aI = gk
	goto b
a:
	m8 = m.G1
	Fn2460(m, m8+55029, ab, m8+2690)
	a = m.M
	gj = U
	gk = V
	gl = W
	gm = X
	gn = Y
	gp = Z
	gq = 0
	gr = aa
	gs = ac
	gt = ad
	goto as
e:
	m7 = 0
	U = cW
	V = m7
	W = cX
	X = b
	Y = cY
	Z = cZ
	aa = c0
	ab = c1
	ac = c2
	ad = m7
	goto a
at:
	gi = 0
	cW = gi
	cX = gi
	cY = m3
	cZ = m4
	c0 = m5
	c1 = m6
	c2 = gi
	goto e
l:
	m3 = ef
	m4 = eg
	m5 = 0
	m6 = eh
	goto at
au:
	ef = 0
	eg = m1
	eh = m2
	goto l
z:
	m1 = 0
	m2 = 1032
	goto au
bX:
	gJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if gJ == 0 {
		goto ce
	}
	nR = m.G17
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	nT = m.Env.PyErr_GivenExceptionMatches(m, gJ, nS)
	a = m.M
	if nT == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ce:
	gK = Fn2463(m, ez)
	a = m.M
	if gK == 0 {
		goto z
	}
	A = gK
	goto an
bY:
	eA = *(*int32)(unsafe.Add(a, uint32(A)+8))
	eB = *(*int32)(unsafe.Add(a, uint32(A)+12))
	gL = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < gL {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(eB))) = gL + 1
cf:
	gM = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < gM {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(eA))) = gM + 1
cg:
	gN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gN {
		goto av
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gO
	if gO != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
av:
	bd = eA
	gP = b + 80
	aL = eB
	gQ = 1
	goto bZ
m:
	U = d6
	V = d7
	W = 0
	X = d8
	Y = d9
	Z = ea
	aa = eb
	ab = ec
	ac = ed
	ad = ee
	goto a
aw:
	mZ = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < mZ {
		d6 = dW
		d7 = dX
		d8 = dY
		d9 = dZ
		ea = d0
		eb = d1
		ec = d2
		ed = d3
		ee = d4
		goto m
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = m0
	if m0 != 0 {
		d6 = dW
		d7 = dX
		d8 = dY
		d9 = dZ
		ea = d0
		eb = d1
		ec = d2
		ed = d3
		ee = d4
		goto m
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
	d6 = dW
	d7 = dX
	d8 = dY
	d9 = dZ
	ea = d0
	eb = d1
	ec = d2
	ed = d3
	ee = d4
	goto m
n:
	if az == 0 {
		goto J
	}
	mV = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < mV {
		goto J
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = mW
	if mW != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
J:
	if ay == 0 {
		goto K
	}
	mX = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < mX {
		goto K
	}
	mY = mX + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = mY
	if mY != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
K:
	if cV == 0 {
		d6 = cM
		d7 = cN
		d8 = cO
		d9 = cP
		ea = cQ
		eb = cR
		ec = cS
		ed = cT
		ee = cU
		goto m
	}
	dW = cM
	dX = cN
	dY = cO
	dZ = cP
	d0 = cQ
	d1 = cR
	d2 = cS
	d3 = cT
	d4 = cU
	d5 = cV
	goto aw
L:
	mT = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < mT {
		cM = cz
		cN = cA
		cO = cB
		cP = cC
		cQ = cD
		ay = cE
		cR = cF
		az = cG
		cS = cH
		cT = cI
		cU = cJ
		cV = cK
		goto n
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = mU
	if mU != 0 {
		cM = cz
		cN = cA
		cO = cB
		cP = cC
		cQ = cD
		ay = cE
		cR = cF
		az = cG
		cS = cH
		cT = cI
		cU = cJ
		cV = cK
		goto n
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
	cM = cz
	cN = cA
	cO = cB
	cP = cC
	cQ = cD
	ay = cE
	cR = cF
	az = cG
	cS = cH
	cT = cI
	cU = cJ
	cV = cK
	goto n
o:
	gh = 0
	if cy == gh {
		cM = gh
		cN = cn
		cO = co
		cP = cp
		cQ = cq
		ay = cr
		cR = cs
		az = ct
		cS = cu
		cT = cv
		cU = cw
		cV = cx
		goto n
	}
	cz = gh
	cA = cn
	cB = co
	cC = cp
	cD = cq
	cE = cr
	cF = cs
	cG = ct
	cH = cu
	cI = cv
	cJ = cw
	cK = cx
	cL = cy
	goto L
M:
	mR = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < mR {
		cn = ca
		co = cc
		cp = cd
		cq = ce
		cr = cf
		cs = cg
		ct = ch
		cu = ci
		cv = cj
		cw = ck
		cx = cl
		cy = cm
		goto o
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = mS
	if mS != 0 {
		cn = ca
		co = cc
		cp = cd
		cq = ce
		cr = cf
		cs = cg
		ct = ch
		cu = ci
		cv = cj
		cw = ck
		cx = cl
		cy = cm
		goto o
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
	cn = ca
	co = cc
	cp = cd
	cq = ce
	cr = cf
	cs = cg
	ct = ch
	cu = ci
	cv = cj
	cw = ck
	cx = cl
	cy = cm
	goto o
p:
	if b0 == 0 {
		cn = bZ
		co = b
		cp = b1
		cq = d
		cr = b2
		cs = b3
		ct = b4
		cu = b5
		cv = b6
		cw = b7
		cx = b8
		cy = b9
		goto o
	}
	ca = bZ
	cb = b0
	cc = b
	cd = b1
	ce = d
	cf = b2
	cg = b3
	ch = b4
	ci = b5
	cj = b6
	ck = b7
	cl = b8
	cm = b9
	goto M
ax:
	mP = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < mP {
		bZ = dK
		b0 = dL
		b1 = dM
		b2 = dN
		b3 = dO
		b4 = dP
		b5 = dQ
		b6 = dR
		b7 = dS
		b8 = dU
		b9 = dV
		goto p
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = mQ
	if mQ != 0 {
		bZ = dK
		b0 = dL
		b1 = dM
		b2 = dN
		b3 = dO
		b4 = dP
		b5 = dQ
		b6 = dR
		b7 = dS
		b8 = dU
		b9 = dV
		goto p
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
	bZ = dK
	b0 = dL
	b1 = dM
	b2 = dN
	b3 = dO
	b4 = dP
	b5 = dQ
	b6 = dR
	b7 = dS
	b8 = dU
	b9 = dV
	goto p
q:
	if bW == 0 {
		bZ = bN
		b0 = bO
		b1 = bP
		b2 = bQ
		b3 = bR
		b4 = bS
		b5 = bT
		b6 = bU
		b7 = bV
		b8 = bX
		b9 = bY
		goto p
	}
	dK = bN
	dL = bO
	dM = bP
	dN = bQ
	dO = bR
	dP = bS
	dQ = bT
	dR = bU
	dS = bV
	dT = bW
	dU = bX
	dV = bY
	goto ax
r:
	mN = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < mN {
		bN = a0
		bO = a1
		bP = a2
		bQ = a3
		bR = a4
		bS = a5
		bT = a6
		bU = a7
		bV = a8
		bW = a9
		bX = ba
		bY = bb
		goto q
	}
	mO = mN + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = mO
	if mO != 0 {
		bN = a0
		bO = a1
		bP = a2
		bQ = a3
		bR = a4
		bS = a5
		bT = a6
		bU = a7
		bV = a8
		bW = a9
		bX = ba
		bY = bb
		goto q
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	bN = a0
	bO = a1
	bP = a2
	bQ = a3
	bR = a4
	bS = a5
	bT = a6
	bU = a7
	bV = a8
	bW = a9
	bX = ba
	bY = bb
	goto q
ay:
	gg = 0
	if f4 == gg {
		bN = f5
		bO = f6
		bP = f7
		bQ = f8
		bR = f9
		bS = ga
		bT = gb
		bU = gc
		bV = gd
		bW = ge
		bX = gg
		bY = gf
		goto q
	}
	aZ = f4
	a0 = f5
	a1 = f6
	a2 = f7
	a3 = f8
	a4 = f9
	a5 = ga
	a6 = gb
	a7 = gc
	a8 = gd
	a9 = ge
	ba = gg
	bb = gf
	goto r
az:
	mM = 0
	f4 = mC
	f5 = mD
	f6 = mE
	f7 = mF
	f8 = mG
	f9 = mM
	ga = mH
	gb = mI
	gc = mM
	gd = mJ
	ge = mK
	gf = mL
	goto ay
aA:
	mB = 0
	U = mv
	V = mw
	W = mB
	X = b
	Y = mx
	Z = d
	aa = my
	ab = mz
	ac = mA
	ad = mB
	goto a
s:
	mr = m.G5
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	if 1073741823 < ms {
		mu = mr
		goto ch
	}
	mt = m.G5
	*(*int32)(unsafe.Add(a, uint32(mt))) = ms + 1
	mu = mt
ch:
	dJ = 0
	aA = dJ
	aB = dJ
	aC = b
	aD = dH
	L = d
	aE = mu
	aF = 0
	aG = dJ
	aH = dJ
	aI = dI
	goto b
f:
	f3 = 0
	U = f3
	V = e
	W = f3
	X = b
	Y = bK
	Z = d
	aa = bL
	ab = bM
	ac = f3
	ad = i
	goto a
aB:
	bK = mq
	bL = S
	bM = 1076
	goto f
aC:
	dG = 0
	ca = mj
	cb = mk
	cc = b
	cd = ml
	ce = d
	cf = dG
	cg = mm
	ch = dG
	ci = mn
	cj = mo
	ck = mp
	cl = dG
	cm = dG
	goto M
N:
	mi = 0
	mj = e
	mk = f0
	ml = f1
	mm = mi
	mn = f2
	mo = mi
	mp = i
	goto aC
O:
	mh = 0
	dK = fQ
	dL = fR
	dM = fS
	dN = fT
	dO = mh
	dP = fU
	dQ = fV
	dR = mh
	dS = fW
	dT = fX
	dU = fY
	dV = fZ
	goto ax
b0:
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if c == 0 {
		m1 = d
		m2 = 1034
		goto au
	}
	n1 = m.G5
	if c == n1 {
		goto ap
	}
	n2 = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[31])))
	n4 = m.Env.PyObject_GetOptionalAttr(m, c, n3, b+80)
	a = m.M
	if n4 != 0 {
		goto ci
	}
	n5 = m.G5
	gX = *(*int32)(unsafe.Add(a, uint32(n5)))
	if 1073741823 < gX {
		goto cj
	}
	n6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(n6))) = gX + 1
cj:
	n7 = m.G5
	af = n7
ck:
	n8 = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[29])))
	n9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(n9)+72))
	if g0 == 0 {
		goto cl
	}
	oa = m.T0[g0].(func(*base.Module, int32, int32) int32)(m, d, gZ)
	a = m.M
	B = oa
cm:
	g1 = 1043
	g2 = 0
	if B != 0 {
		goto cn
	}
	be = 0
	e5 = af
	e6 = be
	e7 = be
	e8 = g2
	e9 = g1
	fa = be
	fb = be
	fc = be
aD:
	ds = 0
	aZ = e5
	a0 = e6
	a1 = e7
	a2 = c
	a3 = ds
	a4 = e8
	a5 = ds
	a6 = e9
	a7 = fa
	a8 = fb
	a9 = fc
	ba = ds
	bb = ds
	goto r
ci:
	gY = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if gY != 0 {
		af = gY
		goto ck
	}
	ef = c
	eg = d
	eh = 1043
	goto l
cl:
	ob = m.Env.PyObject_GetAttr(m, d, gZ)
	a = m.M
	B = ob
	goto cm
cn:
	oc = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[31])))
	od = *(*int32)(unsafe.Add(a, uint32(B)+4))
	g4 = *(*int32)(unsafe.Add(a, uint32(od)+72))
	if g4 == 0 {
		goto co
	}
	oe = m.T0[g4].(func(*base.Module, int32, int32) int32)(m, B, g3)
	a = m.M
	aM = oe
cp:
	if aM != 0 {
		goto cq
	}
	dg = 0
	e5 = af
	e6 = dg
	e7 = B
	e8 = g2
	e9 = g1
	fa = dg
	fb = dg
	fc = dg
	goto aD
co:
	of = m.Env.PyObject_GetAttr(m, B, g3)
	a = m.M
	aM = of
	goto cp
cq:
	g5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < g5 {
		goto aE
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = g6
	if g6 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aE:
	g7 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < g7 {
		goto aF
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = g8
	if g8 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aF:
	g9 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < g9 {
		goto aG
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ha
	if ha != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aG:
	if af == aM {
		dH = c
		dI = 0
		goto s
	}
	og = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[32])))
	oh = *(*int32)(unsafe.Add(a, uint32(k)+4))
	hc = *(*int32)(unsafe.Add(a, uint32(oh)+72))
	if hc == 0 {
		goto cr
	}
	oi = m.T0[hc].(func(*base.Module, int32, int32) int32)(m, k, hb)
	a = m.M
	f = oi
cs:
	if f != 0 {
		goto ct
	}
	ef = c
	eg = d
	eh = 1050
	goto l
cr:
	oj = m.Env.PyObject_GetAttr(m, k, hb)
	a = m.M
	f = oj
	goto cs
ct:
	hd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hd {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = hd + 1
cu:
	he = m.G1
	ok = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[27])))
	eC = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[33])))
	ol = *(*int32)(unsafe.Add(a, uint32(eC)+12))
	bf = m.Env.X_PyDict_GetItem_KnownHash(m, ok, eC, ol)
	a = m.M
	if bf == 0 {
		goto cv
	}
	hf = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < hf {
		C = bf
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = hf + 1
	C = bf
aH:
	op = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[34])))
	oq = *(*int32)(unsafe.Add(a, uint32(C)+4))
	hj = *(*int32)(unsafe.Add(a, uint32(oq)+72))
	if hj == 0 {
		goto cw
	}
	or = m.T0[hj].(func(*base.Module, int32, int32) int32)(m, C, hi)
	a = m.M
	v = or
cx:
	eD = 1050
	if v != 0 {
		goto cy
	}
	N = 0
	aZ = f
	a0 = N
	a1 = f
	a2 = c
	a3 = C
	a4 = N
	a5 = N
	a6 = eD
	a7 = N
	a8 = N
	a9 = N
	ba = N
	bb = N
	goto r
aI:
	br = 0
	e5 = f
	e6 = br
	e7 = f
	e8 = br
	e9 = jS
	fa = br
	fb = br
	fc = br
	goto aD
aJ:
	jS = 1050
	goto aI
cv:
	hg = m.Env.PyErr_Occurred(m)
	a = m.M
	if hg == 0 {
		goto cz
	}
	om = m.G17
	on = *(*int32)(unsafe.Add(a, uint32(om)))
	oo = m.Env.PyErr_GivenExceptionMatches(m, hg, on)
	a = m.M
	if oo == 0 {
		goto aJ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cz:
	hh = Fn2463(m, eC)
	a = m.M
	if hh == 0 {
		goto aJ
	}
	C = hh
	goto aH
cw:
	os = m.Env.PyObject_GetAttr(m, C, hi)
	a = m.M
	v = os
	goto cx
cy:
	hk = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hk {
		goto aK
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hl
	if hl != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aK:
	hm = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[27])))
	eE = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[35])))
	ou = *(*int32)(unsafe.Add(a, uint32(eE)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, ot, eE, ou)
	a = m.M
	if bg == 0 {
		goto cA
	}
	hn = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < hn {
		D = bg
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = hn + 1
	D = bg
aL:
	oy = *(*int32)(unsafe.Add(a, uint32(D)+4))
	oz = m.G22
	if oy == oz {
		goto cB
	}
	aN = 0
	bh = D
	hu = b + 84
	hv = -2147483647
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aN
	bi = Fn2447(m, bh, hu, hv)
	a = m.M
	if aN == 0 {
		goto P
	}
	hw = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < hw {
		goto P
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = hx
	if hx != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
P:
	hy = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < hy {
		goto aM
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = hz
	if hz != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
aM:
	if bi == 0 {
		goto Q
	}
	oA = *(*int32)(unsafe.Add(a, uint32(v)+4))
	oB = m.G22
	if oA == oB {
		goto cD
	}
	hE = b + 84
	aO = 0
	hF = -2147483646
	bj = v
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aO
	aP = Fn2447(m, bj, hE, hF)
	a = m.M
	if aO == 0 {
		goto R
	}
	hG = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < hG {
		goto R
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = hH
	if hH != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
R:
	hI = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < hI {
		goto aN
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = hJ
	if hJ != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
aN:
	hK = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < hK {
		goto aO
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = hL
	if hL != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aO:
	if aP == 0 {
		jS = eD
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	oC = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[36])))
	if ag != 0 {
		goto cF
	}
	hV = f
	hW = f
	hX = aP
cG:
	bk = 0
	mC = hV
	mD = bk
	mE = hW
	mF = c
	mG = bk
	mH = bk
	mI = 1050
	mJ = bk
	mK = bk
	mL = hX
	goto az
Q:
	Q = 0
	aZ = f
	a0 = Q
	a1 = f
	a2 = c
	a3 = Q
	a4 = Q
	a5 = Q
	a6 = eD
	a7 = Q
	a8 = Q
	a9 = Q
	ba = v
	bb = Q
	goto r
cA:
	ho = m.Env.PyErr_Occurred(m)
	a = m.M
	if ho == 0 {
		goto cH
	}
	ov = m.G17
	ow = *(*int32)(unsafe.Add(a, uint32(ov)))
	ox = m.Env.PyErr_GivenExceptionMatches(m, ho, ow)
	a = m.M
	if ox == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cH:
	hp = Fn2463(m, eE)
	a = m.M
	if hp == 0 {
		goto Q
	}
	D = hp
	goto aL
cB:
	eF = *(*int32)(unsafe.Add(a, uint32(D)+8))
	eG = *(*int32)(unsafe.Add(a, uint32(D)+12))
	hq = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < hq {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(eG))) = hq + 1
cI:
	hr = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < hr {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(eF))) = hr + 1
cJ:
	hs = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hs {
		goto aP
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ht
	if ht != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aP:
	aN = eG
	bh = eF
	hu = b + 80
	hv = 2
	goto cC
cD:
	eH = *(*int32)(unsafe.Add(a, uint32(v)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(v)+12))
	hA = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < hA {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(eI))) = hA + 1
cK:
	hB = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < hB {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(eH))) = hB + 1
cL:
	hC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hC {
		goto aQ
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hD
	if hD != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aQ:
	hE = b + 80
	aO = eI
	hF = 3
	bj = eH
	goto cE
cM:
	oF = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(E)+4))
	hZ = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[37])))
	ah = m.Env.X_PyType_Lookup(m, hY, hZ)
	a = m.M
	if ah == 0 {
		goto cN
	}
	oG = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	h0 = *(*int32)(unsafe.Add(a, uint32(oG)+136))
	if h0 != 0 {
		goto cO
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < h1 {
		l = ah
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = h1 + 1
	l = ah
aR:
	oJ = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[38])))
	ai = m.Env.X_PyType_Lookup(m, h3, h4)
	a = m.M
	if ai == 0 {
		goto cP
	}
	eK = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	h5 = *(*int32)(unsafe.Add(a, uint32(eK)+136))
	if h5 != 0 {
		goto cQ
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < h6 {
		O = ai
		eM = eK
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = h6 + 1
	O = ai
	eM = eK
aS:
	oL = m.G22
	if eM == oL {
		goto cR
	}
	bl = O
	aQ = 0
	ib = b + 84
	ic = -2147483648
cS:
	id = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = id
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aQ
	aj = Fn2447(m, bl, ib, ic)
	a = m.M
	if aQ == id {
		goto S
	}
	ie = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ie {
		goto S
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ig
	if ig != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
S:
	ih = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ih {
		goto aT
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = ii
	if ii != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aT:
	if aj == 0 {
		goto T
	}
	ij = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ij {
		goto aU
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ik
	if ik != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aU:
	oM = m.G5
	if aj == oM {
		goto cT
	}
	il = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < il {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = il + 1
cU:
	oN = m.G1
	oO = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[39])))
	dh = Fn2496(m, l, oO)
	a = m.M
	im = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < im {
		goto aV
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = in
	if in != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aV:
	if dh != 0 {
		goto cV
	}
	jR = aj
cW:
	m3 = c
	m4 = d
	m5 = jR
	m6 = 1050
	goto at
cF:
	hM = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hM {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = hM + 1
cX:
	oD = m.G1
	oE = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[40])))
	E = m.Env.PyObject_VectorcallMethod(m, oE, b+80, int32(-2147483647), ag)
	a = m.M
	hN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hN {
		goto aW
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hO
	if hO != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aW:
	hP = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < hP {
		goto aX
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = hQ
	if hQ != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aX:
	hR = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hR {
		goto aY
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hS
	if hS != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aY:
	hT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hT {
		goto aZ
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hU
	if hU != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aZ:
	if E != 0 {
		goto cM
	}
	eJ = 0
	hV = eJ
	hW = eJ
	hX = eJ
	goto cG
U:
	dr = 0
	aA = dr
	aB = dr
	aC = b
	aD = c
	L = d
	aE = aj
	aF = aj
	aG = 0
	aH = dr
	aI = dr
	goto b
t:
	aS = 0
	fQ = aS
	fR = aS
	fS = c
	fT = aS
	fU = aS
	fV = dp
	fW = aS
	fX = E
	fY = dq
	fZ = aS
	goto O
a0:
	dp = 1050
	dq = 0
	goto t
cO:
	h2 = m.T0[h0].(func(*base.Module, int32, int32, int32) int32)(m, ah, E, hY)
	a = m.M
	if h2 != 0 {
		l = h2
		goto aR
	}
	goto a0
cN:
	oH = m.G4
	oI = *(*int32)(unsafe.Add(a, uint32(oH)))
	m.Env.PyErr_SetObject(m, oI, hZ)
	a = m.M
	goto a0
V:
	iD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iD {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iD + 1
cY:
	oV = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[41])))
	iE = 1059
	iF = 0
	oX = m.G5
	F = Fn2441(m, oW)
	a = m.M
	if F != 0 {
		goto cZ
	}
	mj = 0
	mk = c
	ml = c
	mm = oX
	mn = iE
	mo = g
	mp = iF
	goto aC
a1:
	*(*int32)(unsafe.Add(a, uint32(iC))) = iA + 1
	oU = *(*int32)(unsafe.Add(a, uint32(iB)))
	g = oU
	goto V
c0:
	iy = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[42])))
	iz = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < iz {
		g = eS
		goto V
	}
	iA = iz
	iB = iy + 808204
	iC = eS
	goto a1
T:
	eQ = 0
	eR = 1050
	iw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < iw {
		dp = eR
		dq = eQ
		goto t
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ix
	if ix != 0 {
		dp = eR
		dq = eQ
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	dp = eR
	dq = eQ
	goto t
cP:
	oS = m.G4
	oT = *(*int32)(unsafe.Add(a, uint32(oS)))
	m.Env.PyErr_SetObject(m, oT, h4)
	a = m.M
	goto T
cQ:
	eL = m.T0[h5].(func(*base.Module, int32, int32, int32) int32)(m, ai, E, h3)
	a = m.M
	if eL == 0 {
		goto T
	}
	oK = *(*int32)(unsafe.Add(a, uint32(eL)+4))
	O = eL
	eM = oK
	goto aS
cR:
	eN = *(*int32)(unsafe.Add(a, uint32(O)+8))
	eO = *(*int32)(unsafe.Add(a, uint32(O)+12))
	h7 = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < h7 {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(eO))) = h7 + 1
c1:
	h8 = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < h8 {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(eN))) = h8 + 1
c2:
	h9 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < h9 {
		goto a2
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ia
	if ia != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
a2:
	bl = eN
	aQ = eO
	ib = b + 80
	ic = 1
	goto cS
cV:
	iu = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < iu {
		goto U
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = iv
	if iv != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
	goto U
cT:
	oP = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[39])))
	di = Fn2496(m, l, oQ)
	a = m.M
	io = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < io {
		goto a3
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ip
	if ip != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
a3:
	oR = m.G5
	if di == 0 {
		jR = oR
		goto cW
	}
	iq = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < iq {
		goto a4
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = ir
	if ir != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
a4:
	if z != gH {
		goto c0
	}
	is = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[43])))
	it = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741824 <= it {
		g = eP
		goto V
	}
	iA = it
	iB = is + 812144
	iC = eP
	goto a1
cZ:
	oY = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[44])))
	oZ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	iH = *(*int32)(unsafe.Add(a, uint32(oZ)+72))
	if iH == 0 {
		goto c3
	}
	o0 = m.T0[iH].(func(*base.Module, int32, int32) int32)(m, k, iG)
	a = m.M
	ak = o0
c4:
	o2 = m.G5
	if ak != 0 {
		goto c5
	}
	dj = 0
	ca = dj
	cb = c
	cc = b
	cd = c
	ce = d
	cf = F
	cg = o2
	ch = dj
	ci = iE
	cj = g
	ck = iF
	cl = dj
	cm = dj
	goto M
c3:
	o1 = m.Env.PyObject_GetAttr(m, k, iG)
	a = m.M
	ak = o1
	goto c4
c5:
	o3 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	o4 = m.G22
	if o3 == o4 {
		goto c6
	}
	dk = 0
	iM = b + 80 | 4
	aR = F
	iN = -2147483646
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dk
	o5 = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[45])))
	if al == 0 {
		iV = dk
		iW = aR
		iX = ak
		goto c8
	}
	iO = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < iO {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = iO + 1
c9:
	bm = m.Env.PyObject_Vectorcall(m, aR, iM, iN, al)
	a = m.M
	Fn2410(m, dk)
	a = m.M
	iP = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < iP {
		goto a5
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = iQ
	if iQ != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
a5:
	iR = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < iR {
		goto a6
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = iS
	if iS != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
a6:
	iT = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < iT {
		goto a7
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = iU
	if iU != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
a7:
	if bm != 0 {
		goto da
	}
	eV = 0
	iV = eV
	iW = eV
	iX = eV
c8:
	o6 = m.G5
	dl = 0
	f4 = iV
	f5 = dl
	f6 = c
	f7 = c
	f8 = iW
	f9 = o6
	ga = iX
	gb = 1059
	gc = g
	gd = dl
	ge = dl
	gf = dl
	goto ay
c6:
	eT = *(*int32)(unsafe.Add(a, uint32(F)+8))
	eU = *(*int32)(unsafe.Add(a, uint32(F)+12))
	iI = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < iI {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(eU))) = iI + 1
db:
	iJ = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < iJ {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(eT))) = iJ + 1
dc:
	iK = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < iK {
		goto a8
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = iL
	if iL != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
a8:
	dk = eU
	iM = b + 80
	aR = eT
	iN = 3
	goto c7
da:
	o7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o8 = m.G22
	if o7 == o8 {
		goto dd
	}
	dm = b + 84
	am = c
	bp = 0
	dn = -2147483646
W:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gH
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bm
	n = Fn2447(m, am, dm, dn)
	a = m.M
	Fn2410(m, bp)
	a = m.M
	i2 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < i2 {
		goto a9
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = i3
	if i3 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
a9:
	i4 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < i4 {
		goto ba
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = i5
	if i5 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ba:
	i6 = 0
	o9 = m.G5
	if n != 0 {
		goto de
	}
	cW = 0
	cX = i6
	cY = c
	cZ = d
	c0 = o9
	c1 = 1058
	c2 = g
	goto e
dd:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+12))
	iY = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < iY {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = iY + 1
df:
	iZ = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < iZ {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = iZ + 1
dg:
	eW = 3
	eX = b + 80
	i0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i0 {
		dm = eX
		am = bn
		bp = bo
		dn = eW
		goto W
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i1
	if i1 != 0 {
		dm = eX
		am = bn
		bp = bo
		dn = eW
		goto W
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	dm = eX
	am = bn
	bp = bo
	dn = eW
	goto W
de:
	i7 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	pa = m.G10
	pb = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[46])))
	if i7 == pa {
		goto dh
	}
	pc = m.G38
	if i7 != pc {
		goto di
	}
dh:
	pd = Fn2446(m, n, i8)
	a = m.M
	an = pd
dj:
	pf = m.G5
	if an != 0 {
		goto dk
	}
	cW = n
	cX = i6
	cY = c
	cZ = d
	c0 = pf
	c1 = 1061
	c2 = g
	goto e
di:
	pe = m.Env.PyObject_GetItem(m, n, i8)
	a = m.M
	an = pe
	goto dj
dk:
	i9 = 0
	pg = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[47])))
	ja = Fn2674(m, an, ph)
	a = m.M
	pi = m.G5
	if !(i9 <= ja) {
		do = 0
		cz = n
		cA = do
		cB = b
		cC = c
		cD = d
		cE = do
		cF = pi
		cG = do
		cH = 1061
		cI = g
		cJ = do
		cK = i9
		cL = an
		goto L
	}
	jb = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < jb {
		goto bb
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = jc
	if jc != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bb:
	if ja == 0 {
		o = n
		goto dl
	}
	pj = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[32])))
	pk = *(*int32)(unsafe.Add(a, uint32(k)+4))
	je = *(*int32)(unsafe.Add(a, uint32(pk)+72))
	if je == 0 {
		goto dm
	}
	pl = m.T0[je].(func(*base.Module, int32, int32) int32)(m, k, jd)
	a = m.M
	q = pl
dn:
	jf = 1062
	pn = m.G5
	if q == 0 {
		jO = n
		jP = pn
		jQ = jf
		goto bc
	}
	jg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < jg {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = jg + 1
do:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n
	po = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	jh = 0
	ji = m.Env.PyObject_VectorcallMethod(m, pp, b+80, int32(-2147483646), jh)
	a = m.M
	jj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < jj {
		goto X
	}
	eY = jj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eY
	if eY != 0 {
		jl = eY
		goto dp
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	jk = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < jk {
		goto X
	}
	jl = jk
dp:
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = jm
	if jm != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
X:
	pq = m.G5
	if ji == 0 {
		cW = n
		cX = jh
		cY = c
		cZ = d
		c0 = pq
		c1 = jf
		c2 = g
		goto e
	}
	jn = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < jn {
		goto bd
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = jo
	if jo != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bd:
	o = ji
dl:
	pr = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[49])))
	jp = 1064
	pt = m.G5
	P = Fn2441(m, ps)
	a = m.M
	if P == 0 {
		jO = o
		jP = pt
		jQ = jp
		goto bc
	}
	pu = *(*int32)(unsafe.Add(a, uint32(P)+4))
	pv = m.G22
	if pu == pv {
		goto dq
	}
	bq = P
	ju = b + 84
	e1 = 0
	jv = -2147483647
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e1
	r = Fn2447(m, bq, ju, jv)
	a = m.M
	Fn2410(m, e1)
	a = m.M
	jw = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < jw {
		goto be
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = jx
	if jx != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
be:
	e2 = 0
	pw = m.G5
	if r == e2 {
		mv = o
		mw = e2
		mx = c
		my = pw
		mz = jp
		mA = g
		goto aA
	}
	px = m.G12
	if r == px {
		goto bf
	}
	py = m.G11
	if r == py {
		goto bf
	}
	pz = m.G5
	if r != pz {
		goto ds
	}
bf:
	pA = m.G12
	jA = base.B2i32(r == pA)
dt:
	if jA == 0 {
		goto du
	}
	pC = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[32])))
	pD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	jC = *(*int32)(unsafe.Add(a, uint32(pD)+72))
	if jC == 0 {
		goto dv
	}
	pE = m.T0[jC].(func(*base.Module, int32, int32) int32)(m, k, jB)
	a = m.M
	s = pE
dw:
	jD = 1066
	pG = m.G5
	if s != 0 {
		goto dx
	}
	U = o
	V = e2
	W = r
	X = b
	Y = c
	Z = d
	aa = pG
	ab = jD
	ac = g
	ad = 0
	goto a
bc:
	cW = jO
	cX = 0
	cY = c
	cZ = d
	c0 = jP
	c1 = jQ
	c2 = g
	goto e
dm:
	pm = m.Env.PyObject_GetAttr(m, k, jd)
	a = m.M
	q = pm
	goto dn
dq:
	eZ = *(*int32)(unsafe.Add(a, uint32(P)+8))
	e0 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	jq = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < jq {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(e0))) = jq + 1
dy:
	jr = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < jr {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(eZ))) = jr + 1
dz:
	js = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < js {
		goto bg
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = jt
	if jt != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bg:
	bq = eZ
	ju = b + 80
	e1 = e0
	jv = 2
	goto dr
ds:
	jy = 0
	jz = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	pB = m.G5
	if jy <= jz {
		jA = jz
		goto dt
	}
	U = o
	V = 0
	W = r
	X = b
	Y = c
	Z = d
	aa = pB
	ab = 1065
	ac = g
	ad = jy
	goto a
du:
	jM = *(*int32)(unsafe.Add(a, uint32(o)))
	pJ = m.G5
	if 1073741823 < jM {
		jN = pJ
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = jM + 1
	pK = m.G5
	jN = pK
dA:
	aA = o
	aB = r
	aC = b
	aD = c
	L = d
	aE = o
	aF = jN
	aG = g
	aH = 0
	aI = 0
	goto b
dv:
	pF = m.Env.PyObject_GetAttr(m, k, jB)
	a = m.M
	s = pF
	goto dw
dx:
	jE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < jE {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = jE + 1
dB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	pH = m.G1
	pI = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	e3 = 0
	jF = m.Env.PyObject_VectorcallMethod(m, pI, b+80, int32(-2147483646), e3)
	a = m.M
	jG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < jG {
		goto Y
	}
	e4 = jG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = e4
	if e4 != 0 {
		jI = e4
		goto dC
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	jH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < jH {
		goto Y
	}
	jI = jH
dC:
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = jJ
	if jJ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Y:
	jK = m.G5
	jL = 0
	if jF != 0 {
		aA = o
		aB = r
		aC = b
		aD = c
		L = d
		aE = jF
		aF = jK
		aG = g
		aH = e3
		aI = jL
		goto b
	}
	U = o
	V = jL
	W = r
	X = b
	Y = c
	Z = d
	aa = jK
	ab = jD
	ac = g
	ad = e3
	goto a
Z:
	jV = m.G1
	pQ = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = pQ
	fi = 0
	pR = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[52])))
	aT = Fn2439(m, pR, b+80, 1, fi, fi)
	a = m.M
	pS = m.G5
	if aT != 0 {
		goto dD
	}
	jW = 0
	mv = jW
	mw = e
	mx = pS
	my = fi
	mz = 1073
	mA = jW
	goto aA
bh:
	*(*int32)(unsafe.Add(a, uint32(R))) = bv + 1
	if 1073741822 < bv {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bv
	if bv != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	fg = m.G5
	if R == fg {
		dH = fg
		dI = fg
		goto s
	}
	e = R
	goto Z
b2:
	bu = m.G5
	jU = fd + 1
	*(*int32)(unsafe.Add(a, uint32(bu))) = jU
	if fd != 1073741823 {
		bv = jU
		R = bu
		goto bh
	}
	dt = 0
	aA = dt
	aB = dt
	aC = b
	aD = bu
	L = d
	aE = bu
	aF = 0
	aG = dt
	aH = dt
	aI = bu
	goto b
b1:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+80))
	pP = m.G5
	if bt == 0 {
		ef = pP
		eg = d
		eh = 1072
		goto l
	}
	jT = *(*int32)(unsafe.Add(a, uint32(bt)))
	if jT < 1073741824 {
		bv = jT
		R = bt
		goto bh
	}
	ff = m.G5
	if bt != ff {
		e = bt
		goto Z
	}
	dH = ff
	dI = ff
	goto s
bi:
	fh = m.G5
	if R == fh {
		dH = fh
		dI = fh
		goto s
	}
	e = R
	goto Z
dD:
	pT = m.G1
	pU = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[51])))
	pV = m.G5
	i = Fn2440(m, aT, pU)
	a = m.M
	if i == 0 {
		ao = 0
		cz = ao
		cA = e
		cB = b
		cC = pV
		cD = d
		cE = ao
		cF = ao
		cG = ao
		cH = 1073
		cI = ao
		cJ = ao
		cK = ao
		cL = aT
		goto L
	}
	bw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bw {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bw + 1
	if bw == 1073741823 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bw
	if bw != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aa:
	jX = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < jX {
		goto bj
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = jY
	if jY != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bj:
	pW = m.Env.PyObject_IsSubclass(m, z, i)
	a = m.M
	S = 0
	pX = m.G5
	switch pW + 1 {
	case 0:
		U = S
		V = e
		W = S
		X = b
		Y = pX
		Z = d
		aa = S
		ab = 1075
		ac = S
		ad = i
		goto a
	case 1:
		goto dE
	default:
	}
	jZ = m.G1
	pY = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[27])))
	fj = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[53])))
	pZ = *(*int32)(unsafe.Add(a, uint32(fj)+12))
	bx = m.Env.X_PyDict_GetItem_KnownHash(m, pY, fj, pZ)
	a = m.M
	if bx == 0 {
		goto dF
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < j0 {
		G = bx
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = j0 + 1
	G = bx
bk:
	p5 = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[54])))
	p6 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	j4 = *(*int32)(unsafe.Add(a, uint32(p6)+72))
	if j4 == 0 {
		goto dG
	}
	p7 = m.T0[j4].(func(*base.Module, int32, int32) int32)(m, G, j3)
	a = m.M
	t = p7
dH:
	p9 = m.G5
	if t != 0 {
		goto dI
	}
	f0 = G
	f1 = p9
	f2 = 1076
	goto N
bl:
	bK = mg
	bL = S
	bM = 1081
	goto f
bm:
	fP = 0
	dW = fP
	dX = e
	dY = b
	dZ = mf
	d0 = d
	d1 = fP
	d2 = 1083
	d3 = fP
	d4 = i
	d5 = x
	goto aw
g:
	kZ = m.G1
	q0 = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[27])))
	fu = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[55])))
	q1 = *(*int32)(unsafe.Add(a, uint32(fu)+12))
	bD = m.Env.X_PyDict_GetItem_KnownHash(m, q0, fu, q1)
	a = m.M
	if bD == 0 {
		goto dJ
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < k0 {
		I = bD
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = k0 + 1
	I = bD
bn:
	q7 = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(q7)+uint32(_consts[56])))
	q8 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	k4 = *(*int32)(unsafe.Add(a, uint32(q8)+72))
	if k4 == 0 {
		goto dK
	}
	q9 = m.T0[k4].(func(*base.Module, int32, int32) int32)(m, I, k3)
	a = m.M
	y = q9
dL:
	rb = m.G5
	if y != 0 {
		goto dM
	}
	f0 = I
	f1 = rb
	f2 = 1085
	goto N
bo:
	m.Env.X_Py_Dealloc(m, kY)
	a = m.M
	goto g
dE:
	ky = m.G1
	qC = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[27])))
	fq = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[53])))
	qD = *(*int32)(unsafe.Add(a, uint32(fq)+12))
	bA = m.Env.X_PyDict_GetItem_KnownHash(m, qC, fq, qD)
	a = m.M
	if bA == 0 {
		goto dN
	}
	kz = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < kz {
		H = bA
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = kz + 1
	H = bA
bp:
	qJ = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(qJ)+uint32(_consts[54])))
	qK = *(*int32)(unsafe.Add(a, uint32(H)+4))
	kD = *(*int32)(unsafe.Add(a, uint32(qK)+72))
	if kD == 0 {
		goto dO
	}
	qL = m.T0[kD].(func(*base.Module, int32, int32) int32)(m, H, kC)
	a = m.M
	x = qL
dP:
	qN = m.G5
	if x != 0 {
		goto dQ
	}
	f0 = H
	f1 = qN
	f2 = 1081
	goto N
dF:
	j1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j1 == 0 {
		goto dR
	}
	p0 = m.G17
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)))
	p2 = m.G5
	p3 = m.Env.PyErr_GivenExceptionMatches(m, j1, p1)
	a = m.M
	if p3 == 0 {
		mq = p2
		goto aB
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dR:
	p4 = m.G5
	j2 = Fn2463(m, fj)
	a = m.M
	if j2 == 0 {
		mq = p4
		goto aB
	}
	G = j2
	goto bk
dG:
	p8 = m.Env.PyObject_GetAttr(m, G, j3)
	a = m.M
	t = p8
	goto dH
dI:
	j5 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < j5 {
		goto bq
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = j6
	if j6 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bq:
	qa = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[57])))
	qb = *(*int32)(unsafe.Add(a, uint32(z)+4))
	j8 = *(*int32)(unsafe.Add(a, uint32(qb)+72))
	if j8 == 0 {
		goto dS
	}
	qc = m.T0[j8].(func(*base.Module, int32, int32) int32)(m, z, j7)
	a = m.M
	j = qc
dT:
	qe = m.G5
	j9 = 0
	ka = 1077
	if j != 0 {
		goto dU
	}
	kg = qe
	kh = 0
dV:
	fn = 0
	fQ = e
	fR = fn
	fS = kg
	fT = kh
	fU = fn
	fV = ka
	fW = i
	fX = t
	fY = j9
	fZ = fn
	goto O
dS:
	qd = m.Env.PyObject_GetAttr(m, z, j7)
	a = m.M
	j = qd
	goto dT
dW:
	ki = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ki {
		goto br
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = kj
	if kj != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
br:
	qx = *(*int32)(unsafe.Add(a, uint32(t)+4))
	qy = m.G22
	if qx == qy {
		goto dX
	}
	aU = 0
	ko = b + 72
	kp = -2147483646
	bz = t
dY:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aU
	qz = m.G57
	qA = *(*int32)(unsafe.Add(a, uint32(qz)))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = qA
	dw = Fn2447(m, bz, ko, kp)
	a = m.M
	if aU == 0 {
		goto ab
	}
	kq = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < kq {
		goto ab
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = kr
	if kr != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
ab:
	ks = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ks {
		goto bs
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = kt
	if kt != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bs:
	ku = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ku {
		goto bt
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = kv
	if kv != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
bt:
	qB = m.G5
	if dw != 0 {
		goto dZ
	}
	bK = qB
	bL = 0
	bM = 1076
	goto f
dU:
	fk = *(*int32)(unsafe.Add(a, uint32(j)+4))
	qf = m.G25
	if fk != qf {
		goto d0
	}
	kb = *(*int32)(unsafe.Add(a, uint32(j)))
	if kb <= 1073741823 {
		goto d1
	}
	w = j
ac:
	ke = m.G1
	qt = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = qt
	qu = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = qu
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	kf = *(*int32)(unsafe.Add(a, uint32(w)+16))
	qv = *(*int32)(unsafe.Add(a, uint32(w)+8))
	qw = m.G5
	by = Fn2671(m, b+80, 3, qv+109, kf<<25>>31+int32(uint32(kf)>>2)&7)
	a = m.M
	if by != 0 {
		goto dW
	}
	kg = qw
	kh = w
	goto dV
bu:
	if 1073741823 < fm {
		w = dv
		goto ac
	}
	kd = fm + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = kd
	if kd != 0 {
		w = dv
		goto ac
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	w = dv
	goto ac
d0:
	qg = m.G24
	if fk != qg {
		goto d2
	}
	qh = m.G24
	qi = *(*int32)(unsafe.Add(a, uint32(qh)+44))
	qj = m.T0[qi].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	du = qj
bv:
	qr = m.G5
	if du != 0 {
		goto d3
	}
	fl = 0
	fQ = e
	fR = j
	fS = qr
	fT = fl
	fU = fl
	fV = ka
	fW = i
	fX = t
	fY = j9
	fZ = fl
	goto O
d1:
	kc = kb + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = kc
	fm = kc
	dv = j
	goto bu
d2:
	qk = m.G23
	if fk == qk {
		ql = m.G23
		qm = *(*int32)(unsafe.Add(a, uint32(ql)+44))
		qn = m.T0[qm].(func(*base.Module, int32) int32)(m, j)
		a = m.M
		du = qn
		goto bv
	}
	qo = m.G1
	qp = *(*int32)(unsafe.Add(a, uint32(qo)+uint32(_consts[60])))
	qq = m.Env.PyObject_Format(m, j, qp)
	a = m.M
	du = qq
	goto bv
d3:
	qs = *(*int32)(unsafe.Add(a, uint32(j)))
	fm = qs
	dv = du
	goto bu
dX:
	fo = *(*int32)(unsafe.Add(a, uint32(t)+8))
	fp = *(*int32)(unsafe.Add(a, uint32(t)+12))
	kk = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < kk {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(fp))) = kk + 1
d4:
	kl = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < kl {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(fo))) = kl + 1
d5:
	km = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < km {
		goto bw
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = kn
	if kn != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bw:
	aU = fp
	ko = b + 68
	kp = 3
	bz = fo
	goto dY
dZ:
	kw = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < kw {
		goto g
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = kx
	if kx == 0 {
		kY = dw
		goto bo
	}
	goto g
dN:
	kA = m.Env.PyErr_Occurred(m)
	a = m.M
	if kA == 0 {
		goto d6
	}
	qE = m.G17
	qF = *(*int32)(unsafe.Add(a, uint32(qE)))
	qG = m.G5
	qH = m.Env.PyErr_GivenExceptionMatches(m, kA, qF)
	a = m.M
	if qH == 0 {
		mg = qG
		goto bl
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d6:
	qI = m.G5
	kB = Fn2463(m, fq)
	a = m.M
	if kB == 0 {
		mg = qI
		goto bl
	}
	H = kB
	goto bp
dO:
	qM = m.Env.PyObject_GetAttr(m, H, kC)
	a = m.M
	x = qM
	goto dP
dQ:
	kE = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < kE {
		goto bx
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = kF
	if kF != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bx:
	kG = m.G1
	qO = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[27])))
	fr = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[61])))
	qP = *(*int32)(unsafe.Add(a, uint32(fr)+12))
	bB = m.Env.X_PyDict_GetItem_KnownHash(m, qO, fr, qP)
	a = m.M
	if bB == 0 {
		goto d7
	}
	kH = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < kH {
		aV = bB
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = kH + 1
	aV = bB
by:
	qV = *(*int32)(unsafe.Add(a, uint32(x)+4))
	qW = m.G22
	if qV == qW {
		goto d8
	}
	kO = b + 84
	aW = 0
	kP = -2147483646
	bC = x
d9:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aV
	qX = m.G1
	qY = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = qY
	dx = Fn2447(m, bC, kO, kP)
	a = m.M
	if aW == 0 {
		goto ad
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < kQ {
		goto ad
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = kR
	if kR != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ad:
	kS = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < kS {
		goto bz
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = kT
	if kT != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bz:
	kU = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < kU {
		goto bA
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = kV
	if kV != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
bA:
	qZ = m.G5
	if dx != 0 {
		goto ea
	}
	bK = qZ
	bL = 0
	bM = 1081
	goto f
d7:
	kI = m.Env.PyErr_Occurred(m)
	a = m.M
	if kI == 0 {
		goto eb
	}
	qQ = m.G17
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)))
	qS = m.G5
	qT = m.Env.PyErr_GivenExceptionMatches(m, kI, qR)
	a = m.M
	if qT == 0 {
		mf = qS
		goto bm
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eb:
	qU = m.G5
	kJ = Fn2463(m, fr)
	a = m.M
	if kJ == 0 {
		mf = qU
		goto bm
	}
	aV = kJ
	goto by
d8:
	fs = *(*int32)(unsafe.Add(a, uint32(x)+8))
	ft = *(*int32)(unsafe.Add(a, uint32(x)+12))
	kK = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < kK {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(ft))) = kK + 1
ec:
	kL = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < kL {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(fs))) = kL + 1
ed:
	kM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < kM {
		goto bB
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = kN
	if kN != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bB:
	kO = b + 80
	aW = ft
	kP = 3
	bC = fs
	goto d9
ea:
	kW = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < kW {
		goto g
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = kX
	if kX != 0 {
		goto g
	}
	kY = dx
	goto bo
ae:
	bK = fN
	bL = fO
	bM = 1085
	goto f
dJ:
	k1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k1 == 0 {
		goto ee
	}
	q2 = m.G17
	q3 = *(*int32)(unsafe.Add(a, uint32(q2)))
	q4 = m.G5
	q5 = m.Env.PyErr_GivenExceptionMatches(m, k1, q3)
	a = m.M
	if q5 == 0 {
		fN = q4
		fO = S
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ee:
	q6 = m.G5
	k2 = Fn2463(m, fu)
	a = m.M
	if k2 == 0 {
		fN = q6
		fO = S
		goto ae
	}
	I = k2
	goto bn
dK:
	ra = m.Env.PyObject_GetAttr(m, I, k3)
	a = m.M
	y = ra
	goto dL
dM:
	k5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < k5 {
		goto bC
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = k6
	if k6 != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bC:
	ap = 0
	u = m.Env.PyList_New(m, ap)
	a = m.M
	if u == ap {
		au = ap
		av = ap
		aw = ap
		ax = ap
		goto c
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < k7 {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = k7 + 1
ef:
	rc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	rd = m.G22
	if rc == rd {
		goto eg
	}
	T = 0
	aq = e
	dy = b + 72
	dz = -2147483648
af:
	lc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = lc
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	p = Fn2447(m, aq, dy, dz)
	a = m.M
	if T == lc {
		goto ag
	}
	ld = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ld {
		goto ag
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = le
	if le != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ag:
	lf = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < lf {
		goto bD
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = lg
	if lg != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bD:
	lh = 0
	if p != 0 {
		goto eh
	}
	lm = 0
ei:
	ln = 0
	au = lh
	av = ln
	aw = lm
	ax = ln
c:
	Fn2410(m, av)
	a = m.M
	rD = m.G5
	mC = au
	mD = e
	mE = u
	mF = rD
	mG = aw
	mH = ax
	mI = 1085
	mJ = i
	mK = y
	mL = ap
	goto az
eg:
	bE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	k8 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < k8 {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = k8 + 1
ej:
	k9 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < k9 {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = k9 + 1
ek:
	fv = 1
	fw = b + 68
	la = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < la {
		T = bF
		aq = bE
		dy = fw
		dz = fv
		goto af
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = lb
	if lb != 0 {
		T = bF
		aq = bE
		dy = fw
		dz = fv
		goto af
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	T = bF
	aq = bE
	dy = fw
	dz = fv
	goto af
u:
	lq = b + 72
	ar = dE
	as = 0
el:
	if bG != 0 {
		goto em
	}
	ri = *(*int32)(unsafe.Add(a, uint32(h)+4))
	rj = m.G37
	lr = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ri != rj {
		goto en
	}
	if lr <= ar {
		goto v
	}
	rk = *(*int32)(unsafe.Add(a, uint32(h)+12))
	fy = *(*int32)(unsafe.Add(a, uint32(rk+ar<<2)))
	ls = *(*int32)(unsafe.Add(a, uint32(fy)))
	if ls < 1073741824 {
		lu = ls
		fA = fy
		goto bE
	}
	fB = fy
bF:
	lM = ar + 1
	aX = fB
eo:
	if as == 0 {
		goto ah
	}
	lN = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < lN {
		goto ah
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = lO
	if lO != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ah:
	lP = m.G1
	rq = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[27])))
	fH = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[55])))
	rr = *(*int32)(unsafe.Add(a, uint32(fH)+12))
	bI = m.Env.X_PyDict_GetItem_KnownHash(m, rq, fH, rr)
	a = m.M
	if bI == 0 {
		goto ep
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < lQ {
		J = bI
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = lQ + 1
	J = bI
bG:
	rv = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[63])))
	rw = *(*int32)(unsafe.Add(a, uint32(J)+4))
	lU = *(*int32)(unsafe.Add(a, uint32(rw)+72))
	if lU == 0 {
		goto eq
	}
	rx = m.T0[lU].(func(*base.Module, int32, int32) int32)(m, J, lT)
	a = m.M
	K = rx
er:
	if K == 0 {
		md = J
		goto bH
	}
	lV = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < lV {
		goto bI
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = lW
	if lW != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bI:
	rz = *(*int32)(unsafe.Add(a, uint32(K)+4))
	rA = m.G22
	if rz == rA {
		goto es
	}
	aY = 0
	bJ = K
	l5 = -2147483647
	l6 = lq
et:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aY
	at = Fn2447(m, bJ, l6, l5)
	a = m.M
	if aY == 0 {
		goto ai
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < l7 {
		goto ai
	}
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = l8
	if l8 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
ai:
	l9 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < l9 {
		goto bJ
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ma
	if ma != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
bJ:
	fK = 0
	if at == fK {
		md = fK
		goto bH
	}
	rB = *(*int32)(unsafe.Add(a, uint32(u)+16))
	fL = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if rB <= fL {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = fL + 1
	rC = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(rC+fL<<2))) = at
	dF = 0
aj:
	if dF == 0 {
		ar = lM
		as = aX
		goto el
	}
	au = fK
	av = aX
	aw = at
	ax = h
	goto c
bK:
	if 1073741823 < fx {
		dE = dB
		h = dC
		bG = dD
		goto u
	}
	lp = fx + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = lp
	if lp != 0 {
		dE = dB
		h = dC
		bG = dD
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	dE = dB
	h = dC
	bG = dD
	goto u
ev:
	rg = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	lo = *(*int32)(unsafe.Add(a, uint32(rg)+112))
	if lo != 0 {
		goto ew
	}
	au = lh
	av = 0
	aw = p
	ax = dA
	goto c
eh:
	li = *(*int32)(unsafe.Add(a, uint32(p)+4))
	re = m.G37
	if li == re {
		goto ex
	}
	rf = m.G32
	if li != rf {
		goto ey
	}
ex:
	lj = *(*int32)(unsafe.Add(a, uint32(p)))
	if lj <= 1073741823 {
		goto ez
	}
	dE = 0
	h = p
	bG = 0
	goto u
ey:
	dA = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if dA != 0 {
		goto ev
	}
	lm = p
	goto ei
ez:
	lk = lj + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = lk
	ll = 0
	fx = lk
	dB = ll
	dC = p
	dD = ll
	goto bK
ew:
	rh = *(*int32)(unsafe.Add(a, uint32(p)))
	fx = rh
	dB = -1
	dC = dA
	dD = lo
	goto bK
bL:
	me = 0
	au = me
	av = aX
	aw = me
	ax = h
	goto c
bH:
	au = md
	av = aX
	aw = 0
	ax = h
	goto c
v:
	ly = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ly {
		goto bM
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = lz
	if lz != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bM:
	Fn2410(m, as)
	a = m.M
	ro = *(*int32)(unsafe.Add(a, uint32(y)+4))
	rp = m.G22
	if ro == rp {
		goto eA
	}
	fE = 0
	lE = -2147483647
	lF = lq
	bH = y
eB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fE
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	lG = Fn2447(m, bH, lF, lE)
	a = m.M
	Fn2410(m, fE)
	a = m.M
	lH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < lH {
		goto bN
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = lI
	if lI != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bN:
	lJ = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < lJ {
		goto bO
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = lK
	if lK != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
bO:
	fF = 0
	lL = m.G5
	if lG == fF {
		fN = lL
		fO = fF
		goto ae
	}
	fG = 0
	gj = fG
	gk = e
	gl = fG
	gm = b
	gn = lL
	gp = d
	gq = lG
	gr = fF
	gs = fG
	gt = i
	goto as
em:
	lv = m.T0[bG].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if lv != 0 {
		lM = ar
		aX = lv
		goto eo
	}
	lw = m.Env.PyErr_Occurred(m)
	a = m.M
	if lw == 0 {
		goto v
	}
	rl = m.G27
	rm = *(*int32)(unsafe.Add(a, uint32(rl)))
	rn = Fn2484(m, lw, rm)
	a = m.M
	if rn != 0 {
		goto eC
	}
	lx = 0
	au = lx
	av = as
	aw = lx
	ax = h
	goto c
bE:
	*(*int32)(unsafe.Add(a, uint32(fA))) = lu + 1
	fB = fA
	goto bF
en:
	if lr <= ar {
		goto v
	}
	fz = *(*int32)(unsafe.Add(a, uint32(h+16+ar<<2)))
	lt = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < lt {
		fB = fz
		goto bF
	}
	lu = lt
	fA = fz
	goto bE
eC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
eA:
	fC = *(*int32)(unsafe.Add(a, uint32(y)+8))
	fD = *(*int32)(unsafe.Add(a, uint32(y)+12))
	lA = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < lA {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(fD))) = lA + 1
eD:
	lB = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < lB {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(fC))) = lB + 1
eE:
	lC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < lC {
		goto bP
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = lD
	if lD != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bP:
	fE = fD
	lE = 2
	lF = b + 68
	bH = fC
	goto eB
ep:
	lR = m.Env.PyErr_Occurred(m)
	a = m.M
	if lR == 0 {
		goto eF
	}
	rs = m.G17
	rt = *(*int32)(unsafe.Add(a, uint32(rs)))
	ru = m.Env.PyErr_GivenExceptionMatches(m, lR, rt)
	a = m.M
	if ru == 0 {
		goto bL
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eF:
	lS = Fn2463(m, fH)
	a = m.M
	if lS == 0 {
		goto bL
	}
	J = lS
	goto bG
eq:
	ry = m.Env.PyObject_GetAttr(m, J, lT)
	a = m.M
	K = ry
	goto er
es:
	fI = *(*int32)(unsafe.Add(a, uint32(K)+8))
	fJ = *(*int32)(unsafe.Add(a, uint32(K)+12))
	lX = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < lX {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(fJ))) = lX + 1
eG:
	lY = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < lY {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(fI))) = lY + 1
eH:
	lZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < lZ {
		goto bQ
	}
	l4 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = l4
	if l4 != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bQ:
	aY = fJ
	bJ = fI
	l5 = 2
	l6 = b + 68
	goto et
eu:
	fM = m.Env.PyList_Append(m, u, at)
	a = m.M
	mb = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < mb {
		dF = fM
		goto aj
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = mc
	if mc != 0 {
		dF = fM
		goto aj
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	dF = fM
	goto aj
}
func Fn5823(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n0, b, gJ, n1, n2, gK, gL, dv, gM, n3, gN, dw, gO, gP, bF, n4 int32
	var n5, n6, n7, el, gQ, gR, gS, n8, n9, oa, dx, gT, dy, gU, L, ob int32
	var em, bG, en, gV, oc, od, S, gW, gX, gY, gZ, g0, oe, g1, g2, of int32
	var og, oh, aP, eo, ep, I, g, e, g3, oi, eq, oj, bH, g4, g5, ok int32
	var ol, om, g6, aj, on, g7, oo, g8, op, oq, ak, aQ, g9, ha, or, os int32
	var er, es, hb, hc, hd, he, bI, a5, hf, hg, ot, ou, T, hh, hi, hj int32
	var hk, aR, p, hl, ov, ow, hm, hn, ho, bJ, dz, dA, ox, hp, et, dB int32
	var J, eu, dC, ac, aS, oy, oz, hq, oA, ev, hr, ew, hs, ht, ex, ey int32
	var hu, hv, oB, oC, oD, hw, hx, hy, hz, hA, hB, hC, oE, oF, h, U int32
	var hD, f, al, hE, oG, oH, hF, hG, hH, hI, hJ, dD, hK, oI, hL, ez int32
	var dE, N, aT, V, oJ, oK, hM, oL, eA, hN, eB, hO, hP, eC, eD, hQ int32
	var hR, oM, oN, oO, hS, hT, hU, hV, hW, hX, hY, oP, oQ, i, am, hZ int32
	var h0, oR, eE, oS, bK, h1, h2, oT, oU, oV, h3, ad, h4, h5, h6, h7 int32
	var oW, oX, oY, oZ, d, W, h8, h9, ia, o0, eF, o1, bL, ib, ic, o2 int32
	var o3, o4, id, ae, ie, o5, o6, ig, bM, ih, ii, eG, o7, o8, eH, eI int32
	var ij, ik, il, im, bN, in, a6, io, j, ip, iq, ir, is, it, iu, dF int32
	var iv, o9, eJ, pa, bO, iw, ix, pb, pc, pd, iy, X, iz, pe, pf, iA int32
	var a7, iB, iC, a8, eK, pg, iD, ph, pi, pj, pk, pl, pm, pn, po, pp int32
	var pq, pr, dG, aU, iE, ps, pt, a9, iF, iG, iH, bP, iI, iJ, iK, iL int32
	var iM, iN, iO, pu, pv, eL, eM, iP, iQ, iR, iS, ba, iT, iU, bQ, l int32
	var iV, iW, iX, iY, iZ, i0, eN, pw, px, an, i1, i2, py, pz, bR, pA int32
	var pB, eO, eP, i3, i4, i5, i6, eQ, bS, i7, i8, c, i9, ja, jb, jc int32
	var eR, pC, pD, Y, eS, pE, jd, pF, pG, pH, pI, pJ, pK, pL, pM, pN int32
	var pO, pP, dH, af, eT, pQ, je, pR, pS, pT, pU, pV, pW, pX, pY, pZ int32
	var p0, p1, dI, aV, ao, p2, p3, jf, p4, p5, jg, jh, ji, jj, jk, bT int32
	var bb, jl, jm, jn, jo, p6, p7, eU, eV, jp, jq, jr, js, bU, eW, jt int32
	var ju, k, jv, jw, jx, jy, eX, p8, p9, ap, jz, jA, qa, qb, bV, bW int32
	var qc, qd, eY, eZ, jB, jC, jD, jE, e0, bX, jF, jG, o, jH, jI, jJ int32
	var jK, e1, qe, jL, qf, jM, qg, qh, Z, jN, qi, qj, dJ, e2, jO, e3 int32
	var jP, jQ, jR, qk, ql, jS, qm, jT, qn, qo, ag, qp, jU, qq, bc, jV int32
	var qr, qs, qt, bd, jW, jX, jY, jZ, qu, qv, j0, j1, j2, j3, j4, j5 int32
	var qw, j6, qx, j7, qy, qz, aW, qA, j8, qB, H, dK, j9, ka, kb, qC int32
	var kc, qD, kd, qE, qF, ke, qG, kf, qH, qI, aX, kg, kh, qJ, ki, kj int32
	var kk, kl, n, qK, qL, aa, e4, qM, km, qN, qO, qP, qQ, qR, qS, qT int32
	var qU, qV, qW, qX, dL, ah, e5, qY, kn, qZ, q0, q1, q2, q3, q4, q5 int32
	var q6, q7, q8, q9, dM, ko, aq, ra, rb, kp, rc, rd, e6, kq, kr, ks int32
	var kt, bY, e7, ku, kv, kw, kx, re, rf, e8, e9, ky, kz, kA, kB, bZ int32
	var kC, fa, kD, O, kE, kF, kG, kH, fb, rg, rh, ab, fc, ri, kI, rj int32
	var rk, rl, rm, rn, ro, rp, rq, rr, rs, rt, dN, ai, fd, ru, kJ, rv int32
	var rw, rx, ry, rz, rA, rB, rC, rD, rE, rF, dO, kK, ar, rG, rH, kL int32
	var rI, rJ, fe, kM, kN, kO, kP, b0, kQ, kR, kS, kT, rK, rL, ff, fg int32
	var kU, kV, kW, kX, kY, fh, kZ, b1, P, k0, k1, k2, k3, K, k4, k5 int32
	var k6, rM, fi, k7, rN, fj, k8, rO, fk, k9, rP, fl, la, rQ, lb, rR int32
	var lc, rS, ld, rT, rU, aY, le, lf, rV, lg, lh, li, lj, lk, ll, lm int32
	var ln, lo, lp, fm, lq, dP, lr, b2, ls, lt, lu, lv, b3, fn, be, lw int32
	var lx, ly, lz, lA, lB, fo, lC, lD, lE, lF, lG, lH, lI, lJ, lK, lL int32
	var aZ, av, lM, aw, lN, lO, lP, rW, fp, rX, b4, lQ, lR, rY, rZ, r0 int32
	var lS, as, r1, lT, r2, lU, r3, r4, at, lV, lW, r5, r6, fq, fr, lX int32
	var lY, lZ, l2, l3, b5, bf, l4, l5, r7, r8, a0, l6, l7, l8, l9, ma int32
	var r9, fs, sa, ft, mb, mc, dQ, fu, md, dR, dS, bg, me, mf, mg, mh int32
	var mi, mj, mk, ml, mm, au, a1, mn, mo, mp, sb, mq, sc, mr, sd, se int32
	var Q, dT, sf, ms, sg, mt, sh, si, mu, sj, sk, sl, sm, fv, mv, bh int32
	var mw, mx, my, a2, mz, mA, sn, fw, so, fx, mB, mC, dU, mD, mE, mF int32
	var mG, mH, mI, mJ, mK, mL, dV, mM, mN, mO, mP, mQ, mR, mS, mT, mU int32
	var mV, mW, mX, mY, mZ, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6 int32
	var d7, d8, d9, ea, m0, m1, m2, m3, m4, m5, m6, m7, m8, m9, na, nb int32
	var nc, nd, ne, nf, ng, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI int32
	var fJ, fK, fL, fM, fN, fO, nh, b6, b7, ni, bi, bj, bk, bl, eb, ec int32
	var ed, ee, ef, eg, eh, ei, ej, ek, G, b8, a3, b9, ca, cb, cc, cd int32
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, nj, nk, fP, fQ int32
	var fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6 int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, aO, nl, nm, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB int32
	var cC, cD, cE, cF, cG, cH, f7, f8, f9, ga, gb, cI, gc, gd, ge, gf int32
	var gg, gh, gi, gj, gk, gl, gm, gn, gp, nn, no, gq, gr, gs, gt, gu int32
	var gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, bm, bn int32
	var bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD int32
	var bE, np, nq, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, a4, cT, cU int32
	var cV, cW, cX, cY, cZ, nr, ns, c0, c1, c2, c3, c4, c5, c6, c7, c8 int32
	var c9, da, db, dc, dd, de, df, dg, nt, nu, R, q, r, s, t, u int32
	var v, w, x, y, z, A, B, C, D, E, F, nv, nw, nx, dh, di int32
	var dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, ny, nz, nA, nB int32
	var nC, nD, nE, nF, nG, nH, nI, nJ, nK, nL, nM, nN, nO, nP, nQ, nR int32
	var nS, nT, nU, nV, nW, nX, nY, nZ int32
	_, _, _ = n7, oa, oh
	n0 = m.G0
	b = n0 - 64
	m.G0 = b
	gJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n1 = m.G32
	if gJ == n1 {
		goto bM
	}
	n2 = m.G37
	if gJ != n2 {
		goto bN
	}
	gK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if gK != 2 {
		bF = gK
		goto U
	}
	gL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(gL)))
	gM = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < gM {
		gN = gL
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = gM + 1
	n3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	gN = n3
bO:
	dw = *(*int32)(unsafe.Add(a, uint32(gN)+4))
	gO = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < gO {
		g = dv
		e = dw
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = gO + 1
	g = dv
	e = dw
f:
	g3 = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[64])))
	eq = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[65])))
	oj = *(*int32)(unsafe.Add(a, uint32(eq)+12))
	bH = m.Env.X_PyDict_GetItem_KnownHash(m, oi, eq, oj)
	a = m.M
	if bH == 0 {
		goto bP
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < g4 {
		aj = bH
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = g4 + 1
	aj = bH
V:
	on = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[66])))
	oo = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	g8 = *(*int32)(unsafe.Add(a, uint32(oo)+72))
	if g8 == 0 {
		goto bQ
	}
	op = m.T0[g8].(func(*base.Module, int32, int32) int32)(m, aj, g7)
	a = m.M
	ak = op
bR:
	if ak != 0 {
		goto bS
	}
	aQ = 0
	mD = aQ
	mE = 2437
	mF = aj
	mG = aQ
	mH = aQ
	mI = aQ
	mJ = aQ
	mK = aQ
	mL = aQ
bT:
	dV = 0
	mM = mD
	mN = mE
	mO = mF
	mP = dV
	mQ = mG
	mR = mH
	mS = mI
	mT = dV
	mU = dV
	mV = dV
	mW = mJ
	mX = mK
	mY = mL
bU:
	mZ = 0
	dW = mZ
	dX = mM
	dY = mN
	dZ = mO
	d0 = mP
	d1 = mQ
	d2 = mR
	d3 = mS
	d4 = mZ
	d5 = mT
	d6 = mU
	d7 = mV
	d8 = mW
	d9 = mX
	ea = mY
k:
	m0 = 0
	f7 = dW
	f8 = dX
	f9 = g
	ga = e
	gb = dY
	cI = dZ
	gc = d0
	gd = d1
	ge = d2
	gf = d3
	gg = m0
	gh = d4
	gi = d5
	gj = d6
	gk = d7
	gl = d8
	gm = d9
	gn = ea
	gp = m0
W:
	nn = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < nn {
		goto X
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = no
	if no != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
X:
	gq = b
	gr = f7
	gs = f8
	gt = f9
	gu = ga
	gv = gb
	gw = gc
	gx = gd
	gy = ge
	gz = gf
	gA = gg
	gB = gh
	gC = gi
	gD = gj
	gE = gk
	gF = gl
	gG = gm
	gH = gn
	gI = gp
bV:
	if gB == 0 {
		cJ = gq
		cK = gr
		cL = gs
		cM = gt
		cN = gu
		cO = gv
		cP = gw
		cQ = gx
		cR = gy
		cS = gz
		a4 = gA
		cT = gC
		cU = gD
		cV = gE
		cW = gF
		cX = gG
		cY = gH
		cZ = gI
		goto l
	}
	bm = gq
	bn = gr
	bo = gs
	bp = gt
	bq = gu
	br = gv
	bs = gw
	bt = gx
	bu = gy
	bv = gz
	bw = gA
	bx = gB
	by = gC
	bz = gD
	bA = gE
	bB = gF
	bC = gG
	bD = gH
	bE = gI
m:
	np = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < np {
		cJ = bm
		cK = bn
		cL = bo
		cM = bp
		cN = bq
		cO = br
		cP = bs
		cQ = bt
		cR = bu
		cS = bv
		a4 = bw
		cT = by
		cU = bz
		cV = bA
		cW = bB
		cX = bC
		cY = bD
		cZ = bE
		goto l
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = nq
	if nq != 0 {
		cJ = bm
		cK = bn
		cL = bo
		cM = bp
		cN = bq
		cO = br
		cP = bs
		cQ = bt
		cR = bu
		cS = bv
		a4 = bw
		cT = by
		cU = bz
		cV = bA
		cW = bB
		cX = bC
		cY = bD
		cZ = bE
		goto l
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
	cJ = bm
	cK = bn
	cL = bo
	cM = bp
	cN = bq
	cO = br
	cP = bs
	cQ = bt
	cR = bu
	cS = bv
	a4 = bw
	cT = by
	cU = bz
	cV = bA
	cW = bB
	cX = bC
	cY = bD
	cZ = bE
l:
	if a4 == 0 {
		goto n
	}
	nr = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < nr {
		goto n
	}
	ns = nr + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = ns
	if ns != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
n:
	if cZ == 0 {
		q = cJ
		r = cK
		s = cL
		t = cM
		u = cN
		v = cO
		w = cP
		x = cQ
		y = cR
		z = cS
		A = cT
		B = cU
		C = cV
		D = cW
		E = cX
		F = cY
		goto a
	}
	c0 = cJ
	c1 = cK
	c2 = cL
	c3 = cM
	c4 = cN
	c5 = cO
	c6 = cP
	c7 = cQ
	c8 = cR
	c9 = cS
	da = cT
	db = cU
	dc = cV
	dd = cW
	de = cX
	df = cY
	dg = cZ
Y:
	nt = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < nt {
		q = c0
		r = c1
		s = c2
		t = c3
		u = c4
		v = c5
		w = c6
		x = c7
		y = c8
		z = c9
		A = da
		B = db
		C = dc
		D = dd
		E = de
		F = df
		goto a
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = nu
	if nu != 0 {
		q = c0
		r = c1
		s = c2
		t = c3
		u = c4
		v = c5
		w = c6
		x = c7
		y = c8
		z = c9
		A = da
		B = db
		C = dc
		D = dd
		E = de
		F = df
		goto a
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
	q = c0
	r = c1
	s = c2
	t = c3
	u = c4
	v = c5
	w = c6
	x = c7
	y = c8
	z = c9
	A = da
	B = db
	C = dc
	D = dd
	E = de
	F = df
a:
	nv = m.G1
	Fn5516(m, nv+45141, v, nv+2659)
	a = m.M
	nw = 0
	nx = q
	dh = r
	di = s
	dj = t
	dk = u
	dl = w
	dm = x
	dn = y
	do = z
	dp = A
	dq = B
	dr = C
	ds = D
	dt = E
	du = F
bW:
	if dj == 0 {
		goto o
	}
	ny = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < ny {
		goto o
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = nz
	if nz != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
o:
	if dk == 0 {
		goto p
	}
	nA = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < nA {
		goto p
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = nB
	if nB != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
p:
	if dm == 0 {
		goto q
	}
	nC = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < nC {
		goto q
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = nD
	if nD != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
q:
	if dn == 0 {
		goto r
	}
	nE = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < nE {
		goto r
	}
	nF = nE + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = nF
	if nF != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
r:
	if do == 0 {
		goto s
	}
	nG = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < nG {
		goto s
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = nH
	if nH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
s:
	if di == 0 {
		goto t
	}
	nI = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < nI {
		goto t
	}
	nJ = nI + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = nJ
	if nJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
t:
	if du == 0 {
		goto u
	}
	nK = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < nK {
		goto u
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = nL
	if nL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
u:
	if dt == 0 {
		goto v
	}
	nM = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < nM {
		goto v
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = nN
	if nN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
v:
	if ds == 0 {
		goto w
	}
	nO = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < nO {
		goto w
	}
	nP = nO + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = nP
	if nP != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
w:
	if dr == 0 {
		goto x
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < nQ {
		goto x
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = nR
	if nR != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
x:
	if dq == 0 {
		goto y
	}
	nS = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < nS {
		goto y
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = nT
	if nT != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
y:
	if dp == 0 {
		goto z
	}
	nU = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < nU {
		goto z
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = nV
	if nV != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
z:
	if dl == 0 {
		goto A
	}
	nW = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < nW {
		goto A
	}
	nX = nW + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = nX
	if nX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
A:
	if dh == 0 {
		goto B
	}
	nY = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < nY {
		goto B
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = nZ
	if nZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
B:
	m.G0 = nx + 64
	return nw
C:
	R = 0
	q = b
	r = R
	s = R
	t = g
	u = e
	v = 2437
	w = R
	x = R
	y = R
	z = R
	A = R
	B = R
	C = R
	D = R
	E = R
	F = R
	goto a
g:
	cH = 0
	if cu == cH {
		gq = b
		gr = cH
		gs = cq
		gt = cr
		gu = cs
		gv = ct
		gw = cH
		gx = cv
		gy = cw
		gz = cx
		gA = cy
		gB = cz
		gC = cA
		gD = cB
		gE = cC
		gF = cD
		gG = cE
		gH = cF
		gI = cG
		goto bV
	}
	f7 = cH
	f8 = cq
	f9 = cr
	ga = cs
	gb = ct
	cI = cu
	gc = cH
	gd = cv
	ge = cw
	gf = cx
	gg = cy
	gh = cz
	gi = cA
	gj = cB
	gk = cC
	gl = cD
	gm = cE
	gn = cF
	gp = cG
	goto W
b:
	nl = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < nl {
		cq = ax
		cr = ay
		cs = az
		ct = aA
		cu = aB
		cv = aD
		cw = aE
		cx = aF
		cy = aG
		cz = aH
		cA = aI
		cB = aJ
		cC = aK
		cD = aL
		cE = aM
		cF = aN
		cG = aO
		goto g
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = nm
	if nm != 0 {
		cq = ax
		cr = ay
		cs = az
		ct = aA
		cu = aB
		cv = aD
		cw = aE
		cx = aF
		cy = aG
		cz = aH
		cA = aI
		cB = aJ
		cC = aK
		cD = aL
		cE = aM
		cF = aN
		cG = aO
		goto g
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	cq = ax
	cr = ay
	cs = az
	ct = aA
	cu = aB
	cv = aD
	cw = aE
	cx = aF
	cy = aG
	cz = aH
	cA = aI
	cB = aJ
	cC = aK
	cD = aL
	cE = aM
	cF = aN
	cG = aO
	goto g
Z:
	if fU == 0 {
		cq = fP
		cr = fQ
		cs = fR
		ct = fS
		cu = fT
		cv = fV
		cw = fW
		cx = fX
		cy = fY
		cz = fZ
		cA = f0
		cB = f1
		cC = f2
		cD = f3
		cE = f4
		cF = f5
		cG = f6
		goto g
	}
	ax = fP
	ay = fQ
	az = fR
	aA = fS
	aB = fT
	aC = fU
	aD = fV
	aE = fW
	aF = fX
	aG = fY
	aH = fZ
	aI = f0
	aJ = f1
	aK = f2
	aL = f3
	aM = f4
	aN = f5
	aO = f6
	goto b
d:
	nj = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < nj {
		goto aa
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = nk
	if nk != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aa:
	fP = b8
	fQ = ca
	fR = cb
	fS = cc
	fT = cd
	fU = ce
	fV = cf
	fW = cg
	fX = ch
	fY = co
	fZ = cp
	f0 = cn
	f1 = cm
	f2 = cl
	f3 = ck
	f4 = cj
	f5 = ci
	f6 = b9
	goto Z
D:
	G = 0
	if eb == G {
		fP = G
		fQ = ec
		fR = ed
		fS = ee
		fT = ef
		fU = eg
		fV = eh
		fW = ei
		fX = G
		fY = ej
		fZ = ek
		f0 = G
		f1 = G
		f2 = G
		f3 = G
		f4 = G
		f5 = G
		f6 = G
		goto Z
	}
	b8 = G
	a3 = eb
	b9 = G
	ca = ec
	cb = ed
	cc = ee
	cd = ef
	ce = eg
	cf = eh
	cg = ei
	ch = G
	ci = G
	cj = G
	ck = G
	cl = G
	cm = G
	cn = G
	co = ej
	cp = ek
	goto d
c:
	Fn5484(m, bj)
	a = m.M
	eb = bi
	ec = g
	ed = e
	ee = 2439
	ef = bk
	eg = p
	eh = T
	ei = 0
	ej = aR
	ek = bl
	goto D
ab:
	bi = 0
	bj = a1
	bk = ni
	bl = J
	goto c
e:
	bi = b6
	bj = a1
	bk = b7
	bl = J
	goto c
E:
	nh = 0
	b8 = fy
	a3 = fz
	b9 = nh
	ca = fA
	cb = fB
	cc = fC
	cd = fD
	ce = fE
	cf = fF
	cg = fG
	ch = fH
	ci = fI
	cj = fJ
	ck = fK
	cl = fL
	cm = fM
	cn = fN
	co = nh
	cp = fO
	goto d
ac:
	fy = m1
	fz = m2
	fA = m3
	fB = m4
	fC = m5
	fD = m6
	fE = m7
	fF = m8
	fG = m9
	fH = na
	fI = nb
	fJ = nc
	fK = nd
	fL = ne
	fM = nf
	fN = ng
	fO = 0
	goto E
F:
	I = 0
	q = b
	r = eo
	s = I
	t = I
	u = I
	v = ep
	w = I
	x = I
	y = I
	z = I
	A = I
	B = I
	C = I
	D = I
	E = I
	F = I
	goto a
bX:
	ob = *(*int32)(unsafe.Add(a, uint32(L)+4))
	em = *(*int32)(unsafe.Add(a, uint32(ob)+112))
	bG = m.T0[em].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	if bG != 0 {
		goto bY
	}
	gY = 0
bZ:
	gZ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gZ {
		goto ad
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = g0
	if g0 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ad:
	oe = Fn5676(m)
	a = m.M
	if oe != 0 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gY
	g1 = m.G1
	if bG != 0 {
		goto b1
	}
	g2 = 21106
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g1 + g2
	of = m.G26
	og = *(*int32)(unsafe.Add(a, uint32(of)))
	oh = m.Env.PyErr_Format(m, og, g1+41674, b+32)
	a = m.M
b0:
	aP = 0
	eb = bG
	ec = aP
	ed = aP
	ee = 2436
	ef = aP
	eg = aP
	eh = aP
	ei = aP
	ej = 0
	ek = aP
	goto D
ae:
	eo = 0
	ep = 2436
	goto F
bN:
	L = m.Env.PyObject_GetIter(m, l1)
	a = m.M
	if L != 0 {
		goto bX
	}
	goto ae
b3:
	dx = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	gT = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < gT {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = gT + 1
b4:
	dy = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	gU = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < gU {
		g = dx
		e = dy
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = gU + 1
	g = dx
	e = dy
	goto f
U:
	if bF < 3 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	n4 = m.G1
	n5 = m.G26
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	n7 = m.Env.PyErr_Format(m, n6, n4+104471, b)
	a = m.M
	goto ae
bM:
	gP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if gP == 2 {
		goto b3
	}
	bF = gP
	goto U
b5:
	el = 0
	gQ = 2436
	if bF < el {
		eo = el
		ep = gQ
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bF
	gR = m.G1
	if bF == 1 {
		goto b6
	}
	gS = 21106
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gR + gS
	n8 = m.G26
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	oa = m.Env.PyErr_Format(m, n9, gR+41674, b+16)
	a = m.M
	eo = el
	ep = gQ
	goto F
b6:
	gS = 104795
	goto b7
bY:
	en = m.T0[em].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	if en == 0 {
		gY = 1
		goto bZ
	}
	gV = 0
	oc = m.T0[em].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	od = Fn5680(m, oc, 2)
	a = m.M
	if !(gV <= od) {
		S = 0
		m1 = S
		m2 = bG
		m3 = gV
		m4 = S
		m5 = 2436
		m6 = L
		m7 = en
		m8 = S
		m9 = S
		na = S
		nb = S
		nc = S
		nd = S
		ne = S
		nf = S
		ng = S
		goto ac
	}
	gW = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gW {
		goto af
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gX
	if gX != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
af:
	g = bG
	e = en
	goto f
b1:
	g2 = 104795
	goto b2
bP:
	g5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g5 == 0 {
		goto b8
	}
	ok = m.G17
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	om = m.Env.PyErr_GivenExceptionMatches(m, g5, ol)
	a = m.M
	if om == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b8:
	g6 = Fn5519(m, eq)
	a = m.M
	if g6 == 0 {
		goto C
	}
	aj = g6
	goto V
bQ:
	oq = m.Env.PyObject_GetAttr(m, aj, g7)
	a = m.M
	ak = oq
	goto bR
bS:
	g9 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < g9 {
		goto ag
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ha
	if ha != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ag:
	or = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	os = m.G22
	if or == os {
		goto b9
	}
	bI = ak
	a5 = 0
	hf = b + 52
	hg = -2147483646
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	ot = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ou
	T = Fn5509(m, bI, hf, hg)
	a = m.M
	if a5 == 0 {
		goto G
	}
	hh = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < hh {
		goto G
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = hi
	if hi != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
G:
	hj = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < hj {
		goto ah
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = hk
	if hk != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
ah:
	if T == 0 {
		goto C
	}
	aR = 0
	p = m.Env.PyList_New(m, aR)
	a = m.M
	if p == aR {
		bi = aR
		bj = aR
		bk = aR
		bl = aR
		goto c
	}
	hl = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ov = m.G37
	if hl == ov {
		goto cb
	}
	ow = m.G32
	if hl != ow {
		goto cc
	}
cb:
	hm = 0
	hn = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < hn {
		et = hm
		dB = hm
		J = T
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = hn + 1
	ho = 0
	et = ho
	dB = ho
	J = T
ai:
	eu = b + 52
	dC = b + 44
	ac = 0
	aS = et
cd:
	if dB != 0 {
		goto ce
	}
	oy = *(*int32)(unsafe.Add(a, uint32(J)+4))
	oz = m.G37
	hq = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if oy != oz {
		goto cf
	}
	if hq <= aS {
		goto h
	}
	oA = *(*int32)(unsafe.Add(a, uint32(J)+12))
	ev = *(*int32)(unsafe.Add(a, uint32(oA+aS<<2)))
	hr = *(*int32)(unsafe.Add(a, uint32(ev)))
	if hr < 1073741824 {
		ht = hr
		ex = ev
		goto aj
	}
	ey = ev
ak:
	a1 = ey
	mn = aS + 1
cg:
	if ac == 0 {
		goto H
	}
	mo = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < mo {
		goto H
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = mp
	if mp != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
H:
	sb = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(sb)+uint32(_consts[68])))
	sc = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	mr = *(*int32)(unsafe.Add(a, uint32(sc)+72))
	if mr == 0 {
		goto ch
	}
	sd = m.T0[mr].(func(*base.Module, int32, int32) int32)(m, a1, mq)
	a = m.M
	Q = sd
ci:
	dT = 0
	if Q != 0 {
		goto cj
	}
	ni = dT
	goto ab
b9:
	er = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	es = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	hb = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < hb {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = hb + 1
ck:
	hc = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < hc {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(er))) = hc + 1
cl:
	hd = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hd {
		goto al
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = he
	if he != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
al:
	bI = er
	a5 = es
	hf = b + 48
	hg = 3
	goto ca
cc:
	bJ = 0
	dz = m.Env.PyObject_GetIter(m, T)
	a = m.M
	if dz == bJ {
		bi = bJ
		bj = bJ
		bk = bJ
		bl = bJ
		goto c
	}
	dA = 0
	ox = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	hp = *(*int32)(unsafe.Add(a, uint32(ox)+112))
	if hp == dA {
		bi = dA
		bj = dA
		bk = dA
		bl = dz
		goto c
	}
	et = -1
	dB = hp
	J = dz
	goto ai
cm:
	b6 = a2
	b7 = 0
	goto e
h:
	hx = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hx {
		goto am
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hy
	if hy != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
am:
	if ac == 0 {
		goto I
	}
	hz = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < hz {
		goto I
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = hA
	if hA != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
I:
	hB = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < hB {
		goto an
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = hC
	if hC != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
an:
	oE = m.G1
	oF = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[69])))
	h = m.Env.PyUnicode_Join(m, oF, p)
	a = m.M
	if h != 0 {
		goto cn
	}
	U = 0
	q = b
	r = U
	s = U
	t = g
	u = e
	v = 2440
	w = U
	x = p
	y = U
	z = U
	A = U
	B = U
	C = U
	D = U
	E = U
	F = U
	goto a
ce:
	hu = m.T0[dB].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	if hu != 0 {
		a1 = hu
		mn = aS
		goto cg
	}
	hv = m.Env.PyErr_Occurred(m)
	a = m.M
	if hv == 0 {
		goto h
	}
	oB = m.G27
	oC = *(*int32)(unsafe.Add(a, uint32(oB)))
	oD = Fn5540(m, hv, oC)
	a = m.M
	if oD != 0 {
		goto co
	}
	hw = 0
	bi = hw
	bj = ac
	bk = hw
	bl = J
	goto c
aj:
	*(*int32)(unsafe.Add(a, uint32(ex))) = ht + 1
	ey = ex
	goto ak
cf:
	if hq <= aS {
		goto h
	}
	ew = *(*int32)(unsafe.Add(a, uint32(J+16+aS<<2)))
	hs = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < hs {
		ey = ew
		goto ak
	}
	ht = hs
	ex = ew
	goto aj
co:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
cn:
	hD = 0
	f = m.Env.PyList_New(m, hD)
	a = m.M
	if f == 0 {
		al = 0
		q = b
		r = hD
		s = al
		t = g
		u = e
		v = 2442
		w = al
		x = p
		y = h
		z = al
		A = al
		B = al
		C = al
		D = al
		E = al
		F = al
		goto a
	}
	hE = *(*int32)(unsafe.Add(a, uint32(p)+4))
	oG = m.G37
	if hE == oG {
		goto cp
	}
	oH = m.G32
	if hE != oH {
		goto cq
	}
cp:
	hF = 0
	hG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hG {
		ez = hF
		dE = hF
		N = p
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = hG + 1
	hH = 0
	ez = hH
	dE = hH
	N = p
ao:
	aT = ez
	V = 0
cr:
	if dE != 0 {
		goto cs
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(N)+4))
	oK = m.G37
	hM = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if oJ != oK {
		goto ct
	}
	if hM <= aT {
		goto i
	}
	oL = *(*int32)(unsafe.Add(a, uint32(N)+12))
	eA = *(*int32)(unsafe.Add(a, uint32(oL+aT<<2)))
	hN = *(*int32)(unsafe.Add(a, uint32(eA)))
	if hN < 1073741824 {
		hP = hN
		eC = eA
		goto ap
	}
	eD = eA
aq:
	lM = aT + 1
	aw = eD
cu:
	if V == 0 {
		goto J
	}
	lN = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < lN {
		goto J
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = lO
	if lO != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
J:
	lP = m.G1
	rW = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[64])))
	fp = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[65])))
	rX = *(*int32)(unsafe.Add(a, uint32(fp)+12))
	b4 = m.Env.X_PyDict_GetItem_KnownHash(m, rW, fp, rX)
	a = m.M
	if b4 == 0 {
		goto cv
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < lQ {
		as = b4
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = lQ + 1
	as = b4
ar:
	r1 = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[70])))
	r2 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	lU = *(*int32)(unsafe.Add(a, uint32(r2)+72))
	if lU == 0 {
		goto cw
	}
	r3 = m.T0[lU].(func(*base.Module, int32, int32) int32)(m, as, lT)
	a = m.M
	at = r3
cx:
	if at != 0 {
		goto cy
	}
	dR = 0
	dS = as
	bg = aw
K:
	me = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < me {
		goto as
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = mf
	if mf != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
as:
	eb = dR
	ec = g
	ed = e
	ee = 2442
	ef = 0
	eg = f
	eh = p
	ei = h
	ej = dS
	ek = N
	goto D
at:
	au = 0
	ax = au
	ay = g
	az = e
	aA = mj
	aB = au
	aC = f
	aD = p
	aE = h
	aF = au
	aG = mk
	aH = ml
	aI = au
	aJ = au
	aK = au
	aL = au
	aM = au
	aN = au
	aO = mm
	goto b
au:
	mj = mg
	mk = 0
	ml = mh
	mm = mi
	goto at
cq:
	hI = 0
	hJ = 2442
	dD = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if dD == 0 {
		hK = 0
		mj = hJ
		mk = hK
		ml = hK
		mm = hI
		goto at
	}
	oI = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	hL = *(*int32)(unsafe.Add(a, uint32(oI)+112))
	if hL == 0 {
		mg = hJ
		mh = dD
		mi = hI
		goto au
	}
	ez = -1
	dE = hL
	N = dD
	goto ao
L:
	md = 0
	dR = md
	dS = md
	bg = fu
	goto K
cz:
	h0 = m.G1
	oR = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[64])))
	eE = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[71])))
	oS = *(*int32)(unsafe.Add(a, uint32(eE)+12))
	bK = m.Env.X_PyDict_GetItem_KnownHash(m, oR, eE, oS)
	a = m.M
	if bK == 0 {
		goto cA
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < h1 {
		ad = bK
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = h1 + 1
	ad = bK
av:
	h4 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+52))
	h6 = *(*int32)(unsafe.Add(a, uint32(h4)+56))
	if h6 == 0 {
		goto aw
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+4))
	if h7 == 0 {
		goto aw
	}
	oW = m.T0[h7].(func(*base.Module, int32, int32) int32)(m, ad, e)
	a = m.M
	d = oW
ax:
	if d != 0 {
		goto cB
	}
	W = 0
	ax = W
	ay = g
	az = e
	aA = 2445
	aB = W
	aC = ad
	aD = f
	aE = h
	aF = i
	aG = W
	aH = W
	aI = W
	aJ = W
	aK = W
	aL = W
	aM = W
	aN = W
	aO = W
	goto b
cC:
	hZ = 0
	if V == hZ {
		goto cD
	}
	fu = V
	goto L
i:
	hS = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hS {
		goto ay
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hT
	if hT != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ay:
	if V == 0 {
		goto M
	}
	hU = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hU {
		goto M
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hV
	if hV != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
M:
	hW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hW {
		goto az
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hX
	if hX != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
az:
	hY = 0
	oP = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[69])))
	i = m.Env.PyUnicode_Join(m, oQ, f)
	a = m.M
	if i != 0 {
		goto cz
	}
	am = 0
	q = b
	r = hY
	s = am
	t = g
	u = e
	v = 2443
	w = am
	x = f
	y = h
	z = am
	A = am
	B = am
	C = am
	D = am
	E = am
	F = am
	goto a
cs:
	hQ = m.T0[dE].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	if hQ != 0 {
		lM = aT
		aw = hQ
		goto cu
	}
	hR = m.Env.PyErr_Occurred(m)
	a = m.M
	if hR == 0 {
		goto i
	}
	oM = m.G27
	oN = *(*int32)(unsafe.Add(a, uint32(oM)))
	oO = Fn5540(m, hR, oN)
	a = m.M
	if oO == 0 {
		goto cC
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
ap:
	*(*int32)(unsafe.Add(a, uint32(eC))) = hP + 1
	eD = eC
	goto aq
ct:
	if hM <= aT {
		goto i
	}
	eB = *(*int32)(unsafe.Add(a, uint32(N+16+aT<<2)))
	hO = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < hO {
		eD = eB
		goto aq
	}
	hP = hO
	eC = eB
	goto ap
cD:
	mg = 2442
	mh = N
	mi = hZ
	goto au
aA:
	av = 0
	q = b
	r = hY
	s = av
	t = g
	u = e
	v = 2445
	w = av
	x = f
	y = h
	z = i
	A = av
	B = av
	C = av
	D = av
	E = av
	F = av
	goto a
cA:
	h2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h2 == 0 {
		goto cE
	}
	oT = m.G17
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	oV = m.Env.PyErr_GivenExceptionMatches(m, h2, oU)
	a = m.M
	if oV == 0 {
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cE:
	h3 = Fn5519(m, eE)
	a = m.M
	if h3 == 0 {
		goto aA
	}
	ad = h3
	goto av
aw:
	if h5 == 0 {
		goto cF
	}
	oX = *(*int32)(unsafe.Add(a, uint32(h5)+12))
	if oX != 0 {
		oY = Fn5520(m, ad, e)
		a = m.M
		d = oY
		goto ax
	}
cF:
	oZ = Fn5521(m, ad, e)
	a = m.M
	d = oZ
	goto ax
cB:
	h8 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < h8 {
		goto aB
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = h9
	if h9 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aB:
	ia = m.G1
	o0 = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[64])))
	eF = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[72])))
	o1 = *(*int32)(unsafe.Add(a, uint32(eF)+12))
	bL = m.Env.X_PyDict_GetItem_KnownHash(m, o0, eF, o1)
	a = m.M
	if bL == 0 {
		goto cG
	}
	ib = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < ib {
		ae = bL
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = ib + 1
	ae = bL
aC:
	ie = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ie {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ie + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i
	o5 = m.G1
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	ig = 0
	bM = m.Env.PyObject_VectorcallMethod(m, o6, b+48, int32(-2147483646), ig)
	a = m.M
	ih = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ih {
		goto aD
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ii
	if ii != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aD:
	if bM != 0 {
		goto cI
	}
	eG = 0
	lw = ae
	lx = 2450
	ly = ig
	lz = eG
	lA = eG
	lB = eG
cJ:
	fo = 0
	lC = lw
	lD = lx
	lE = fo
	lF = ly
	lG = lz
	lH = lA
	lI = lB
	lJ = fo
	lK = fo
cK:
	m1 = d
	m2 = lC
	m3 = g
	m4 = e
	m5 = lD
	m6 = 0
	m7 = lE
	m8 = f
	m9 = h
	na = i
	nb = lF
	nc = lG
	nd = lH
	ne = lI
	nf = lJ
	ng = lK
	goto ac
aE:
	aZ = 0
	q = b
	r = lL
	s = d
	t = g
	u = e
	v = 2450
	w = aZ
	x = f
	y = h
	z = i
	A = aZ
	B = aZ
	C = aZ
	D = aZ
	E = aZ
	F = aZ
	goto a
aF:
	lL = 0
	goto aE
cG:
	ic = m.Env.PyErr_Occurred(m)
	a = m.M
	if ic == 0 {
		goto cL
	}
	o2 = m.G17
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	o4 = m.Env.PyErr_GivenExceptionMatches(m, ic, o3)
	a = m.M
	if o4 == 0 {
		goto aF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cL:
	id = Fn5519(m, eF)
	a = m.M
	if id == 0 {
		goto aF
	}
	ae = id
	goto aC
cI:
	o7 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	o8 = m.G22
	if o7 == o8 {
		goto cM
	}
	bN = ae
	in = -2147483647
	a6 = 0
	io = eu
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a6
	j = Fn5509(m, bN, io, in)
	a = m.M
	if a6 == 0 {
		goto N
	}
	ip = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ip {
		goto N
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = iq
	if iq != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
N:
	ir = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < ir {
		goto aG
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = is
	if is != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
aG:
	it = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < it {
		goto aH
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = iu
	if iu != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
aH:
	dF = 0
	if j == dF {
		lL = dF
		goto aE
	}
	iv = m.G1
	o9 = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[64])))
	eJ = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[72])))
	pa = *(*int32)(unsafe.Add(a, uint32(eJ)+12))
	bO = m.Env.X_PyDict_GetItem_KnownHash(m, o9, eJ, pa)
	a = m.M
	if bO == 0 {
		goto cO
	}
	iw = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < iw {
		X = bO
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = iw + 1
	X = bO
aI:
	iz = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < iz {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = iz + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i
	pe = m.G1
	pf = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	iA = 0
	a7 = m.Env.PyObject_VectorcallMethod(m, pf, b+48, int32(-2147483646), iA)
	a = m.M
	iB = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < iB {
		goto aJ
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = iC
	if iC != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aJ:
	if a7 != 0 {
		goto cQ
	}
	a8 = 0
	c0 = b
	c1 = iA
	c2 = d
	c3 = g
	c4 = e
	c5 = 2451
	c6 = a8
	c7 = f
	c8 = h
	c9 = i
	da = a8
	db = a8
	dc = a8
	dd = a8
	de = a8
	df = j
	dg = X
	goto Y
cM:
	eH = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	ij = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < ij {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(eI))) = ij + 1
cR:
	ik = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < ik {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(eH))) = ik + 1
cS:
	il = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < il {
		goto aK
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = im
	if im != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aK:
	bN = eH
	in = 2
	a6 = eI
	io = b + 48
	goto cN
O:
	be = 0
	q = b
	r = fn
	s = d
	t = g
	u = e
	v = 2451
	w = be
	x = f
	y = h
	z = i
	A = be
	B = be
	C = be
	D = be
	E = be
	F = j
	goto a
cO:
	ix = m.Env.PyErr_Occurred(m)
	a = m.M
	if ix == 0 {
		goto cT
	}
	pb = m.G17
	pc = *(*int32)(unsafe.Add(a, uint32(pb)))
	pd = m.Env.PyErr_GivenExceptionMatches(m, ix, pc)
	a = m.M
	if pd == 0 {
		fn = dF
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cT:
	iy = Fn5519(m, eJ)
	a = m.M
	if iy == 0 {
		fn = dF
		goto O
	}
	X = iy
	goto aI
cQ:
	eK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	pg = m.G25
	if eK != pg {
		goto cU
	}
	iD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iD {
		aU = d
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = iD + 1
	aU = d
aL:
	iE = 2451
	ps = m.G1
	pt = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[74])))
	a9 = m.Env.PyUnicode_Concat(m, pt, aU)
	a = m.M
	if a9 != 0 {
		goto cV
	}
	iF = 0
	ls = iE
	lt = aU
	lu = iF
	lv = iF
cW:
	b3 = 0
	ax = d
	ay = g
	az = e
	aA = ls
	aB = lt
	aC = a7
	aD = f
	aE = h
	aF = i
	aG = lu
	aH = lv
	aI = b3
	aJ = b3
	aK = b3
	aL = b3
	aM = b3
	aN = j
	aO = X
	goto b
cX:
	iL = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < iL {
		goto aM
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = iM
	if iM != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aM:
	iN = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < iN {
		goto aN
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = iO
	if iO != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aN:
	pu = *(*int32)(unsafe.Add(a, uint32(X)+4))
	pv = m.G22
	if pu == pv {
		goto cY
	}
	ba = 0
	iT = -2147483647
	iU = eu
	bQ = X
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ba
	l = Fn5509(m, bQ, iU, iT)
	a = m.M
	if ba == 0 {
		goto P
	}
	iV = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < iV {
		goto P
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = iW
	if iW != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
P:
	iX = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < iX {
		goto aO
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = iY
	if iY != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
aO:
	iZ = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < iZ {
		goto aP
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = i0
	if i0 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
aP:
	eN = 0
	if l == eN {
		fn = eN
		goto O
	}
	pw = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[72])))
	an = Fn5503(m, px)
	a = m.M
	if an == 0 {
		lr = eN
		goto aQ
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < i1 {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = i1 + 1
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	i2 = 0
	py = m.G1
	pz = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[73])))
	bR = m.Env.PyObject_VectorcallMethod(m, pz, b+48, int32(-2147483646), i2)
	a = m.M
	Fn5484(m, l0)
	a = m.M
	if bR != 0 {
		goto c1
	}
	mD = d
	mE = 2452
	mF = an
	mG = f
	mH = h
	mI = i
	mJ = i2
	mK = l
	mL = j
	goto bT
aR:
	iK = 0
	ls = iI
	lt = iK
	lu = iJ
	lv = iK
	goto cW
cU:
	ph = m.G24
	if eK != ph {
		goto c2
	}
	pi = m.G24
	pj = *(*int32)(unsafe.Add(a, uint32(pi)+44))
	pk = m.T0[pj].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	dG = pk
aS:
	if dG != 0 {
		aU = dG
		goto aL
	}
	iI = 2451
	iJ = 0
	goto aR
c2:
	pl = m.G23
	if eK == pl {
		pm = m.G23
		pn = *(*int32)(unsafe.Add(a, uint32(pm)+44))
		po = m.T0[pn].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		dG = po
		goto aS
	}
	pp = m.G1
	pq = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[75])))
	pr = m.Env.PyObject_Format(m, d, pq)
	a = m.M
	dG = pr
	goto aS
cV:
	iG = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < iG {
		goto aT
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = iH
	if iH != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aT:
	bP = m.Env.PyNumber_Add(m, a7, a9)
	a = m.M
	if bP != 0 {
		goto cX
	}
	iI = iE
	iJ = a9
	goto aR
cY:
	eL = *(*int32)(unsafe.Add(a, uint32(X)+8))
	eM = *(*int32)(unsafe.Add(a, uint32(X)+12))
	iP = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < iP {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(eM))) = iP + 1
c3:
	iQ = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < iQ {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(eL))) = iQ + 1
c4:
	iR = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < iR {
		goto aU
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = iS
	if iS != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aU:
	ba = eM
	iT = 2
	iU = b + 48
	bQ = eL
	goto cZ
aQ:
	b2 = 0
	q = b
	r = lr
	s = d
	t = g
	u = e
	v = 2452
	w = b2
	x = f
	y = h
	z = i
	A = b2
	B = b2
	C = b2
	D = b2
	E = l
	F = j
	goto a
c1:
	pA = *(*int32)(unsafe.Add(a, uint32(an)+4))
	pB = m.G22
	if pA == pB {
		goto c5
	}
	eQ = 0
	bS = an
	i7 = -2147483647
	i8 = eu
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eQ
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bR
	c = Fn5509(m, bS, i8, i7)
	a = m.M
	Fn5484(m, eQ)
	a = m.M
	i9 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < i9 {
		goto aV
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = ja
	if ja != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
aV:
	jb = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < jb {
		goto aW
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = jc
	if jc != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
aW:
	eR = 0
	if c == eR {
		lr = eR
		goto aQ
	}
	pC = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[72])))
	Y = Fn5503(m, pD)
	a = m.M
	if Y == 0 {
		lq = eR
		goto aX
	}
	eS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pE = m.G25
	if eS != pE {
		goto c7
	}
	jd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jd {
		af = c
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = jd + 1
	af = c
aY:
	eT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	pQ = m.G25
	if eT != pQ {
		goto c8
	}
	je = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < je {
		ao = d
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = je + 1
	ao = d
aZ:
	p2 = m.G1
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p3
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = af
	jf = *(*int32)(unsafe.Add(a, uint32(af)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ao
	p4 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	p5 = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	jg = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	jh = 25
	ji = 31
	jj = 2
	jk = 7
	bT = Fn5688(m, b+48, 3, p4+p5+1, jg<<(uint(jh)%32)>>(uint(ji)%32)+int32(uint32(jg)>>(uint(jj)%32))&jk|(jf<<(uint(jh)%32)>>(uint(ji)%32)+int32(uint32(jf)>>(uint(jj)%32))&jk))
	a = m.M
	if bT != 0 {
		goto c9
	}
	bb = 0
	b8 = d
	a3 = Y
	b9 = af
	ca = g
	cb = e
	cc = 2453
	cd = bb
	ce = bb
	cf = f
	cg = h
	ch = i
	ci = j
	cj = l
	ck = c
	cl = bb
	cm = bb
	cn = bb
	co = ao
	cp = bb
	goto d
c5:
	eO = *(*int32)(unsafe.Add(a, uint32(an)+8))
	eP = *(*int32)(unsafe.Add(a, uint32(an)+12))
	i3 = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < i3 {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(eP))) = i3 + 1
da:
	i4 = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < i4 {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(eO))) = i4 + 1
db:
	i5 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < i5 {
		goto a0
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = i6
	if i6 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
a0:
	eQ = eP
	bS = eO
	i7 = 2
	i8 = b + 48
	goto c6
aX:
	dP = 0
	q = b
	r = lq
	s = d
	t = g
	u = e
	v = 2453
	w = dP
	x = f
	y = h
	z = i
	A = dP
	B = dP
	C = dP
	D = c
	E = l
	F = j
	goto a
c7:
	pF = m.G24
	if eS != pF {
		goto dc
	}
	pG = m.G24
	pH = *(*int32)(unsafe.Add(a, uint32(pG)+44))
	pI = m.T0[pH].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	dH = pI
a1:
	if dH != 0 {
		af = dH
		goto aY
	}
	lw = Y
	lx = 2453
	ly = j
	lz = l
	lA = c
	lB = 0
	goto cJ
dc:
	pJ = m.G23
	if eS == pJ {
		pK = m.G23
		pL = *(*int32)(unsafe.Add(a, uint32(pK)+44))
		pM = m.T0[pL].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		dH = pM
		goto a1
	}
	pN = m.G1
	pO = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[75])))
	pP = m.Env.PyObject_Format(m, c, pO)
	a = m.M
	dH = pP
	goto a1
c8:
	pR = m.G24
	if eT != pR {
		goto dd
	}
	pS = m.G24
	pT = *(*int32)(unsafe.Add(a, uint32(pS)+44))
	pU = m.T0[pT].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	dI = pU
a2:
	if dI != 0 {
		ao = dI
		goto aZ
	}
	aV = 0
	b8 = d
	a3 = Y
	b9 = af
	ca = g
	cb = e
	cc = 2453
	cd = aV
	ce = aV
	cf = f
	cg = h
	ch = i
	ci = j
	cj = l
	ck = c
	cl = aV
	cm = aV
	cn = aV
	co = aV
	cp = aV
	goto d
dd:
	pV = m.G23
	if eT == pV {
		pW = m.G23
		pX = *(*int32)(unsafe.Add(a, uint32(pW)+44))
		pY = m.T0[pX].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		dI = pY
		goto a2
	}
	pZ = m.G1
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[75])))
	p1 = m.Env.PyObject_Format(m, d, p0)
	a = m.M
	dI = p1
	goto a2
c9:
	jl = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < jl {
		goto a3
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = jm
	if jm != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
a3:
	jn = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < jn {
		goto a4
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = jo
	if jo != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
a4:
	p6 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	p7 = m.G22
	if p6 == p7 {
		goto de
	}
	bU = Y
	eW = 0
	jt = -2147483647
	ju = dC
df:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eW
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bT
	k = Fn5509(m, bU, ju, jt)
	a = m.M
	Fn5484(m, eW)
	a = m.M
	jv = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < jv {
		goto a5
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = jw
	if jw != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
a5:
	jx = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < jx {
		goto a6
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = jy
	if jy != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
a6:
	eX = 0
	if k == eX {
		lq = eX
		goto aX
	}
	p8 = m.G1
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[72])))
	ap = Fn5503(m, p9)
	a = m.M
	if ap == 0 {
		lp = eX
		goto a7
	}
	jz = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < jz {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = jz + 1
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l0
	jA = 0
	qa = m.G1
	qb = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[73])))
	bV = m.Env.PyObject_VectorcallMethod(m, qb, b+40, int32(-2147483646), jA)
	a = m.M
	Fn5484(m, l0)
	a = m.M
	if bV != 0 {
		goto dh
	}
	bW = 0
	ax = d
	ay = g
	az = e
	aA = 2454
	aB = bW
	aC = ap
	aD = f
	aE = h
	aF = i
	aG = bW
	aH = bW
	aI = bW
	aJ = bW
	aK = k
	aL = c
	aM = l
	aN = j
	aO = jA
	goto b
de:
	eU = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	eV = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	jp = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < jp {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(eV))) = jp + 1
di:
	jq = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < jq {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(eU))) = jq + 1
dj:
	jr = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < jr {
		goto a8
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = js
	if js != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
a8:
	bU = eU
	eW = eV
	jt = 2
	ju = b + 40
	goto df
a7:
	fm = 0
	q = b
	r = lp
	s = d
	t = g
	u = e
	v = 2454
	w = fm
	x = f
	y = h
	z = i
	A = fm
	B = fm
	C = k
	D = c
	E = l
	F = j
	goto a
dh:
	qc = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	qd = m.G22
	if qc == qd {
		goto dk
	}
	e0 = 0
	bX = ap
	jF = -2147483647
	jG = dC
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bV
	o = Fn5509(m, bX, jG, jF)
	a = m.M
	Fn5484(m, e0)
	a = m.M
	jH = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < jH {
		goto a9
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = jI
	if jI != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
a9:
	jJ = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < jJ {
		goto ba
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = jK
	if jK != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
ba:
	e1 = 0
	if o == e1 {
		lp = e1
		goto a7
	}
	qe = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[76])))
	qf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jM = *(*int32)(unsafe.Add(a, uint32(qf)+72))
	if jM == 0 {
		goto dm
	}
	qg = m.T0[jM].(func(*base.Module, int32, int32) int32)(m, l0, jL)
	a = m.M
	Z = qg
dn:
	if Z == 0 {
		ln = e1
		goto bb
	}
	jN = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < jN {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = jN + 1
do:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	qi = m.G1
	qj = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Z
	dJ = 0
	e2 = m.Env.PyObject_VectorcallMethod(m, qj, b+40, int32(-2147483646), dJ)
	a = m.M
	jO = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < jO {
		goto Q
	}
	e3 = jO + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = e3
	if e3 != 0 {
		jQ = e3
		goto dp
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	jP = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < jP {
		goto Q
	}
	jQ = jP
dp:
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = jR
	if jR != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
Q:
	if e2 == 0 {
		ln = dJ
		goto bb
	}
	qk = m.G5
	if e2 != qk {
		n = e2
		goto j
	}
	ql = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[78])))
	qm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jT = *(*int32)(unsafe.Add(a, uint32(qm)+72))
	if jT == 0 {
		goto dq
	}
	qn = m.T0[jT].(func(*base.Module, int32, int32) int32)(m, l0, jS)
	a = m.M
	ag = qn
dr:
	qp = m.G5
	if ag != 0 {
		goto ds
	}
	q = b
	r = dJ
	s = d
	t = g
	u = e
	v = 2457
	w = 0
	x = f
	y = h
	z = i
	A = qp
	B = o
	C = k
	D = c
	E = l
	F = j
	goto a
dk:
	eY = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	eZ = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	jB = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < jB {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(eZ))) = jB + 1
dt:
	jC = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < jC {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(eY))) = jC + 1
du:
	jD = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < jD {
		goto bc
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = jE
	if jE != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bc:
	e0 = eZ
	bX = eY
	jF = 2
	jG = b + 40
	goto dl
dm:
	qh = m.Env.PyObject_GetAttr(m, l0, jL)
	a = m.M
	Z = qh
	goto dn
bb:
	lo = 0
	q = b
	r = ln
	s = d
	t = g
	u = e
	v = 2455
	w = lo
	x = f
	y = h
	z = i
	A = lo
	B = o
	C = k
	D = c
	E = l
	F = j
	goto a
j:
	qK = m.G1
	qL = *(*int32)(unsafe.Add(a, uint32(qK)+uint32(_consts[72])))
	aa = Fn5503(m, qL)
	a = m.M
	if aa == 0 {
		lm = dJ
		goto bd
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	qM = m.G25
	if e4 != qM {
		goto dv
	}
	km = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < km {
		ah = c
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = km + 1
	ah = c
be:
	e5 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	qY = m.G25
	if e5 != qY {
		goto dw
	}
	kn = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < kn {
		aq = n
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = kn + 1
	aq = n
bf:
	ra = m.G1
	rb = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = rb
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ah
	kp = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aq
	rc = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	rd = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	e6 = 2
	kq = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	kr = 25
	ks = 31
	kt = 7
	bY = Fn5688(m, b+48, 3, rc+rd+e6, kq<<(uint(kr)%32)>>(uint(ks)%32)+int32(uint32(kq)>>(uint(e6)%32))&kt|(kp<<(uint(kr)%32)>>(uint(ks)%32)+int32(uint32(kp)>>(uint(e6)%32))&kt))
	a = m.M
	if bY != 0 {
		goto dx
	}
	e7 = 0
	b8 = d
	a3 = aa
	b9 = e7
	ca = g
	cb = e
	cc = 2460
	cd = e7
	ce = ah
	cf = f
	cg = h
	ch = i
	ci = j
	cj = l
	ck = c
	cl = k
	cm = o
	cn = n
	co = aq
	cp = e7
	goto d
dq:
	qo = m.Env.PyObject_GetAttr(m, l0, jS)
	a = m.M
	ag = qo
	goto dr
ds:
	jU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jU {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = jU + 1
dy:
	qq = m.G5
	bc = Fn5504(m, ag, c)
	a = m.M
	if bc == 0 {
		jV = 0
		dW = jV
		dX = d
		dY = 2457
		dZ = c
		d0 = jV
		d1 = f
		d2 = h
		d3 = i
		d4 = ag
		d5 = qq
		d6 = o
		d7 = k
		d8 = c
		d9 = l
		ea = j
		goto k
	}
	qr = m.G1
	qs = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[80])))
	qt = m.G5
	bd = Fn5753(m, bc, qs, 1)
	a = m.M
	if bd == 0 {
		jW = 0
		ax = d
		ay = g
		az = e
		aA = 2457
		aB = c
		aC = bc
		aD = f
		aE = h
		aF = i
		aG = jW
		aH = ag
		aI = qt
		aJ = o
		aK = k
		aL = c
		aM = l
		aN = j
		aO = jW
		goto b
	}
	jX = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < jX {
		goto bg
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = jY
	if jY != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bg:
	jZ = 0
	qu = m.Env.PyObject_SetItem(m, ag, c, bd)
	a = m.M
	qv = m.G5
	if !(jZ <= qu) {
		fy = d
		fz = bd
		fA = g
		fB = e
		fC = 2457
		fD = c
		fE = jZ
		fF = f
		fG = h
		fH = i
		fI = j
		fJ = l
		fK = c
		fL = k
		fM = o
		fN = qv
		fO = ag
		goto E
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < j0 {
		goto bh
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = j1
	if j1 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bh:
	j2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j2 {
		goto bi
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = j3
	if j3 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bi:
	j4 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < j4 {
		goto bj
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = j5
	if j5 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bj:
	qw = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(qw)+uint32(_consts[78])))
	qx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j7 = *(*int32)(unsafe.Add(a, uint32(qx)+72))
	if j7 == 0 {
		goto dz
	}
	qy = m.T0[j7].(func(*base.Module, int32, int32) int32)(m, l0, j6)
	a = m.M
	aW = qy
dA:
	qA = m.G5
	if aW != 0 {
		goto dB
	}
	j8 = 0
	q = b
	r = j8
	s = d
	t = g
	u = e
	v = 2458
	w = j8
	x = f
	y = h
	z = i
	A = qA
	B = o
	C = k
	D = c
	E = l
	F = j
	goto a
dz:
	qz = m.Env.PyObject_GetAttr(m, l0, j6)
	a = m.M
	aW = qz
	goto dA
dB:
	qB = m.G5
	H = Fn5504(m, aW, c)
	a = m.M
	if H == 0 {
		dK = 0
		bm = b
		bn = dK
		bo = d
		bp = g
		bq = e
		br = 2458
		bs = dK
		bt = f
		bu = h
		bv = i
		bw = dK
		bx = aW
		by = qB
		bz = o
		bA = k
		bB = c
		bC = l
		bD = j
		bE = dK
		goto m
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < j9 {
		goto bk
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ka
	if ka != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bk:
	kb = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < kb {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = kb + 1
dC:
	qC = m.G5
	kc = *(*int32)(unsafe.Add(a, uint32(qC)))
	if 1073741823 < kc {
		goto bl
	}
	qD = m.G5
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(qD))) = kd
	if kd != 0 {
		goto bl
	}
	qE = m.G5
	m.Env.X_Py_Dealloc(m, qE)
	a = m.M
bl:
	qF = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[76])))
	qG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kf = *(*int32)(unsafe.Add(a, uint32(qG)+72))
	if kf == 0 {
		goto dD
	}
	qH = m.T0[kf].(func(*base.Module, int32, int32) int32)(m, l0, ke)
	a = m.M
	aX = qH
dE:
	kg = 2458
	kh = 0
	if aX != 0 {
		goto dF
	}
	mM = d
	mN = kg
	mO = H
	mP = kh
	mQ = f
	mR = h
	mS = i
	mT = H
	mU = o
	mV = k
	mW = c
	mX = l
	mY = j
	goto bU
dD:
	qI = m.Env.PyObject_GetAttr(m, l0, ke)
	a = m.M
	aX = qI
	goto dE
dF:
	qJ = m.Env.PyObject_SetItem(m, aX, o, H)
	a = m.M
	if !(0 <= qJ) {
		dW = 0
		dX = d
		dY = kg
		dZ = H
		d0 = kh
		d1 = f
		d2 = h
		d3 = i
		d4 = aX
		d5 = H
		d6 = o
		d7 = k
		d8 = c
		d9 = l
		ea = j
		goto k
	}
	ki = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ki {
		goto bm
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = kj
	if kj != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bm:
	kk = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < kk {
		n = H
		goto j
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = kl
	if kl != 0 {
		n = H
		goto j
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	n = H
	goto j
bd:
	q = b
	r = lm
	s = d
	t = g
	u = e
	v = 2460
	w = 0
	x = f
	y = h
	z = i
	A = n
	B = o
	C = k
	D = c
	E = l
	F = j
	goto a
dv:
	qN = m.G24
	if e4 != qN {
		goto dG
	}
	qO = m.G24
	qP = *(*int32)(unsafe.Add(a, uint32(qO)+44))
	qQ = m.T0[qP].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	dL = qQ
bn:
	if dL != 0 {
		ah = dL
		goto be
	}
	lC = aa
	lD = 2460
	lE = 0
	lF = j
	lG = l
	lH = c
	lI = k
	lJ = o
	lK = n
	goto cK
dG:
	qR = m.G23
	if e4 == qR {
		qS = m.G23
		qT = *(*int32)(unsafe.Add(a, uint32(qS)+44))
		qU = m.T0[qT].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		dL = qU
		goto bn
	}
	qV = m.G1
	qW = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[75])))
	qX = m.Env.PyObject_Format(m, c, qW)
	a = m.M
	dL = qX
	goto bn
dw:
	qZ = m.G24
	if e5 != qZ {
		goto dH
	}
	q0 = m.G24
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)+44))
	q2 = m.T0[q1].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	dM = q2
bo:
	if dM != 0 {
		aq = dM
		goto bf
	}
	ko = 0
	fy = d
	fz = aa
	fA = g
	fB = e
	fC = 2460
	fD = ko
	fE = ah
	fF = f
	fG = h
	fH = i
	fI = j
	fJ = l
	fK = c
	fL = k
	fM = o
	fN = n
	fO = ko
	goto E
dH:
	q3 = m.G23
	if e5 == q3 {
		q4 = m.G23
		q5 = *(*int32)(unsafe.Add(a, uint32(q4)+44))
		q6 = m.T0[q5].(func(*base.Module, int32) int32)(m, n)
		a = m.M
		dM = q6
		goto bo
	}
	q7 = m.G1
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)+uint32(_consts[75])))
	q9 = m.Env.PyObject_Format(m, n, q8)
	a = m.M
	dM = q9
	goto bo
dx:
	ku = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ku {
		goto bp
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = kv
	if kv != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bp:
	kw = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < kw {
		goto bq
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = kx
	if kx != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bq:
	re = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	rf = m.G22
	if re == rf {
		goto dI
	}
	bZ = aa
	kC = -2147483647
	fa = 0
	kD = dC
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fa
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bY
	O = Fn5509(m, bZ, kD, kC)
	a = m.M
	Fn5484(m, fa)
	a = m.M
	kE = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < kE {
		goto br
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = kF
	if kF != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
br:
	kG = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < kG {
		goto bs
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = kH
	if kH != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
bs:
	fb = 0
	if O == fb {
		lm = fb
		goto bd
	}
	rg = m.G1
	rh = *(*int32)(unsafe.Add(a, uint32(rg)+uint32(_consts[72])))
	ab = Fn5503(m, rh)
	a = m.M
	if ab == 0 {
		ll = fb
		goto bt
	}
	fc = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ri = m.G25
	if fc != ri {
		goto dK
	}
	kI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < kI {
		ai = k
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = kI + 1
	ai = k
bu:
	fd = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ru = m.G25
	if fd != ru {
		goto dL
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < kJ {
		ar = n
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = kJ + 1
	ar = n
bv:
	rG = m.G1
	rH = *(*int32)(unsafe.Add(a, uint32(rG)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = rH
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ai
	kL = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ar
	rI = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	rJ = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	fe = 2
	kM = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	kN = 25
	kO = 31
	kP = 7
	b0 = Fn5688(m, b+48, 3, rI+rJ+fe, kM<<(uint(kN)%32)>>(uint(kO)%32)+int32(uint32(kM)>>(uint(fe)%32))&kP|(kL<<(uint(kN)%32)>>(uint(kO)%32)+int32(uint32(kL)>>(uint(fe)%32))&kP))
	a = m.M
	if b0 != 0 {
		goto dM
	}
	bm = b
	bn = 0
	bo = d
	bp = g
	bq = e
	br = 2461
	bs = O
	bt = f
	bu = h
	bv = i
	bw = ar
	bx = ai
	by = n
	bz = o
	bA = k
	bB = c
	bC = l
	bD = j
	bE = ab
	goto m
dI:
	e8 = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	e9 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ky = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < ky {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(e9))) = ky + 1
dN:
	kz = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < kz {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(e8))) = kz + 1
dO:
	kA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < kA {
		goto bw
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = kB
	if kB != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bw:
	bZ = e8
	kC = 2
	fa = e9
	kD = b + 40
	goto dJ
bt:
	q = b
	r = ll
	s = d
	t = g
	u = e
	v = 2461
	w = O
	x = f
	y = h
	z = i
	A = n
	B = o
	C = k
	D = c
	E = l
	F = j
	goto a
dK:
	rj = m.G24
	if fc != rj {
		goto dP
	}
	rk = m.G24
	rl = *(*int32)(unsafe.Add(a, uint32(rk)+44))
	rm = m.T0[rl].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	dN = rm
bx:
	if dN != 0 {
		ai = dN
		goto bu
	}
	c0 = b
	c1 = 0
	c2 = d
	c3 = g
	c4 = e
	c5 = 2461
	c6 = O
	c7 = f
	c8 = h
	c9 = i
	da = n
	db = o
	dc = k
	dd = c
	de = l
	df = j
	dg = ab
	goto Y
dP:
	rn = m.G23
	if fc == rn {
		ro = m.G23
		rp = *(*int32)(unsafe.Add(a, uint32(ro)+44))
		rq = m.T0[rp].(func(*base.Module, int32) int32)(m, k)
		a = m.M
		dN = rq
		goto bx
	}
	rr = m.G1
	rs = *(*int32)(unsafe.Add(a, uint32(rr)+uint32(_consts[75])))
	rt = m.Env.PyObject_Format(m, k, rs)
	a = m.M
	dN = rt
	goto bx
dL:
	rv = m.G24
	if fd != rv {
		goto dQ
	}
	rw = m.G24
	rx = *(*int32)(unsafe.Add(a, uint32(rw)+44))
	ry = m.T0[rx].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	dO = ry
by:
	if dO != 0 {
		ar = dO
		goto bv
	}
	kK = 0
	bm = b
	bn = kK
	bo = d
	bp = g
	bq = e
	br = 2461
	bs = O
	bt = f
	bu = h
	bv = i
	bw = kK
	bx = ai
	by = n
	bz = o
	bA = k
	bB = c
	bC = l
	bD = j
	bE = ab
	goto m
dQ:
	rz = m.G23
	if fd == rz {
		rA = m.G23
		rB = *(*int32)(unsafe.Add(a, uint32(rA)+44))
		rC = m.T0[rB].(func(*base.Module, int32) int32)(m, n)
		a = m.M
		dO = rC
		goto by
	}
	rD = m.G1
	rE = *(*int32)(unsafe.Add(a, uint32(rD)+uint32(_consts[75])))
	rF = m.Env.PyObject_Format(m, n, rE)
	a = m.M
	dO = rF
	goto by
dM:
	kQ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < kQ {
		goto bz
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = kR
	if kR != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bz:
	kS = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < kS {
		goto bA
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = kT
	if kT != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bA:
	rK = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	rL = m.G22
	if rK == rL {
		goto dR
	}
	kY = -2147483647
	fh = 0
	kZ = dC
	b1 = ab
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fh
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b0
	P = Fn5509(m, b1, kZ, kY)
	a = m.M
	Fn5484(m, fh)
	a = m.M
	k0 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < k0 {
		goto bB
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = k1
	if k1 != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
bB:
	k2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < k2 {
		goto bC
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = k3
	if k3 != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
bC:
	if P != 0 {
		goto dT
	}
	ll = 0
	goto bt
dR:
	ff = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	fg = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	kU = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < kU {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(fg))) = kU + 1
dU:
	kV = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < kV {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(ff))) = kV + 1
dV:
	kW = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < kW {
		goto bD
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = kX
	if kX != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bD:
	kY = 2
	fh = fg
	kZ = b + 40
	b1 = ff
	goto dS
dT:
	K = m.Env.PyList_New(m, int32(6))
	a = m.M
	if K == 0 {
		q = b
		r = P
		s = d
		t = g
		u = e
		v = 2463
		w = O
		x = f
		y = h
		z = i
		A = n
		B = o
		C = k
		D = c
		E = l
		F = j
		goto a
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < k4 {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = k4 + 1
dW:
	k5 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(k5))) = j
	k6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < k6 {
		fi = k5
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = k6 + 1
	rM = *(*int32)(unsafe.Add(a, uint32(K)+12))
	fi = rM
dX:
	*(*int32)(unsafe.Add(a, uint32(fi)+4)) = l
	k7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k7 {
		fj = fi
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k7 + 1
	rN = *(*int32)(unsafe.Add(a, uint32(K)+12))
	fj = rN
dY:
	*(*int32)(unsafe.Add(a, uint32(fj)+8)) = c
	k8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < k8 {
		fk = fj
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = k8 + 1
	rO = *(*int32)(unsafe.Add(a, uint32(K)+12))
	fk = rO
dZ:
	*(*int32)(unsafe.Add(a, uint32(fk)+12)) = k
	k9 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < k9 {
		fl = fk
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = k9 + 1
	rP = *(*int32)(unsafe.Add(a, uint32(K)+12))
	fl = rP
d0:
	*(*int32)(unsafe.Add(a, uint32(fl)+16)) = O
	la = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < la {
		lb = fl
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = la + 1
	rQ = *(*int32)(unsafe.Add(a, uint32(K)+12))
	lb = rQ
d1:
	*(*int32)(unsafe.Add(a, uint32(lb)+20)) = P
	rR = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[81])))
	rS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ld = *(*int32)(unsafe.Add(a, uint32(rS)+72))
	if ld == 0 {
		goto d2
	}
	rT = m.T0[ld].(func(*base.Module, int32, int32) int32)(m, l0, lc)
	a = m.M
	aY = rT
d3:
	le = 2463
	lf = 0
	if aY != 0 {
		goto d4
	}
	dW = P
	dX = d
	dY = le
	dZ = K
	d0 = O
	d1 = f
	d2 = h
	d3 = i
	d4 = lf
	d5 = n
	d6 = o
	d7 = k
	d8 = c
	d9 = l
	ea = j
	goto k
d2:
	rU = m.Env.PyObject_GetAttr(m, l0, lc)
	a = m.M
	aY = rU
	goto d3
d4:
	rV = m.Env.PyObject_SetItem(m, aY, P, K)
	a = m.M
	if !(0 <= rV) {
		f7 = P
		f8 = d
		f9 = g
		ga = e
		gb = le
		cI = K
		gc = O
		gd = f
		ge = h
		gf = i
		gg = 0
		gh = lf
		gi = n
		gj = o
		gk = k
		gl = c
		gm = l
		gn = j
		gp = aY
		goto W
	}
	lg = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < lg {
		goto bE
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = lh
	if lh != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bE:
	li = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < li {
		goto bF
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = lj
	if lj != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bF:
	lk = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < lk {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = lk + 1
d5:
	nw = P
	nx = b
	dh = P
	di = d
	dj = g
	dk = e
	dl = O
	dm = f
	dn = h
	do = i
	dp = n
	dq = o
	dr = k
	ds = c
	dt = l
	du = j
	goto bW
cv:
	lR = m.Env.PyErr_Occurred(m)
	a = m.M
	if lR == 0 {
		goto d6
	}
	rY = m.G17
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)))
	r0 = m.Env.PyErr_GivenExceptionMatches(m, lR, rZ)
	a = m.M
	if r0 == 0 {
		fu = aw
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d6:
	lS = Fn5519(m, fp)
	a = m.M
	if lS == 0 {
		fu = aw
		goto L
	}
	as = lS
	goto ar
cw:
	r4 = m.Env.PyObject_GetAttr(m, as, lT)
	a = m.M
	at = r4
	goto cx
cy:
	lV = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < lV {
		goto bG
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = lW
	if lW != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bG:
	r5 = *(*int32)(unsafe.Add(a, uint32(at)+4))
	r6 = m.G22
	if r5 == r6 {
		goto d7
	}
	l3 = -2147483645
	b5 = at
	bf = 0
	l4 = b + 48 | 4
d8:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aw
	l5 = m.G1
	r7 = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r7
	r8 = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r8
	a0 = Fn5509(m, b5, l4, l3)
	a = m.M
	if bf == 0 {
		goto R
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < l6 {
		goto R
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = l7
	if l7 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
R:
	l8 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < l8 {
		goto bH
	}
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = l9
	if l9 != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
bH:
	ma = 0
	if a0 != 0 {
		goto d9
	}
	dR = 0
	dS = ma
	bg = aw
	goto K
d7:
	fq = *(*int32)(unsafe.Add(a, uint32(at)+8))
	fr = *(*int32)(unsafe.Add(a, uint32(at)+12))
	lX = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < lX {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(fr))) = lX + 1
ea:
	lY = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < lY {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(fq))) = lY + 1
eb:
	lZ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < lZ {
		goto bI
	}
	l2 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = l2
	if l2 != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bI:
	l3 = 4
	b5 = fq
	bf = fr
	l4 = b + 48
	goto d8
d9:
	r9 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	fs = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if r9 <= fs {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = fs + 1
	sa = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(sa+fs<<2))) = a0
	dQ = 0
S:
	if dQ == 0 {
		aT = lM
		V = aw
		goto cr
	}
	dR = a0
	dS = ma
	bg = aw
	goto K
ec:
	ft = m.Env.PyList_Append(m, f, a0)
	a = m.M
	mb = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < mb {
		dQ = ft
		goto S
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = mc
	if mc != 0 {
		dQ = ft
		goto S
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	dQ = ft
	goto S
ch:
	se = m.Env.PyObject_GetAttr(m, a1, mq)
	a = m.M
	Q = se
	goto ci
cj:
	sf = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(sf)+uint32(_consts[84])))
	sg = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	mt = *(*int32)(unsafe.Add(a, uint32(sg)+64))
	if mt == 0 {
		goto ed
	}
	sh = m.G1
	si = m.Env.Py_EnterRecursiveCall(m, sh+8445)
	a = m.M
	if si != 0 {
		b6 = Q
		b7 = dT
		goto e
	}
	mu = m.T0[mt].(func(*base.Module, int32, int32, int32) int32)(m, Q, ms, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if mu != 0 {
		bh = mu
		goto bJ
	}
	sj = m.Env.PyErr_Occurred(m)
	a = m.M
	if sj != 0 {
		b6 = Q
		b7 = dT
		goto e
	}
	sk = m.G1
	sl = m.G18
	sm = *(*int32)(unsafe.Add(a, uint32(sl)))
	m.Env.PyErr_SetString(m, sm, sk+40250)
	a = m.M
	b6 = Q
	b7 = dT
	goto e
bJ:
	mw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < mw {
		goto bK
	}
	mx = mw + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = mx
	if mx != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bK:
	my = 0
	a2 = Fn5647(m, bh, my, my)
	a = m.M
	if a2 != 0 {
		goto ee
	}
	ni = bh
	goto ab
ed:
	fv = 0
	mv = m.Env.PyObject_Call(m, Q, ms, fv)
	a = m.M
	if mv == fv {
		b6 = Q
		b7 = fv
		goto e
	}
	bh = mv
	goto bJ
ee:
	mz = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < mz {
		goto bL
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = mA
	if mA != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
bL:
	sn = *(*int32)(unsafe.Add(a, uint32(p)+16))
	fw = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if sn <= fw {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = fw + 1
	so = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(so+fw<<2))) = a2
	dU = 0
T:
	if dU == 0 {
		ac = a1
		aS = mn
		goto cd
	}
	goto cm
ef:
	fx = m.Env.PyList_Append(m, p, a2)
	a = m.M
	mB = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < mB {
		dU = fx
		goto T
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = mC
	if mC != 0 {
		dU = fx
		goto T
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	dU = fx
	goto T
}
func Fn7759(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eX, lW, b, du, cM, eY, dv, eZ, dw, e0, dx, e1, dy, e2, dz, e3 int32
	var dA, lX, lY, dB, e4, dC, e5, dD, e6, dE, e7, dF, e8, cN, lZ, l4 int32
	var l5, dG, l6, l7, e9, dH, fa, dI, l8, fb, fc, dJ, a6, a7, l9, ma int32
	var mb, mc, fd, fe, cO, aq, dK, dL, ff, j, fg, md, fh, fi, a8, me int32
	var mf, fj, fk, fl, fm, fn, g, fo, fp, mg, fq, mh, fr, mi, mj, au int32
	var fs, ft, fu, fv, fw, mk, ml, cP, z, mm, mn, mo, mp, mq, mr, fx int32
	var fy, dM, ms, mt, fz, mu, mv, dN, mw, mx, fA, my, fB, mz, mA, mB int32
	var mC, k, dO, cQ, bC, fC, fD, fE, mD, dP, mE, bD, fF, fG, mF, mG int32
	var mH, fH, A, mI, mJ, mK, mL, fI, fJ, fK, fL, fM, fN, dQ, fO, fP int32
	var fQ, mM, mN, dR, mO, mP, fR, mQ, mR, dS, mS, mT, fS, mU, fT, mV int32
	var mW, mX, mY, bE, fU, fV, mZ, fW, fX, fY, fZ, c, f0, m0, m1, m2 int32
	var m3, m4, f1, f2, m5, dT, m6, bF, f3, f4, m7, m8, m9, f5, f6, na int32
	var dU, nb, bG, f7, f8, nc, nd, ne, f9, cR, dV, h, dW, ga, e, gb int32
	var gc, gd, ge, dX, gf, bH, nf, cS, ng, nh, cT, gg, dY, ni, f, gh int32
	var dZ, nj, nk, nl, d, gi, nm, nn, gj, gk, gl, no, d0, np, bI, gm int32
	var gn, nq, nr, ns, gp, E, nt, gq, nu, gr, nv, nw, av, a9, nx, ny int32
	var d1, d2, gs, gt, gu, gv, aw, ba, gw, gx, nz, nA, nB, ax, gy, F int32
	var gz, gA, gB, gC, gD, gE, gF, gG, d3, gH, gI, gJ, cU, X, cV, gK int32
	var gL, nC, nD, nE, d4, gM, nF, nG, nH, bJ, nI, nJ, nK, nL, bb, bK int32
	var nM, nN, d5, d6, gN, gO, gP, gQ, gR, bc, gS, bL, gT, ay, gU, gV int32
	var gW, gX, gY, gZ, nO, nP, nQ, g0, nR, nS, g1, g2, g3, g4, g5, nT int32
	var d7, nU, bM, g6, g7, nV, nW, nX, g8, G, nY, g9, nZ, ha, n0, n1 int32
	var az, bd, n2, n3, d8, d9, hb, hc, hd, he, be, hf, aA, hg, n4, n5 int32
	var n6, aB, hh, H, hi, hj, hk, hl, hm, hn, ho, hp, ea, hq, hr, hs int32
	var ht, Y, bf, hu, hv, n7, n8, n9, eb, hw, oa, ob, oc, bN, od, oe int32
	var of, og, bg, bO, oh, oi, ec, ed, hx, hy, hz, hA, hB, ee, hC, bP int32
	var aC, hD, hE, hF, hG, oj, ok, ol, hH, om, on, hI, hJ, hK, hL, aD int32
	var ef, oo, op, Z, oq, or, bh, os, ot, eg, eh, hM, hN, hO, hP, hQ int32
	var bi, hR, cW, ou, ov, ow, aE, hS, I, hT, hU, hV, hW, hX, hY, ei int32
	var hZ, h0, h1, h2, aa, cX, h3, h4, ox, oy, oz, h5, h6, oA, oB, oC int32
	var ej, bQ, oD, oE, oF, oG, bj, bR, oH, oI, ek, el, h7, h8, h9, ia int32
	var bS, em, ib, ic, aF, id, ie, ig, ih, oJ, oK, oL, ii, oM, oN, ij int32
	var ik, il, im, ab, en, oO, oP, ac, oQ, oR, bk, oS, oT, eo, ep, in int32
	var io, ip, iq, bl, ir, is, cY, oU, oV, oW, aG, it, x, iu, iv, iw int32
	var ix, iy, iz, eq, iA, iB, iC, cZ, B, iD, iE, oX, oY, oZ, iF, iG int32
	var o0, o1, o2, er, bT, o3, o4, o5, o6, bm, bU, o7, o8, es, et, iH int32
	var iI, iJ, iK, iL, eu, iM, bV, aH, iN, iO, iP, iQ, o9, pa, pb, iR int32
	var pc, pd, iS, iT, iU, iV, c0, ev, i, ew, iW, iX, n, iY, iZ, C int32
	var ex, pe, pf, pg, v, c1, c2, c3, ey, i0, ph, pi, i1, i2, pj, pk int32
	var ar, pl, i3, pm, i4, pn, po, aI, i5, i6, i7, pp, pq, aJ, i8, i9 int32
	var pr, ps, pt, ja, pu, pv, jb, jc, jd, je, pw, px, aK, jf, py, pz int32
	var pA, jg, pB, pC, jh, ji, jj, jk, jl, jm, jn, jo, jp, jq, pD, pE int32
	var l, bW, jr, js, jt, ju, jv, jw, pF, pG, y, ez, jx, pH, pI, J int32
	var pJ, jy, pK, jz, pL, pM, ad, jA, pN, jB, pO, jC, pP, pQ, bn, bX int32
	var jD, jE, pR, pS, eA, eB, jF, jG, jH, jI, bY, jJ, eC, jK, aL, jL int32
	var jM, jN, jO, eD, eE, ae, jP, jQ, pT, pU, pV, pW, pX, pY, pZ, jR int32
	var p0, jS, eF, p1, p2, eG, eH, jT, jU, jV, jW, eI, jX, jY, bZ, aM int32
	var jZ, j0, j1, j2, j3, j4, p3, j5, p4, j6, p5, p6, j7, j8, aN, j9 int32
	var ka, kb, kc, kd, p7, p8, p9, as, ke, kf, kg, kh, ki, kj, eJ, kk int32
	var kl, km, kn, ko, kp, eK, eL, eM, eN, kq, kr, ks, kt, ku, kv, eO int32
	var c4, kw, kx, ky, kz, kA, kB, kC, kD, c5, kE, eP, kF, kG, kH, kI int32
	var b0, b1, b2, b3, kJ, kK, o, p, q, r, s, t, u, eQ, af, ag int32
	var ah, ai, aj, ak, al, am, an, ao, kL, kM, kN, bo, D, K, L, N int32
	var O, P, Q, R, S, T, U, V, kO, kP, eR, b4, b5, b6, b7, b8 int32
	var b9, ca, cb, cc, cd, ce, cf, kQ, kR, cg, ch, ci, cj, ck, cl, cm int32
	var cn, co, cp, cq, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, kS int32
	var kT, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, bp, bq, br int32
	var bs, bt, bu, bv, bw, bx, by, bz, bA, kU, kV, aO, aP, cD, aQ, cE int32
	var cF, dh, aR, cG, aS, aT, kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5 int32
	var k6, k7, k8, k9, ap, qa, qb, eS, eT, la, lb, lc, ld, cH, le, lf int32
	var bB, qc, qd, lg, cI, lh, li, lj, lk, di, ll, lm, W, ln, lo, lp int32
	var lq, eU, eV, eW, lr, aU, aV, aW, aX, aY, ls, lt, aZ, a0, a1, a2 int32
	var lu, lv, a3, a4, lw, at, w, a5, lx, ly, dj, lz, lA, dk, lB, lC int32
	var dl, lD, lE, dm, lF, lG, dn, lH, lI, cJ, do, qe, qf, qg, dp, lJ int32
	var lK, dq, lL, lM, dr, lN, lO, ds, lP, lQ, dt, lR, lS, lT, cK, cL int32
	var lU, qh, qi, qj, lV int64
	_, _, _ = l5, me, qg
	eX = 0
	lW = m.G0
	b = lW - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eX
	lU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = lU
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = lU
	du = m.G1
	qh = *(*int64)(unsafe.Add(a, uint32(du)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = qh
	qi = *(*int64)(unsafe.Add(a, uint32(du)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = qi
	qj = *(*int64)(unsafe.Add(a, uint32(du)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = qj
	if l3 == eX {
		goto Z
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cM < 0 {
		goto j
	}
	if cM == 0 {
		goto Z
	}
	eY = l1 + l2<<2
	switch l2 {
	case 0:
		goto bF
	case 1:
		goto aa
	case 2:
		goto ab
	case 3:
		goto ac
	case 4:
		goto ad
	case 5:
		goto bG
	default:
	}
bH:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	cN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cN + 40659
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cN + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cN + 21106
	lZ = m.G13
	l4 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	l5 = m.Env.PyErr_Format(m, l4, cN+104387, b)
	a = m.M
k:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if dq == 0 {
		goto p
	}
	lL = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < lL {
		goto p
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = lM
	if lM != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
p:
	dr = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if dr == 0 {
		goto q
	}
	lN = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < lN {
		goto q
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = lO
	if lO != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
q:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ds == 0 {
		goto r
	}
	lP = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < lP {
		goto r
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = lQ
	if lQ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
r:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dt == 0 {
		goto s
	}
	lR = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < lR {
		goto s
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = lS
	if lS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
s:
	lT = m.G1
	Fn7649(m, lT+40589, 208, lT+1729)
	a = m.M
	cK = 0
	cL = b
l:
	m.G0 = cL + 128
	return cK
j:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if dp == 0 {
		goto k
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < lJ {
		goto k
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = lK
	if lK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
	goto k
g:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 5
	do = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = do + 40659
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = do + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = do + 21106
	qe = m.G13
	qf = *(*int32)(unsafe.Add(a, uint32(qe)))
	qg = m.Env.PyErr_Format(m, qf, do+104387, b+32)
	a = m.M
	goto j
bI:
	cJ = a7 + 2
	goto g
bJ:
	cJ = a7 + 3
	goto g
m:
	fe = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[88])))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dK = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dL = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ff = *(*int32)(unsafe.Add(a, uint32(b)+100))
	j = *(*int32)(unsafe.Add(a, uint32(b)+96))
	fg = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[89])))
	if fg < 1 {
		goto ae
	}
	md = *(*int32)(unsafe.Add(a, uint32(cO)+16))
	if md != 20 {
		goto ae
	}
	fh = m.G1
	fi = fg + -1
	*(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[89]))) = fi
	a8 = *(*int32)(unsafe.Add(a, uint32(fh+863700+fi<<2)+1144))
	*(*int32)(unsafe.Add(a, uint32(a8)+16)) = 0
	lV = 0
	*(*int64)(unsafe.Add(a, uint32(a8)+8)) = lV
	*(*int64)(unsafe.Add(a, uint32(a8))) = lV
	me = m.Env.PyObject_Init(m, a8, cO)
	a = m.M
	m.Env.PyObject_GC_Track(m, a8)
	a = m.M
	g = a8
bK:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = dL
	fo = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < fo {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(dL))) = fo + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = dK
	fp = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < fp {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = fp + 1
bM:
	mg = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[90])))
	mh = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(mh)+72))
	if fr == 0 {
		goto bN
	}
	mi = m.T0[fr].(func(*base.Module, int32, int32) int32)(m, j, fq)
	a = m.M
	au = mi
bO:
	if au != 0 {
		goto bP
	}
	a3 = 209
	a4 = g
e:
	lw = m.G1
	Fn7649(m, lw+40589, a3, lw+1729)
	a = m.M
	at = 0
	w = b
	a5 = a4
n:
	lx = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < lx {
		goto af
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = ly
	if ly != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
af:
	dj = *(*int32)(unsafe.Add(a, uint32(w)+96))
	if dj == 0 {
		goto t
	}
	lz = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < lz {
		goto t
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = lA
	if lA != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
t:
	dk = *(*int32)(unsafe.Add(a, uint32(w)+100))
	if dk == 0 {
		goto u
	}
	lB = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < lB {
		goto u
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = lC
	if lC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
u:
	dl = *(*int32)(unsafe.Add(a, uint32(w)+104))
	if dl == 0 {
		goto v
	}
	lD = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < lD {
		goto v
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = lE
	if lE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
v:
	dm = *(*int32)(unsafe.Add(a, uint32(w)+108))
	if dm == 0 {
		goto w
	}
	lF = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < lF {
		goto w
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = lG
	if lG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
w:
	dn = *(*int32)(unsafe.Add(a, uint32(w)+112))
	if dn == 0 {
		cK = at
		cL = w
		goto l
	}
	lH = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < lH {
		cK = at
		cL = w
		goto l
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = lI
	if lI != 0 {
		cK = at
		cL = w
		goto l
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
	cK = at
	cL = w
	goto l
ag:
	e9 = (1 - l2) & 3
	if e9 == 0 {
		dJ = l2
		goto bQ
	}
	dH = b + 96 + l2<<2
	fa = e9
	dI = l2
bR:
	l8 = *(*int32)(unsafe.Add(a, uint32(dH)))
	if l8 == 0 {
		cJ = dI
		goto g
	}
	fb = dI + 1
	fc = fa + -1
	if fc != 0 {
		dH = dH + 4
		fa = fc
		dI = fb
		goto bR
	}
	dJ = fb
bQ:
	if uint32(l2+-2) < 3 {
		goto m
	}
	a6 = b + 96 + dJ<<2
	a7 = dJ
bS:
	l9 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if l9 == 0 {
		cJ = a7
		goto g
	}
	ma = *(*int32)(unsafe.Add(a, uint32(a6+4)))
	if ma != 0 {
		goto bT
	}
	cJ = a7 + 1
	goto g
bF:
	dG = 0
	l6 = m.G1
	l7 = Fn7715(m, l3, eY, b+64, dG, b+96, l2, cM, l6+40659, dG)
	a = m.M
	if l7 < dG {
		goto j
	}
	goto ag
Z:
	if l2 != 5 {
		goto bH
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l1)))
	e4 = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < e4 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = e4 + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < e5 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = e5 + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e6 = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < e6 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = e6 + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e7 = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < e7 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(dE))) = e7 + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	e8 = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < e8 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = e8 + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dF
	goto m
aa:
	dz = *(*int32)(unsafe.Add(a, uint32(l1)))
	e3 = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < e3 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = e3 + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dz
	dA = 0
	lX = m.G1
	lY = Fn7715(m, l3, eY, b+64, dA, b+96, l2, cM, lX+40659, dA)
	a = m.M
	if lY < dA {
		goto j
	}
	if 4 < uint32(l2) {
		goto m
	}
	goto ag
ab:
	dy = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < e2 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = e2 + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dy
	goto aa
ac:
	dx = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e1 = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < e1 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = e1 + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dx
	goto ab
ad:
	dw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e0 = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < e0 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = e0 + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dw
	goto ac
bG:
	dv = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	eZ = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < eZ {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = eZ + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dv
	goto ad
bT:
	mb = *(*int32)(unsafe.Add(a, uint32(a6+8)))
	if mb == 0 {
		goto bI
	}
	mc = *(*int32)(unsafe.Add(a, uint32(a6+12)))
	if mc == 0 {
		goto bJ
	}
	fd = a7 + 4
	if fd != 5 {
		a6 = a6 + 16
		a7 = fd
		goto bS
	}
	goto m
ae:
	mf = *(*int32)(unsafe.Add(a, uint32(cO)+152))
	fj = m.T0[mf].(func(*base.Module, int32, int32) int32)(m, cO, 0)
	a = m.M
	if fj != 0 {
		g = fj
		goto bK
	}
	fk = 208
	fl = m.G5
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < fm {
		a3 = fk
		a4 = fl
		goto e
	}
	fn = m.G5
	*(*int32)(unsafe.Add(a, uint32(fn))) = fm + 1
	a3 = fk
	a4 = fn
	goto e
bN:
	mj = m.Env.PyObject_GetAttr(m, j, fq)
	a = m.M
	au = mj
	goto bO
bP:
	fs = m.Env.PyObject_Size(m, au)
	a = m.M
	if fs != -1 {
		goto b4
	}
	ft = 0
	fK = au
	fL = ft
	fM = 209
	fN = ft
b5:
	dQ = 0
	o = fK
	p = dQ
	q = fL
	r = fM
	s = fN
	t = dQ
	u = dQ
a:
	eQ = 0
	af = o
	ag = eQ
	ah = eQ
	ai = p
	aj = q
	ak = r
	al = s
	am = t
	an = u
	ao = eQ
c:
	kL = 0
	D = af
	K = ag
	L = kL
	N = ah
	O = ai
	P = aj
	Q = ak
	R = al
	S = am
	T = an
	U = ao
	V = kL
d:
	kO = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < kO {
		goto ah
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = kP
	if kP != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ah:
	eR = 0
	if R == eR {
		cg = K
		ch = L
		ci = N
		cj = O
		ck = P
		cl = Q
		cm = S
		cn = T
		co = eR
		cp = U
		cq = V
		goto x
	}
	b4 = K
	b5 = L
	b6 = N
	b7 = O
	b8 = P
	b9 = Q
	ca = R
	cb = S
	cc = T
	cd = eR
	ce = U
	cf = V
ai:
	kQ = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < kQ {
		cg = b4
		ch = b5
		ci = b6
		cj = b7
		ck = b8
		cl = b9
		cm = cb
		cn = cc
		co = cd
		cp = ce
		cq = cf
		goto x
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = kR
	if kR != 0 {
		cg = b4
		ch = b5
		ci = b6
		cj = b7
		ck = b8
		cl = b9
		cm = cb
		cn = cc
		co = cd
		cp = ce
		cq = cf
		goto x
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
	cg = b4
	ch = b5
	ci = b6
	cj = b7
	ck = b8
	cl = b9
	cm = cb
	cn = cc
	co = cd
	cp = ce
	cq = cf
x:
	if cj == 0 {
		cr = cg
		cs = ch
		ct = b
		cu = ci
		cv = g
		cw = ck
		cx = cl
		cy = cm
		cz = cn
		cA = co
		cB = cp
		cC = cq
		goto y
	}
	c6 = cg
	c7 = ch
	c8 = ci
	c9 = cj
	da = ck
	db = cl
	dc = cm
	dd = cn
	de = co
	df = cp
	dg = cq
b6:
	kS = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < kS {
		cr = c6
		cs = c7
		ct = b
		cu = c8
		cv = g
		cw = da
		cx = db
		cy = dc
		cz = dd
		cA = de
		cB = df
		cC = dg
		goto y
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = kT
	if kT != 0 {
		cr = c6
		cs = c7
		ct = b
		cu = c8
		cv = g
		cw = da
		cx = db
		cy = dc
		cz = dd
		cA = de
		cB = df
		cC = dg
		goto y
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
	cr = c6
	cs = c7
	ct = b
	cu = c8
	cv = g
	cw = da
	cx = db
	cy = dc
	cz = dd
	cA = de
	cB = df
	cC = dg
y:
	if cy == 0 {
		aO = cr
		aP = cs
		cD = ct
		aQ = cu
		cE = cv
		cF = cw
		dh = cx
		aR = cz
		cG = cA
		aS = cB
		aT = cC
		goto z
	}
	bp = cr
	bq = cs
	br = ct
	bs = cu
	bt = cv
	bu = cw
	bv = cx
	bw = cy
	bx = cz
	by = cA
	bz = cB
	bA = cC
A:
	kU = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < kU {
		aO = bp
		aP = bq
		cD = br
		aQ = bs
		cE = bt
		cF = bu
		dh = bv
		aR = bx
		cG = by
		aS = bz
		aT = bA
		goto z
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = kV
	if kV != 0 {
		aO = bp
		aP = bq
		cD = br
		aQ = bs
		cE = bt
		cF = bu
		dh = bv
		aR = bx
		cG = by
		aS = bz
		aT = bA
		goto z
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	aO = bp
	aP = bq
	cD = br
	aQ = bs
	cE = bt
	cF = bu
	dh = bv
	aR = bx
	cG = by
	aS = bz
	aT = bA
z:
	if aR == 0 {
		goto B
	}
	kW = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < kW {
		goto B
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = kX
	if kX != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
B:
	if aS == 0 {
		goto C
	}
	kY = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < kY {
		goto C
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = kZ
	if kZ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
C:
	if aO == 0 {
		goto D
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < k0 {
		goto D
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = k1
	if k1 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
D:
	if aQ == 0 {
		goto E
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < k2 {
		goto E
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = k3
	if k3 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
E:
	if aP == 0 {
		goto F
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < k4 {
		goto F
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = k5
	if k5 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
F:
	if aT == 0 {
		goto G
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < k6 {
		goto G
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = k7
	if k7 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
G:
	k8 = m.G1
	Fn7649(m, k8+40589, dh, k8+1729)
	a = m.M
	k9 = 0
	if cF != 0 {
		aU = k9
		aV = cD
		aW = cE
		aX = cF
		aY = cG
		goto h
	}
	aZ = k9
	a0 = cD
	a1 = cE
	a2 = cG
H:
	if a2 == 0 {
		at = aZ
		w = a0
		a5 = a1
		goto n
	}
	lu = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < lu {
		at = aZ
		w = a0
		a5 = a1
		goto n
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = lv
	if lv != 0 {
		at = aZ
		w = a0
		a5 = a1
		goto n
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	at = aZ
	w = a0
	a5 = a1
	goto n
h:
	ls = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ls {
		aZ = aU
		a0 = aV
		a1 = aW
		a2 = aY
		goto H
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = lt
	if lt != 0 {
		aZ = aU
		a0 = aV
		a1 = aW
		a2 = aY
		goto H
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	aZ = aU
	a0 = aV
	a1 = aW
	a2 = aY
	goto H
I:
	lr = m.G1
	Fn7649(m, lr+40589, eU, lr+1729)
	a = m.M
	aU = 0
	aV = b
	aW = g
	aX = eV
	aY = eW
	goto h
aj:
	eU = lp
	eV = k
	eW = lq
	goto I
ak:
	lp = 214
	lq = 0
	goto aj
b:
	ln = m.G1
	Fn7649(m, ln+40589, W, ln+1729)
	a = m.M
	lo = 0
	aU = lo
	aV = b
	aW = g
	aX = c
	aY = lo
	goto h
J:
	qa = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	qb = m.G22
	if qa == qb {
		goto b7
	}
	cH = ap
	le = -2147483647
	lf = b + 68
	bB = 0
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bB
	qc = m.G1
	qd = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = qd
	lg = 0
	cI = Fn7646(m, cH, lf, le, lg)
	a = m.M
	if bB == lg {
		goto K
	}
	lh = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < lh {
		goto K
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = li
	if li != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
K:
	lj = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < lj {
		goto al
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = lk
	if lk != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
al:
	di = 221
	if cI == 0 {
		W = di
		goto b
	}
	Fn7730(m, cI, 0)
	a = m.M
	ll = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < ll {
		W = di
		goto b
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = lm
	if lm != 0 {
		W = di
		goto b
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
	W = di
	goto b
am:
	bo = 0
	D = f
	K = bo
	L = bo
	N = bo
	O = kM
	P = c
	Q = 226
	R = e
	S = kN
	T = bo
	U = bo
	V = bo
	goto d
an:
	fP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fP {
		goto ao
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fQ
	if fQ != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ao:
	if fO == 0 {
		goto b9
	}
	c = k
f:
	f0 = 220
	m0 = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[92])))
	m2 = m.Env.PyObject_HasAttrWithError(m, c, m1)
	a = m.M
	switch m2 + 1 {
	case 0:
		W = f0
		goto b
	case 1:
		goto ca
	default:
	}
cb:
	f2 = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[93])))
	dT = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[94])))
	m6 = *(*int32)(unsafe.Add(a, uint32(dT)+12))
	bF = m.Env.X_PyDict_GetItem_KnownHash(m, m5, dT, m6)
	a = m.M
	if bF == 0 {
		goto cc
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < f3 {
		ap = bF
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = f3 + 1
	ap = bF
	goto J
b4:
	fu = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fu {
		goto ap
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fv
	if fv != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = fs
	fw = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[95])))
	ml = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[96])))
	cP = 211
	z = m.Env.PyDict_New(m)
	a = m.M
	if z == 0 {
		a3 = cP
		a4 = g
		goto e
	}
	mm = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[97])))
	mo = m.Env.PyObject_SetItem(m, z, mn, mk)
	a = m.M
	if mo < 0 {
		goto cd
	}
	mp = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[98])))
	mr = m.Env.PyObject_SetItem(m, z, mq, ml)
	a = m.M
	if -1 < mr {
		goto ce
	}
cd:
	fx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fx {
		a3 = cP
		a4 = g
		goto e
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fy
	if fy != 0 {
		a3 = cP
		a4 = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	a3 = cP
	a4 = g
	goto e
ce:
	dM = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[99])))
	mt = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = mt
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ms
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	fz = b + 64 | 4
	mu = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[101])))
	mv = m.G8
	dN = *(*int32)(unsafe.Add(a, uint32(mv)+4))
	if mu != dN {
		goto cf
	}
	fA = 24
cg:
	my = m.G8
	fB = *(*int32)(unsafe.Add(a, uint32(my+fA)))
	if fB == 0 {
		goto aq
	}
	mz = m.G8
	mA = m.T0[fB].(func(*base.Module, int32, int32, int32, int32) int32)(m, mz, fz, -2147483645, 0)
	a = m.M
	k = mA
ch:
	dO = 0
	if k != 0 {
		goto ci
	}
	cQ = 0
	o = z
	p = cQ
	q = cQ
	r = 211
	s = cQ
	t = dO
	u = cQ
	goto a
aq:
	mB = m.G8
	mC = m.Env.PyObject_VectorcallDict(m, mB, fz, int32(-2147483645), int32(0))
	a = m.M
	k = mC
	goto ch
cf:
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(dN)+85)))
	if mw&8 == 0 {
		goto aq
	}
	mx = *(*int32)(unsafe.Add(a, uint32(dN)+28))
	fA = mx
	goto cg
ci:
	bC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bC {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bC + 1
	if bC == 1073741823 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bC
	if bC != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
L:
	fC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fC {
		goto ar
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fD
	if fD != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ar:
	fE = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[93])))
	dP = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[102])))
	mE = *(*int32)(unsafe.Add(a, uint32(dP)+12))
	bD = m.Env.X_PyDict_GetItem_KnownHash(m, mD, dP, mE)
	a = m.M
	if bD == 0 {
		goto cj
	}
	fF = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < fF {
		A = bD
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = fF + 1
	A = bD
as:
	mI = m.G12
	if A == mI {
		goto at
	}
	mJ = m.G11
	if A == mJ {
		goto at
	}
	mK = m.G5
	if A != mK {
		goto ck
	}
at:
	mL = m.G12
	fO = base.B2i32(A == mL)
	goto an
cj:
	fG = m.Env.PyErr_Occurred(m)
	a = m.M
	if fG == 0 {
		goto cl
	}
	mF = m.G17
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	mH = m.Env.PyErr_GivenExceptionMatches(m, fG, mG)
	a = m.M
	if mH == 0 {
		goto ak
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cl:
	fH = Fn7652(m, dP)
	a = m.M
	if fH == 0 {
		goto ak
	}
	A = fH
	goto as
ck:
	fI = 0
	fJ = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if fI <= fJ {
		fO = fJ
		goto an
	}
	fK = A
	fL = k
	fM = 214
	fN = fI
	goto b5
b9:
	mM = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(mM)+87)))
	if mN&32 == 0 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aq
	dR = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mO
	mP = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = mP
	fR = b + 64 | 4
	mQ = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[101])))
	mR = m.G8
	dS = *(*int32)(unsafe.Add(a, uint32(mR)+4))
	if mQ != dS {
		goto cn
	}
	fS = 24
co:
	mU = m.G8
	fT = *(*int32)(unsafe.Add(a, uint32(mU+fS)))
	if fT == 0 {
		goto au
	}
	mV = m.G8
	mW = m.T0[fT].(func(*base.Module, int32, int32, int32, int32) int32)(m, mV, fR, -2147483645, 0)
	a = m.M
	bE = mW
cp:
	if bE != 0 {
		goto cq
	}
	lp = 216
	lq = 0
	goto aj
av:
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	c = fZ
	goto f
cm:
	mZ = m.G5
	if aq != mZ {
		goto cr
	}
	c = k
	goto f
au:
	mX = m.G8
	mY = m.Env.PyObject_VectorcallDict(m, mX, fR, int32(-2147483645), int32(0))
	a = m.M
	bE = mY
	goto cp
cn:
	mS = int32(*(*uint8)(unsafe.Add(a, uint32(dS)+85)))
	if mS&8 == 0 {
		goto au
	}
	mT = *(*int32)(unsafe.Add(a, uint32(dS)+28))
	fS = mT
	goto co
cq:
	fU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fU {
		c = bE
		goto f
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fV
	if fV == 0 {
		fZ = bE
		goto av
	}
	c = bE
	goto f
cr:
	fW = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fW {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = fW + 1
cs:
	fX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fX {
		c = aq
		goto f
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fY
	if fY != 0 {
		c = aq
		goto f
	}
	fZ = aq
	goto av
ct:
	f6 = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[93])))
	dU = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[104])))
	nb = *(*int32)(unsafe.Add(a, uint32(dU)+12))
	bG = m.Env.X_PyDict_GetItem_KnownHash(m, na, dU, nb)
	a = m.M
	if bG == 0 {
		goto cu
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < f7 {
		cR = bG
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = f7 + 1
	cR = bG
aw:
	dV = 226
	h = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if h != 0 {
		goto cv
	}
	dW = 0
	o = cR
	p = dW
	q = c
	r = dV
	s = dW
	t = dO
	u = dW
	goto a
ca:
	m3 = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[105])))
	f1 = m.Env.PyObject_HasAttrWithError(m, c, m4)
	a = m.M
	if f1 == 0 {
		goto ct
	}
	if f1 == -1 {
		W = f0
		goto b
	}
	goto cb
cc:
	f4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f4 == 0 {
		goto ax
	}
	m7 = m.G17
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	m9 = m.Env.PyErr_GivenExceptionMatches(m, f4, m8)
	a = m.M
	if m9 != 0 {
		goto cw
	}
	W = 221
	goto b
ax:
	f5 = Fn7652(m, dT)
	a = m.M
	if f5 != 0 {
		ap = f5
		goto J
	}
	W = 221
	goto b
cw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ax
cu:
	f8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f8 == 0 {
		goto ay
	}
	nc = m.G17
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	ne = m.Env.PyErr_GivenExceptionMatches(m, f8, nd)
	a = m.M
	if ne != 0 {
		goto cx
	}
	W = 226
	goto b
ay:
	f9 = Fn7652(m, dU)
	a = m.M
	if f9 != 0 {
		cR = f9
		goto aw
	}
	W = 226
	goto b
cx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
cv:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = cR
	ga = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ga {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ga + 1
cy:
	e = Fn7760(m, h)
	a = m.M
	if e == 0 {
		gb = 0
		o = h
		p = h
		q = c
		r = dV
		s = gb
		t = dO
		u = gb
		goto a
	}
	gc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gc {
		goto az
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gd
	if gd != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
az:
	ge = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 <= ge {
		goto cz
	}
	dY = 0
cA:
	ni = m.G8
	if dY != 0 {
		goto cB
	}
	f = ni
cC:
	gh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gh {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = gh + 1
cD:
	dZ = m.G1
	nj = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[106])))
	nk = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[107])))
	nl = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[95])))
	d = Fn7647(m, f, e, nj, nk, nl)
	a = m.M
	if d != 0 {
		goto cE
	}
	kM = h
	kN = 0
	goto am
aA:
	kK = 0
	o = f
	p = kK
	q = c
	r = 227
	s = e
	t = d
	u = kK
	goto a
i:
	kJ = 0
	af = f
	ag = kJ
	ah = b0
	ai = b1
	aj = c
	ak = b2
	al = e
	am = d
	an = b3
	ao = kJ
	goto c
aB:
	kI = 0
	b0 = kG
	b1 = kI
	b2 = kH
	b3 = kI
	goto i
M:
	kF = 0
	af = f
	ag = kF
	ah = X
	ai = eP
	aj = c
	ak = a9
	al = e
	am = d
	an = kF
	ao = F
	goto c
o:
	kE = 0
	o = f
	p = kE
	q = c
	r = c5
	s = e
	t = d
	u = kE
	goto a
aC:
	kD = 0
	o = f
	p = kD
	q = c
	r = 234
	s = e
	t = d
	u = kD
	goto a
aD:
	kC = 0
	D = f
	K = kC
	L = kw
	N = kx
	O = ky
	P = c
	Q = kz
	R = e
	S = d
	T = kA
	U = kB
	V = kC
	goto d
N:
	c4 = 0
	D = f
	K = c4
	L = c4
	N = Y
	O = eO
	P = c
	Q = bd
	R = e
	S = d
	T = c4
	U = c4
	V = H
	goto d
aE:
	o = f
	p = ku
	q = c
	r = kv
	s = e
	t = d
	u = 0
	goto a
aF:
	b0 = kr
	b1 = ks
	b2 = kt
	b3 = 0
	goto i
O:
	kq = 0
	af = f
	ag = I
	ah = aa
	ai = eN
	aj = c
	ak = aD
	al = e
	am = d
	an = kq
	ao = kq
	goto c
P:
	D = f
	K = v
	L = eK
	N = eL
	O = eM
	P = c
	Q = 262
	R = e
	S = d
	T = C
	U = n
	V = 0
	goto d
aG:
	kp = 0
	bp = kk
	bq = kl
	br = b
	bs = km
	bt = g
	bu = c
	bv = kn
	bw = y
	bx = kp
	by = l
	bz = kp
	bA = ko
	goto A
aH:
	eJ = 0
	kk = eJ
	kl = eJ
	km = eJ
	kn = ki
	ko = kj
	goto aG
aI:
	kh = 0
	bp = kh
	bq = ke
	br = b
	bs = kf
	bt = g
	bu = c
	bv = eE
	bw = y
	bx = kh
	by = l
	bz = aL
	bA = kg
	goto A
cF:
	p7 = m.G1
	p8 = m.G13
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)))
	m.Env.PyErr_SetString(m, p9, p7+18968)
	a = m.M
	as = 0
	b4 = as
	b5 = as
	b6 = as
	b7 = h
	b8 = c
	b9 = 226
	ca = e
	cb = as
	cc = as
	cd = as
	ce = as
	cf = as
	goto ai
cz:
	dX = e + 16
	gf = ge
	bH = 0
cG:
	nf = *(*int32)(unsafe.Add(a, uint32(dX)))
	cS = *(*int32)(unsafe.Add(a, uint32(nf)+4))
	if bH != 0 {
		goto cH
	}
	cT = cS
aJ:
	gg = gf + -1
	if gg != 0 {
		dX = dX + 4
		gf = gg
		bH = cT
		goto cG
	}
	dY = cT
	goto cA
cH:
	ng = m.Env.PyType_IsSubtype(m, bH, cS)
	a = m.M
	if ng != 0 {
		cT = bH
		goto aJ
	}
	nh = m.Env.PyType_IsSubtype(m, cS, bH)
	a = m.M
	if nh == 0 {
		goto cF
	}
	cT = cS
	goto aJ
cB:
	f = dY
	goto cC
cE:
	if e == h {
		goto cI
	}
	gi = 0
	nm = m.G1
	nn = m.Env.PyDict_SetItemString(m, d, nm+79956, h)
	a = m.M
	if nn < gi {
		o = f
		p = h
		q = c
		r = dV
		s = e
		t = d
		u = gi
		goto a
	}
cI:
	gj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gj {
		goto aK
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gk
	if gk != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aK:
	gl = m.G1
	no = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[93])))
	d0 = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[108])))
	np = *(*int32)(unsafe.Add(a, uint32(d0)+12))
	bI = m.Env.X_PyDict_GetItem_KnownHash(m, no, d0, np)
	a = m.M
	if bI == 0 {
		goto cJ
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < gm {
		E = bI
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = gm + 1
	E = bI
aL:
	nt = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[109])))
	nu = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(nu)+72))
	if gr == 0 {
		goto cK
	}
	nv = m.T0[gr].(func(*base.Module, int32, int32) int32)(m, j, gq)
	a = m.M
	av = nv
cL:
	a9 = 227
	if av == 0 {
		kG = E
		kH = a9
		goto aB
	}
	nx = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ny = m.G22
	if nx == ny {
		goto cM
	}
	aw = 0
	ba = E
	gw = -2147483647
	gx = b + 64 | 4
cN:
	nz = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = nz
	nA = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = nA
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aw
	nB = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[110])))
	if ax == 0 {
		gH = aw
		gI = av
		gJ = ba
		goto cO
	}
	gy = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gy {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = gy + 1
cP:
	F = m.Env.PyObject_Vectorcall(m, ba, gx, gw, ax)
	a = m.M
	if aw == 0 {
		goto Q
	}
	gz = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < gz {
		goto Q
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = gA
	if gA != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
Q:
	gB = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gB {
		goto aM
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = gC
	if gC != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aM:
	gD = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gD {
		goto aN
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gE
	if gE != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aN:
	gF = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gF {
		goto aO
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gG
	if gG != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aO:
	if F != 0 {
		goto cQ
	}
	d3 = 0
	gH = d3
	gI = d3
	gJ = d3
cO:
	cU = 0
	D = f
	K = gH
	L = gI
	N = gJ
	O = cU
	P = c
	Q = a9
	R = e
	S = d
	T = cU
	U = cU
	V = cU
	goto d
cJ:
	gn = m.Env.PyErr_Occurred(m)
	a = m.M
	if gn == 0 {
		goto cR
	}
	nq = m.G17
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	ns = m.Env.PyErr_GivenExceptionMatches(m, gn, nr)
	a = m.M
	if ns == 0 {
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cR:
	gp = Fn7652(m, d0)
	a = m.M
	if gp == 0 {
		goto aA
	}
	E = gp
	goto aL
cK:
	nw = m.Env.PyObject_GetAttr(m, j, gq)
	a = m.M
	av = nw
	goto cL
cM:
	d1 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	gs = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < gs {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(d2))) = gs + 1
cS:
	gt = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < gt {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = gt + 1
cT:
	gu = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gu {
		goto aP
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gv
	if gv != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aP:
	aw = d2
	ba = d1
	gw = 2
	gx = b + 64
	goto cN
cQ:
	X = m.Env.PyDict_New(m)
	a = m.M
	if X == 0 {
		cV = 0
		af = f
		ag = cV
		ah = cV
		ai = cV
		aj = c
		ak = a9
		al = e
		am = d
		an = cV
		ao = F
		goto c
	}
	gK = 0
	gL = m.G1
	nC = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[111])))
	nD = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[112])))
	nE = m.Env.PyDict_SetItem(m, X, nC, nD)
	a = m.M
	if nE < gK {
		eP = gK
		goto M
	}
	d4 = 0
	gM = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[113])))
	nG = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[112])))
	nH = m.Env.PyDict_SetItem(m, X, nF, nG)
	a = m.M
	if nH < d4 {
		eP = d4
		goto M
	}
	bJ = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[114])))
	nJ = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[95])))
	nK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[93])))
	nL = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[115])))
	bb = Fn7645(m, bJ+756280, nI, g, nJ, nK, nL)
	a = m.M
	if bb == 0 {
		eP = d4
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(bb)+76)) = X
	bK = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bK {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bK + 1
	if bK == 1073741823 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bK
	if bK != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
R:
	nM = *(*int32)(unsafe.Add(a, uint32(F)+4))
	nN = m.G22
	if nM == nN {
		goto cU
	}
	gR = b + 68
	bc = 0
	gS = -2147483647
	bL = F
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bc
	gT = 0
	ay = Fn7646(m, bL, gR, gS, gT)
	a = m.M
	if bc == gT {
		goto S
	}
	gU = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gU {
		goto S
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gV
	if gV != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
S:
	gW = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gW {
		goto aQ
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gX
	if gX != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aQ:
	gY = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < gY {
		goto aR
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = gZ
	if gZ != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
aR:
	if ay == 0 {
		c5 = a9
		goto o
	}
	nO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	nP = m.G10
	nQ = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[116])))
	if nO != nP {
		goto cW
	}
	nR = m.Env.PyDict_SetItem(m, d, g0, ay)
	a = m.M
	g1 = nR
cX:
	g2 = 0
	if g1 < g2 {
		o = f
		p = ay
		q = c
		r = a9
		s = e
		t = d
		u = g2
		goto a
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < g3 {
		goto aS
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = g4
	if g4 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aS:
	g5 = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[93])))
	d7 = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[108])))
	nU = *(*int32)(unsafe.Add(a, uint32(d7)+12))
	bM = m.Env.X_PyDict_GetItem_KnownHash(m, nT, d7, nU)
	a = m.M
	if bM == 0 {
		goto cY
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < g6 {
		G = bM
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = g6 + 1
	G = bM
aT:
	nY = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[117])))
	nZ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ha = *(*int32)(unsafe.Add(a, uint32(nZ)+72))
	if ha == 0 {
		goto cZ
	}
	n0 = m.T0[ha].(func(*base.Module, int32, int32) int32)(m, j, g9)
	a = m.M
	az = n0
c0:
	bd = 234
	if az == 0 {
		kG = G
		kH = bd
		goto aB
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	n3 = m.G22
	if n2 == n3 {
		goto c1
	}
	be = G
	hf = b + 64 | 4
	aA = 0
	hg = -2147483647
c2:
	n4 = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n4
	n5 = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	n6 = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[110])))
	if aB == 0 {
		hq = az
		hr = be
		hs = aA
		goto c3
	}
	hh = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < hh {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = hh + 1
c4:
	H = m.Env.PyObject_Vectorcall(m, be, hf, hg, aB)
	a = m.M
	if aA == 0 {
		goto T
	}
	hi = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < hi {
		goto T
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = hj
	if hj != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
T:
	hk = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < hk {
		goto aU
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = hl
	if hl != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aU:
	hm = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < hm {
		goto aV
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = hn
	if hn != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aV:
	ho = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ho {
		goto aW
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = hp
	if hp != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aW:
	if H != 0 {
		goto c5
	}
	ea = 0
	hq = ea
	hr = ea
	hs = ea
c3:
	ht = 0
	kw = hq
	kx = hr
	ky = ht
	kz = bd
	kA = hs
	kB = ht
	goto aD
cU:
	d5 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	d6 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	gN = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < gN {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(d6))) = gN + 1
c6:
	gO = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < gO {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(d5))) = gO + 1
c7:
	gP = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gP {
		goto aX
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gQ
	if gQ != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aX:
	gR = b + 64
	bc = d6
	gS = 2
	bL = d5
	goto cV
cW:
	nS = m.Env.PyObject_SetItem(m, d, g0, ay)
	a = m.M
	g1 = nS
	goto cX
cY:
	g7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g7 == 0 {
		goto c8
	}
	nV = m.G17
	nW = *(*int32)(unsafe.Add(a, uint32(nV)))
	nX = m.Env.PyErr_GivenExceptionMatches(m, g7, nW)
	a = m.M
	if nX == 0 {
		goto aC
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c8:
	g8 = Fn7652(m, d7)
	a = m.M
	if g8 == 0 {
		goto aC
	}
	G = g8
	goto aT
cZ:
	n1 = m.Env.PyObject_GetAttr(m, j, g9)
	a = m.M
	az = n1
	goto c0
c1:
	d8 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	hb = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < hb {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = hb + 1
c9:
	hc = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < hc {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(d8))) = hc + 1
da:
	hd = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hd {
		goto aY
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = he
	if he != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aY:
	be = d8
	hf = b + 64
	aA = d9
	hg = 2
	goto c2
c5:
	Y = m.Env.PyDict_New(m)
	a = m.M
	if Y == 0 {
		bf = 0
		D = f
		K = bf
		L = bf
		N = bf
		O = bf
		P = c
		Q = bd
		R = e
		S = d
		T = bf
		U = bf
		V = H
		goto d
	}
	hu = 0
	hv = m.G1
	n7 = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[111])))
	n8 = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[118])))
	n9 = m.Env.PyDict_SetItem(m, Y, n7, n8)
	a = m.M
	if n9 < hu {
		eO = hu
		goto N
	}
	eb = 0
	hw = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[113])))
	ob = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[118])))
	oc = m.Env.PyDict_SetItem(m, Y, oa, ob)
	a = m.M
	if oc < eb {
		eO = eb
		goto N
	}
	bN = m.G1
	od = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[119])))
	oe = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[95])))
	of = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[93])))
	og = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[120])))
	bg = Fn7645(m, bN+756296, od, g, oe, of, og)
	a = m.M
	if bg == 0 {
		eO = eb
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(bg)+76)) = Y
	bO = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bO {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bO + 1
	if bO == 1073741823 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bO
	if bO != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
U:
	oh = *(*int32)(unsafe.Add(a, uint32(H)+4))
	oi = m.G22
	if oh == oi {
		goto db
	}
	hB = b + 68
	ee = 0
	hC = -2147483647
	bP = H
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bg
	aC = Fn7646(m, bP, hB, hC, 0)
	a = m.M
	Fn7631(m, ee)
	a = m.M
	hD = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < hD {
		goto aZ
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = hE
	if hE != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
aZ:
	hF = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hF {
		goto a0
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = hG
	if hG != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
a0:
	if aC == 0 {
		c5 = bd
		goto o
	}
	oj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ok = m.G10
	ol = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[121])))
	if oj != ok {
		goto dd
	}
	om = m.Env.PyDict_SetItem(m, d, hH, aC)
	a = m.M
	hI = om
de:
	hJ = 0
	if hI < hJ {
		o = f
		p = aC
		q = c
		r = bd
		s = e
		t = d
		u = hJ
		goto a
	}
	hK = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < hK {
		goto a1
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = hL
	if hL != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
a1:
	aD = 243
	ef = 0
	oo = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[108])))
	Z = Fn7643(m, op)
	a = m.M
	if Z == ef {
		ku = ef
		kv = aD
		goto aE
	}
	oq = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[122])))
	bh = Fn7643(m, or)
	a = m.M
	if bh == 0 {
		kr = Z
		ks = ef
		kt = aD
		goto aF
	}
	os = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	ot = m.G22
	if os == ot {
		goto df
	}
	hQ = b + 64 | 4
	bi = Z
	hR = -2147483647
	cW = 0
dg:
	ou = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ou
	ov = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ov
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cW
	ow = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[110])))
	if aE == 0 {
		hZ = bh
		h0 = bi
		h1 = cW
		goto dh
	}
	hS = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < hS {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = hS + 1
di:
	I = m.Env.PyObject_Vectorcall(m, bi, hQ, hR, aE)
	a = m.M
	Fn7631(m, cW)
	a = m.M
	hT = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < hT {
		goto a2
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = hU
	if hU != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
a2:
	hV = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < hV {
		goto a3
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = hW
	if hW != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
a3:
	hX = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < hX {
		goto a4
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = hY
	if hY != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
a4:
	if I != 0 {
		goto dj
	}
	ei = 0
	hZ = ei
	h0 = ei
	h1 = ei
dh:
	h2 = 0
	kw = hZ
	kx = h0
	ky = h2
	kz = aD
	kA = h2
	kB = h1
	goto aD
db:
	ec = *(*int32)(unsafe.Add(a, uint32(H)+8))
	ed = *(*int32)(unsafe.Add(a, uint32(H)+12))
	hx = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < hx {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(ed))) = hx + 1
dk:
	hy = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < hy {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(ec))) = hy + 1
dl:
	hz = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hz {
		goto a5
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hA
	if hA != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
a5:
	hB = b + 64
	ee = ed
	hC = 2
	bP = ec
	goto dc
dd:
	on = m.Env.PyObject_SetItem(m, d, hH, aC)
	a = m.M
	hI = on
	goto de
df:
	eg = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	hM = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < hM {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(eh))) = hM + 1
dm:
	hN = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < hN {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(eg))) = hN + 1
dn:
	hO = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hO {
		goto a6
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hP
	if hP != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
a6:
	hQ = b + 64
	bi = eg
	hR = 2
	cW = eh
	goto dg
dj:
	aa = m.Env.PyDict_New(m)
	a = m.M
	if aa == 0 {
		cX = 0
		af = f
		ag = I
		ah = cX
		ai = cX
		aj = c
		ak = aD
		al = e
		am = d
		an = cX
		ao = cX
		goto c
	}
	h3 = 0
	h4 = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[111])))
	oy = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[123])))
	oz = m.Env.PyDict_SetItem(m, aa, ox, oy)
	a = m.M
	if oz < h3 {
		eN = h3
		goto O
	}
	h5 = 0
	h6 = m.G1
	oA = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[113])))
	oB = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[124])))
	oC = m.Env.PyDict_SetItem(m, aa, oA, oB)
	a = m.M
	if oC < h5 {
		eN = h5
		goto O
	}
	ej = 0
	bQ = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[125])))
	oE = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[95])))
	oF = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[93])))
	oG = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[126])))
	bj = Fn7645(m, bQ+756312, oD, ej, oE, oF, oG)
	a = m.M
	if bj == ej {
		eN = ej
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(bj)+76)) = aa
	bR = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bR {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bR + 1
	if bR == 1073741823 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bR
	if bR != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
V:
	oH = *(*int32)(unsafe.Add(a, uint32(I)+4))
	oI = m.G22
	if oH == oI {
		goto do
	}
	bS = I
	em = 0
	ib = b + 68
	ic = -2147483647
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	aF = Fn7646(m, bS, ib, ic, 0)
	a = m.M
	Fn7631(m, em)
	a = m.M
	id = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < id {
		goto a7
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = ie
	if ie != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
a7:
	ig = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ig {
		goto a8
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = ih
	if ih != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
a8:
	if aF == 0 {
		c5 = aD
		goto o
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	oK = m.G10
	oL = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[127])))
	if oJ != oK {
		goto dq
	}
	oM = m.Env.PyDict_SetItem(m, d, ii, aF)
	a = m.M
	ij = oM
dr:
	ik = 0
	if ij < ik {
		o = f
		p = aF
		q = c
		r = aD
		s = e
		t = d
		u = ik
		goto a
	}
	il = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < il {
		goto a9
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = im
	if im != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
a9:
	ab = 252
	en = 0
	oO = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[108])))
	ac = Fn7643(m, oP)
	a = m.M
	if ac == en {
		ku = en
		kv = ab
		goto aE
	}
	oQ = m.G1
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[128])))
	bk = Fn7643(m, oR)
	a = m.M
	if bk == 0 {
		kr = ac
		ks = en
		kt = ab
		goto aF
	}
	oS = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	oT = m.G22
	if oS == oT {
		goto ds
	}
	bl = ac
	ir = b + 64 | 4
	is = -2147483647
	cY = 0
dt:
	oU = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = oU
	oV = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = oV
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cY
	oW = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[110])))
	if aG == 0 {
		iA = bk
		iB = bl
		iC = cY
		goto du
	}
	it = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < it {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = it + 1
dv:
	x = m.Env.PyObject_Vectorcall(m, bl, ir, is, aG)
	a = m.M
	Fn7631(m, cY)
	a = m.M
	iu = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < iu {
		goto ba
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = iv
	if iv != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
ba:
	iw = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < iw {
		goto bb
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ix
	if ix != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bb:
	iy = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < iy {
		goto bc
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = iz
	if iz != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bc:
	if x != 0 {
		goto dw
	}
	eq = 0
	iA = eq
	iB = eq
	iC = eq
du:
	cZ = 0
	D = f
	K = cZ
	L = iA
	N = iB
	O = cZ
	P = c
	Q = ab
	R = e
	S = d
	T = cZ
	U = cZ
	V = iC
	goto d
do:
	ek = *(*int32)(unsafe.Add(a, uint32(I)+8))
	el = *(*int32)(unsafe.Add(a, uint32(I)+12))
	h7 = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < h7 {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(el))) = h7 + 1
dx:
	h8 = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < h8 {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(ek))) = h8 + 1
dy:
	h9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < h9 {
		goto bd
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ia
	if ia != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bd:
	bS = ek
	em = el
	ib = b + 64
	ic = 2
	goto dp
dq:
	oN = m.Env.PyObject_SetItem(m, d, ii, aF)
	a = m.M
	ij = oN
	goto dr
ds:
	eo = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	ep = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	in = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < in {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(ep))) = in + 1
dz:
	io = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < io {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(eo))) = io + 1
dA:
	ip = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ip {
		goto be
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = iq
	if iq != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
be:
	bl = eo
	ir = b + 64
	is = 2
	cY = ep
	goto dt
dw:
	B = m.Env.PyDict_New(m)
	a = m.M
	if B == 0 {
		o = f
		p = 0
		q = c
		r = ab
		s = e
		t = d
		u = x
		goto a
	}
	iD = 0
	iE = m.G1
	oX = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[111])))
	oY = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[123])))
	oZ = m.Env.PyDict_SetItem(m, B, oX, oY)
	a = m.M
	if oZ < iD {
		b0 = B
		b1 = iD
		b2 = ab
		b3 = x
		goto i
	}
	iF = 0
	iG = m.G1
	o0 = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[113])))
	o1 = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[124])))
	o2 = m.Env.PyDict_SetItem(m, B, o0, o1)
	a = m.M
	if o2 < iF {
		b0 = B
		b1 = iF
		b2 = ab
		b3 = x
		goto i
	}
	er = 0
	bT = m.G1
	o3 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[129])))
	o4 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[95])))
	o5 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[93])))
	o6 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[130])))
	bm = Fn7645(m, bT+756328, o3, er, o4, o5, o6)
	a = m.M
	if bm == er {
		b0 = B
		b1 = er
		b2 = ab
		b3 = x
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(bm)+76)) = B
	bU = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bU {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bU + 1
	if bU == 1073741823 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bU
	if bU != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
W:
	o7 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	o8 = m.G22
	if o7 == o8 {
		goto dB
	}
	iL = b + 68
	eu = 0
	iM = -2147483647
	bV = x
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bm
	aH = Fn7646(m, bV, iL, iM, 0)
	a = m.M
	Fn7631(m, eu)
	a = m.M
	iN = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < iN {
		goto bf
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = iO
	if iO != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bf:
	iP = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < iP {
		goto bg
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = iQ
	if iQ != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
bg:
	if aH == 0 {
		c5 = ab
		goto o
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	pa = m.G10
	pb = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[131])))
	if o9 != pa {
		goto dD
	}
	pc = m.Env.PyDict_SetItem(m, d, iR, aH)
	a = m.M
	iS = pc
dE:
	iT = 0
	if iS < iT {
		o = f
		p = aH
		q = c
		r = ab
		s = e
		t = d
		u = iT
		goto a
	}
	iU = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < iU {
		goto bh
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = iV
	if iV != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bh:
	c0 = 261
	ev = 0
	i = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if i != 0 {
		goto dF
	}
	ew = 0
	c1 = ew
	c2 = ew
	c3 = ew
X:
	ey = 0
	D = f
	K = ey
	L = ev
	N = ey
	O = c1
	P = c
	Q = c0
	R = e
	S = d
	T = c2
	U = c3
	V = ey
	goto d
dB:
	es = *(*int32)(unsafe.Add(a, uint32(x)+8))
	et = *(*int32)(unsafe.Add(a, uint32(x)+12))
	iH = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < iH {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(et))) = iH + 1
dG:
	iI = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < iI {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = iI + 1
dH:
	iJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < iJ {
		goto bi
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = iK
	if iK != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bi:
	iL = b + 64
	eu = et
	iM = 2
	bV = es
	goto dC
dD:
	pd = m.Env.PyObject_SetItem(m, d, iR, aH)
	a = m.M
	iS = pd
	goto dE
dI:
	if n == i {
		goto dJ
	}
	i0 = 0
	ph = m.G1
	pi = m.Env.PyDict_SetItemString(m, v, ph+79956, i)
	a = m.M
	if pi < i0 {
		af = f
		ag = v
		ah = i0
		ai = i
		aj = c
		ak = c0
		al = e
		am = d
		an = C
		ao = n
		goto c
	}
dJ:
	i1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < i1 {
		goto bj
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = i2
	if i2 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bj:
	pj = m.G1
	pk = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[132])))
	ar = Fn7643(m, pk)
	a = m.M
	if ar != 0 {
		goto dK
	}
	i5 = 0
dL:
	eK = ev
	eL = 0
	eM = i5
	goto P
dF:
	iW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iW {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iW + 1
dM:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = c
	iX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < iX {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = iX + 1
dN:
	n = Fn7760(m, i)
	a = m.M
	if n == 0 {
		c1 = i
		c2 = i
		c3 = 0
		goto X
	}
	iY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < iY {
		goto bk
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = iZ
	if iZ != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bk:
	C = Fn7761(m, n)
	a = m.M
	if C == 0 {
		c1 = i
		c2 = 0
		c3 = n
		goto X
	}
	ex = m.G1
	pe = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[103])))
	pf = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[133])))
	pg = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[95])))
	v = Fn7647(m, C, n, pe, pf, pg)
	a = m.M
	if v != 0 {
		goto dI
	}
	c1 = i
	c2 = C
	c3 = n
	goto X
dO:
	i6 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < i6 {
		goto bl
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = i7
	if i7 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bl:
	pp = m.G1
	pq = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[134])))
	aJ = Fn7762(m, c, pq, aI)
	a = m.M
	if aJ != 0 {
		goto dP
	}
	eK = ev
	eL = aI
	eM = 0
	goto P
dK:
	pl = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[135])))
	pm = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	i4 = *(*int32)(unsafe.Add(a, uint32(pm)+72))
	if i4 == 0 {
		goto dQ
	}
	pn = m.T0[i4].(func(*base.Module, int32, int32) int32)(m, ar, i3)
	a = m.M
	aI = pn
dR:
	if aI != 0 {
		goto dO
	}
	i5 = ar
	goto dL
dQ:
	po = m.Env.PyObject_GetAttr(m, ar, i3)
	a = m.M
	aI = po
	goto dR
dP:
	i8 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < i8 {
		goto bm
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = i9
	if i9 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bm:
	pr = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ps = m.G10
	pt = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[134])))
	if pr != ps {
		goto dS
	}
	pu = m.Env.PyDict_SetItem(m, v, ja, aJ)
	a = m.M
	jb = pu
dT:
	jc = 0
	if jc <= jb {
		goto dU
	}
	eK = 0
	eL = jc
	eM = aJ
	goto P
dS:
	pv = m.Env.PyObject_SetItem(m, v, ja, aJ)
	a = m.M
	jb = pv
	goto dT
dU:
	jd = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < jd {
		goto bn
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = je
	if je != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bn:
	pw = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[103])))
	aK = Fn7648(m, C, px, n, v)
	a = m.M
	if aK == 0 {
		jf = 0
		af = f
		ag = v
		ah = jf
		ai = jf
		aj = c
		ak = c0
		al = e
		am = d
		an = C
		ao = n
		goto c
	}
	py = *(*int32)(unsafe.Add(a, uint32(d)+4))
	pz = m.G10
	pA = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[103])))
	if py != pz {
		goto dV
	}
	pB = m.Env.PyDict_SetItem(m, d, jg, aK)
	a = m.M
	jh = pB
dW:
	ji = 0
	if jh < ji {
		af = f
		ag = v
		ah = ji
		ai = aK
		aj = c
		ak = c0
		al = e
		am = d
		an = C
		ao = n
		goto c
	}
	jj = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < jj {
		goto bo
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = jk
	if jk != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bo:
	jl = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jl {
		goto bp
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = jm
	if jm != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bp:
	jn = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < jn {
		goto bq
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = jo
	if jo != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bq:
	jp = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < jp {
		goto br
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = jq
	if jq != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
br:
	pD = m.G1
	pE = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[106])))
	l = Fn7648(m, f, pE, e, d)
	a = m.M
	if l != 0 {
		goto dX
	}
	kM = 0
	kN = d
	goto am
dV:
	pC = m.Env.PyObject_SetItem(m, d, jg, aK)
	a = m.M
	jh = pC
	goto dW
dX:
	bW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bW {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bW + 1
	if bW == 1073741823 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bW
	if bW != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Y:
	jr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jr {
		goto bs
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = js
	if js != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bs:
	jt = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < jt {
		goto bt
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ju
	if ju != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bt:
	jv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < jv {
		goto bu
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = jw
	if jw != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bu:
	pF = m.G1
	pG = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[136])))
	y = Fn7643(m, pG)
	a = m.M
	if y == 0 {
		eU = 264
		eV = c
		eW = l
		goto I
	}
	ez = 0
	jx = 264
	pH = m.G1
	pI = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[137])))
	J = Fn7643(m, pI)
	a = m.M
	if J == ez {
		ki = jx
		kj = ez
		goto aH
	}
	pJ = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[138])))
	pK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	jz = *(*int32)(unsafe.Add(a, uint32(pK)+72))
	if jz == 0 {
		goto dY
	}
	pL = m.T0[jz].(func(*base.Module, int32, int32) int32)(m, j, jy)
	a = m.M
	ad = pL
dZ:
	if ad != 0 {
		goto d0
	}
	jA = 0
	kk = J
	kl = jA
	km = jA
	kn = jx
	ko = ez
	goto aG
dY:
	pM = m.Env.PyObject_GetAttr(m, j, jy)
	a = m.M
	ad = pM
	goto dZ
d0:
	pN = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[139])))
	pO = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	jC = *(*int32)(unsafe.Add(a, uint32(pO)+72))
	if jC == 0 {
		goto d1
	}
	pP = m.T0[jC].(func(*base.Module, int32, int32) int32)(m, ad, jB)
	a = m.M
	bn = pP
d2:
	if bn != 0 {
		goto d3
	}
	bX = 0
	c6 = J
	c7 = bX
	c8 = bX
	c9 = ad
	da = c
	db = 264
	dc = y
	dd = bX
	de = l
	df = bX
	dg = bX
	goto b6
d1:
	pQ = m.Env.PyObject_GetAttr(m, ad, jB)
	a = m.M
	bn = pQ
	goto d2
d3:
	jD = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < jD {
		goto bv
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = jE
	if jE != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bv:
	pR = *(*int32)(unsafe.Add(a, uint32(J)+4))
	pS = m.G22
	if pR == pS {
		goto d4
	}
	bY = J
	jJ = b + 68
	eC = 0
	jK = -2147483647
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bn
	aL = Fn7646(m, bY, jJ, jK, 0)
	a = m.M
	Fn7631(m, eC)
	a = m.M
	jL = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < jL {
		goto bw
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = jM
	if jM != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bw:
	jN = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < jN {
		goto bx
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = jO
	if jO != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
bx:
	eD = 0
	eE = 264
	if aL == eD {
		ki = eE
		kj = eD
		goto aH
	}
	ae = m.Env.PyDict_New(m)
	a = m.M
	if ae != 0 {
		goto d6
	}
	jP = 0
	ke = jP
	kf = jP
	kg = eD
	goto aI
d4:
	eA = *(*int32)(unsafe.Add(a, uint32(J)+8))
	eB = *(*int32)(unsafe.Add(a, uint32(J)+12))
	jF = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < jF {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(eB))) = jF + 1
d7:
	jG = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < jG {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(eA))) = jG + 1
d8:
	jH = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < jH {
		goto by
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = jI
	if jI != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
by:
	bY = eA
	jJ = b + 64
	eC = eB
	jK = 2
	goto d5
d6:
	jQ = 0
	pT = m.G1
	pU = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[140])))
	pV = m.Env.PyDict_SetItem(m, ae, pU, l)
	a = m.M
	if !(jQ <= pV) {
		ke = 0
		kf = ae
		kg = jQ
		goto aI
	}
	pW = m.G5
	if ff != pW {
		goto d9
	}
	pX = m.G1
	pY = m.G13
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)))
	m.Env.PyErr_SetString(m, pZ, pX+49899)
	a = m.M
	jS = 0
ea:
	eF = 0
	bp = ae
	bq = eF
	br = b
	bs = eF
	bt = g
	bu = c
	bv = eE
	bw = y
	bx = eF
	by = l
	bz = aL
	bA = jS
	goto A
eb:
	p1 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	p2 = m.G22
	if p1 == p2 {
		goto ec
	}
	eI = 0
	jX = -2147483647
	jY = b + 68
	bZ = y
ed:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eI
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aL
	aM = Fn7646(m, bZ, jY, jX, ae)
	a = m.M
	Fn7631(m, eI)
	a = m.M
	jZ = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < jZ {
		goto bz
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = j0
	if j0 != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bz:
	j1 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < j1 {
		goto bA
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = j2
	if j2 != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bA:
	j3 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < j3 {
		goto bB
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = j4
	if j4 != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
bB:
	if aM != 0 {
		goto ee
	}
	eU = 264
	eV = c
	eW = l
	goto I
d9:
	jR = 0
	p0 = Fn7758(m, ae, ff)
	a = m.M
	if jR <= p0 {
		goto eb
	}
	jS = jR
	goto ea
ec:
	eG = *(*int32)(unsafe.Add(a, uint32(y)+8))
	eH = *(*int32)(unsafe.Add(a, uint32(y)+12))
	jT = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < jT {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(eH))) = jT + 1
ef:
	jU = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < jU {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(eG))) = jU + 1
eg:
	jV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < jV {
		goto bC
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = jW
	if jW != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bC:
	eI = eH
	jX = 2
	jY = b + 64
	bZ = eG
	goto ed
ee:
	p3 = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[141])))
	p4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	j6 = *(*int32)(unsafe.Add(a, uint32(p4)+76))
	if j6 == 0 {
		goto eh
	}
	p5 = m.T0[j6].(func(*base.Module, int32, int32, int32) int32)(m, j, j5, aM)
	a = m.M
	j7 = p5
ei:
	j8 = 0
	if j8 <= j7 {
		goto ej
	}
	aN = 0
	b4 = aN
	b5 = aN
	b6 = aN
	b7 = aN
	b8 = c
	b9 = 264
	ca = aM
	cb = aN
	cc = aN
	cd = l
	ce = aN
	cf = j8
	goto ai
eh:
	p6 = m.Env.PyObject_SetAttr(m, j, j5, aM)
	a = m.M
	j7 = p6
	goto ei
ej:
	j9 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < j9 {
		goto bD
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ka
	if ka != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bD:
	kb = m.G5
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	if 1073741823 < kc {
		aU = kb
		aV = b
		aW = g
		aX = c
		aY = l
		goto h
	}
	kd = m.G5
	*(*int32)(unsafe.Add(a, uint32(kd))) = kc + 1
	aU = kd
	aV = b
	aW = g
	aX = c
	aY = l
	goto h
b7:
	eS = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	eT = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	la = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < la {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(eT))) = la + 1
ek:
	lb = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < lb {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(eS))) = lb + 1
el:
	lc = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < lc {
		goto bE
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ld
	if ld != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bE:
	cH = eS
	le = 2
	lf = b + 64
	bB = eT
	goto b8
}
func Fn8515(m *base.Module, l0 int32) int32 {
	a := m.M
	var hI, g, hJ, cc, hK, hL, hM, cd, ce, bi, bv, cf, cg, ch, ci, cj int32
	var ck, bw, hN, hO, hP, hQ, bx, cl, by, cm, hR, cn, bz, hS, co, hT int32
	var cp, cq, cr, cs, ct, cu, cv, bA, o, aX, cw, cx, bB, hU, hV, ak int32
	var bj, Q, hW, hX, cy, cz, hY, cA, cB, bC, aY, hZ, h0, bD, bk, bE int32
	var bF, bl, bm, bG, bn, bH, bI, h1, h2, cC, cD, bo, h3, bp, cE, cF int32
	var h4, cG, cH, h5, z, cI, h6, cJ, h7, cK, h8, cL, h9, cM, ia, cN int32
	var ib, cO, ic, cP, id, cQ, cR, cS, bJ, bq, ie, ig, ih, cT, aZ, ii int32
	var cU, ij, cV, ik, cW, il, im, cX, a0, cY, cZ, c0, c1, in, io, c2 int32
	var ip, iq, ir, is, bK, it, iu, iv, iw, bL, ix, iy, c3, iz, iA, A int32
	var bM, iB, iC, iD, iE, iF, bN, al, bO, c4, iG, iH, iI, c5, c6, c7 int32
	var iJ, c8, iK, R, c9, iL, da, am, db, iM, iN, iO, dc, dd, de, df int32
	var dg, iP, dh, iQ, S, di, iR, dj, an, dk, iS, iT, iU, dl, dm, dn int32
	var do, dp, iV, bP, iW, T, dq, iX, dr, ao, ds, iY, iZ, i0, dt, du int32
	var dv, dw, br, i1, ap, bQ, bR, dx, aq, i2, i3, i4, dy, dz, dA, dB int32
	var dC, dD, i5, dE, i6, U, dF, i7, dG, ar, dH, i8, i9, ja, dI, dJ int32
	var dK, dL, dM, jb, dN, jc, V, dO, jd, dP, as, dQ, je, jf, jg, dR int32
	var dS, dT, dU, dV, jh, bS, ji, W, dW, jj, dX, at, dY, jk, jl, jm int32
	var dZ, d0, d1, d2, au, jn, jo, jp, jq, jr, js, k, a1, d3, d4, d5 int32
	var d6, w, d7, av, d8, jt, ju, jv, d9, ea, aw, eb, jw, jx, jy, ec int32
	var ed, ax, ee, jz, jA, jB, ef, eg, ay, eh, jC, jD, jE, ei, ej, az int32
	var ek, jF, jG, jH, el, em, en, eo, ep, jI, eq, jJ, X, er, jK, es int32
	var aA, et, jL, jM, jN, eu, ev, ew, ex, ey, jO, ez, jP, Y, eA, jQ int32
	var eB, aB, eC, jR, jS, jT, eD, eE, eF, eG, eH, jU, x, jV, Z, eI int32
	var jW, eJ, aC, eK, jX, jY, jZ, eL, eM, eN, eO, eP, j0, y, eQ, eR int32
	var bs, eS, aD, eT, j1, j2, j3, eU, eV, aE, eW, j4, j5, j6, eX, eY int32
	var eZ, e0, bT, j7, j8, j9, ka, q, e1, bU, e2, kb, kc, kd, bV, e3 int32
	var ke, kf, kg, a2, kh, ki, kj, kk, B, kl, a3, e4, e5, km, kn, ko int32
	var e6, e7, r, e8, bW, e9, kp, kq, kr, bX, fa, ks, kt, ku, a4, kv int32
	var kw, kx, ky, C, kz, a5, bY, fb, kA, kB, kC, fc, fd, f, j, a6 int32
	var kD, kE, kF, kG, aa, kH, fe, kI, kJ, ff, fg, kK, kL, aF, fh, fi int32
	var kM, kN, fj, fk, fl, kO, kP, D, kQ, fm, kR, fn, kS, kT, E, fo int32
	var fp, kU, kV, aG, kW, fq, fr, fs, ft, fu, kX, kY, F, kZ, fv, k0 int32
	var fw, k1, k2, G, fx, fy, k3, k4, aH, k5, fz, fA, fB, fC, fD, k6 int32
	var k7, H, k8, fE, k9, fF, la, lb, I, fG, fH, lc, ld, aI, le, fI int32
	var fJ, fK, fL, fM, lf, lg, J, lh, fN, li, fO, lj, lk, K, fP, fQ int32
	var a7, ll, lm, ln, lo, ab, lp, lq, fR, fS, fT, fU, fV, lr, ls, ac int32
	var lt, lu, aJ, lv, fW, fX, fY, fZ, f0, lw, lx, ad, a8, ly, lz, lA int32
	var lB, ae, lC, lD, f1, f2, f3, f4, bZ, lE, lF, lG, lH, lI, aK, f5 int32
	var lJ, lK, f6, f7, lL, lM, aL, f8, f9, lN, lO, ga, gb, lP, lQ, aM int32
	var gc, gd, lR, lS, ge, gf, lT, lU, aN, gg, gh, lV, lW, gi, gj, lX int32
	var lY, aO, gk, gl, lZ, l1, gm, gn, l2, l3, aP, gp, gq, l4, l5, gr int32
	var gs, l6, l7, aQ, gt, gu, l8, l9, gv, gw, ma, mb, aR, gx, gy, mc int32
	var md, gz, gA, me, mf, aS, gB, gC, mg, mh, gD, gE, mi, mj, aT, gF int32
	var gG, mk, ml, gH, gI, gJ, mm, mn, af, a9, mo, mp, mq, mr, ag, ms int32
	var mt, gK, gL, gM, gN, mu, mv, aU, gO, gP, mw, mx, gQ, gR, my, mz int32
	var aV, gS, gT, mA, mB, gU, gV, b0, mC, mD, mE, mF, mG, aW, gW, mH int32
	var mI, gX, gY, gZ, g0, mJ, mK, mL, g1, g2, s, g3, b1, g4, mM, mN int32
	var mO, b2, g5, mP, mQ, mR, ba, mS, mT, mU, mV, L, mW, bb, g6, mX int32
	var mY, mZ, g7, g8, p, bt, g9, m0, m1, m2, ha, m3, m4, m5, hb, m6 int32
	var m7, m8, bc, m9, na, nb, nc, N, nd, bd, hc, hd, ne, nf, ng, he int32
	var hf, t, hg, b3, hh, nh, ni, nj, b4, hi, nk, nl, nm, be, nn, no int32
	var np, nq, O, nr, bf, hj, ns, nt, nu, hk, hl, P, hm, hn, nv, nw int32
	var nx, ho, ny, nz, nA, hp, hq, l, n, hr, c, b, d, e, hs, ht int32
	var ah, ai, aj, hu, hv, bg, bh, u, v, b5, hw, hx, hy, b6, b7, hz int32
	var hA, nB, nC, nD, b8, b9, hB, hC, h, i, nE, hD, nF, nG, ca, hE int32
	var bu, nH, hF, hG, nI, nJ, nK, nL, nM, nN, hH, cb int32
	var nO, nP, nQ, nR, nS, nT, nU int64
	_, _, _, _, _, _, _, _, _, _ = hR, kl, kz, kH, lp, lC, ms, mW, nd, nr
	hI = m.G0
	g = hI - 256
	m.G0 = g
	hJ = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[142])))
	if cc == 0 {
		goto aN
	}
	if cc != l0 {
		goto aO
	}
	cb = 0
o:
	m.G0 = g + 256
	return cb
aN:
	cd = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cd {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cd + 1
aP:
	ce = m.G1
	*(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[142]))) = l0
	bi = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[143]))) = bi
	bv = 0
	if bi != 0 {
		goto aQ
	}
	h = bv
	i = 1
b:
	nE = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[142])))
	if hD == 0 {
		goto aR
	}
	nF = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[143])))
	if h^1|base.B2i32(nG == 0) != 0 {
		bu = hD
		goto aS
	}
	ca = m.G1
	Fn8524(m, ca+37385, i, ca+1979)
	a = m.M
	hE = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[142])))
	if hE == 0 {
		goto g
	}
	bu = hE
aS:
	nH = m.G1
	*(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[142]))) = 0
	hF = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < hF {
		goto g
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = hG
	if hG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
g:
	nM = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[142])))
	if nN != 0 {
		goto aT
	}
	hH = -1
aU:
	cb = hH
	goto o
aO:
	hK = m.G1
	hL = m.G6
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	m.Env.PyErr_SetString(m, hM, hK+102322)
	a = m.M
	cb = -1
	goto o
aQ:
	cf = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cf {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cf + 1
aV:
	cg = m.G1
	ch = m.Env.PyImport_AddModuleRef(m, cg+14628)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[144]))) = ch
	if ch == 0 {
		h = bv
		i = 1
		goto b
	}
	ci = m.G1
	cj = m.Env.PyImport_AddModuleRef(m, ci+50455)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[145]))) = cj
	if cj == 0 {
		h = bv
		i = 1
		goto b
	}
	ck = 0
	bw = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[142])))
	hO = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[144])))
	hP = m.Env.PyObject_SetAttrString(m, hN, bw+79008, hO)
	a = m.M
	if !(ck <= hP) {
		h = ck
		i = 1
		goto b
	}
	hQ = m.G7
	bx = *(*int32)(unsafe.Add(a, uint32(hQ)))
	if bx&-65536 == 51314688 {
		goto aW
	}
	cl = 16
	*(*int32)(unsafe.Add(a, uint32(g+32))) = int32(uint32(bx) >> 24)
	*(*int32)(unsafe.Add(a, uint32(g+36))) = int32(uint32(bx)>>(uint(cl)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 64424509443
	by = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = by + 37390
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = by + 43003
	cm = g + 48
	hR = m.Env.PyOS_snprintf(m, cm, int32(200), by+57353, g+cl)
	a = m.M
	cn = 1
	bz = 0
	hS = m.Env.PyErr_WarnEx(m, bz, cm, cn)
	a = m.M
	if hS < bz {
		h = bz
		i = cn
		goto b
	}
aW:
	co = 0
	hT = m.G1
	cp = m.Env.PyTuple_New(m, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[146]))) = cp
	if cp == 0 {
		h = co
		i = 1
		goto b
	}
	cq = 0
	cr = m.G1
	cs = m.Env.PyBytes_FromStringAndSize(m, cr+104795, cq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[147]))) = cs
	if cs == 0 {
		h = cq
		i = 1
		goto b
	}
	ct = 0
	cu = m.G1
	cv = m.Env.PyUnicode_FromStringAndSize(m, cu+104795, ct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[148]))) = cv
	if cv == 0 {
		h = ct
		i = 1
		goto b
	}
	bA = 0
	o = m.Env.PyBytes_FromStringAndSize(m, bA, int32(1833))
	a = m.M
	if o == bA {
		h = bA
		i = 1
		goto b
	}
	aX = o + 16
	cw = 0
	cx = cw
	bB = cw
aX:
	hU = m.G1
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(hU+597744+bB))))
	ak = cx
	bj = hV | 65280
	Q = bB + 1
aY:
	if bj&1 == 0 {
		goto aZ
	}
	hW = m.G1
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(hW+597744+Q))))
	*(*uint8)(unsafe.Add(a, uint32(aX+ak))) = uint8(hX)
	cy = 1
	bl = ak + cy
	bm = Q + cy
a0:
	if 1833 <= uint32(bl) {
		goto a1
	}
	if bj&512 == 0 {
		cx = bl
		bB = bm
		goto aX
	}
	ak = bl
	bj = int32(uint32(bj) >> 1)
	Q = bm
	goto aY
a1:
	if bm != 1422 {
		goto a2
	}
	bG = 0
	bn = bG
	bH = bG
	bI = bG
a3:
	h1 = m.G1
	h2 = int32(*(*uint16)(unsafe.Add(a, uint32(h1+597296+bn))))
	cC = h2 & 511
	cD = 0
	bo = m.Env.PyUnicode_DecodeUTF8(m, aX+bH, cC, cD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = bo
	if bo == cD {
		bp = bo
		goto p
	}
	if uint32(bI) < 15 {
		bp = bo
		goto p
	}
	m.Env.PyUnicode_InternInPlace(m, g+48)
	a = m.M
	h3 = *(*int32)(unsafe.Add(a, uint32(g)+48))
	bp = h3
p:
	if bp != 0 {
		goto a4
	}
	cE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cE {
		goto q
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cF
	if cF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	h = 0
	i = 1
	goto b
aZ:
	cz = Q + 2
	hY = m.G1
	cA = hY + 597744 + Q
	cB = int32(*(*int8)(unsafe.Add(a, uint32(cA))))
	bC = cB & 255
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(cA+1))))
	if cB <= -1 {
		goto a5
	}
	bD = cz
	bk = aY
	bE = bC
r:
	bF = bk + 3
	if bF == 0 {
		goto a6
	}
	base.MemoryCopy(m, aX+ak, aX+(ak-(bE+bk))+-3, bF)
a6:
	bl = bF + ak
	bm = bD
	goto a0
a5:
	if !(base.I32_extend8_s(aY) < 0) {
		bD = cz
		bk = aY & 31
		bE = aY<<2&384 + bC
		goto r
	}
	hZ = m.G1
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(hZ+597744+Q+2))))
	bD = Q + 3
	bk = h0
	bE = aY<<7&16256 + bC
	goto r
a2:
	nB = m.G1
	nC = m.G6
	nD = *(*int32)(unsafe.Add(a, uint32(nC)))
	m.Env.PyErr_SetString(m, nD, nB+56996)
	a = m.M
	b8 = 1
	b9 = 0
	hB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hB {
		h = b9
		i = b8
		goto b
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hC
	if hC != 0 {
		h = b9
		i = b8
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	h = b9
	i = b8
	goto b
a7:
	h5 = m.G1
	z = aX + cG
	cI = m.Env.PyBytes_FromStringAndSize(m, z, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[149]))) = cI
	if cI == 0 {
		goto e
	}
	h6 = m.G1
	cJ = m.Env.PyBytes_FromStringAndSize(m, z+6, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[150]))) = cJ
	if cJ == 0 {
		goto e
	}
	h7 = m.G1
	cK = m.Env.PyBytes_FromStringAndSize(m, z+14, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[151]))) = cK
	if cK == 0 {
		goto e
	}
	h8 = m.G1
	cL = m.Env.PyBytes_FromStringAndSize(m, z+20, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[152]))) = cL
	if cL == 0 {
		goto e
	}
	h9 = m.G1
	cM = m.Env.PyBytes_FromStringAndSize(m, z+28, int32(17))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[153]))) = cM
	if cM == 0 {
		goto e
	}
	ia = m.G1
	cN = m.Env.PyBytes_FromStringAndSize(m, z+45, int32(124))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[154]))) = cN
	if cN == 0 {
		goto e
	}
	ib = m.G1
	cO = m.Env.PyBytes_FromStringAndSize(m, z+169, int32(100))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[155]))) = cO
	if cO == 0 {
		goto e
	}
	ic = m.G1
	cP = m.Env.PyBytes_FromStringAndSize(m, z+269, int32(42))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[156]))) = cP
	if cP == 0 {
		goto e
	}
	id = m.G1
	cQ = m.Env.PyBytes_FromStringAndSize(m, z+311, int32(64))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[157]))) = cQ
	if cQ == 0 {
		goto e
	}
	cR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cR {
		goto s
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cS
	if cS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	bJ = 128
a8:
	bq = 1
	ie = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(ie+872388+bJ)))
	ih = m.Env.PyObject_Hash(m, ig)
	a = m.M
	if ih == -1 {
		goto a9
	}
	cT = bJ + 4
	if cT != 612 {
		bJ = cT
		goto a8
	}
	aZ = 0
	ii = m.G1
	cU = m.Env.PyLong_FromLong(m, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[158]))) = cU
	if cU == aZ {
		h = aZ
		i = bq
		goto b
	}
	ij = m.G1
	cV = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[159]))) = cV
	if cV == 0 {
		h = aZ
		i = bq
		goto b
	}
	ik = m.G1
	cW = m.Env.PyLong_FromLong(m, int32(60))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[160]))) = cW
	if cW == 0 {
		h = aZ
		i = bq
		goto b
	}
	il = m.Env.PyErr_Occurred(m)
	a = m.M
	if il != 0 {
		goto d
	}
	im = m.G8
	*(*int32)(unsafe.Add(a, uint32(g))) = im
	cX = 1
	a0 = m.Env.PyTuple_Pack(m, cX, g)
	a = m.M
	if a0 == 0 {
		goto ba
	}
	cY = m.G1
	cZ = Fn8516(m, 0, cY+768080, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[161]))) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < c0 {
		c2 = cZ
		goto bb
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = c1
	if c1 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bc:
	in = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[161])))
	c2 = io
bb:
	if c2 != 0 {
		goto t
	}
ba:
	ip = m.Env.PyErr_Occurred(m)
	a = m.M
	if ip == 0 {
		goto t
	}
	h = cX
	i = 1
	goto b
a4:
	h4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(h4+872388+bn+128))) = bp
	cG = bH + cC
	cH = bI + 1
	if cH != 112 {
		bn = bn + 4
		bH = cG
		bI = cH
		goto a3
	}
	goto a7
e:
	b6 = 1
	b7 = 0
	hz = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hz {
		h = b7
		i = b6
		goto b
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hA
	if hA != 0 {
		h = b7
		i = b6
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	h = b7
	i = b6
	goto b
d:
	hy = 1
	h = hy
	i = hy
	goto b
bd:
	h = 1
	i = bg
	goto b
f:
	b5 = 1
	hw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hw {
		h = b5
		i = u
		goto b
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hx
	if hx != 0 {
		h = b5
		i = u
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	h = b5
	i = u
	goto b
i:
	if bh == 0 {
		goto bd
	}
	u = bg
	v = bh
	goto f
h:
	hu = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hu {
		bg = ah
		bh = ai
		goto i
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hv
	if hv != 0 {
		bg = ah
		bh = ai
		goto i
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	bg = ah
	bh = ai
	goto i
a:
	hs = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < hs {
		goto u
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ht
	if ht != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
u:
	if e == 0 {
		bg = c
		bh = d
		goto i
	}
	ah = c
	ai = d
	aj = e
	goto h
c:
	hr = 0
	c = l
	b = n
	d = hr
	e = hr
	goto a
a9:
	h = 0
	i = bq
	goto b
t:
	iq = m.Env.PyErr_Occurred(m)
	a = m.M
	if iq != 0 {
		goto d
	}
	ir = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[162])))
	if is == 0 {
		goto be
	}
	bK = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[142])))
	iu = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[163])))
	iv = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[164])))
	iw = m.Env.PyObject_SetAttr(m, it, iu, iv)
	a = m.M
	if iw < 0 {
		goto d
	}
be:
	bL = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bL == 0 {
		goto d
	}
	ix = m.G1
	iy = m.Env.PyDict_GetItemString(m, bL, ix+37390)
	a = m.M
	if iy != 0 {
		goto bf
	}
	c3 = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[142])))
	iA = m.Env.PyDict_SetItemString(m, bL, c3+37390, iz)
	a = m.M
	if iA < 0 {
		goto d
	}
bf:
	A = m.G1
	bM = m.G10
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[165]))) = bM
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[166]))) = bM
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[167]))) = bM
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[168]))) = A + 872960
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[169]))) = A + 872872
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[170]))) = A + 872844
	iB = Fn8517(m)
	a = m.M
	if iB < 0 {
		goto d
	}
	iC = Fn8518(m)
	a = m.M
	if iC < 0 {
		goto d
	}
	iD = Fn8519(m)
	a = m.M
	if iD < 0 {
		goto d
	}
	iE = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[171])))
	bN = 0
	al = Fn8520(m, iF, bN, bN)
	a = m.M
	if al == bN {
		goto d
	}
	bO = 0
	c4 = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[143])))
	iH = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[171])))
	iI = m.Env.PyDict_SetItem(m, iG, iH, al)
	a = m.M
	if !(bO <= iI) {
		c = 1
		b = al
		d = bO
		e = 0
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c5 {
		goto v
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c6
	if c6 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
v:
	c7 = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = iJ
	c8 = 1
	iK = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[173])))
	R = Fn8520(m, iK, g+48, c8)
	a = m.M
	if R == 0 {
		h = c8
		i = 2
		goto b
	}
	c9 = 2
	iL = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[172])))
	am = Fn8521(m, R, da)
	a = m.M
	if am == 0 {
		c = c9
		b = R
		d = bO
		e = 0
		goto a
	}
	db = 0
	iM = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[143])))
	iO = m.Env.PyDict_SetItem(m, iN, da, am)
	a = m.M
	if iO < db {
		c = c9
		b = R
		d = db
		e = am
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dc {
		goto w
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dd
	if dd != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
w:
	de = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < de {
		goto x
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = df
	if df != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
x:
	dg = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = iP
	dh = 1
	iQ = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[175])))
	S = Fn8520(m, iQ, g+48, dh)
	a = m.M
	if S == 0 {
		h = dh
		i = 3
		goto b
	}
	di = 3
	iR = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[174])))
	an = Fn8521(m, S, dj)
	a = m.M
	if an == 0 {
		l = di
		n = S
		goto c
	}
	dk = 0
	iS = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[143])))
	iU = m.Env.PyDict_SetItem(m, iT, dj, an)
	a = m.M
	if iU < dk {
		c = di
		b = S
		d = dk
		e = an
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dl {
		goto y
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dm
	if dm != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
y:
	dn = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dn {
		goto z
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = do
	if do != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
z:
	dp = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = iV
	bP = 1
	iW = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[177])))
	T = Fn8520(m, iW, g+48, bP)
	a = m.M
	if T == 0 {
		h = bP
		i = 4
		goto b
	}
	dq = 4
	iX = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[176])))
	ao = Fn8521(m, T, dr)
	a = m.M
	if ao == 0 {
		l = dq
		n = T
		goto c
	}
	ds = 0
	iY = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[143])))
	i0 = m.Env.PyDict_SetItem(m, iZ, dr, ao)
	a = m.M
	if i0 < ds {
		c = dq
		b = T
		d = ds
		e = ao
		goto a
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dt {
		goto A
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = du
	if du != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
A:
	dv = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dv {
		goto B
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dw
	if dw != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
B:
	br = m.G1
	nO = *(*int64)(unsafe.Add(a, uint32(br)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = nO
	nP = *(*int64)(unsafe.Add(a, uint32(br)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(g)+56)) = nP
	nQ = *(*int64)(unsafe.Add(a, uint32(br)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(g)+64)) = nQ
	i1 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[181])))
	ap = Fn8520(m, i1, g+48, 6)
	a = m.M
	if ap == 0 {
		h = bP
		i = 5
		goto b
	}
	bQ = m.G1
	nR = *(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = nR
	nS = *(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(g)+56)) = nS
	nT = *(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(g)+64)) = nT
	bR = 0
bg:
	dx = *(*int32)(unsafe.Add(a, uint32(g+48+bR)))
	aq = Fn8521(m, ap, dx)
	a = m.M
	if aq == 0 {
		goto C
	}
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[143])))
	i4 = m.Env.PyDict_SetItem(m, i3, dx, aq)
	a = m.M
	if i4 < 0 {
		goto C
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dy {
		goto D
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dz
	if dz != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
D:
	dA = bR + 4
	if dA != 24 {
		bR = dA
		goto bg
	}
	dB = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dB {
		goto E
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dC
	if dC != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
E:
	dD = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = i5
	dE = 1
	i6 = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[183])))
	U = Fn8520(m, i6, g+48, dE)
	a = m.M
	if U != 0 {
		goto bh
	}
	h = dE
	i = 6
	goto b
C:
	c = 5
	b = ap
	d = 0
	e = aq
	goto a
bh:
	dF = 6
	i7 = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[182])))
	ar = Fn8521(m, U, dG)
	a = m.M
	if ar == 0 {
		l = dF
		n = U
		goto c
	}
	dH = 0
	i8 = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[143])))
	ja = m.Env.PyDict_SetItem(m, i9, dG, ar)
	a = m.M
	if ja < dH {
		c = dF
		b = U
		d = dH
		e = ar
		goto a
	}
	dI = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dI {
		goto F
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dJ
	if dJ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
F:
	dK = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dK {
		goto G
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dL
	if dL != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
G:
	dM = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = jb
	dN = 1
	jc = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[185])))
	V = Fn8520(m, jc, g+48, dN)
	a = m.M
	if V == 0 {
		h = dN
		i = 7
		goto b
	}
	dO = 7
	jd = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[184])))
	as = Fn8521(m, V, dP)
	a = m.M
	if as == 0 {
		l = dO
		n = V
		goto c
	}
	dQ = 0
	je = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[143])))
	jg = m.Env.PyDict_SetItem(m, jf, dP, as)
	a = m.M
	if jg < dQ {
		c = dO
		b = V
		d = dQ
		e = as
		goto a
	}
	dR = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dR {
		goto H
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dS
	if dS != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
H:
	dT = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dT {
		goto I
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dU
	if dU != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
I:
	dV = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = jh
	bS = 1
	ji = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[187])))
	W = Fn8520(m, ji, g+48, bS)
	a = m.M
	if W == 0 {
		h = bS
		i = 8
		goto b
	}
	dW = 8
	jj = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[186])))
	at = Fn8521(m, W, dX)
	a = m.M
	if at == 0 {
		l = dW
		n = W
		goto c
	}
	dY = 0
	jk = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[143])))
	jm = m.Env.PyDict_SetItem(m, jl, dX, at)
	a = m.M
	if jm < dY {
		c = dW
		b = W
		d = dY
		e = at
		goto a
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dZ {
		goto J
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = d0
	if d0 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
J:
	d1 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < d1 {
		goto K
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = d2
	if d2 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
K:
	au = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = jn
	jo = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = jo
	jp = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = jp
	jq = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = jq
	jr = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = jr
	js = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[193])))
	k = Fn8520(m, js, g+48, 5)
	a = m.M
	if k == 0 {
		h = bS
		i = 9
		goto b
	}
	a1 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[192])))
	d4 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[191])))
	d5 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[190])))
	d6 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[189])))
	w = 9
	d7 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[188])))
	av = Fn8521(m, k, d7)
	a = m.M
	if av == 0 {
		l = w
		n = k
		goto c
	}
	d8 = 0
	jt = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[143])))
	jv = m.Env.PyDict_SetItem(m, ju, d7, av)
	a = m.M
	if jv < d8 {
		c = w
		b = k
		d = d8
		e = av
		goto a
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < d9 {
		goto L
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ea
	if ea != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
L:
	aw = Fn8521(m, k, d6)
	a = m.M
	if aw == 0 {
		l = w
		n = k
		goto c
	}
	eb = 0
	jw = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[143])))
	jy = m.Env.PyDict_SetItem(m, jx, d6, aw)
	a = m.M
	if jy < eb {
		c = w
		b = k
		d = eb
		e = aw
		goto a
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ec {
		goto M
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ed
	if ed != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
M:
	ax = Fn8521(m, k, d5)
	a = m.M
	if ax == 0 {
		l = w
		n = k
		goto c
	}
	ee = 0
	jz = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[143])))
	jB = m.Env.PyDict_SetItem(m, jA, d5, ax)
	a = m.M
	if jB < ee {
		c = w
		b = k
		d = ee
		e = ax
		goto a
	}
	ef = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ef {
		goto N
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eg
	if eg != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
N:
	ay = Fn8521(m, k, d4)
	a = m.M
	if ay == 0 {
		l = w
		n = k
		goto c
	}
	eh = 0
	jC = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[143])))
	jE = m.Env.PyDict_SetItem(m, jD, d4, ay)
	a = m.M
	if jE < eh {
		c = w
		b = k
		d = eh
		e = ay
		goto a
	}
	ei = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ei {
		goto O
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ej
	if ej != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
O:
	az = Fn8521(m, k, d3)
	a = m.M
	if az == 0 {
		l = w
		n = k
		goto c
	}
	ek = 0
	jF = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[143])))
	jH = m.Env.PyDict_SetItem(m, jG, d3, az)
	a = m.M
	if jH < ek {
		c = w
		b = k
		d = ek
		e = az
		goto a
	}
	el = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < el {
		goto P
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = em
	if em != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
P:
	en = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < en {
		goto Q
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eo
	if eo != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Q:
	ep = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = jI
	eq = 1
	jJ = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[195])))
	X = Fn8520(m, jJ, g+48, eq)
	a = m.M
	if X == 0 {
		h = eq
		i = 10
		goto b
	}
	er = 10
	jK = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[194])))
	aA = Fn8521(m, X, es)
	a = m.M
	if aA == 0 {
		l = er
		n = X
		goto c
	}
	et = 0
	jL = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[143])))
	jN = m.Env.PyDict_SetItem(m, jM, es, aA)
	a = m.M
	if jN < et {
		c = er
		b = X
		d = et
		e = aA
		goto a
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eu {
		goto R
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ev
	if ev != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
R:
	ew = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ew {
		goto S
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ex
	if ex != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
S:
	ey = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = jO
	ez = 1
	jP = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[197])))
	Y = Fn8520(m, jP, g+48, ez)
	a = m.M
	if Y == 0 {
		h = ez
		i = 12
		goto b
	}
	eA = 12
	jQ = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[196])))
	aB = Fn8521(m, Y, eB)
	a = m.M
	if aB == 0 {
		l = eA
		n = Y
		goto c
	}
	eC = 0
	jR = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[143])))
	jT = m.Env.PyDict_SetItem(m, jS, eB, aB)
	a = m.M
	if jT < eC {
		c = eA
		b = Y
		d = eC
		e = aB
		goto a
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < eD {
		goto T
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eE
	if eE != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
T:
	eF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eF {
		goto U
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eG
	if eG != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
U:
	eH = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = jU
	x = 1
	jV = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[199])))
	Z = Fn8520(m, jV, g+48, x)
	a = m.M
	if Z == 0 {
		h = x
		i = 13
		goto b
	}
	eI = 13
	jW = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[198])))
	aC = Fn8521(m, Z, eJ)
	a = m.M
	if aC == 0 {
		l = eI
		n = Z
		goto c
	}
	eK = 0
	jX = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[143])))
	jZ = m.Env.PyDict_SetItem(m, jY, eJ, aC)
	a = m.M
	if jZ < eK {
		c = eI
		b = Z
		d = eK
		e = aC
		goto a
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eL {
		goto V
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eM
	if eM != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
V:
	eN = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eN {
		goto W
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eO
	if eO != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
W:
	eP = m.G1
	nU = *(*int64)(unsafe.Add(a, uint32(eP)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = nU
	j0 = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[201])))
	y = Fn8520(m, j0, g+48, 2)
	a = m.M
	if y == 0 {
		h = x
		i = 14
		goto b
	}
	eQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[202])))
	bs = 14
	eS = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[200])))
	aD = Fn8521(m, y, eS)
	a = m.M
	if aD == 0 {
		l = bs
		n = y
		goto c
	}
	eT = 0
	j1 = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[143])))
	j3 = m.Env.PyDict_SetItem(m, j2, eS, aD)
	a = m.M
	if j3 < eT {
		c = bs
		b = y
		d = eT
		e = aD
		goto a
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eU {
		goto X
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eV
	if eV != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
X:
	aE = Fn8521(m, y, eR)
	a = m.M
	if aE == 0 {
		l = bs
		n = y
		goto c
	}
	eW = 0
	j4 = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[143])))
	j6 = m.Env.PyDict_SetItem(m, j5, eR, aE)
	a = m.M
	if j6 < eW {
		c = bs
		b = y
		d = eW
		e = aE
		goto a
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eX {
		goto Y
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = eY
	if eY != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
Y:
	eZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eZ {
		goto Z
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = e0
	if e0 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Z:
	bT = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[143])))
	j8 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[203])))
	j9 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[204])))
	ka = m.Env.PyDict_SetItem(m, j7, j8, j9)
	a = m.M
	if !(0 <= ka) {
		h = x
		i = 16
		goto b
	}
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		h = x
		i = 19
		goto b
	}
	e1 = 0
	bU = 19
	e2 = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[205])))
	kc = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[206])))
	kd = m.Env.PyDict_SetItem(m, q, kb, kc)
	a = m.M
	if !(e1 <= kd) {
		c = bU
		b = q
		d = e1
		e = 0
		goto a
	}
	bV = 0
	e3 = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[207])))
	kf = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[208])))
	kg = m.Env.PyDict_SetItem(m, q, ke, kf)
	a = m.M
	if !(bV <= kg) {
		c = bU
		b = q
		d = bV
		e = 0
		goto a
	}
	a2 = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[209])))
	ki = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[210])))
	kj = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[143])))
	kk = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[211])))
	B = Fn8522(m, a2+767936, kh, ki, kj, kk)
	a = m.M
	if B == 0 {
		c = bU
		b = q
		d = bV
		e = 0
		goto a
	}
	kl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+76)) = q
	a3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a3 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = a3 + 1
	if a3 == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = a3
	if a3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	e4 = 0
	e5 = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[143])))
	kn = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[209])))
	ko = m.Env.PyDict_SetItem(m, km, kn, B)
	a = m.M
	if !(e4 <= ko) {
		ah = 19
		ai = e4
		aj = B
		goto h
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < e6 {
		goto aa
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = e7
	if e7 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aa:
	r = m.Env.PyDict_New(m)
	a = m.M
	if r == 0 {
		h = x
		i = 23
		goto b
	}
	e8 = 0
	bW = 23
	e9 = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[212])))
	kq = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[174])))
	kr = m.Env.PyDict_SetItem(m, r, kp, kq)
	a = m.M
	if kr < e8 {
		ah = bW
		ai = e8
		aj = r
		goto h
	}
	bX = 0
	fa = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[207])))
	kt = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[213])))
	ku = m.Env.PyDict_SetItem(m, r, ks, kt)
	a = m.M
	if ku < bX {
		ah = bW
		ai = bX
		aj = r
		goto h
	}
	a4 = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[214])))
	kw = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[210])))
	kx = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[143])))
	ky = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[215])))
	C = Fn8522(m, a4+767952, kv, kw, kx, ky)
	a = m.M
	if C == 0 {
		ah = bW
		ai = bX
		aj = r
		goto h
	}
	kz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+76)) = r
	a5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a5 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = a5 + 1
	if a5 == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = a5
	if a5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	bY = 0
	fb = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[143])))
	kB = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[214])))
	kC = m.Env.PyDict_SetItem(m, kA, kB, C)
	a = m.M
	if !(bY <= kC) {
		c = 23
		b = C
		d = bY
		e = 0
		goto a
	}
	fc = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fc {
		goto ab
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fd
	if fd != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ab:
	f = m.Env.X_PyDict_NewPresized(m, int32(24))
	a = m.M
	if f == 0 {
		h = x
		i = 45
		goto b
	}
	j = 45
	a6 = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[216])))
	kE = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[210])))
	kF = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[143])))
	kG = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[217])))
	aa = Fn8522(m, a6+767968, kD, kE, kF, kG)
	a = m.M
	if aa == 0 {
		c = j
		b = f
		d = bY
		e = 0
		goto a
	}
	kH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	fe = 0
	kI = m.G39
	kJ = m.Env.PyDict_SetItem(m, f, kI, aa)
	a = m.M
	if kJ < fe {
		c = j
		b = f
		d = fe
		e = aa
		goto a
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ff {
		goto ac
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fg
	if fg != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ac:
	kK = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[196])))
	aF = Fn8523(m, kL)
	a = m.M
	if aF == 0 {
		fh = 0
		c = 46
		b = f
		d = fh
		e = fh
		goto a
	}
	fi = 0
	kM = m.G25
	kN = m.Env.PyDict_SetItem(m, f, aF, kM)
	a = m.M
	if kN < fi {
		c = j
		b = f
		d = fi
		e = aF
		goto a
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fj {
		goto ad
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fk
	if fk != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
ad:
	fl = 0
	kO = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[171])))
	D = Fn8523(m, kP)
	a = m.M
	if D == 0 {
		c = 47
		b = f
		d = 0
		e = fl
		goto a
	}
	kQ = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[218])))
	kR = *(*int32)(unsafe.Add(a, uint32(D)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(kR)+72))
	if fn == 0 {
		goto bi
	}
	kS = m.T0[fn].(func(*base.Module, int32, int32) int32)(m, D, fm)
	a = m.M
	E = kS
bj:
	if E != 0 {
		goto bk
	}
	c = 47
	b = f
	d = 0
	e = D
	goto a
bi:
	kT = m.Env.PyObject_GetAttr(m, D, fm)
	a = m.M
	E = kT
	goto bj
bk:
	fo = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fo {
		goto ae
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fp
	if fp != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ae:
	kU = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[209])))
	aG = Fn8523(m, kV)
	a = m.M
	if aG == 0 {
		c = 47
		b = f
		d = E
		e = fl
		goto a
	}
	kW = m.Env.PyDict_SetItem(m, f, E, aG)
	a = m.M
	if !(0 <= kW) {
		c = j
		b = f
		d = E
		e = aG
		goto a
	}
	fq = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fq {
		goto af
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fr
	if fr != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
af:
	fs = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fs {
		goto ag
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ft
	if ft != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ag:
	fu = 0
	kX = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[171])))
	F = Fn8523(m, kY)
	a = m.M
	if F == 0 {
		c = 48
		b = f
		d = 0
		e = fu
		goto a
	}
	kZ = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[171])))
	k0 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(k0)+72))
	if fw == 0 {
		goto bl
	}
	k1 = m.T0[fw].(func(*base.Module, int32, int32) int32)(m, F, fv)
	a = m.M
	G = k1
bm:
	if G != 0 {
		goto bn
	}
	c = 48
	b = f
	d = 0
	e = F
	goto a
bl:
	k2 = m.Env.PyObject_GetAttr(m, F, fv)
	a = m.M
	G = k2
	goto bm
bn:
	fx = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fx {
		goto ah
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fy
	if fy != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ah:
	k3 = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[209])))
	aH = Fn8523(m, k4)
	a = m.M
	if aH == 0 {
		c = 48
		b = f
		d = G
		e = fu
		goto a
	}
	k5 = m.Env.PyDict_SetItem(m, f, G, aH)
	a = m.M
	if !(0 <= k5) {
		c = j
		b = f
		d = G
		e = aH
		goto a
	}
	fz = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fz {
		goto ai
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fA
	if fA != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ai:
	fB = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fB {
		goto aj
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fC
	if fC != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aj:
	fD = 0
	k6 = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[171])))
	H = Fn8523(m, k7)
	a = m.M
	if H == 0 {
		c = 49
		b = f
		d = 0
		e = fD
		goto a
	}
	k8 = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[219])))
	k9 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(k9)+72))
	if fF == 0 {
		goto bo
	}
	la = m.T0[fF].(func(*base.Module, int32, int32) int32)(m, H, fE)
	a = m.M
	I = la
bp:
	if I != 0 {
		goto bq
	}
	c = 49
	b = f
	d = 0
	e = H
	goto a
bo:
	lb = m.Env.PyObject_GetAttr(m, H, fE)
	a = m.M
	I = lb
	goto bp
bq:
	fG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fG {
		goto ak
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fH
	if fH != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ak:
	lc = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[209])))
	aI = Fn8523(m, ld)
	a = m.M
	if aI == 0 {
		c = 49
		b = f
		d = I
		e = fD
		goto a
	}
	le = m.Env.PyDict_SetItem(m, f, I, aI)
	a = m.M
	if !(0 <= le) {
		c = j
		b = f
		d = I
		e = aI
		goto a
	}
	fI = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fI {
		goto al
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fJ
	if fJ != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
al:
	fK = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fK {
		goto am
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fL
	if fL != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
am:
	fM = 0
	lf = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[171])))
	J = Fn8523(m, lg)
	a = m.M
	if J == 0 {
		c = 50
		b = f
		d = 0
		e = fM
		goto a
	}
	lh = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[220])))
	li = *(*int32)(unsafe.Add(a, uint32(J)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(li)+72))
	if fO == 0 {
		goto br
	}
	lj = m.T0[fO].(func(*base.Module, int32, int32) int32)(m, J, fN)
	a = m.M
	K = lj
bs:
	if K != 0 {
		goto bt
	}
	c = 50
	b = f
	d = 0
	e = J
	goto a
br:
	lk = m.Env.PyObject_GetAttr(m, J, fN)
	a = m.M
	K = lk
	goto bs
bt:
	fP = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fP {
		goto an
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fQ
	if fQ != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
an:
	a7 = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[216])))
	lm = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[210])))
	ln = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[143])))
	lo = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[221])))
	ab = Fn8522(m, a7+767984, ll, lm, ln, lo)
	a = m.M
	if ab == 0 {
		c = 50
		b = f
		d = K
		e = fM
		goto a
	}
	lp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	lq = m.Env.PyDict_SetItem(m, f, K, ab)
	a = m.M
	if !(0 <= lq) {
		c = j
		b = f
		d = K
		e = ab
		goto a
	}
	fR = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fR {
		goto ao
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fS
	if fS != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ao:
	fT = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fT {
		goto ap
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fU
	if fU != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ap:
	fV = 0
	lr = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[174])))
	ac = Fn8523(m, ls)
	a = m.M
	if ac == 0 {
		c = 51
		b = f
		d = fV
		e = 0
		goto a
	}
	lt = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[214])))
	aJ = Fn8523(m, lu)
	a = m.M
	if aJ == 0 {
		c = 51
		b = f
		d = fV
		e = ac
		goto a
	}
	lv = m.Env.PyDict_SetItem(m, f, ac, aJ)
	a = m.M
	if !(0 <= lv) {
		c = j
		b = f
		d = aJ
		e = ac
		goto a
	}
	fW = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fW {
		goto aq
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fX
	if fX != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aq:
	fY = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fY {
		goto ar
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fZ
	if fZ != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ar:
	f0 = 0
	lw = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[176])))
	ad = Fn8523(m, lx)
	a = m.M
	if ad == 0 {
		c = 52
		b = f
		d = 0
		e = f0
		goto a
	}
	a8 = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[216])))
	lz = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[210])))
	lA = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[143])))
	lB = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[222])))
	ae = Fn8522(m, a8+768000, ly, lz, lA, lB)
	a = m.M
	if ae == 0 {
		c = 52
		b = f
		d = ad
		e = f0
		goto a
	}
	lC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	lD = m.Env.PyDict_SetItem(m, f, ad, ae)
	a = m.M
	if !(0 <= lD) {
		c = j
		b = f
		d = ad
		e = ae
		goto a
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < f1 {
		goto as
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = f2
	if f2 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
as:
	f3 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < f3 {
		goto at
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = f4
	if f4 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
at:
	bZ = 0
	lE = m.G37
	lF = m.G48
	lG = m.Env.PyDict_SetItem(m, f, lF, lE)
	a = m.M
	if !(bZ <= lG) {
		c = j
		b = f
		d = bZ
		e = 0
		goto a
	}
	lH = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[172])))
	aK = Fn8523(m, lI)
	a = m.M
	if aK == 0 {
		c = 54
		b = f
		d = bZ
		e = 0
		goto a
	}
	f5 = 0
	lJ = m.G37
	lK = m.Env.PyDict_SetItem(m, f, aK, lJ)
	a = m.M
	if lK < f5 {
		c = j
		b = f
		d = f5
		e = aK
		goto a
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < f6 {
		goto au
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = f7
	if f7 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
au:
	lL = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[186])))
	aL = Fn8523(m, lM)
	a = m.M
	if aL == 0 {
		f8 = 0
		c = 55
		b = f
		d = f8
		e = f8
		goto a
	}
	f9 = 0
	lN = m.G37
	lO = m.Env.PyDict_SetItem(m, f, aL, lN)
	a = m.M
	if lO < f9 {
		c = j
		b = f
		d = f9
		e = aL
		goto a
	}
	ga = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ga {
		goto av
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = gb
	if gb != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
av:
	lP = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[178])))
	aM = Fn8523(m, lQ)
	a = m.M
	if aM == 0 {
		gc = 0
		c = 56
		b = f
		d = gc
		e = gc
		goto a
	}
	gd = 0
	lR = m.G25
	lS = m.Env.PyDict_SetItem(m, f, aM, lR)
	a = m.M
	if lS < gd {
		c = j
		b = f
		d = gd
		e = aM
		goto a
	}
	ge = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ge {
		goto aw
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gf
	if gf != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aw:
	lT = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[223])))
	aN = Fn8523(m, lU)
	a = m.M
	if aN == 0 {
		gg = 0
		c = 57
		b = f
		d = gg
		e = gg
		goto a
	}
	gh = 0
	lV = m.G25
	lW = m.Env.PyDict_SetItem(m, f, aN, lV)
	a = m.M
	if lW < gh {
		c = j
		b = f
		d = gh
		e = aN
		goto a
	}
	gi = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gi {
		goto ax
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gj
	if gj != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ax:
	lX = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[179])))
	aO = Fn8523(m, lY)
	a = m.M
	if aO == 0 {
		gk = 0
		c = 58
		b = f
		d = gk
		e = gk
		goto a
	}
	gl = 0
	lZ = m.G25
	l1 = m.Env.PyDict_SetItem(m, f, aO, lZ)
	a = m.M
	if l1 < gl {
		c = j
		b = f
		d = gl
		e = aO
		goto a
	}
	gm = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gm {
		goto ay
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gn
	if gn != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ay:
	l2 = m.G1
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[224])))
	aP = Fn8523(m, l3)
	a = m.M
	if aP == 0 {
		gp = 0
		c = 59
		b = f
		d = gp
		e = gp
		goto a
	}
	gq = 0
	l4 = m.G25
	l5 = m.Env.PyDict_SetItem(m, f, aP, l4)
	a = m.M
	if l5 < gq {
		c = j
		b = f
		d = gq
		e = aP
		goto a
	}
	gr = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gr {
		goto az
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = gs
	if gs != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
az:
	l6 = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[180])))
	aQ = Fn8523(m, l7)
	a = m.M
	if aQ == 0 {
		gt = 0
		c = 60
		b = f
		d = gt
		e = gt
		goto a
	}
	gu = 0
	l8 = m.G25
	l9 = m.Env.PyDict_SetItem(m, f, aQ, l8)
	a = m.M
	if l9 < gu {
		c = j
		b = f
		d = gu
		e = aQ
		goto a
	}
	gv = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gv {
		goto aA
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gw
	if gw != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aA:
	ma = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[225])))
	aR = Fn8523(m, mb)
	a = m.M
	if aR == 0 {
		gx = 0
		c = 61
		b = f
		d = gx
		e = gx
		goto a
	}
	gy = 0
	mc = m.G25
	md = m.Env.PyDict_SetItem(m, f, aR, mc)
	a = m.M
	if md < gy {
		c = j
		b = f
		d = gy
		e = aR
		goto a
	}
	gz = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gz {
		goto aB
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = gA
	if gA != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aB:
	me = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[198])))
	aS = Fn8523(m, mf)
	a = m.M
	if aS == 0 {
		gB = 0
		c = 62
		b = f
		d = gB
		e = gB
		goto a
	}
	gC = 0
	mg = m.G25
	mh = m.Env.PyDict_SetItem(m, f, aS, mg)
	a = m.M
	if mh < gC {
		c = j
		b = f
		d = gC
		e = aS
		goto a
	}
	gD = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gD {
		goto aC
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = gE
	if gE != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aC:
	mi = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[182])))
	aT = Fn8523(m, mj)
	a = m.M
	if aT == 0 {
		gF = 0
		c = 63
		b = f
		d = gF
		e = gF
		goto a
	}
	gG = 0
	mk = m.G25
	ml = m.Env.PyDict_SetItem(m, f, aT, mk)
	a = m.M
	if ml < gG {
		c = j
		b = f
		d = gG
		e = aT
		goto a
	}
	gH = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < gH {
		goto aD
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = gI
	if gI != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aD:
	gJ = 0
	mm = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[184])))
	af = Fn8523(m, mn)
	a = m.M
	if af == 0 {
		c = 64
		b = f
		d = gJ
		e = 0
		goto a
	}
	a9 = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[216])))
	mp = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[210])))
	mq = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[143])))
	mr = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[226])))
	ag = Fn8522(m, a9+768016, mo, mp, mq, mr)
	a = m.M
	if ag == 0 {
		c = 64
		b = f
		d = gJ
		e = af
		goto a
	}
	ms = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	mt = m.Env.PyDict_SetItem(m, f, af, ag)
	a = m.M
	if !(0 <= mt) {
		c = j
		b = f
		d = ag
		e = af
		goto a
	}
	gK = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gK {
		goto aE
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gL
	if gL != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aE:
	gM = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gM {
		goto aF
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gN
	if gN != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aF:
	mu = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[200])))
	aU = Fn8523(m, mv)
	a = m.M
	if aU == 0 {
		gO = 0
		c = 65
		b = f
		d = gO
		e = gO
		goto a
	}
	gP = 0
	mw = m.G25
	mx = m.Env.PyDict_SetItem(m, f, aU, mw)
	a = m.M
	if mx < gP {
		c = j
		b = f
		d = aU
		e = gP
		goto a
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gQ {
		goto aG
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = gR
	if gR != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aG:
	my = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[202])))
	aV = Fn8523(m, mz)
	a = m.M
	if aV == 0 {
		gS = 0
		c = 66
		b = f
		d = gS
		e = gS
		goto a
	}
	gT = 0
	mA = m.G25
	mB = m.Env.PyDict_SetItem(m, f, aV, mA)
	a = m.M
	if mB < gT {
		c = j
		b = f
		d = aV
		e = gT
		goto a
	}
	gU = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gU {
		goto aH
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = gV
	if gV != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aH:
	b0 = 0
	mC = m.G37
	mD = m.G47
	mE = m.Env.PyDict_SetItem(m, f, mD, mC)
	a = m.M
	if !(b0 <= mE) {
		c = j
		b = f
		d = b0
		e = 0
		goto a
	}
	mF = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[194])))
	aW = Fn8523(m, mG)
	a = m.M
	if aW == 0 {
		c = 68
		b = f
		d = b0
		e = 0
		goto a
	}
	gW = 0
	mH = m.G25
	mI = m.Env.PyDict_SetItem(m, f, aW, mH)
	a = m.M
	if !(gW <= mI) {
		c = j
		b = f
		d = aW
		e = gW
		goto a
	}
	gX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gX {
		goto aI
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = gY
	if gY != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aI:
	gZ = 0
	g0 = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[143])))
	mK = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[227])))
	mL = m.Env.PyDict_SetItem(m, mJ, mK, f)
	a = m.M
	if !(gZ <= mL) {
		c = 44
		b = f
		d = gZ
		e = 0
		goto a
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < g1 {
		goto aJ
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = g2
	if g2 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aJ:
	s = m.Env.PyDict_New(m)
	a = m.M
	if s == 0 {
		h = x
		i = 72
		goto b
	}
	g3 = 0
	b1 = 72
	g4 = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[228])))
	mN = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[188])))
	mO = m.Env.PyDict_SetItem(m, s, mM, mN)
	a = m.M
	if !(g3 <= mO) {
		c = b1
		b = s
		d = g3
		e = 0
		goto a
	}
	b2 = 0
	g5 = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[207])))
	mQ = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[188])))
	mR = m.Env.PyDict_SetItem(m, s, mP, mQ)
	a = m.M
	if !(b2 <= mR) {
		c = b1
		b = s
		d = b2
		e = 0
		goto a
	}
	ba = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[229])))
	mT = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[210])))
	mU = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[143])))
	mV = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[230])))
	L = Fn8522(m, ba+768032, mS, mT, mU, mV)
	a = m.M
	if L == 0 {
		c = b1
		b = s
		d = b2
		e = 0
		goto a
	}
	mW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+76)) = s
	bb = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bb {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bb + 1
	if bb == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bb
	if bb != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	g6 = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[143])))
	mY = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[229])))
	mZ = m.Env.PyDict_SetItem(m, mX, mY, L)
	a = m.M
	if !(0 <= mZ) {
		u = 72
		v = L
		goto f
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < g7 {
		goto aK
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = g8
	if g8 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aK:
	p = m.Env.PyDict_New(m)
	a = m.M
	if p == 0 {
		h = x
		i = 93
		goto b
	}
	bt = 93
	g9 = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[231])))
	m1 = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[232])))
	m2 = m.Env.PyDict_SetItem(m, p, m0, m1)
	a = m.M
	if m2 < 0 {
		u = bt
		v = p
		goto f
	}
	ha = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[228])))
	m4 = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[188])))
	m5 = m.Env.PyDict_SetItem(m, p, m3, m4)
	a = m.M
	if m5 < 0 {
		u = bt
		v = p
		goto f
	}
	hb = m.G1
	m6 = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[207])))
	m7 = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[188])))
	m8 = m.Env.PyDict_SetItem(m, p, m6, m7)
	a = m.M
	if m8 < 0 {
		u = bt
		v = p
		goto f
	}
	bc = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[233])))
	na = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[210])))
	nb = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[143])))
	nc = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[234])))
	N = Fn8522(m, bc+768048, m9, na, nb, nc)
	a = m.M
	if N == 0 {
		u = bt
		v = p
		goto f
	}
	nd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+76)) = p
	bd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bd {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bd + 1
	if bd == 1073741823 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bd
	if bd != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
m:
	hc = 0
	hd = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[143])))
	nf = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[233])))
	ng = m.Env.PyDict_SetItem(m, ne, nf, N)
	a = m.M
	if !(hc <= ng) {
		c = 93
		b = N
		d = hc
		e = 0
		goto a
	}
	he = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < he {
		goto aL
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hf
	if hf != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aL:
	t = m.Env.PyDict_New(m)
	a = m.M
	if t == 0 {
		h = x
		i = 106
		goto b
	}
	hg = 0
	b3 = 106
	hh = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[235])))
	ni = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[236])))
	nj = m.Env.PyDict_SetItem(m, t, nh, ni)
	a = m.M
	if !(hg <= nj) {
		c = b3
		b = t
		d = hg
		e = 0
		goto a
	}
	b4 = 0
	hi = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[207])))
	nl = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[208])))
	nm = m.Env.PyDict_SetItem(m, t, nk, nl)
	a = m.M
	if !(b4 <= nm) {
		c = b3
		b = t
		d = b4
		e = 0
		goto a
	}
	be = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[237])))
	no = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[210])))
	np = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[143])))
	nq = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[238])))
	O = Fn8522(m, be+768064, nn, no, np, nq)
	a = m.M
	if O == 0 {
		c = b3
		b = t
		d = b4
		e = 0
		goto a
	}
	nr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+76)) = t
	bf = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bf {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bf + 1
	if bf == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bf
	if bf != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	hj = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[143])))
	nt = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[237])))
	nu = m.Env.PyDict_SetItem(m, ns, nt, O)
	a = m.M
	if !(0 <= nu) {
		u = 106
		v = O
		goto f
	}
	hk = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < hk {
		goto aM
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hl
	if hl != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aM:
	P = m.Env.PyDict_New(m)
	a = m.M
	if P == 0 {
		goto d
	}
	hm = 1
	hn = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[239])))
	nw = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[240])))
	nx = m.Env.PyDict_SetItem(m, P, nv, nw)
	a = m.M
	if nx < 0 {
		u = hm
		v = P
		goto f
	}
	ho = m.G1
	ny = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[143])))
	nz = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[241])))
	nA = m.Env.PyDict_SetItem(m, ny, nz, P)
	a = m.M
	if nA < 0 {
		u = hm
		v = P
		goto f
	}
	hp = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hp {
		goto g
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hq
	if hq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto g
aR:
	nI = m.Env.PyErr_Occurred(m)
	a = m.M
	if nI != 0 {
		goto g
	}
	nJ = m.G1
	nK = m.G3
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	m.Env.PyErr_SetString(m, nL, nJ+37385)
	a = m.M
	goto g
aT:
	hH = 0
	goto aU
}
