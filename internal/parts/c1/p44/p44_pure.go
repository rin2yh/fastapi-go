//go:build !arm64 && !amd64

package p44

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p43"
	"unsafe"
)

func Fn347(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[0])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 120 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[0]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+908404+f<<2)+3088))
		base.MemoryFill(m, b, int32(0), int32(120))
		k = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto b
	}
	h = g
b:
	return h
}
func Fn1113(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dq, j4, b, j5, ct, cu, dr, cv, j6, j7, ak, bJ, j8, j9, ka, bK int32
	var ds, d, dt, du, kb, cw, kc, a2, dv, bL, kd, ke, kf, dw, dx, dy int32
	var kg, kh, ki, dz, L, kj, kk, cx, cy, dA, dB, dC, dD, aB, a3, dE int32
	var dF, dG, l, dH, dI, dJ, dK, kl, dL, km, kn, ko, kp, kq, dM, dN int32
	var kr, dO, dP, ks, kt, ku, U, kv, dQ, kw, dR, kx, ky, C, kz, dS int32
	var dT, kA, aC, dU, kB, kC, dV, V, dW, dX, kD, dY, kE, kF, dZ, kG int32
	var kH, kI, kJ, d0, kK, kL, kM, cz, cA, d1, d2, d3, d4, cB, a4, d5 int32
	var d6, a5, d7, d8, d9, ea, eb, kN, cC, ec, ed, kO, ee, ef, cD, eg int32
	var cE, kP, al, eh, kQ, cF, kR, a6, ei, ej, kS, kT, kU, kV, kW, ek int32
	var am, el, em, kX, en, eo, ep, eq, kY, er, kZ, cG, k0, a7, es, et int32
	var k1, k2, k3, k4, k5, eu, N, k6, k7, cH, cI, ev, ew, ex, ey, a8 int32
	var ez, aD, eA, p, eB, eC, eD, eE, eF, k8, eG, k9, la, eH, eI, bM int32
	var eJ, lb, eK, cJ, eL, eM, a9, lc, ld, le, lf, lg, cK, lh, eN, eO int32
	var eP, li, lj, lk, ll, bN, eQ, cL, eR, cM, eS, eT, ba, bb, eU, eV int32
	var lm, y, eW, eX, eY, ln, cN, W, bc, eZ, lo, lp, lq, e0, e1, e2 int32
	var e3, e4, r, x, lr, e5, ls, e6, lt, e7, e8, lu, lv, lw, lx, e9 int32
	var fa, g, c, cO, s, ly, lz, X, lA, fb, lB, fc, lC, lD, D, cP int32
	var fd, fe, lE, aE, ff, lF, lG, fg, Y, fh, fi, fj, lH, lI, fk, lJ int32
	var lK, lL, lM, fl, lN, lO, cQ, cR, fm, fn, fo, fp, fq, cS, fr, bd int32
	var be, fs, ft, fu, fv, fw, cT, fx, fy, cU, cV, fz, lP, fA, lQ, lR int32
	var lS, lT, bf, cW, fB, fC, lU, fD, lV, lW, lX, lY, lZ, fE, l4, fF int32
	var l5, bg, fG, l6, fH, bh, fI, fJ, cX, an, fK, l7, cY, l8, bi, fL int32
	var fM, l9, ma, mb, fN, ao, fO, fP, fQ, fR, fS, fT, mc, md, Z, me int32
	var fU, mf, fV, mg, mh, E, fW, fX, mi, aF, fY, mj, mk, cZ, aa, fZ int32
	var f0, f1, f2, ml, mm, f3, mn, mo, mp, mq, mr, ms, c0, c1, f4, f5 int32
	var f6, f7, bj, c2, f8, f9, bk, ga, gb, gc, gd, ge, c3, gf, gg, gh int32
	var gi, c4, gj, mt, c5, mu, bl, gk, gl, mv, mw, mx, gm, O, my, mz int32
	var c6, c7, gn, gp, gq, gr, aG, bm, gs, gt, q, gu, gv, gw, gx, gy int32
	var mA, mB, gz, gA, bO, gB, mC, gC, c8, gD, gE, bn, mD, mE, mF, mG int32
	var c9, gF, gG, gH, mH, mI, mJ, bP, gI, da, gJ, db, gK, gL, bo, bp int32
	var gM, gN, z, gO, gP, mK, dc, ab, bq, gQ, mL, mM, gR, gS, gT, gU int32
	var gV, f, e, gW, gX, mN, mO, mP, mQ, gY, gZ, g0, g1, g2, mR, mS int32
	var ac, mT, g3, mU, g4, mV, mW, F, g5, g6, g7, mX, aH, g8, mY, mZ int32
	var ad, g9, ha, hb, m0, m1, hc, m2, m3, m4, m5, m6, m7, dd, de, hd int32
	var he, hf, hg, df, br, hh, hi, bs, hj, hk, hl, hm, hn, ho, hp, hq int32
	var hr, m8, hs, ap, ht, m9, dg, na, bt, hu, hv, nb, nc, nd, hw, aq int32
	var hx, hy, hz, hA, hB, t, hC, ne, hD, ae, hE, hF, hG, nf, ng, nh int32
	var ni, nj, nk, nl, nm, hH, hI, hJ, hK, hL, nn, hM, hN, hO, no, np int32
	var nq, nr, ns, nt, nu, nv, hP, hQ, nw, hR, nx, hS, hT, ny, nz, hU int32
	var bQ, hV, nA, nB, hW, nC, nD, hX, bR, nE, hY, nF, hZ, nG, nH, v int32
	var n, w, h0, nI, dh, nJ, bu, h1, h2, nK, nL, nM, h3, P, nN, nO int32
	var di, dj, h4, h5, h6, h7, bv, h8, aI, h9, o, ia, ib, ic, id, ie int32
	var nP, nQ, ig, ih, bS, ii, nR, ij, dk, ik, il, bw, nS, nT, nU, nV int32
	var im, in, io, nW, nX, nY, bT, ip, dl, iq, dm, ir, is, bx, by, it int32
	var iu, A, iv, iw, nZ, dn, ar, bz, ix, n0, n1, iy, iz, iA, iB, iC int32
	var B, u, iD, iE, iF, iG, n2, as, iH, n3, iI, iJ, iK, n4, n5, n6 int32
	var n7, n8, n9, oa, ob, iL, iM, oc, od, iN, bU, iO, oe, of, og, oh int32
	var iP, bV, iQ, iR, bW, iS, iT, bX, bY, bZ, b0, b1, iU, iV, iW, oi int32
	var iX, iY, oj, ok, ol, af, ag, ah, ai, aj, iZ, b2, b3, b4, Q, R int32
	var S, T, i0, i1, i2, i3, i4, om, i5, i6, on, oo, op, b5, b6, b7 int32
	var b8, b9, i7, i8, i9, ja, jb, oq, or, jc, jd, os, ot, ou, ov, ca int32
	var cb, cc, cd, ce, je, jf, h, i, j, k, jg, jh, ji, jj, jk, jl int32
	var jm, jn, jo, jp, jq, jr, js, jt, ju, jv, jw, jx, jy, jz, jA, aJ int32
	var cf, cg, ch, ci, cj, ck, cl, jB, jC, at, au, av, aw, ax, ay, az int32
	var jD, jE, jF, jG, jH, jI, aK, aL, aM, aN, aO, aP, aQ, jJ, jK, bA int32
	var bB, bC, bD, bE, bF, aR, aS, aT, aU, aV, aW, jL, jM, aX, aY, aZ int32
	var a0, a1, G, H, I, J, K, jN, jO, cm, cn, co, cp, jP, jQ, jR int32
	var jS, do, dp, bG, bH, jT, jU, jV, jW, jX, jY, cq, cr, jZ, j0, aA int32
	var cs, j1, j2, j3, bI int32
	var ow int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ka, kf, kJ, lf, lk, lM, mq, mG, mJ, m5, nj, ns, nV, nY, n8, ol
	_, _ = op, ou
	dq = 0
	j4 = m.G0
	b = j4 - 320
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = dq
	j5 = m.G1
	ow = *(*int64)(unsafe.Add(a, uint32(j5)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ow
	if l3 == dq {
		goto O
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ct < 0 {
		goto e
	}
	if ct == 0 {
		goto O
	}
	switch l2 {
	case 0:
		goto P
	case 1:
		goto bw
	default:
	}
bx:
	*(*int32)(unsafe.Add(a, uint32(b+272))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 1
	bL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bL + 44704
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bL + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bL + 107542
	kd = m.G16
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	kf = m.Env.PyErr_Format(m, ke, bL+106922, b+256)
	a = m.M
e:
	j3 = m.G1
	Fn780(m, j3+44677, 1806, j3+2244)
	a = m.M
	bI = 0
j:
	m.G0 = b + 320
	return bI
k:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if cs == 0 {
		bI = aA
		goto j
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < j1 {
		bI = aA
		goto j
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = j2
	if j2 != 0 {
		bI = aA
		goto j
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
	bI = aA
	goto j
Q:
	jZ = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < jZ {
		aA = cr
		goto k
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = j0
	if j0 != 0 {
		aA = cr
		goto k
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
	aA = cr
	goto k
R:
	jT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < jT {
		goto S
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = jU
	if jU != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
S:
	if bG == 0 {
		goto C
	}
	jV = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < jV {
		goto C
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = jW
	if jW != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
C:
	if bH == 0 {
		goto D
	}
	jX = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < jX {
		goto D
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = jY
	if jY != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
D:
	if do == 0 {
		aA = dp
		goto k
	}
	cq = do
	cr = dp
	goto Q
T:
	do = jQ
	dp = 0
	bG = jR
	bH = jS
	goto R
l:
	jP = m.G1
	Fn780(m, jP+44677, cp, jP+2244)
	a = m.M
	jQ = cm
	jR = cn
	jS = co
	goto T
c:
	jN = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < jN {
		cm = G
		cn = I
		co = J
		cp = K
		goto l
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = jO
	if jO != 0 {
		cm = G
		cn = I
		co = J
		cp = K
		goto l
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	cm = G
	cn = I
	co = J
	cp = K
	goto l
g:
	if aY == 0 {
		cm = aX
		cn = aZ
		co = a0
		cp = a1
		goto l
	}
	G = aX
	H = aY
	I = aZ
	J = a0
	K = a1
	goto c
m:
	jL = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < jL {
		aX = aR
		aY = aS
		aZ = aT
		a0 = aV
		a1 = aW
		goto g
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = jM
	if jM != 0 {
		aX = aR
		aY = aS
		aZ = aT
		a0 = aV
		a1 = aW
		goto g
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	aX = aR
	aY = aS
	aZ = aT
	a0 = aV
	a1 = aW
	goto g
n:
	if bD == 0 {
		aX = bA
		aY = bB
		aZ = bC
		a0 = bE
		a1 = bF
		goto g
	}
	aR = bA
	aS = bB
	aT = bC
	aU = bD
	aV = bE
	aW = bF
	goto m
o:
	jJ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < jJ {
		bA = aK
		bB = aL
		bC = aM
		bD = aN
		bE = aO
		bF = aQ
		goto n
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = jK
	if jK != 0 {
		bA = aK
		bB = aL
		bC = aM
		bD = aN
		bE = aO
		bF = aQ
		goto n
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	bA = aK
	bB = aL
	bC = aM
	bD = aN
	bE = aO
	bF = aQ
	goto n
U:
	jI = 0
	aK = jD
	aL = jE
	aM = jF
	aN = jI
	aO = jI
	aP = jG
	aQ = jH
	goto o
f:
	if ay == 0 {
		bA = at
		bB = au
		bC = av
		bD = aw
		bE = ax
		bF = az
		goto n
	}
	aK = at
	aL = au
	aM = av
	aN = aw
	aO = ax
	aP = ay
	aQ = az
	goto o
p:
	jB = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < jB {
		goto V
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = jC
	if jC != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
V:
	at = ci
	au = cf
	av = cg
	aw = ch
	ax = cl
	ay = ck
	az = cj
	goto f
W:
	jA = 0
	aJ = ju
	cf = jA
	cg = jv
	ch = jA
	ci = jw
	cj = jx
	ck = jy
	cl = jz
	goto p
X:
	ju = jq
	jv = jr
	jw = jp
	jx = js
	jy = 0
	jz = jt
	goto W
Y:
	jp = d
	jq = al
	jr = jo
	js = 1816
	jt = 0
	goto X
Z:
	aJ = jh
	cf = ji
	cg = jj
	ch = 0
	ci = jk
	cj = jl
	ck = jm
	cl = jn
	goto p
a:
	jg = m.G1
	Fn780(m, jg+44677, i, jg+2244)
	a = m.M
	jQ = h
	jR = j
	jS = k
	goto T
aa:
	if dP != 0 {
		goto by
	}
	ks = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[4])))
	ku = m.G5
	U = Fn769(m, kt)
	a = m.M
	if U != 0 {
		goto bz
	}
	h = d
	i = 1814
	j = ku
	k = 0
	goto a
E:
	dO = m.G1
	Fn780(m, dO+44677, 1810, dO+2244)
	a = m.M
	cq = d
	cr = 0
	goto Q
F:
	kj = *(*int32)(unsafe.Add(a, uint32(L)+4))
	kk = m.G32
	if kj == kk {
		goto bA
	}
	aB = 0
	a3 = L
	dE = b + 316
	dF = -2147483648
bB:
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = dG
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aB
	l = Fn772(m, a3, dE, dF)
	a = m.M
	if aB == dG {
		goto G
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dH {
		goto G
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dI
	if dI != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
G:
	dJ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < dJ {
		goto ab
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = dK
	if dK != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
ab:
	if l == 0 {
		goto E
	}
	kl = m.G5
	dL = *(*int32)(unsafe.Add(a, uint32(kl)))
	if 1073741823 < dL {
		goto bC
	}
	km = m.G5
	*(*int32)(unsafe.Add(a, uint32(km))) = dL + 1
bC:
	kn = m.G26
	if d == kn {
		goto ac
	}
	ko = m.G14
	if d == ko {
		goto ac
	}
	kp = m.G5
	if d != kp {
		goto bD
	}
ac:
	kq = m.G26
	dP = base.B2i32(d == kq)
	goto aa
bE:
	dy = m.Env.PyErr_Occurred(m)
	a = m.M
	if dy == 0 {
		goto bF
	}
	kg = m.G20
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	ki = m.Env.PyErr_GivenExceptionMatches(m, dy, kh)
	a = m.M
	if ki == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bF:
	dz = Fn783(m, cw)
	a = m.M
	if dz == 0 {
		goto E
	}
	L = dz
	goto F
bG:
	if ak == 0 {
		goto e
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dw {
		goto e
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dx
	if dx != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	goto e
H:
	dt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dt {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dt + 1
bH:
	du = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[2])))
	cw = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[3])))
	kc = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, kb, cw, kc)
	a = m.M
	if a2 == 0 {
		goto bE
	}
	dv = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dv {
		L = a2
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = dv + 1
	L = a2
	goto F
O:
	if l2 != 1 {
		goto bx
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l1)))
	ds = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < ds {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = ds + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bK
	d = bK
	goto H
P:
	cv = 0
	j6 = m.G1
	j7 = Fn927(m, l3, l1+l2<<2, b+312, cv, b+308, l2, ct, j6+44704, cv)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if j7 < cv {
		goto bG
	}
	if l2 != 0 {
		d = ak
		goto H
	}
	if ak != 0 {
		d = ak
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b+304))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 1
	bJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = bJ + 44704
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bJ + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = bJ + 107542
	j8 = m.G16
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	ka = m.Env.PyErr_Format(m, j9, bJ+106922, b+288)
	a = m.M
	goto e
bw:
	cu = *(*int32)(unsafe.Add(a, uint32(l1)))
	dr = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < dr {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = dr + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = cu
	goto P
bA:
	cx = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(L)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < dA {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = dA + 1
bK:
	dB = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < dB {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = dB + 1
bL:
	dC = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dC {
		goto ad
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dD
	if dD != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ad:
	aB = cy
	a3 = cx
	dE = b + 312
	dF = 1
	goto bB
bD:
	dM = 0
	dN = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	kr = m.G5
	if dM <= dN {
		dP = dN
		goto aa
	}
	h = d
	i = 1813
	j = kr
	k = dM
	goto a
ae:
	h = d
	i = 1817
	j = jf
	k = 0
	goto a
q:
	je = 0
	at = ca
	au = je
	av = cb
	aw = je
	ax = cc
	ay = ce
	az = cd
	goto f
af:
	i8 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < i8 {
		goto ag
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = i9
	if i9 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ag:
	ja = 1817
	jb = 0
	oq = m.G5
	or = Fn1035(m)
	a = m.M
	if or != 0 {
		ca = d
		cb = oq
		cc = jb
		cd = ja
		ce = W
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = i7
	jc = m.G1
	if W != 0 {
		goto bM
	}
	jd = 29282
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = jc + jd
	os = m.G34
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	ou = m.Env.PyErr_Format(m, ot, jc+55781, b+240)
	a = m.M
	ov = m.G5
	ca = d
	cb = ov
	cc = jb
	cd = ja
	ce = W
	goto q
ah:
	G = g
	H = an
	I = c
	J = 0
	K = 1822
	goto c
I:
	h = g
	i = 1825
	j = c
	k = 0
	goto a
r:
	aR = b5
	aS = 0
	aT = b6
	aU = b7
	aV = b8
	aW = b9
	goto m
ai:
	i1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < i1 {
		goto aj
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = i2
	if i2 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aj:
	i3 = 1825
	i4 = 0
	om = Fn1035(m)
	a = m.M
	if om != 0 {
		ca = g
		cb = c
		cc = i4
		cd = i3
		ce = ab
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = i0
	i5 = m.G1
	if ab != 0 {
		goto bO
	}
	i6 = 29282
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = i5 + i6
	on = m.G34
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	op = m.Env.PyErr_Format(m, oo, i5+55781, b+192)
	a = m.M
	ca = g
	cb = c
	cc = i4
	cd = i3
	ce = ab
	goto q
b:
	h = Q
	i = R
	j = S
	k = T
	goto a
s:
	aR = f
	aS = b2
	aT = c
	aU = b3
	aV = e
	aW = b4
	goto m
ak:
	b2 = 0
	b3 = ap
	b4 = 1830
	goto s
al:
	Q = f
	R = 1835
	S = iZ
	T = e
	goto b
J:
	Q = v
	R = 1836
	S = n
	T = w
	goto b
d:
	G = af
	H = ag
	I = ah
	J = aj
	K = ai
	goto c
am:
	iV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < iV {
		goto an
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = iW
	if iW != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
an:
	oi = Fn1035(m)
	a = m.M
	if oi != 0 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = iU
	iX = m.G1
	if ar != 0 {
		goto bR
	}
	iY = 29282
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iX + iY
	oj = m.G34
	ok = *(*int32)(unsafe.Add(a, uint32(oj)))
	ol = m.Env.PyErr_Format(m, ok, iX+55781, b+80)
	a = m.M
bQ:
	at = v
	au = 0
	av = n
	aw = 0
	ax = w
	ay = ar
	az = 1836
	goto f
ao:
	h = B
	i = 1839
	j = n
	k = u
	goto a
t:
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
	h = bX
	i = bY
	j = bZ
	k = b0
	goto a
by:
	cE = 0
	kP = m.G5
	al = Fn948(m, d, cE, cE)
	a = m.M
	if al != 0 {
		goto bT
	}
	h = d
	i = 1816
	j = kP
	k = cE
	goto a
bz:
	kv = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[5])))
	kw = *(*int32)(unsafe.Add(a, uint32(U)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(kw)+72))
	if dR == 0 {
		goto bU
	}
	kx = m.T0[dR].(func(*base.Module, int32, int32) int32)(m, U, dQ)
	a = m.M
	C = kx
bV:
	kz = m.G5
	if C != 0 {
		goto bW
	}
	jD = d
	jE = 0
	jF = kz
	jG = U
	jH = 1814
	goto U
bU:
	ky = m.Env.PyObject_GetAttr(m, U, dQ)
	a = m.M
	C = ky
	goto bV
bW:
	dS = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dS {
		goto ap
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dT
	if dT != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ap:
	kA = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[6])))
	dU = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dU {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = dU + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = d
	kB = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aC
	dV = 0
	V = m.Env.PyObject_VectorcallMethod(m, kC, b+312, int32(-2147483646), dV)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dW {
		goto aq
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dX
	if dX != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aq:
	kD = m.G5
	if V == 0 {
		G = d
		H = C
		I = kD
		J = dV
		K = 1815
		goto c
	}
	dY = *(*int32)(unsafe.Add(a, uint32(V)+4))
	kE = m.G33
	if dY == kE {
		goto bY
	}
	kF = m.G5
	if V != kF {
		dZ = m.G1
		kG = *(*int32)(unsafe.Add(a, uint32(dY)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = dZ + 29556
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = kG
		kH = m.G16
		kI = *(*int32)(unsafe.Add(a, uint32(kH)))
		kJ = m.Env.PyErr_Format(m, kI, dZ+29047, b)
		a = m.M
		d0 = 0
		kK = m.G5
		at = d
		au = C
		av = kK
		aw = d0
		ax = d0
		ay = V
		az = 1815
		goto f
	}
bY:
	kL = *(*int32)(unsafe.Add(a, uint32(C)+4))
	kM = m.G32
	if kL == kM {
		goto bZ
	}
	cB = 0
	a4 = C
	d5 = b + 316
	d6 = -2147483647
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = V
	a5 = Fn772(m, a4, d5, d6)
	a = m.M
	Fn746(m, cB)
	a = m.M
	d7 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < d7 {
		goto ar
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = d8
	if d8 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ar:
	d9 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < d9 {
		goto as
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = ea
	if ea != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
as:
	eb = 1814
	kN = m.G5
	cC = 0
	if a5 == cC {
		h = d
		i = eb
		j = kN
		k = cC
		goto a
	}
	ec = 0
	Fn815(m, a5, ec, ec)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(a5)))
	kO = m.G5
	if 1073741823 < ed {
		h = d
		i = eb
		j = kO
		k = cC
		goto a
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = ee
	ef = 1814
	cD = 0
	eg = m.G5
	if ee == cD {
		bX = d
		bY = ef
		bZ = eg
		b0 = cD
		b1 = a5
		goto t
	}
	h = d
	i = ef
	j = eg
	k = cD
	goto a
bZ:
	cz = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(C)+12))
	d1 = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < d1 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = d1 + 1
b1:
	d2 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < d2 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = d2 + 1
b2:
	d3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < d3 {
		goto at
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = d4
	if d4 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
at:
	cB = cA
	a4 = cz
	d5 = b + 312
	d6 = 2
	goto b0
bT:
	eh = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[2])))
	cF = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[8])))
	kR = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, kQ, cF, kR)
	a = m.M
	if a6 == 0 {
		goto b3
	}
	ei = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ei {
		am = a6
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = ei + 1
	am = a6
au:
	el = 0
	em = m.Env.PySequence_Contains(m, am, al)
	a = m.M
	kX = m.G5
	if el <= em {
		goto b4
	}
	jh = al
	ji = am
	jj = kX
	jk = d
	jl = 1816
	jm = 0
	jn = el
	goto Z
b3:
	ej = m.Env.PyErr_Occurred(m)
	a = m.M
	if ej == 0 {
		goto b5
	}
	kS = m.G20
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	kU = m.G5
	kV = m.Env.PyErr_GivenExceptionMatches(m, ej, kT)
	a = m.M
	if kV == 0 {
		jo = kU
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b5:
	kW = m.G5
	ek = Fn783(m, cF)
	a = m.M
	if ek == 0 {
		jo = kW
		goto Y
	}
	am = ek
	goto au
b4:
	en = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < en {
		goto av
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eo
	if eo != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
av:
	ep = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ep {
		goto aw
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eq
	if eq != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aw:
	kY = m.G5
	if em != 1 {
		g = d
		c = kY
		goto ax
	}
	er = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[2])))
	cG = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[9])))
	k0 = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	a7 = m.Env.X_PyDict_GetItem_KnownHash(m, kZ, cG, k0)
	a = m.M
	if a7 == 0 {
		goto b6
	}
	es = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < es {
		N = a7
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = es + 1
	N = a7
ay:
	k6 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	k7 = m.G32
	if k6 == k7 {
		goto b7
	}
	a8 = N
	ez = b + 316
	aD = 0
	eA = -2147483647
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aD
	p = Fn772(m, a8, ez, eA)
	a = m.M
	if aD == 0 {
		goto K
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eB {
		goto K
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eC
	if eC != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
K:
	eD = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eD {
		goto az
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = eE
	if eE != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
az:
	eF = 0
	k8 = m.G5
	if p != 0 {
		goto b9
	}
	h = d
	i = 1817
	j = k8
	k = eF
	goto a
h:
	h0 = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[2])))
	dh = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[10])))
	nJ = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	bu = m.Env.X_PyDict_GetItem_KnownHash(m, nI, dh, nJ)
	a = m.M
	if bu == 0 {
		goto ca
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < h1 {
		P = bu
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = h1 + 1
	P = bu
aA:
	nN = *(*int32)(unsafe.Add(a, uint32(P)+4))
	nO = m.G32
	if nN == nO {
		goto cb
	}
	bv = P
	h8 = b + 316
	aI = 0
	h9 = -2147483647
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aI
	o = Fn772(m, bv, h8, h9)
	a = m.M
	if aI == 0 {
		goto L
	}
	ia = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ia {
		goto L
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ib
	if ib != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
L:
	ic = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ic {
		goto aB
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = id
	if id != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
aB:
	if o == 0 {
		goto J
	}
	ie = *(*int32)(unsafe.Add(a, uint32(o)+4))
	nP = m.G13
	if ie == nP {
		goto cd
	}
	nQ = m.G11
	if ie != nQ {
		goto ce
	}
	ig = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if ig != 2 {
		bw = ig
		goto aC
	}
	ih = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(ih)))
	ii = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ii {
		ij = ih
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = ii + 1
	nR = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ij = nR
cf:
	dk = *(*int32)(unsafe.Add(a, uint32(ij)+4))
	ik = *(*int32)(unsafe.Add(a, uint32(dk)))
	if ik <= 1073741823 {
		dm = dk
		ir = ik
		is = bS
		goto aD
	}
	bx = dk
	by = bS
aE:
	it = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < it {
		B = bx
		u = by
		goto u
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = iu
	if iu == 0 {
		iA = bx
		iB = o
		iC = by
		goto aF
	}
	B = bx
	u = by
u:
	if w == 0 {
		goto M
	}
	iD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < iD {
		goto M
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = iE
	if iE != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
M:
	iF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < iF {
		goto aG
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = iG
	if iG != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aG:
	n2 = m.G5
	if n == n2 {
		goto v
	}
	as = m.Env.PyList_New(m, int32(1))
	a = m.M
	if as != 0 {
		goto cg
	}
	h = B
	i = 1838
	j = n
	k = u
	goto a
aH:
	if g2 != 0 {
		goto ch
	}
	mR = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[4])))
	ac = Fn769(m, mS)
	a = m.M
	if ac != 0 {
		goto ci
	}
	Q = f
	R = 1827
	S = c
	T = e
	goto b
cj:
	gZ = fy + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gZ
	g0 = 1819
	g1 = 0
	if gZ != 0 {
		h = r
		i = g0
		j = x
		k = g1
		goto a
	}
	bX = r
	bY = g0
	bZ = x
	b0 = g1
	b1 = be
	goto t
ck:
	fz = 0
	lP = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[11])))
	if s == fA {
		bh = fz
		goto w
	}
	lQ = m.G5
	if s != lQ {
		goto cl
	}
	bh = 1
w:
	fI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fI {
		goto aI
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fJ
	if fJ != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aI:
	if bh != 0 {
		goto cm
	}
	v = g
	n = c
	w = 0
	goto h
cn:
	ly = m.G1
	lz = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[4])))
	X = Fn769(m, lz)
	a = m.M
	if X != 0 {
		goto co
	}
	cU = 1819
	cV = eF
aJ:
	h = r
	i = cU
	j = x
	k = cV
	goto a
ax:
	cO = 0
	s = Fn948(m, g, cO, cO)
	a = m.M
	if s != 0 {
		goto ck
	}
	h = g
	i = 1821
	j = c
	k = cO
	goto a
b6:
	et = m.Env.PyErr_Occurred(m)
	a = m.M
	if et == 0 {
		goto cp
	}
	k1 = m.G20
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	k3 = m.G5
	k4 = m.Env.PyErr_GivenExceptionMatches(m, et, k2)
	a = m.M
	if k4 == 0 {
		jf = k3
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cp:
	k5 = m.G5
	eu = Fn783(m, cG)
	a = m.M
	if eu == 0 {
		jf = k5
		goto ae
	}
	N = eu
	goto ay
b7:
	cH = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(N)+12))
	ev = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < ev {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = ev + 1
cq:
	ew = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < ew {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = ew + 1
cr:
	ex = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ex {
		goto aK
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ey
	if ey != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aK:
	a8 = cH
	ez = b + 312
	aD = cI
	eA = 2
	goto b8
b9:
	eG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	k9 = m.G13
	if eG == k9 {
		goto cs
	}
	la = m.G11
	if eG != la {
		goto ct
	}
	eH = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if eH != 2 {
		a9 = eH
		goto aL
	}
	eI = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(eI)))
	eJ = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < eJ {
		eK = eI
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = eJ + 1
	lb = *(*int32)(unsafe.Add(a, uint32(p)+12))
	eK = lb
cu:
	cJ = *(*int32)(unsafe.Add(a, uint32(eK)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if eL <= 1073741823 {
		cM = cJ
		eS = eL
		eT = bM
		goto aM
	}
	ba = cJ
	bb = bM
aN:
	eU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eU {
		r = ba
		x = bb
		goto x
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eV
	if eV == 0 {
		e2 = ba
		e3 = p
		e4 = bb
		goto aO
	}
	r = ba
	x = bb
x:
	lr = m.G5
	e5 = *(*int32)(unsafe.Add(a, uint32(lr)))
	if 1073741823 < e5 {
		goto aP
	}
	ls = m.G5
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(ls))) = e6
	if e6 != 0 {
		goto aP
	}
	lt = m.G5
	m.Env.X_Py_Dealloc(m, lt)
	a = m.M
aP:
	e7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e7 {
		goto aQ
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e8
	if e8 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aQ:
	lu = m.G26
	if r == lu {
		goto aR
	}
	lv = m.G14
	if r == lv {
		goto aR
	}
	lw = m.G5
	if r != lw {
		goto cv
	}
aR:
	lx = m.G26
	fa = base.B2i32(r == lx)
cw:
	if fa == 0 {
		goto cn
	}
	g = r
	c = x
	goto ax
aO:
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
	r = e2
	x = e4
	goto x
cx:
	eX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eX {
		goto aS
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eY
	if eY != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aS:
	ln = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(ln)+112))
	W = m.T0[cN].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if W != 0 {
		goto cy
	}
	i7 = 0
	goto af
aT:
	G = d
	H = p
	I = eW
	J = 0
	K = 1817
	goto c
ct:
	lm = m.G5
	y = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if y != 0 {
		goto cx
	}
	eW = lm
	goto aT
aM:
	*(*int32)(unsafe.Add(a, uint32(cM))) = eS + 1
	ba = cM
	bb = eT
	goto aN
cz:
	bN = *(*int32)(unsafe.Add(a, uint32(p)+16))
	eQ = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < eQ {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = eQ + 1
cA:
	cL = *(*int32)(unsafe.Add(a, uint32(p)+20))
	eR = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741824 <= eR {
		ba = cL
		bb = bN
		goto aN
	}
	cM = cL
	eS = eR
	eT = bN
	goto aM
aL:
	if a9 < 3 {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 2
	lc = m.G1
	ld = m.G34
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	lf = m.Env.PyErr_Format(m, le, lc+107006, b+208)
	a = m.M
	lg = m.G5
	eW = lg
	goto aT
cs:
	eM = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if eM == 2 {
		goto cz
	}
	a9 = eM
	goto aL
cB:
	cK = 0
	lh = m.G5
	eN = 1817
	if a9 < cK {
		G = d
		H = p
		I = lh
		J = cK
		K = eN
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = a9
	eO = m.G1
	if a9 == 1 {
		goto cC
	}
	eP = 29282
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = eO + eP
	li = m.G34
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	lk = m.Env.PyErr_Format(m, lj, eO+55781, b+224)
	a = m.M
	ll = m.G5
	G = d
	H = p
	I = ll
	J = cK
	K = eN
	goto c
cC:
	eP = 107542
	goto cD
cy:
	bc = m.T0[cN].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if bc == 0 {
		i7 = 1
		goto af
	}
	eZ = 0
	lo = m.T0[cN].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	lp = Fn1038(m, lo, 2)
	a = m.M
	lq = m.G5
	if !(eZ <= lp) {
		aJ = bc
		cf = 0
		cg = lq
		ch = y
		ci = d
		cj = 1817
		ck = W
		cl = eZ
		goto p
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < e0 {
		r = bc
		x = W
		goto x
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = e1
	if e1 != 0 {
		r = bc
		x = W
		goto x
	}
	e2 = bc
	e3 = y
	e4 = W
	goto aO
cv:
	e9 = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if 0 <= e9 {
		fa = e9
		goto cw
	}
	h = r
	i = 1818
	j = x
	k = 0
	goto a
co:
	lA = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[5])))
	lB = *(*int32)(unsafe.Add(a, uint32(X)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(lB)+72))
	if fc == 0 {
		goto cE
	}
	lC = m.T0[fc].(func(*base.Module, int32, int32) int32)(m, X, fb)
	a = m.M
	D = lC
cF:
	if D != 0 {
		goto cG
	}
	cP = 0
	aK = r
	aL = cP
	aM = x
	aN = cP
	aO = cP
	aP = X
	aQ = 1819
	goto o
cE:
	lD = m.Env.PyObject_GetAttr(m, X, fb)
	a = m.M
	D = lD
	goto cF
cG:
	fd = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fd {
		goto aU
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fe
	if fe != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aU:
	lE = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[6])))
	ff = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ff {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = ff + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = x
	lF = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aE
	fg = 0
	Y = m.Env.PyObject_VectorcallMethod(m, lG, b+312, int32(-2147483646), fg)
	a = m.M
	fh = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fh {
		goto aV
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fi
	if fi != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aV:
	if Y == 0 {
		b5 = r
		b6 = x
		b7 = D
		b8 = fg
		b9 = 1820
		goto r
	}
	fj = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	lH = m.G33
	if fj == lH {
		goto cI
	}
	lI = m.G5
	if Y != lI {
		fk = m.G1
		lJ = *(*int32)(unsafe.Add(a, uint32(fj)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = fk + 29556
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = lJ
		lK = m.G16
		lL = *(*int32)(unsafe.Add(a, uint32(lK)))
		lM = m.Env.PyErr_Format(m, lL, fk+29047, b+16)
		a = m.M
		fl = 0
		at = r
		au = fl
		av = x
		aw = D
		ax = fl
		ay = Y
		az = 1820
		goto f
	}
cI:
	lN = *(*int32)(unsafe.Add(a, uint32(D)+4))
	lO = m.G32
	if lN == lO {
		goto cJ
	}
	fq = b + 316
	cS = 0
	fr = -2147483647
	bd = D
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = Y
	be = Fn772(m, bd, fq, fr)
	a = m.M
	Fn746(m, cS)
	a = m.M
	fs = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fs {
		goto aW
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ft
	if ft != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aW:
	fu = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fu {
		goto aX
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fv
	if fv != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aX:
	fw = 1819
	cT = 0
	if be == cT {
		cU = fw
		cV = cT
		goto aJ
	}
	fx = 0
	Fn815(m, be, fx, fx)
	a = m.M
	fy = *(*int32)(unsafe.Add(a, uint32(be)))
	if fy <= 1073741823 {
		goto cj
	}
	cU = fw
	cV = cT
	goto aJ
cJ:
	cQ = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(D)+12))
	fm = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < fm {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = fm + 1
cL:
	fn = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < fn {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = fn + 1
cM:
	fo = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fo {
		goto aY
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fp
	if fp != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aY:
	fq = b + 312
	cS = cR
	fr = 2
	bd = cQ
	goto cK
cl:
	lR = *(*int32)(unsafe.Add(a, uint32(s)+4))
	lS = m.G33
	if lR != lS {
		goto cN
	}
	lT = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if lT != 1 {
		goto cO
	}
	bf = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cW = bf & 32
	fB = int32(uint32(bf)>>2) & 7
	if fB == 1 {
		goto cP
	}
	if fB != 2 {
		goto cQ
	}
	if cW == 0 {
		goto cR
	}
	if bf&64 != 0 {
		goto cS
	}
	fC = 28
cT:
	lU = int32(*(*uint16)(unsafe.Add(a, uint32(s+fC))))
	bg = lU
y:
	if bg == 60 {
		bh = fz
		goto w
	}
cO:
	bh = 1
	goto w
cN:
	fG = 0
	l6 = m.Env.PyObject_RichCompare(m, s, fA, int32(3))
	a = m.M
	fH = Fn963(m, l6)
	a = m.M
	if fH < fG {
		aX = g
		aY = s
		aZ = c
		a0 = fG
		a1 = 1821
		goto g
	}
	bh = fH
	goto w
cQ:
	if cW == 0 {
		goto cU
	}
	if bf&64 != 0 {
		goto cV
	}
	fE = 28
cW:
	fF = s + fE
cX:
	l5 = *(*int32)(unsafe.Add(a, uint32(fF)))
	bg = l5
	goto y
cR:
	lY = *(*int32)(unsafe.Add(a, uint32(s)+28))
	lZ = int32(*(*uint16)(unsafe.Add(a, uint32(lY))))
	bg = lZ
	goto y
cP:
	if cW == 0 {
		goto cY
	}
	if bf&64 != 0 {
		goto cZ
	}
	fD = 28
c0:
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(s+fD))))
	bg = lV
	goto y
cS:
	fC = 20
	goto cT
cY:
	lW = *(*int32)(unsafe.Add(a, uint32(s)+28))
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(lW))))
	bg = lX
	goto y
cZ:
	fD = 20
	goto c0
cU:
	l4 = *(*int32)(unsafe.Add(a, uint32(s)+28))
	fF = l4
	goto cX
cV:
	fE = 20
	goto cW
cm:
	cX = 0
	an = Fn948(m, g, cX, cX)
	a = m.M
	if an == 0 {
		h = g
		i = 1822
		j = c
		k = cX
		goto a
	}
	fK = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[2])))
	cY = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[12])))
	l8 = *(*int32)(unsafe.Add(a, uint32(cY)+12))
	bi = m.Env.X_PyDict_GetItem_KnownHash(m, l7, cY, l8)
	a = m.M
	if bi == 0 {
		goto c1
	}
	fL = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fL {
		ao = bi
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = fL + 1
	ao = bi
aZ:
	fO = 0
	fP = m.Env.PySequence_Contains(m, ao, an)
	a = m.M
	if fO <= fP {
		goto c2
	}
	aR = g
	aS = an
	aT = c
	aU = ao
	aV = fO
	aW = 1822
	goto m
c1:
	fM = m.Env.PyErr_Occurred(m)
	a = m.M
	if fM == 0 {
		goto c3
	}
	l9 = m.G20
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	mb = m.Env.PyErr_GivenExceptionMatches(m, fM, ma)
	a = m.M
	if mb == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c3:
	fN = Fn783(m, cY)
	a = m.M
	if fN == 0 {
		goto ah
	}
	ao = fN
	goto aZ
c2:
	fQ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fQ {
		goto a0
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fR
	if fR != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
a0:
	fS = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fS {
		goto a1
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fT
	if fT != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
a1:
	if fP != 1 {
		goto c4
	}
	mc = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[4])))
	Z = Fn769(m, md)
	a = m.M
	if Z != 0 {
		goto c5
	}
	h = g
	i = 1823
	j = c
	k = 0
	goto a
c4:
	gj = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[2])))
	c5 = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[13])))
	mu = *(*int32)(unsafe.Add(a, uint32(c5)+12))
	bl = m.Env.X_PyDict_GetItem_KnownHash(m, mt, c5, mu)
	a = m.M
	if bl == 0 {
		goto c6
	}
	gk = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gk {
		O = bl
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = gk + 1
	O = bl
a2:
	my = *(*int32)(unsafe.Add(a, uint32(O)+4))
	mz = m.G32
	if my == mz {
		goto c7
	}
	aG = 0
	bm = O
	gs = b + 316
	gt = -2147483647
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aG
	q = Fn772(m, bm, gs, gt)
	a = m.M
	if aG == 0 {
		goto N
	}
	gu = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gu {
		goto N
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = gv
	if gv != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
N:
	gw = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gw {
		goto a3
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = gx
	if gx != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
a3:
	if q == 0 {
		goto I
	}
	gy = *(*int32)(unsafe.Add(a, uint32(q)+4))
	mA = m.G13
	if gy == mA {
		goto c9
	}
	mB = m.G11
	if gy != mB {
		goto da
	}
	gz = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if gz != 2 {
		bn = gz
		goto a4
	}
	gA = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(gA)))
	gB = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < gB {
		gC = gA
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = gB + 1
	mC = *(*int32)(unsafe.Add(a, uint32(q)+12))
	gC = mC
db:
	c8 = *(*int32)(unsafe.Add(a, uint32(gC)+4))
	gD = *(*int32)(unsafe.Add(a, uint32(c8)))
	if gD <= 1073741823 {
		db = c8
		gK = gD
		gL = bO
		goto a5
	}
	bo = c8
	bp = bO
a6:
	gM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gM {
		f = bo
		e = bp
		goto z
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gN
	if gN == 0 {
		gT = bo
		gU = q
		gV = bp
		goto a7
	}
	f = bo
	e = bp
z:
	gW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gW {
		goto a8
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gX
	if gX != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a8:
	mN = m.G26
	if f == mN {
		goto a9
	}
	mO = m.G14
	if f == mO {
		goto a9
	}
	mP = m.G5
	if f != mP {
		goto dc
	}
a9:
	mQ = m.G26
	g2 = base.B2i32(f == mQ)
	goto aH
c5:
	me = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[5])))
	mf = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(mf)+72))
	if fV == 0 {
		goto dd
	}
	mg = m.T0[fV].(func(*base.Module, int32, int32) int32)(m, Z, fU)
	a = m.M
	E = mg
de:
	if E != 0 {
		goto df
	}
	jD = g
	jE = 0
	jF = c
	jG = Z
	jH = 1823
	goto U
dd:
	mh = m.Env.PyObject_GetAttr(m, Z, fU)
	a = m.M
	E = mh
	goto de
df:
	fW = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fW {
		goto ba
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fX
	if fX != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ba:
	mi = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[6])))
	fY = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fY {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = fY + 1
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = g
	mj = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aF
	cZ = 0
	aa = m.Env.PyObject_VectorcallMethod(m, mk, b+312, int32(-2147483646), cZ)
	a = m.M
	fZ = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fZ {
		goto bb
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = f0
	if f0 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bb:
	f1 = 1824
	if aa == 0 {
		jp = g
		jq = E
		jr = c
		js = f1
		jt = cZ
		goto X
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ml = m.G33
	if f2 == ml {
		goto dh
	}
	mm = m.G5
	if aa != mm {
		f3 = m.G1
		mn = *(*int32)(unsafe.Add(a, uint32(f2)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = f3 + 29556
		*(*int32)(unsafe.Add(a, uint32(b)+100)) = mn
		mo = m.G16
		mp = *(*int32)(unsafe.Add(a, uint32(mo)))
		mq = m.Env.PyErr_Format(m, mp, f3+29047, b+96)
		a = m.M
		ju = E
		jv = c
		jw = g
		jx = f1
		jy = aa
		jz = cZ
		goto W
	}
dh:
	mr = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ms = m.G32
	if mr == ms {
		goto di
	}
	bj = E
	c2 = 0
	f8 = b + 316
	f9 = -2147483647
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = aa
	bk = Fn772(m, bj, f8, f9)
	a = m.M
	Fn746(m, c2)
	a = m.M
	ga = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ga {
		goto bc
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gb
	if gb != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bc:
	gc = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gc {
		goto bd
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gd
	if gd != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bd:
	ge = 1823
	c3 = 0
	if bk == c3 {
		h = g
		i = ge
		j = c
		k = c3
		goto a
	}
	gf = 0
	Fn815(m, bk, gf, gf)
	a = m.M
	gg = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gg {
		h = g
		i = ge
		j = c
		k = c3
		goto a
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gh
	gi = 1823
	c4 = 0
	if gh == c4 {
		bX = g
		bY = gi
		bZ = c
		b0 = c4
		b1 = bk
		goto t
	}
	h = g
	i = gi
	j = c
	k = c4
	goto a
di:
	c0 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	f4 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < f4 {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = f4 + 1
dk:
	f5 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < f5 {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = f5 + 1
dl:
	f6 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < f6 {
		goto be
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = f7
	if f7 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
be:
	bj = c0
	c2 = c1
	f8 = b + 312
	f9 = 2
	goto dj
c6:
	gl = m.Env.PyErr_Occurred(m)
	a = m.M
	if gl == 0 {
		goto dm
	}
	mv = m.G20
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	mx = m.Env.PyErr_GivenExceptionMatches(m, gl, mw)
	a = m.M
	if mx == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dm:
	gm = Fn783(m, c5)
	a = m.M
	if gm == 0 {
		goto I
	}
	O = gm
	goto a2
c7:
	c6 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	gn = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < gn {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = gn + 1
dn:
	gp = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < gp {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = gp + 1
do:
	gq = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gq {
		goto bf
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gr
	if gr != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bf:
	aG = c7
	bm = c6
	gs = b + 312
	gt = 2
	goto c8
a7:
	m.Env.X_Py_Dealloc(m, gU)
	a = m.M
	f = gT
	e = gV
	goto z
dp:
	gO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gO {
		goto bg
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gP
	if gP != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bg:
	mK = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(mK)+112))
	ab = m.T0[dc].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	if ab != 0 {
		goto dq
	}
	i0 = 0
	goto ai
bh:
	b5 = g
	b6 = c
	b7 = q
	b8 = 0
	b9 = 1825
	goto r
da:
	z = m.Env.PyObject_GetIter(m, q)
	a = m.M
	if z != 0 {
		goto dp
	}
	goto bh
a5:
	*(*int32)(unsafe.Add(a, uint32(db))) = gK + 1
	bo = db
	bp = gL
	goto a6
dr:
	bP = *(*int32)(unsafe.Add(a, uint32(q)+16))
	gI = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < gI {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = gI + 1
ds:
	da = *(*int32)(unsafe.Add(a, uint32(q)+20))
	gJ = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741824 <= gJ {
		bo = da
		bp = bP
		goto a6
	}
	db = da
	gK = gJ
	gL = bP
	goto a5
a4:
	if bn < 3 {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 2
	mD = m.G1
	mE = m.G34
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	mG = m.Env.PyErr_Format(m, mF, mD+107006, b+160)
	a = m.M
	goto bh
c9:
	gE = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if gE == 2 {
		goto dr
	}
	bn = gE
	goto a4
dt:
	c9 = 0
	gF = 1825
	if bn < c9 {
		b5 = g
		b6 = c
		b7 = q
		b8 = c9
		b9 = gF
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bn
	gG = m.G1
	if bn == 1 {
		goto du
	}
	gH = 29282
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = gG + gH
	mH = m.G34
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	mJ = m.Env.PyErr_Format(m, mI, gG+55781, b+176)
	a = m.M
	b5 = g
	b6 = c
	b7 = q
	b8 = c9
	b9 = gF
	goto r
du:
	gH = 107542
	goto dv
dq:
	bq = m.T0[dc].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	if bq == 0 {
		i0 = 1
		goto ai
	}
	gQ = 0
	mL = m.T0[dc].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	mM = Fn1038(m, mL, 2)
	a = m.M
	if !(gQ <= mM) {
		jh = bq
		ji = z
		jj = c
		jk = g
		jl = 1825
		jm = ab
		jn = gQ
		goto Z
	}
	gR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gR {
		f = bq
		e = ab
		goto z
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gS
	if gS != 0 {
		f = bq
		e = ab
		goto z
	}
	gT = bq
	gU = z
	gV = ab
	goto a7
dc:
	gY = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= gY {
		g2 = gY
		goto aH
	}
	Q = f
	R = 1826
	S = c
	T = e
	goto b
ch:
	m8 = m.G5
	if c == m8 {
		goto A
	}
	hs = 0
	ap = Fn948(m, e, hs, hs)
	a = m.M
	if ap != 0 {
		goto dw
	}
	Q = f
	R = 1830
	S = c
	T = e
	goto b
ci:
	mT = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[5])))
	mU = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	g4 = *(*int32)(unsafe.Add(a, uint32(mU)+72))
	if g4 == 0 {
		goto dx
	}
	mV = m.T0[g4].(func(*base.Module, int32, int32) int32)(m, ac, g3)
	a = m.M
	F = mV
dy:
	if F != 0 {
		goto dz
	}
	g5 = 0
	aK = f
	aL = g5
	aM = c
	aN = g5
	aO = e
	aP = ac
	aQ = 1827
	goto o
dx:
	mW = m.Env.PyObject_GetAttr(m, ac, g3)
	a = m.M
	F = mW
	goto dy
dz:
	g6 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < g6 {
		goto bi
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = g7
	if g7 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bi:
	mX = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[6])))
	g8 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < g8 {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = g8 + 1
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = e
	mY = m.G1
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aH
	ad = m.Env.PyObject_VectorcallMethod(m, mZ, b+312, int32(-2147483646), int32(0))
	a = m.M
	g9 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < g9 {
		goto bj
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ha
	if ha != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bj:
	if ad == 0 {
		af = f
		ag = F
		ah = c
		ai = 1828
		aj = e
		goto d
	}
	hb = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	m0 = m.G33
	if hb == m0 {
		goto dB
	}
	m1 = m.G5
	if ad != m1 {
		hc = m.G1
		m2 = *(*int32)(unsafe.Add(a, uint32(hb)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+112)) = hc + 29556
		*(*int32)(unsafe.Add(a, uint32(b)+116)) = m2
		m3 = m.G16
		m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
		m5 = m.Env.PyErr_Format(m, m4, hc+29047, b+112)
		a = m.M
		at = f
		au = F
		av = c
		aw = 0
		ax = e
		ay = ad
		az = 1828
		goto f
	}
dB:
	m6 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	m7 = m.G32
	if m6 == m7 {
		goto dC
	}
	df = 0
	br = F
	hh = b + 316
	hi = -2147483647
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = df
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = ad
	bs = Fn772(m, br, hh, hi)
	a = m.M
	Fn746(m, df)
	a = m.M
	hj = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hj {
		goto bk
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hk
	if hk != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bk:
	hl = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hl {
		goto bl
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = hm
	if hm != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
bl:
	hn = 1827
	if bs == 0 {
		Q = f
		R = hn
		S = c
		T = e
		goto b
	}
	ho = 0
	Fn815(m, bs, ho, ho)
	a = m.M
	hp = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < hp {
		Q = f
		R = hn
		S = c
		T = e
		goto b
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = hq
	hr = 1827
	if hq == 0 {
		bX = f
		bY = hr
		bZ = c
		b0 = e
		b1 = bs
		goto t
	}
	h = f
	i = hr
	j = c
	k = e
	goto a
dC:
	dd = *(*int32)(unsafe.Add(a, uint32(F)+8))
	de = *(*int32)(unsafe.Add(a, uint32(F)+12))
	hd = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < hd {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = hd + 1
dE:
	he = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < he {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = he + 1
dF:
	hf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hf {
		goto bm
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hg
	if hg != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bm:
	df = de
	br = dd
	hh = b + 312
	hi = 2
	goto dD
A:
	ny = *(*int32)(unsafe.Add(a, uint32(l)+4))
	nz = m.G11
	if ny != nz {
		goto dG
	}
	hU = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if hU <= bQ {
		goto bn
	}
	if bQ <= hU>>1 {
		goto bn
	}
	hV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hV {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = hV + 1
dH:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bQ + 1
	nA = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(nA+bQ<<2))) = e
dI:
	nH = m.G5
	v = f
	n = nH
	w = e
	goto h
dw:
	ht = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[2])))
	dg = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[14])))
	na = *(*int32)(unsafe.Add(a, uint32(dg)+12))
	bt = m.Env.X_PyDict_GetItem_KnownHash(m, m9, dg, na)
	a = m.M
	if bt == 0 {
		goto dJ
	}
	hu = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < hu {
		aq = bt
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = hu + 1
	aq = bt
bo:
	hx = m.Env.PyObject_IsInstance(m, ap, aq)
	a = m.M
	if hx != -1 {
		goto dK
	}
	b2 = aq
	b3 = ap
	b4 = 1830
	goto s
dJ:
	hv = m.Env.PyErr_Occurred(m)
	a = m.M
	if hv == 0 {
		goto dL
	}
	nb = m.G20
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	nd = m.Env.PyErr_GivenExceptionMatches(m, hv, nc)
	a = m.M
	if nd == 0 {
		goto ak
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dL:
	hw = Fn783(m, dg)
	a = m.M
	if hw == 0 {
		goto ak
	}
	aq = hw
	goto bo
dK:
	hy = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hy {
		goto bp
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hz
	if hz != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bp:
	hA = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hA {
		goto bq
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hB
	if hB != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bq:
	t = m.Env.PyList_New(m, int32(1))
	a = m.M
	if hx == 0 {
		goto dM
	}
	if t != 0 {
		goto dN
	}
	Q = f
	R = 1831
	S = c
	T = e
	goto b
i:
	nw = m.G5
	hR = *(*int32)(unsafe.Add(a, uint32(nw)))
	if 1073741823 < hR {
		goto dO
	}
	nx = m.G5
	*(*int32)(unsafe.Add(a, uint32(nx))) = hR + 1
dO:
	hS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hS {
		goto A
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hT
	if hT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto A
br:
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto i
dM:
	if t != 0 {
		goto dP
	}
	Q = f
	R = 1833
	S = c
	T = e
	goto b
dN:
	hC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hC {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hC + 1
dQ:
	ne = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(ne))) = c
	hD = 0
	ae = Fn948(m, e, hD, hD)
	a = m.M
	if ae == 0 {
		af = f
		ag = t
		ah = c
		ai = 1831
		aj = e
		goto d
	}
	hE = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	hF = *(*int32)(unsafe.Add(a, uint32(hE)+56))
	if hF == 0 {
		goto dR
	}
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+8))
	if hG != 0 {
		goto dS
	}
dR:
	nf = *(*int32)(unsafe.Add(a, uint32(hE)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = nf
	ng = m.G1
	nh = m.G16
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	nj = m.Env.PyErr_Format(m, ni, ng+10760, b+144)
	a = m.M
	b2 = t
	b3 = ae
	b4 = 1831
	goto s
dS:
	nk = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[15])))
	nm = m.T0[hG].(func(*base.Module, int32, int32, int32) int32)(m, ae, nl, t)
	a = m.M
	if !(0 <= nm) {
		b2 = t
		b3 = ae
		b4 = 1831
		goto s
	}
	hH = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hH {
		goto bs
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hI
	if hI != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bs:
	hJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hJ {
		goto i
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hK
	if hK == 0 {
		goto br
	}
	goto i
dP:
	hL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hL {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hL + 1
dT:
	nn = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(nn))) = c
	hM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+56))
	if hN == 0 {
		goto dU
	}
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+8))
	if hO != 0 {
		goto dV
	}
dU:
	no = *(*int32)(unsafe.Add(a, uint32(hM)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = no
	np = m.G1
	nq = m.G16
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	ns = m.Env.PyErr_Format(m, nr, np+10760, b+128)
	a = m.M
	af = f
	ag = t
	ah = c
	ai = 1833
	aj = e
	goto d
dV:
	nt = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[15])))
	nv = m.T0[hO].(func(*base.Module, int32, int32, int32) int32)(m, e, nu, t)
	a = m.M
	if !(0 <= nv) {
		af = f
		ag = t
		ah = c
		ai = 1833
		aj = e
		goto d
	}
	hP = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hP {
		goto i
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hQ
	if hQ != 0 {
		goto i
	}
	goto br
dG:
	nC = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = l
	hX = 0
	bR = m.Env.PyObject_VectorcallMethod(m, nD, b+312, int32(-2147483646), hX)
	a = m.M
	nE = m.G5
	if bR == hX {
		iZ = nE
		goto al
	}
	hY = *(*int32)(unsafe.Add(a, uint32(bR)))
	nF = m.G5
	if 1073741823 < hY {
		v = f
		n = nF
		w = e
		goto h
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = hZ
	nG = m.G5
	if hZ != 0 {
		v = f
		n = nG
		w = e
		goto h
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
	goto dI
bn:
	nB = m.Env.PyList_Append(m, l, e)
	a = m.M
	hW = m.G5
	if 0 <= nB {
		v = f
		n = hW
		w = e
		goto h
	}
	iZ = hW
	goto al
ca:
	h2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h2 == 0 {
		goto dW
	}
	nK = m.G20
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	nM = m.Env.PyErr_GivenExceptionMatches(m, h2, nL)
	a = m.M
	if nM == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dW:
	h3 = Fn783(m, dh)
	a = m.M
	if h3 == 0 {
		goto J
	}
	P = h3
	goto aA
cb:
	di = *(*int32)(unsafe.Add(a, uint32(P)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(P)+12))
	h4 = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < h4 {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = h4 + 1
dX:
	h5 = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < h5 {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = h5 + 1
dY:
	h6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < h6 {
		goto bt
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = h7
	if h7 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bt:
	bv = di
	h8 = b + 312
	aI = dj
	h9 = 2
	goto cc
aF:
	m.Env.X_Py_Dealloc(m, iB)
	a = m.M
	B = iA
	u = iC
	goto u
ce:
	A = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if A != 0 {
		goto dZ
	}
	af = v
	ag = o
	ah = n
	ai = 1836
	aj = w
	goto d
aD:
	*(*int32)(unsafe.Add(a, uint32(dm))) = ir + 1
	bx = dm
	by = is
	goto aE
d0:
	bT = *(*int32)(unsafe.Add(a, uint32(o)+16))
	ip = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < ip {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = ip + 1
d1:
	dl = *(*int32)(unsafe.Add(a, uint32(o)+20))
	iq = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741824 <= iq {
		bx = dl
		by = bT
		goto aE
	}
	dm = dl
	ir = iq
	is = bT
	goto aD
aC:
	if bw < 3 {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	nS = m.G1
	nT = m.G34
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	nV = m.Env.PyErr_Format(m, nU, nS+107006, b+48)
	a = m.M
	af = v
	ag = o
	ah = n
	ai = 1836
	aj = w
	goto d
cd:
	il = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if il == 2 {
		goto d0
	}
	bw = il
	goto aC
d2:
	im = 1836
	if bw < 0 {
		af = v
		ag = o
		ah = n
		ai = im
		aj = w
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bw
	in = m.G1
	if bw == 1 {
		goto d3
	}
	io = 29282
d4:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = in + io
	nW = m.G34
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	nY = m.Env.PyErr_Format(m, nX, in+55781, b+64)
	a = m.M
	af = v
	ag = o
	ah = n
	ai = im
	aj = w
	goto d
d3:
	io = 107542
	goto d4
dZ:
	iv = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < iv {
		goto bu
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = iw
	if iw != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bu:
	nZ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(nZ)+112))
	ar = m.T0[dn].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if ar == 0 {
		iU = 0
		goto am
	}
	bz = m.T0[dn].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if bz == 0 {
		iU = 1
		goto am
	}
	ix = 0
	n0 = m.T0[dn].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	n1 = Fn1038(m, n0, 2)
	a = m.M
	if !(ix <= n1) {
		aJ = A
		cf = ix
		cg = n
		ch = bz
		ci = v
		cj = 1836
		ck = ar
		cl = w
		goto p
	}
	iy = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < iy {
		B = bz
		u = ar
		goto u
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = iz
	if iz != 0 {
		B = bz
		u = ar
		goto u
	}
	iA = bz
	iB = A
	iC = ar
	goto aF
v:
	oc = *(*int32)(unsafe.Add(a, uint32(l)+4))
	od = m.G11
	if oc != od {
		goto d5
	}
	iN = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if iN <= bU {
		goto bv
	}
	if bU <= iN>>1 {
		goto bv
	}
	iO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < iO {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = iO + 1
d6:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bU + 1
	oe = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(oe+bU<<2))) = u
B:
	bW = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bW != 0 {
		goto d7
	}
	h = B
	i = 1840
	j = n
	k = u
	goto a
cg:
	iH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < iH {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = iH + 1
d8:
	n3 = *(*int32)(unsafe.Add(a, uint32(as)+12))
	*(*int32)(unsafe.Add(a, uint32(n3))) = n
	iI = *(*int32)(unsafe.Add(a, uint32(u)+4))
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)+56))
	if iJ == 0 {
		goto d9
	}
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+8))
	if iK != 0 {
		goto ea
	}
d9:
	n4 = *(*int32)(unsafe.Add(a, uint32(iI)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n4
	n5 = m.G1
	n6 = m.G16
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	n8 = m.Env.PyErr_Format(m, n7, n5+10760, b+32)
	a = m.M
eb:
	G = B
	H = as
	I = n
	J = u
	K = 1838
	goto c
ec:
	iL = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < iL {
		goto v
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = iM
	if iM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	goto v
ea:
	n9 = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[15])))
	ob = m.T0[iK].(func(*base.Module, int32, int32, int32) int32)(m, u, oa, as)
	a = m.M
	if 0 <= ob {
		goto ec
	}
	goto eb
d5:
	og = m.G1
	oh = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = l
	iP = 0
	bV = m.Env.PyObject_VectorcallMethod(m, oh, b+312, int32(-2147483646), iP)
	a = m.M
	if bV == iP {
		goto ao
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < iQ {
		goto B
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = iR
	if iR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	goto B
bv:
	of = m.Env.PyList_Append(m, l, u)
	a = m.M
	if 0 <= of {
		goto B
	}
	goto ao
d7:
	iS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < iS {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = iS + 1
ed:
	*(*int32)(unsafe.Add(a, uint32(bW)+16)) = l
	iT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < iT {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = iT + 1
ee:
	*(*int32)(unsafe.Add(a, uint32(bW)+20)) = B
	do = B
	dp = bW
	bG = n
	bH = u
	goto R
bR:
	iY = 107542
	goto bS
bO:
	i6 = 107542
	goto bP
bM:
	jd = 107542
	goto bN
}
func Fn8387(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var mh, b, fi, mi, cP, fj, d2, fk, d3, fl, mj, mk, d4, fm, d5, fn int32
	var cQ, ml, mm, mn, mo, mp, fo, d6, d7, fp, mq, fq, fr, d8, aP, aQ int32
	var mr, ms, mt, mu, fs, mv, k, aR, mw, ft, mx, fu, my, mz, C, fv int32
	var fw, fx, mA, mB, cR, fy, d9, fz, fA, fB, fC, fD, fE, fF, fG, fH int32
	var mC, ea, mD, bw, fI, fJ, mE, mF, mG, fK, P, mH, fL, mI, fM, mJ int32
	var mK, Q, cS, fN, fO, mL, mM, eb, ec, fP, fQ, fR, fS, fT, fU, aS int32
	var bx, fV, n, fW, fX, fY, fZ, f0, mN, mO, f1, f2, cT, f3, mP, ed int32
	var cU, f4, mQ, f5, ee, f6, f7, by, mR, mS, mT, mU, ef, f8, f9, ga int32
	var mV, mW, mX, cV, gb, cW, gc, eg, gd, ge, eh, gf, gg, bz, bA, bB int32
	var gh, gi, s, gj, gk, mY, mZ, cX, aT, gl, m0, aU, m1, bC, gm, m2 int32
	var m3, gn, gp, gq, gr, gs, gt, bD, gu, gv, gw, gx, gy, gz, c, g int32
	var f, m4, m5, m6, m7, gA, gB, gC, gD, m8, ei, m9, bE, gE, gF, na int32
	var nb, nc, gG, R, nd, gH, ne, gI, nf, ng, q, gJ, gK, gL, nh, ni int32
	var aV, ej, gM, gN, gO, nj, nk, nl, nm, nn, no, np, nq, gP, gQ, gR int32
	var gS, gT, nr, aW, aX, K, gU, ek, ns, bF, nt, bG, gV, gW, nu, bH int32
	var gX, gY, gZ, g0, nv, nw, el, em, g1, g2, g3, g4, aY, g5, bI, g6 int32
	var g7, g8, g9, ha, hb, hc, hd, he, d, hf, nx, ny, aZ, en, hg, hh int32
	var hi, nz, nA, nB, nC, nD, nE, nF, nG, nH, nI, nJ, nK, nL, hj, hk int32
	var nM, a0, bJ, Y, hl, eo, nN, hm, hn, bK, nO, i, ho, hp, hq, hr int32
	var ep, nP, nQ, hs, ht, nR, eq, nS, bL, hu, hv, nT, nU, nV, hw, S int32
	var nW, nX, er, es, hx, hy, hz, hA, bM, a1, hB, hC, et, h, hD, hE int32
	var hF, hG, hH, nY, hI, nZ, hJ, n0, n1, ao, n2, hK, hL, hM, hN, bN int32
	var n3, hO, n4, hP, n5, n6, p, hQ, hR, B, hS, hT, hU, n7, n8, n9 int32
	var eu, oa, ob, oc, hV, od, oe, hW, of, og, oh, ap, hX, oi, oj, ok int32
	var hY, hZ, ol, om, cY, h0, h1, h2, h3, h4, h5, h6, h7, h8, on, oo int32
	var Z, op, h9, oq, ia, or, os, T, cZ, ib, ic, ot, ou, ev, ew, id int32
	var ie, ig, ih, bO, ex, ii, ij, ik, D, il, im, in, io, ov, ow, ip int32
	var bP, iq, ir, ox, oy, o, is, it, iu, iv, iw, ix, ey, oz, iy, oA int32
	var iz, oB, oC, E, iA, iB, oD, oE, iC, c0, iD, ez, iE, iF, iG, iH int32
	var iI, iJ, oF, iK, oG, iL, oH, oI, U, iM, iN, iO, oJ, iP, oK, iQ int32
	var oL, oM, a2, iR, iS, oN, oO, c1, iT, iU, iV, iW, iX, iY, iZ, i0 int32
	var bQ, eA, oP, oQ, i1, i2, oR, eB, oS, bR, i3, i4, oT, oU, oV, i5 int32
	var V, oW, i6, oX, i7, oY, oZ, W, bS, i8, i9, o0, o1, eC, eD, ja int32
	var jb, jc, jd, a3, je, bT, jf, o2, jg, j, jh, ji, jj, jk, jl, jm int32
	var jn, eE, o3, o4, L, jo, jp, o5, o6, o7, o8, jq, jr, js, eF, bU int32
	var eG, eH, eI, eJ, eK, eL, eM, eN, eO, jt, ju, jv, c2, o9, pa, jw int32
	var pb, pc, aa, pd, jx, pe, jy, pf, pg, X, eP, jz, jA, ph, pi, eQ int32
	var eR, jB, jC, jD, jE, eS, jF, bV, jG, l, jH, jI, jJ, jK, a4, jL int32
	var jM, jN, jO, pj, eT, pk, pl, bW, bX, jP, jQ, eU, eV, jR, jS, c3 int32
	var bY, aq, c4, jT, c5, jU, jV, jW, jX, ar, pm, jY, pn, jZ, po, pp int32
	var F, j0, pq, pr, j1, e, j2, eW, j3, j4, j5, bZ, j6, eX, j7, eY int32
	var j8, eZ, c6, ps, pt, j9, pu, c7, pv, ka, pw, px, t, kb, N, e0 int32
	var kc, kd, py, pz, pA, e1, pB, pC, pD, ke, pE, pF, kf, pG, pH, pI int32
	var as, kg, pJ, pK, pL, kh, ki, pM, pN, c8, kj, kk, kl, km, kn, ko int32
	var kp, kq, at, pO, kr, pP, pQ, G, ks, kt, c9, pR, pS, da, ku, e2 int32
	var kv, kw, kx, ky, kz, pT, kA, pU, kB, pV, pW, r, kC, kD, au, kE int32
	var kF, pX, pY, pZ, p0, p1, db, kG, kH, kI, kJ, kK, kL, kM, kN, a5 int32
	var p2, p3, p4, p5, p6, e3, e4, e5, e6, e7, kO, kP, kQ, kR, kS, av int32
	var kT, kU, kV, p7, p8, dc, kW, kX, kY, kZ, k0, k1, a6, b0, b1, b2 int32
	var b3, b4, a7, a8, k2, u, v, w, x, k3, k4, k5, k6, k7, k8, e8 int32
	var k9, la, H, I, J, lb, dd, de, y, z, A, lc, b5, b6, b7, ld int32
	var b8, aw, ax, ay, az, aA, aB, aC, le, e9, fa, fb, lf, lg, p9, qa int32
	var qb, qc, qd, ab, fc, fd, fe, lh, li, lj, lk, ll, lm, ln, lo, lp int32
	var lq, lr, ls, lt, lu, lv, df, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	var al, am, an, ff, lw, lx, a9, ba, bb, bc, bd, be, bf, bg, bh, bi int32
	var bj, bk, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ly, lz int32
	var b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, fg, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, lA, lB, ck, cl, cm, cn, co, cp int32
	var cq, cr, cs, ct, cu, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC int32
	var lC, lD, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, dD, dE, dF, dG int32
	var dH, dI, dJ, dK, dL, dM, lE, lF, cv, cw, cx, dN, cy, cz, cA, cB int32
	var cC, lG, cD, dO, dP, dQ, dR, dS, dT, dU, bv, dV, dW, lH, lI, cE int32
	var cF, cG, cH, cI, cJ, cK, cL, cM, lJ, lK, lL, lM, lN, lO, lP, lQ int32
	var lR, lS, lT, lU, lV, lW, lX, lY, fh, lZ, O, dX, l4, l5, dY, l6 int32
	var l7, cN, dZ, qe, qf, qg, d0, l8, l9, d1, ma, mb, mc, cO int32
	var qh, qi, qj, md, me, qk, ql, mf, mg int64
	var qm, qn float64
	_, _, _, _, _, _, _ = mn, mU, mX, nL, p6, qd, qg
	mh = m.G0
	b = mh - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 0
	fi = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = mi
	qh = *(*int64)(unsafe.Add(a, uint32(fi)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = qh
	if l3 == 0 {
		goto ad
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cP < 0 {
		goto n
	}
	if cP == 0 {
		goto ad
	}
	fj = l1 + l2<<2
	switch l2 {
	case 0:
		goto bD
	case 1:
		goto ae
	case 2:
		goto bE
	default:
	}
bF:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	cQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cQ + 69339
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cQ + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cQ + 29282
	ml = m.G16
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	mn = m.Env.PyErr_Format(m, mm, cQ+106922, b+80)
	a = m.M
o:
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if d1 == 0 {
		goto v
	}
	ma = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < ma {
		goto v
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = mb
	if mb != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
v:
	mc = m.G1
	Fn8164(m, mc+69316, 117, mc+1010)
	a = m.M
	cO = 0
p:
	m.G0 = b + 160
	return cO
n:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if d0 == 0 {
		goto o
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < l8 {
		goto o
	}
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = l9
	if l9 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
	goto o
h:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 2
	dZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dZ + 69339
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dZ + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dZ + 29282
	qe = m.G16
	qf = *(*int32)(unsafe.Add(a, uint32(qe)))
	qg = m.Env.PyErr_Format(m, qf, dZ+106922, b+112)
	a = m.M
	goto n
bG:
	cN = aP + 2
	goto h
bH:
	cN = aP + 3
	goto h
q:
	mv = m.G5
	k = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if mv != aR {
		goto bI
	}
	mw = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[19])))
	mx = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(mx)+72))
	if fu == 0 {
		goto bJ
	}
	my = m.T0[fu].(func(*base.Module, int32, int32) int32)(m, k, ft)
	a = m.M
	C = my
bK:
	fv = 119
	if C == 0 {
		fh = fv
		goto w
	}
	fw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fw {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = fw + 1
bL:
	fx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fx
	mA = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = C
	cR = m.Env.PyObject_VectorcallMethod(m, mB, b+144, int32(-2147483647), fx)
	a = m.M
	fy = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fy {
		goto x
	}
	d9 = fy + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = d9
	if d9 != 0 {
		fA = d9
		goto bM
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	fz = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fz {
		goto x
	}
	fA = fz
bM:
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fB
	if fB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
x:
	if cR == 0 {
		fh = fv
		goto w
	}
	fC = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < fC {
		goto af
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = fD
	if fD != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
af:
	fE = m.G5
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < fF {
		O = fE
		goto e
	}
	fG = m.G5
	*(*int32)(unsafe.Add(a, uint32(fG))) = fF + 1
	O = fG
e:
	dX = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if dX == 0 {
		goto y
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < l4 {
		goto y
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = l5
	if l5 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
y:
	dY = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if dY == 0 {
		cO = O
		goto p
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < l6 {
		cO = O
		goto p
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = l7
	if l7 != 0 {
		cO = O
		goto p
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
	cO = O
	goto p
ag:
	fo = (2 - l2) & 3
	if fo == 0 {
		d8 = l2
		goto bN
	}
	d6 = l2
	d7 = b + 136 + l2<<2
	fp = fo
bO:
	mq = *(*int32)(unsafe.Add(a, uint32(d7)))
	if mq == 0 {
		cN = d6
		goto h
	}
	fq = d6 + 1
	fr = fp + -1
	if fr != 0 {
		d6 = fq
		d7 = d7 + 4
		fp = fr
		goto bO
	}
	d8 = fq
bN:
	if uint32(l2+1) < 3 {
		goto q
	}
	aP = d8
	aQ = b + 136 + d8<<2
bP:
	mr = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if mr == 0 {
		cN = aP
		goto h
	}
	ms = *(*int32)(unsafe.Add(a, uint32(aQ+4)))
	if ms != 0 {
		goto bQ
	}
	cN = aP + 1
	goto h
bD:
	mo = m.G1
	mp = Fn8358(m, l3, fj, b+144, b+136, l2, cP, mo+69339)
	a = m.M
	if mp < 0 {
		goto n
	}
	goto ag
ad:
	if l2 != 2 {
		goto bF
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	fm = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < fm {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(d4))) = fm + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < fn {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(d5))) = fn + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d5
	goto q
ae:
	d3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	fl = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < fl {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(d3))) = fl + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d3
	mj = m.G1
	mk = Fn8358(m, l3, fj, b+144, b+136, l2, cP, mj+69339)
	a = m.M
	if mk < 0 {
		goto n
	}
	if 1 < uint32(l2) {
		goto q
	}
	goto ag
bE:
	d2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < fk {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(d2))) = fk + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d2
	goto ae
bQ:
	mt = *(*int32)(unsafe.Add(a, uint32(aQ+8)))
	if mt == 0 {
		goto bG
	}
	mu = *(*int32)(unsafe.Add(a, uint32(aQ+12)))
	if mu == 0 {
		goto bH
	}
	fs = aP + 4
	if fs != 2 {
		aP = fs
		aQ = aQ + 16
		goto bP
	}
	goto q
w:
	lZ = m.G1
	Fn8164(m, lZ+69316, fh, lZ+1010)
	a = m.M
	O = 0
	goto e
bI:
	fH = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[21])))
	ea = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[22])))
	mD = *(*int32)(unsafe.Add(a, uint32(ea)+12))
	bw = m.Env.X_PyDict_GetItem_KnownHash(m, mC, ea, mD)
	a = m.M
	if bw == 0 {
		goto bV
	}
	fI = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fI {
		P = bw
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = fI + 1
	P = bw
ah:
	mH = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[23])))
	mI = *(*int32)(unsafe.Add(a, uint32(P)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(mI)+72))
	if fM == 0 {
		goto bW
	}
	mJ = m.T0[fM].(func(*base.Module, int32, int32) int32)(m, P, fL)
	a = m.M
	Q = mJ
bX:
	if Q != 0 {
		goto bY
	}
	cS = 0
	gn = cS
	gp = P
	gq = cS
	gr = 121
	gs = cS
	gt = cS
bZ:
	bD = 0
	eF = gn
	bU = gp
	eG = bD
	eH = bD
	eI = gq
	eJ = gr
	eK = gs
	eL = gt
	eM = bD
	eN = bD
	eO = bD
ai:
	jt = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < jt {
		goto aj
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = ju
	if ju != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
aj:
	jv = 0
	a9 = eF
	ba = jv
	bb = eG
	bc = eH
	bd = eI
	be = eJ
	bf = eK
	bg = eL
	bh = eM
	bi = eN
	bj = eO
	bk = jv
r:
	if bf == 0 {
		b9 = a9
		ca = ba
		cb = bb
		cc = bc
		cd = bd
		ce = be
		cf = bg
		cg = bh
		ch = bi
		ci = bj
		cj = bk
		goto z
	}
	dg = a9
	dh = ba
	di = bb
	dj = bc
	dk = bd
	dl = be
	dm = bf
	dn = bg
	do = bh
	dp = bi
	dq = bj
	dr = bk
b0:
	ly = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < ly {
		b9 = dg
		ca = dh
		cb = di
		cc = dj
		cd = dk
		ce = dl
		cf = dn
		cg = do
		ch = dp
		ci = dq
		cj = dr
		goto z
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = lz
	if lz != 0 {
		b9 = dg
		ca = dh
		cb = di
		cc = dj
		cd = dk
		ce = dl
		cf = dn
		cg = do
		ch = dp
		ci = dq
		cj = dr
		goto z
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
	b9 = dg
	ca = dh
	cb = di
	cc = dj
	cd = dk
	ce = dl
	cf = dn
	cg = do
	ch = dp
	ci = dq
	cj = dr
z:
	fg = 0
	if b9 == fg {
		ck = ca
		cl = cb
		cm = cc
		cn = cd
		co = ce
		cp = fg
		cq = cf
		cr = cg
		cs = ch
		ct = ci
		cu = cj
		goto A
	}
	aD = b9
	aE = ca
	aF = cb
	aG = cc
	aH = cd
	aI = ce
	aJ = fg
	aK = cf
	aL = cg
	aM = ch
	aN = ci
	aO = cj
s:
	lA = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < lA {
		ck = aE
		cl = aF
		cm = aG
		cn = aH
		co = aI
		cp = aJ
		cq = aK
		cr = aL
		cs = aM
		ct = aN
		cu = aO
		goto A
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = lB
	if lB != 0 {
		ck = aE
		cl = aF
		cm = aG
		cn = aH
		co = aI
		cp = aJ
		cq = aK
		cr = aL
		cs = aM
		ct = aN
		cu = aO
		goto A
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	ck = aE
	cl = aF
	cm = aG
	cn = aH
	co = aI
	cp = aJ
	cq = aK
	cr = aL
	cs = aM
	ct = aN
	cu = aO
A:
	if cn == 0 {
		bl = ck
		bm = cl
		bn = cm
		bo = co
		bp = cp
		bq = cq
		br = cr
		bs = cs
		bt = ct
		bu = cu
		goto t
	}
	ds = ck
	dt = cl
	du = cm
	dv = cn
	dw = co
	dx = cp
	dy = cq
	dz = cr
	dA = cs
	dB = ct
	dC = cu
b1:
	lC = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < lC {
		bl = ds
		bm = dt
		bn = du
		bo = dw
		bp = dx
		bq = dy
		br = dz
		bs = dA
		bt = dB
		bu = dC
		goto t
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = lD
	if lD != 0 {
		bl = ds
		bm = dt
		bn = du
		bo = dw
		bp = dx
		bq = dy
		br = dz
		bs = dA
		bt = dB
		bu = dC
		goto t
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
	bl = ds
	bm = dt
	bn = du
	bo = dw
	bp = dx
	bq = dy
	br = dz
	bs = dA
	bt = dB
	bu = dC
t:
	if bu == 0 {
		cv = bl
		cw = bm
		cx = bn
		dN = bo
		cy = bp
		cz = bq
		cA = br
		cB = bs
		cC = bt
		goto B
	}
	dD = bl
	dE = bm
	dF = bn
	dG = bo
	dH = bp
	dI = bq
	dJ = br
	dK = bs
	dL = bt
	dM = bu
b2:
	lE = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < lE {
		cv = dD
		cw = dE
		cx = dF
		dN = dG
		cy = dH
		cz = dI
		cA = dJ
		cB = dK
		cC = dL
		goto B
	}
	lF = lE + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = lF
	if lF != 0 {
		cv = dD
		cw = dE
		cx = dF
		dN = dG
		cy = dH
		cz = dI
		cA = dJ
		cB = dK
		cC = dL
		goto B
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
	cv = dD
	cw = dE
	cx = dF
	dN = dG
	cy = dH
	cz = dI
	cA = dJ
	cB = dK
	cC = dL
B:
	lG = m.G1
	Fn8164(m, lG+69316, dN, lG+1010)
	a = m.M
	cD = 0
	if cA == cD {
		cE = cD
		cF = cv
		cG = cw
		cH = cx
		cI = cD
		cJ = cy
		cK = cz
		cL = cB
		cM = cC
		goto b3
	}
	dO = cD
	dP = cv
	dQ = cw
	dR = cx
	dS = cD
	dT = cy
	dU = cz
	bv = cA
	dV = cB
	dW = cC
C:
	lH = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < lH {
		goto ak
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = lI
	if lI != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
ak:
	cE = dO
	cF = dP
	cG = dQ
	cH = dR
	cI = dS
	cJ = dT
	cK = dU
	cL = dV
	cM = dW
b3:
	if cL == 0 {
		goto D
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < lJ {
		goto D
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = lK
	if lK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
D:
	if cG == 0 {
		goto E
	}
	lL = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < lL {
		goto E
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = lM
	if lM != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
E:
	if cM == 0 {
		goto F
	}
	lN = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < lN {
		goto F
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = lO
	if lO != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
F:
	if cH == 0 {
		goto G
	}
	lP = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < lP {
		goto G
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = lQ
	if lQ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
G:
	if cF == 0 {
		goto H
	}
	lR = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < lR {
		goto H
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = lS
	if lS != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
H:
	if cJ == 0 {
		goto I
	}
	lT = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < lT {
		goto I
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = lU
	if lU != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
I:
	if cK == 0 {
		goto J
	}
	lV = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < lV {
		goto J
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = lW
	if lW != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
J:
	if cI == 0 {
		O = cE
		goto e
	}
	lX = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < lX {
		O = cE
		goto e
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = lY
	if lY != 0 {
		O = cE
		goto e
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
	O = cE
	goto e
bJ:
	mz = m.Env.PyObject_GetAttr(m, k, ft)
	a = m.M
	C = mz
	goto bK
K:
	fh = 121
	goto w
bV:
	fJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if fJ == 0 {
		goto b4
	}
	mE = m.G20
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	mG = m.Env.PyErr_GivenExceptionMatches(m, fJ, mF)
	a = m.M
	if mG == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b4:
	fK = Fn8167(m, ea)
	a = m.M
	if fK == 0 {
		goto K
	}
	P = fK
	goto ah
bW:
	mK = m.Env.PyObject_GetAttr(m, P, fL)
	a = m.M
	Q = mK
	goto bX
f:
	ff = 0
	lw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < lw {
		a9 = ad
		ba = ae
		bb = af
		bc = ag
		bd = ah
		be = ai
		bf = aj
		bg = ff
		bh = ak
		bi = al
		bj = am
		bk = an
		goto r
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = lx
	if lx != 0 {
		a9 = ad
		ba = ae
		bb = af
		bc = ag
		bd = ah
		be = ai
		bf = aj
		bg = ff
		bh = ak
		bi = al
		bj = am
		bk = an
		goto r
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	a9 = ad
	ba = ae
	bb = af
	bc = ag
	bd = ah
	be = ai
	bf = aj
	bg = ff
	bh = ak
	bi = al
	bj = am
	bk = an
	goto r
al:
	df = 0
	ac = lo
	ad = df
	ae = lp
	af = lq
	ag = lr
	ah = df
	ai = ls
	aj = df
	ak = lt
	al = lu
	am = lv
	an = df
	goto f
am:
	ln = 0
	lo = lh
	lp = ln
	lq = li
	lr = ln
	ls = lj
	lt = lk
	lu = ll
	lv = lm
	goto al
L:
	fe = 0
	lh = n
	li = fe
	lj = fc
	lk = fd
	ll = fe
	lm = fe
	goto am
M:
	lf = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < lf {
		goto an
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = lg
	if lg != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
an:
	p9 = Fn8391(m)
	a = m.M
	if p9 != 0 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fa
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e9
	qa = m.G1
	qb = m.G34
	qc = *(*int32)(unsafe.Add(a, uint32(qb)))
	qd = m.Env.PyErr_Format(m, qc, qa+55781, b+64)
	a = m.M
b5:
	ab = 0
	a9 = aT
	ba = ab
	bb = ab
	bc = ab
	bd = ab
	be = 121
	bf = fb
	bg = ab
	bh = ab
	bi = ab
	bj = ab
	bk = 0
	goto r
d:
	le = m.G1
	Fn8164(m, le+69316, aw, le+1010)
	a = m.M
	dO = 0
	dP = ax
	dQ = c
	dR = ay
	dS = az
	dT = aA
	dU = aB
	bv = g
	dV = f
	dW = aC
	goto C
ao:
	b8 = 0
	aw = 122
	ax = b8
	ay = b8
	az = ld
	aA = b8
	aB = b8
	aC = b8
	goto d
N:
	ld = 0
	goto ao
i:
	b7 = 0
	aD = b5
	aE = b7
	aF = c
	aG = b7
	aH = b6
	aI = 122
	aJ = b7
	aK = b7
	aL = g
	aM = f
	aN = b7
	aO = 0
	goto s
ap:
	lo = Y
	lp = hm
	lq = c
	lr = 0
	ls = 123
	lt = g
	lu = f
	lv = d
	goto al
a:
	lc = 0
	aw = y
	ax = lc
	ay = i
	az = z
	aA = lc
	aB = A
	aC = d
	goto d
aq:
	y = 125
	z = ep
	A = 0
	goto a
u:
	ac = p
	ad = 0
	ae = h
	af = c
	ag = i
	ah = p
	ai = hR
	aj = dd
	ak = g
	al = f
	am = d
	an = de
	goto f
c:
	lb = 0
	aw = H
	ax = I
	ay = i
	az = J
	aA = lb
	aB = lb
	aC = d
	goto d
ar:
	H = 127
	I = h
	J = la
	goto c
as:
	k9 = 0
	ac = e8
	ad = k9
	ae = k6
	af = c
	ag = i
	ah = k9
	ai = k7
	aj = k8
	ak = g
	al = f
	am = d
	an = e8
	goto f
at:
	y = 131
	z = eA
	A = 0
	goto a
b:
	k3 = m.G5
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	if 1073741823 < k4 {
		dO = k3
		dP = u
		dQ = c
		dR = i
		dS = v
		dT = w
		dU = x
		bv = g
		dV = f
		dW = d
		goto C
	}
	k5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(k5))) = k4 + 1
	dO = k5
	dP = u
	dQ = c
	dR = i
	dS = v
	dT = w
	dU = x
	bv = g
	dV = f
	dW = d
	goto C
g:
	k2 = 0
	u = k2
	v = a7
	w = k2
	x = a8
	goto b
au:
	a7 = 0
	a8 = j
	goto g
j:
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	u = b1
	v = b2
	w = b3
	x = b4
	goto b
av:
	kQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < kQ {
		goto aw
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = kR
	if kR != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aw:
	if kP != 0 {
		goto au
	}
	kS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < kS {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = kS + 1
b6:
	av = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if av != 0 {
		goto b7
	}
	kT = 0
	bl = kT
	bm = c
	bn = i
	bo = 133
	bp = kT
	bq = j
	br = g
	bs = f
	bt = d
	bu = j
	goto t
ax:
	y = 137
	z = kO
	A = 0
	goto a
O:
	ac = t
	ad = t
	ae = e
	af = c
	ag = i
	ah = e5
	ai = 139
	aj = e6
	ak = g
	al = f
	am = d
	an = e7
	goto f
P:
	e5 = 0
	e6 = e4
	e7 = N
	goto O
ay:
	e3 = 0
	u = e
	v = e3
	w = e3
	x = e3
	goto b
az:
	p2 = *(*int32)(unsafe.Add(a, uint32(hl)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = p2
	p3 = m.G1
	p4 = m.G16
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)))
	p6 = m.Env.PyErr_Format(m, p5, p3+71878, b)
	a = m.M
	lh = Y
	li = c
	lj = 123
	lk = g
	ll = f
	lm = d
	goto am
b8:
	c2 = 0
	o9 = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[24])))
	jw = Fn8389(m, g, pa)
	a = m.M
	if c2 <= jw {
		goto b9
	}
	y = 134
	z = c2
	A = 0
	goto a
k:
	m4 = m.G26
	if c == m4 {
		goto aA
	}
	m5 = m.G14
	if c == m5 {
		goto aA
	}
	m6 = m.G5
	if c != m6 {
		goto ca
	}
aA:
	m7 = m.G26
	gC = base.B2i32(c == m7)
cb:
	if gC == 0 {
		goto cc
	}
	gD = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[21])))
	ei = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[25])))
	m9 = *(*int32)(unsafe.Add(a, uint32(ei)+12))
	bE = m.Env.X_PyDict_GetItem_KnownHash(m, m8, ei, m9)
	a = m.M
	if bE == 0 {
		goto cd
	}
	gE = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gE {
		R = bE
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = gE + 1
	R = bE
aB:
	nd = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[26])))
	ne = *(*int32)(unsafe.Add(a, uint32(R)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(ne)+72))
	if gI == 0 {
		goto ce
	}
	nf = m.T0[gI].(func(*base.Module, int32, int32) int32)(m, R, gH)
	a = m.M
	q = nf
cf:
	if q != 0 {
		goto cg
	}
	b5 = R
	b6 = 0
	goto i
aC:
	m.Env.X_Py_Dealloc(m, gw)
	a = m.M
	c = gx
	g = gy
	f = gz
	goto k
ch:
	gu = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gu {
		c = bC
		g = aT
		f = aU
		goto k
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gv
	if gv != 0 {
		c = bC
		g = aT
		f = aU
		goto k
	}
	gw = s
	gx = bC
	gy = aT
	gz = aU
	goto aC
bY:
	fN = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fN {
		goto aD
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fO
	if fO != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aD:
	mL = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	mM = m.G32
	if mL == mM {
		goto ci
	}
	fT = b + 148
	fU = -2147483647
	aS = 0
	bx = Q
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aS
	fV = 0
	n = Fn8157(m, bx, fT, fU, fV)
	a = m.M
	if aS == fV {
		goto Q
	}
	fW = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fW {
		goto Q
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fX
	if fX != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
Q:
	fY = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fY {
		goto aE
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = fZ
	if fZ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
aE:
	if n == 0 {
		goto K
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	mN = m.G13
	if f0 == mN {
		goto ck
	}
	mO = m.G11
	if f0 != mO {
		goto cl
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if f1 != 3 {
		by = f1
		goto aF
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(f2)))
	f3 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < f3 {
		ed = f2
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = f3 + 1
	mP = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ed = mP
cm:
	cU = *(*int32)(unsafe.Add(a, uint32(ed)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < f4 {
		f5 = ed
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = f4 + 1
	mQ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	f5 = mQ
cn:
	ee = *(*int32)(unsafe.Add(a, uint32(f5)+8))
	f6 = *(*int32)(unsafe.Add(a, uint32(ee)))
	if f6 <= 1073741823 {
		ge = f6
		eh = ee
		gf = cT
		gg = cU
		goto aG
	}
	bz = ee
	bA = cT
	bB = cU
aH:
	gh = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gh {
		c = bz
		g = bA
		f = bB
		goto k
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gi
	if gi == 0 {
		gw = n
		gx = bz
		gy = bA
		gz = bB
		goto aC
	}
	c = bz
	g = bA
	f = bB
	goto k
ci:
	eb = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	ec = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	fP = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < fP {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(ec))) = fP + 1
co:
	fQ = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < fQ {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(eb))) = fQ + 1
cp:
	fR = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fR {
		goto aI
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fS
	if fS != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aI:
	fT = b + 144
	fU = 2
	aS = ec
	bx = eb
	goto cj
cq:
	gj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gj {
		goto aJ
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gk
	if gk != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aJ:
	mY = m.G1
	mZ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(mZ)+112))
	aT = m.T0[cX].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if aT != 0 {
		goto cr
	}
	gl = 0
	e9 = mY + 29282
	fa = gl
	fb = gl
	goto M
aK:
	fc = 121
	fd = 0
	goto L
cl:
	s = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if s != 0 {
		goto cq
	}
	goto aK
aG:
	*(*int32)(unsafe.Add(a, uint32(eh))) = ge + 1
	bz = eh
	bA = gf
	bB = gg
	goto aH
cs:
	cV = *(*int32)(unsafe.Add(a, uint32(n)+16))
	gb = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < gb {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = gb + 1
ct:
	cW = *(*int32)(unsafe.Add(a, uint32(n)+20))
	gc = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < gc {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = gc + 1
cu:
	eg = *(*int32)(unsafe.Add(a, uint32(n)+24))
	gd = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741824 <= gd {
		bz = eg
		bA = cV
		bB = cW
		goto aH
	}
	ge = gd
	eh = eg
	gf = cV
	gg = cW
	goto aG
aF:
	if by < 4 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 3
	mR = m.G1
	mS = m.G34
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	mU = m.Env.PyErr_Format(m, mT, mR+107006, b+32)
	a = m.M
	goto aK
ck:
	f7 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if f7 == 3 {
		goto cs
	}
	by = f7
	goto aF
cv:
	ef = 0
	f8 = 121
	if by < ef {
		fc = f8
		fd = ef
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = by
	f9 = m.G1
	if by == 1 {
		goto cw
	}
	ga = 29282
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f9 + ga
	mV = m.G34
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	mX = m.Env.PyErr_Format(m, mW, f9+55781, b+48)
	a = m.M
	fc = f8
	fd = ef
	goto L
cw:
	ga = 107542
	goto cx
cr:
	m0 = m.G1
	aU = m.T0[cX].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if aU == 0 {
		e9 = m0 + 107542
		fa = 1
		fb = 0
		goto M
	}
	m1 = m.G1
	bC = m.T0[cX].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if bC == 0 {
		e9 = m1 + 29282
		fa = 2
		fb = aU
		goto M
	}
	gm = 0
	m2 = m.T0[cX].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	m3 = Fn8388(m, m2, 3)
	a = m.M
	if gm <= m3 {
		goto ch
	}
	gn = aT
	gp = bC
	gq = s
	gr = 121
	gs = aU
	gt = gm
	goto bZ
ca:
	gA = 0
	gB = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if gB < gA {
		ld = gA
		goto ao
	}
	gC = gB
	goto cb
R:
	hl = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(hl)+56))
	if eo == 0 {
		goto az
	}
	nN = *(*int32)(unsafe.Add(a, uint32(eo)+4))
	if nN == 0 {
		goto az
	}
	hm = 0
	hn = m.G5
	bK = m.Env.PySlice_New(m, Y, hn, hn)
	a = m.M
	if bK == hm {
		goto ap
	}
	nO = *(*int32)(unsafe.Add(a, uint32(eo)+4))
	i = m.T0[nO].(func(*base.Module, int32, int32) int32)(m, aR, bK)
	a = m.M
	ho = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < ho {
		goto aL
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = hp
	if hp != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
aL:
	if i == 0 {
		goto ap
	}
	hq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hq {
		goto aM
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hr
	if hr != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aM:
	ep = 0
	nP = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[27])))
	hs = Fn8389(m, g, nQ)
	a = m.M
	if ep <= hs {
		goto cy
	}
	y = 124
	z = ep
	A = 0
	goto a
l:
	if a0 != 0 {
		Y = a0
		goto R
	}
	bJ = 0
	aw = 123
	ax = bJ
	ay = bJ
	az = bJ
	aA = bJ
	aB = bJ
	aC = d
	goto d
cz:
	hj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if hh != 0 {
		goto cA
	}
	hk = hj
cB:
	nM = m.Env.PyLong_FromLong(m, hk+9)
	a = m.M
	a0 = nM
	goto l
aN:
	nH = *(*int32)(unsafe.Add(a, uint32(gU)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = nH
	nI = m.G1
	nJ = m.G16
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	nL = m.Env.PyErr_Format(m, nK, nI+71878, b+16)
	a = m.M
	b5 = K
	b6 = q
	goto i
S:
	hf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nx = m.G27
	ny = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[28])))
	if hf != nx {
		goto cC
	}
	en = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if en&1 == 0 {
		goto cD
	}
	hg = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < hg {
		Y = aZ
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = hg + 1
	Y = aZ
	goto R
T:
	gU = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(gU)+56))
	if ek == 0 {
		goto aN
	}
	ns = *(*int32)(unsafe.Add(a, uint32(ek)+4))
	if ns == 0 {
		goto aN
	}
	bF = m.Env.PyLong_FromSsize_t(m, int32(9))
	a = m.M
	if bF == 0 {
		b5 = K
		b6 = q
		goto i
	}
	nt = m.G5
	bG = m.Env.PySlice_New(m, bF, K, nt)
	a = m.M
	gV = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gV {
		goto aO
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = gW
	if gW != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
aO:
	if bG == 0 {
		b5 = K
		b6 = q
		goto i
	}
	nu = *(*int32)(unsafe.Add(a, uint32(ek)+4))
	bH = m.T0[nu].(func(*base.Module, int32, int32) int32)(m, aR, bG)
	a = m.M
	gX = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < gX {
		goto aP
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = gY
	if gY != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
aP:
	if bH == 0 {
		b5 = K
		b6 = q
		goto i
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gZ {
		goto aQ
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = g0
	if g0 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aQ:
	nv = *(*int32)(unsafe.Add(a, uint32(q)+4))
	nw = m.G32
	if nv == nw {
		goto cE
	}
	aY = 0
	g5 = b + 148
	bI = q
	g6 = -2147483647
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aY
	g7 = 0
	g8 = Fn8157(m, bI, g5, g6, g7)
	a = m.M
	if aY == g7 {
		goto U
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < g9 {
		goto U
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ha
	if ha != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
U:
	hb = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hb {
		goto aR
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = hc
	if hc != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
aR:
	hd = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < hd {
		goto aS
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = he
	if he != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
aS:
	if g8 == 0 {
		goto N
	}
	d = g8
	goto S
m:
	if aW != 0 {
		K = aW
		goto T
	}
	aX = 0
	ds = aX
	dt = c
	du = aX
	dv = q
	dw = 122
	dx = aX
	dy = aX
	dz = g
	dA = f
	dB = aX
	dC = aX
	goto b1
cG:
	gS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if gN != 0 {
		goto cH
	}
	gT = gS
cI:
	nr = m.Env.PyLong_FromLong(m, gT+9)
	a = m.M
	aW = nr
	goto m
cc:
	gP = m.G5
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	if 1073741823 < gQ {
		d = gP
		goto S
	}
	gR = m.G5
	*(*int32)(unsafe.Add(a, uint32(gR))) = gQ + 1
	d = gR
	goto S
cd:
	gF = m.Env.PyErr_Occurred(m)
	a = m.M
	if gF == 0 {
		goto cJ
	}
	na = m.G20
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	nc = m.Env.PyErr_GivenExceptionMatches(m, gF, nb)
	a = m.M
	if nc == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cJ:
	gG = Fn8167(m, ei)
	a = m.M
	if gG == 0 {
		goto N
	}
	R = gG
	goto aB
ce:
	ng = m.Env.PyObject_GetAttr(m, R, gH)
	a = m.M
	q = ng
	goto cf
cg:
	gJ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gJ {
		goto aT
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gK
	if gK != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aT:
	gL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nh = m.G27
	ni = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[28])))
	if gL != nh {
		goto cK
	}
	ej = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ej&1 == 0 {
		goto cL
	}
	gM = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gM {
		K = aV
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = gM + 1
	K = aV
	goto T
cK:
	no = m.G25
	if gL != no {
		goto cM
	}
	qm = *(*float64)(unsafe.Add(a, uint32(c)+8))
	np = m.Env.PyFloat_FromDouble(m, base.F64_add(qm, float64(9)))
	a = m.M
	aW = np
	goto m
cL:
	gN = ej & 2
	gO = int32(uint32(ej) >> 3)
	if gO == 1 {
		goto cG
	}
	if gO != 2 {
		goto cN
	}
	qi = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	qj = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	md = qi<<30 | qj
	if gN != 0 {
		goto cO
	}
	me = md
cP:
	nj = m.Env.PyLong_FromLongLong(m, me+9)
	a = m.M
	aW = nj
	goto m
cN:
	nk = m.G27
	nl = *(*int32)(unsafe.Add(a, uint32(nk)+48))
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	nn = m.T0[nm].(func(*base.Module, int32, int32) int32)(m, aV, c)
	a = m.M
	aW = nn
	goto m
cO:
	me = 0 - md
	goto cP
cM:
	nq = m.Env.PyNumber_Add(m, aV, c)
	a = m.M
	aW = nq
	goto m
cH:
	gT = 0 - gS
	goto cI
cE:
	el = *(*int32)(unsafe.Add(a, uint32(q)+8))
	em = *(*int32)(unsafe.Add(a, uint32(q)+12))
	g1 = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < g1 {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(em))) = g1 + 1
cQ:
	g2 = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < g2 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(el))) = g2 + 1
cR:
	g3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < g3 {
		goto aU
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = g4
	if g4 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aU:
	aY = em
	g5 = b + 144
	bI = el
	g6 = 2
	goto cF
cC:
	nE = m.G25
	if hf != nE {
		goto cS
	}
	qn = *(*float64)(unsafe.Add(a, uint32(c)+8))
	nF = m.Env.PyFloat_FromDouble(m, base.F64_add(qn, float64(9)))
	a = m.M
	a0 = nF
	goto l
cD:
	hh = en & 2
	hi = int32(uint32(en) >> 3)
	if hi == 1 {
		goto cz
	}
	if hi != 2 {
		goto cT
	}
	qk = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	ql = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	mf = qk<<30 | ql
	if hh != 0 {
		goto cU
	}
	mg = mf
cV:
	nz = m.Env.PyLong_FromLongLong(m, mg+9)
	a = m.M
	a0 = nz
	goto l
cT:
	nA = m.G27
	nB = *(*int32)(unsafe.Add(a, uint32(nA)+48))
	nC = *(*int32)(unsafe.Add(a, uint32(nB)))
	nD = m.T0[nC].(func(*base.Module, int32, int32) int32)(m, aZ, c)
	a = m.M
	a0 = nD
	goto l
cU:
	mg = 0 - mf
	goto cV
cS:
	nG = m.Env.PyNumber_Add(m, aZ, c)
	a = m.M
	a0 = nG
	goto l
cA:
	hk = 0 - hj
	goto cB
cy:
	if hs == 0 {
		goto cW
	}
	ht = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[21])))
	eq = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[29])))
	nS = *(*int32)(unsafe.Add(a, uint32(eq)+12))
	bL = m.Env.X_PyDict_GetItem_KnownHash(m, nR, eq, nS)
	a = m.M
	if bL == 0 {
		goto cX
	}
	hu = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hu {
		S = bL
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = hu + 1
	S = bL
aV:
	nW = *(*int32)(unsafe.Add(a, uint32(S)+4))
	nX = m.G32
	if nW == nX {
		goto cY
	}
	bM = S
	a1 = 0
	hB = b + 148
	hC = -2147483648
cZ:
	et = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a1
	h = Fn8157(m, bM, hB, hC, et)
	a = m.M
	if a1 == et {
		goto V
	}
	hD = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < hD {
		goto V
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = hE
	if hE != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
V:
	hF = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hF {
		goto aW
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hG
	if hG != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
aW:
	if h != 0 {
		goto c0
	}
	hH = 0
	y = 125
	z = hH
	A = hH
	goto a
cW:
	eA = 0
	oP = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[30])))
	i1 = Fn8389(m, g, oQ)
	a = m.M
	if eA <= i1 {
		goto c1
	}
	y = 130
	z = eA
	A = 0
	goto a
cX:
	hv = m.Env.PyErr_Occurred(m)
	a = m.M
	if hv == 0 {
		goto c2
	}
	nT = m.G20
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	nV = m.Env.PyErr_GivenExceptionMatches(m, hv, nU)
	a = m.M
	if nV == 0 {
		goto aq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c2:
	hw = Fn8167(m, eq)
	a = m.M
	if hw == 0 {
		goto aq
	}
	S = hw
	goto aV
cY:
	er = *(*int32)(unsafe.Add(a, uint32(S)+8))
	es = *(*int32)(unsafe.Add(a, uint32(S)+12))
	hx = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < hx {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = hx + 1
c3:
	hy = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < hy {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(er))) = hy + 1
c4:
	hz = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hz {
		goto aX
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hA
	if hA != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aX:
	bM = er
	a1 = es
	hB = b + 144
	hC = 1
	goto cZ
c0:
	nY = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[31])))
	nZ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	hJ = *(*int32)(unsafe.Add(a, uint32(nZ)+72))
	if hJ == 0 {
		goto c5
	}
	n0 = m.T0[hJ].(func(*base.Module, int32, int32) int32)(m, k, hI)
	a = m.M
	ao = n0
c6:
	if ao != 0 {
		goto c7
	}
	hK = 0
c8:
	hL = 0
	eF = 0
	bU = h
	eG = c
	eH = i
	eI = hK
	eJ = 125
	eK = hL
	eL = hL
	eM = g
	eN = f
	eO = d
	goto ai
c5:
	n1 = m.Env.PyObject_GetAttr(m, k, hI)
	a = m.M
	ao = n1
	goto c6
c9:
	hM = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < hM {
		goto aY
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = hN
	if hN != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aY:
	bN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bN {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bN + 1
	if bN == 1073741823 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bN
	if bN != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
W:
	n3 = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[32])))
	n4 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hP = *(*int32)(unsafe.Add(a, uint32(n4)+72))
	if hP == 0 {
		goto da
	}
	n5 = m.T0[hP].(func(*base.Module, int32, int32) int32)(m, h, hO)
	a = m.M
	p = n5
db:
	if p != 0 {
		goto dc
	}
	H = 126
	I = h
	J = 0
	goto c
c7:
	n2 = m.Env.PyObject_SetItem(m, ao, f, h)
	a = m.M
	if 0 <= n2 {
		goto c9
	}
	hK = ao
	goto c8
da:
	n6 = m.Env.PyObject_GetAttr(m, h, hO)
	a = m.M
	p = n6
	goto db
dc:
	hQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hQ {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = hQ + 1
dd:
	hR = 126
	B = m.Env.PyDict_New(m)
	a = m.M
	if B == 0 {
		hS = 0
		dd = hS
		de = hS
		goto u
	}
	hT = 0
	hU = m.G1
	n7 = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[33])))
	n8 = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[34])))
	n9 = m.Env.PyDict_SetItem(m, B, n7, n8)
	a = m.M
	if n9 < hT {
		dd = hT
		de = B
		goto u
	}
	eu = 0
	oa = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[35])))
	oc = m.Env.PyDict_SetItem(m, B, ob, i)
	a = m.M
	if oc < eu {
		dd = eu
		de = B
		goto u
	}
	hV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	od = m.G9
	oe = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[36])))
	if hV == od {
		goto de
	}
	of = m.G10
	if hV != of {
		goto df
	}
de:
	og = Fn8390(m, d, hW)
	a = m.M
	ap = og
dg:
	if ap == 0 {
		dd = eu
		de = B
		goto u
	}
	hX = 0
	oi = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[37])))
	ok = m.Env.PyDict_SetItem(m, B, oj, ap)
	a = m.M
	if hX <= ok {
		goto dh
	}
	ac = p
	ad = hX
	ae = h
	af = c
	ag = i
	ah = p
	ai = hR
	aj = ap
	ak = g
	al = f
	am = d
	an = B
	goto f
df:
	oh = m.Env.PyObject_GetItem(m, d, hW)
	a = m.M
	ap = oh
	goto dg
dh:
	hY = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hY {
		goto aZ
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hZ
	if hZ != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = B
	ol = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = p
	cY = m.Env.PyObject_VectorcallMethod(m, om, b+144, int32(-2147483646), int32(0))
	a = m.M
	h0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < h0 {
		goto a0
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = h1
	if h1 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
a0:
	h2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < h2 {
		goto a1
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = h3
	if h3 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
a1:
	h4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < h4 {
		goto a2
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = h5
	if h5 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
a2:
	h6 = 0
	if cY == 0 {
		H = 126
		I = h
		J = h6
		goto c
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < h7 {
		goto a3
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = h8
	if h8 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
a3:
	on = m.G1
	oo = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[39])))
	Z = Fn8156(m, oo)
	a = m.M
	if Z == 0 {
		la = h6
		goto ar
	}
	op = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[40])))
	oq = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	ia = *(*int32)(unsafe.Add(a, uint32(oq)+72))
	if ia == 0 {
		goto di
	}
	or = m.T0[ia].(func(*base.Module, int32, int32) int32)(m, Z, h9)
	a = m.M
	T = or
dj:
	if T != 0 {
		goto dk
	}
	cZ = 0
	dg = cZ
	dh = h
	di = c
	dj = i
	dk = cZ
	dl = 127
	dm = Z
	dn = cZ
	do = g
	dp = f
	dq = d
	dr = cZ
	goto b0
di:
	os = m.Env.PyObject_GetAttr(m, Z, h9)
	a = m.M
	T = os
	goto dj
dk:
	ib = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ib {
		goto a4
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ic
	if ic != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
a4:
	ot = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ou = m.G32
	if ot == ou {
		goto dl
	}
	bO = T
	ex = 0
	ii = b + 148
	ij = -2147483648
dm:
	ik = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ik
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ex
	D = Fn8157(m, bO, ii, ij, ik)
	a = m.M
	Fn8127(m, ex)
	a = m.M
	il = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < il {
		goto a5
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = im
	if im != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
a5:
	if D != 0 {
		goto dn
	}
	H = 127
	I = h
	J = 0
	goto c
dl:
	ev = *(*int32)(unsafe.Add(a, uint32(T)+8))
	ew = *(*int32)(unsafe.Add(a, uint32(T)+12))
	id = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < id {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(ew))) = id + 1
do:
	ie = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < ie {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(ev))) = ie + 1
dp:
	ig = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ig {
		goto a6
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ih
	if ih != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
a6:
	bO = ev
	ex = ew
	ii = b + 144
	ij = 1
	goto dm
dn:
	in = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < in {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = in + 1
dq:
	io = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < io {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = io + 1
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = f
	ov = m.G1
	ow = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = k
	ip = 0
	bP = m.Env.PyObject_VectorcallMethod(m, ow, b+144, int32(-2147483644), ip)
	a = m.M
	iq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < iq {
		goto a7
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ir
	if ir != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a7:
	if bP == 0 {
		k6 = h
		k7 = 127
		k8 = ip
		e8 = D
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bP
	ox = m.G1
	oy = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = D
	o = m.Env.PyObject_VectorcallMethod(m, oy, b+144, int32(-2147483646), int32(0))
	a = m.M
	is = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < is {
		goto a8
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = it
	if it != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a8:
	iu = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < iu {
		goto a9
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = iv
	if iv != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
a9:
	iw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < iw {
		goto ba
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ix
	if ix != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ba:
	ey = 0
	if o == ey {
		la = ey
		goto ar
	}
	oz = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[43])))
	oA = *(*int32)(unsafe.Add(a, uint32(k)+4))
	iz = *(*int32)(unsafe.Add(a, uint32(oA)+72))
	if iz == 0 {
		goto ds
	}
	oB = m.T0[iz].(func(*base.Module, int32, int32) int32)(m, k, iy)
	a = m.M
	E = oB
dt:
	iA = 128
	if E != 0 {
		goto du
	}
	aw = iA
	ax = h
	ay = i
	az = ey
	aA = o
	aB = 0
	aC = d
	goto d
ds:
	oC = m.Env.PyObject_GetAttr(m, k, iy)
	a = m.M
	E = oC
	goto dt
du:
	iB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < iB {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = iB + 1
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = o
	oD = m.G1
	oE = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = E
	iC = 0
	c0 = m.Env.PyObject_VectorcallMethod(m, oE, b+144, int32(-2147483646), iC)
	a = m.M
	iD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < iD {
		goto X
	}
	ez = iD + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ez
	if ez != 0 {
		iF = ez
		goto dw
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	iE = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < iE {
		goto X
	}
	iF = iE
dw:
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = iG
	if iG != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
X:
	if c0 == 0 {
		aw = iA
		ax = h
		ay = i
		az = iC
		aA = o
		aB = 0
		aC = d
		goto d
	}
	iH = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < iH {
		goto bb
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = iI
	if iI != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
bb:
	iJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < iJ {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = iJ + 1
dx:
	oF = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[43])))
	oG = *(*int32)(unsafe.Add(a, uint32(k)+4))
	iL = *(*int32)(unsafe.Add(a, uint32(oG)+72))
	if iL == 0 {
		goto dy
	}
	oH = m.T0[iL].(func(*base.Module, int32, int32) int32)(m, k, iK)
	a = m.M
	U = oH
dz:
	iM = 0
	iN = 129
	if U != 0 {
		goto dA
	}
	iO = 0
	aD = o
	aE = h
	aF = c
	aG = i
	aH = iM
	aI = iN
	aJ = o
	aK = iO
	aL = g
	aM = f
	aN = d
	aO = iO
	goto s
dy:
	oI = m.Env.PyObject_GetAttr(m, k, iK)
	a = m.M
	U = oI
	goto dz
dA:
	oJ = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[45])))
	oK = *(*int32)(unsafe.Add(a, uint32(U)+4))
	iQ = *(*int32)(unsafe.Add(a, uint32(oK)+72))
	if iQ == 0 {
		goto dB
	}
	oL = m.T0[iQ].(func(*base.Module, int32, int32) int32)(m, U, iP)
	a = m.M
	a2 = oL
dC:
	if a2 != 0 {
		goto dD
	}
	aD = o
	aE = h
	aF = c
	aG = i
	aH = iM
	aI = iN
	aJ = o
	aK = 0
	aL = g
	aM = f
	aN = d
	aO = U
	goto s
dB:
	oM = m.Env.PyObject_GetAttr(m, U, iP)
	a = m.M
	a2 = oM
	goto dC
dD:
	iR = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < iR {
		goto bc
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = iS
	if iS != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a2
	oN = m.G1
	oO = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = o
	c1 = m.Env.PyObject_VectorcallMethod(m, oO, b+144, int32(-2147483646), int32(0))
	a = m.M
	iT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < iT {
		goto bd
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = iU
	if iU != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bd:
	iV = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < iV {
		goto be
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = iW
	if iW != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
be:
	if c1 == 0 {
		iX = 0
		aw = 129
		ax = h
		ay = i
		az = iX
		aA = o
		aB = iX
		aC = d
		goto d
	}
	iY = *(*int32)(unsafe.Add(a, uint32(c1)))
	if !(iY <= 1073741823) {
		iZ = 0
		u = h
		v = iZ
		w = o
		x = iZ
		goto b
	}
	i0 = iY + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = i0
	bQ = 0
	if i0 == bQ {
		b0 = c1
		b1 = h
		b2 = bQ
		b3 = o
		b4 = bQ
		goto j
	}
	u = h
	v = bQ
	w = o
	x = bQ
	goto b
c1:
	if i1 == 0 {
		goto b8
	}
	i2 = m.G1
	oR = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[21])))
	eB = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[47])))
	oS = *(*int32)(unsafe.Add(a, uint32(eB)+12))
	bR = m.Env.X_PyDict_GetItem_KnownHash(m, oR, eB, oS)
	a = m.M
	if bR == 0 {
		goto dE
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < i3 {
		V = bR
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = i3 + 1
	V = bR
bf:
	oW = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[48])))
	oX = *(*int32)(unsafe.Add(a, uint32(V)+4))
	i7 = *(*int32)(unsafe.Add(a, uint32(oX)+72))
	if i7 == 0 {
		goto dF
	}
	oY = m.T0[i7].(func(*base.Module, int32, int32) int32)(m, V, i6)
	a = m.M
	W = oY
dG:
	if W != 0 {
		goto dH
	}
	bS = 0
	aD = V
	aE = bS
	aF = c
	aG = i
	aH = bS
	aI = 131
	aJ = bS
	aK = bS
	aL = g
	aM = f
	aN = d
	aO = bS
	goto s
dE:
	i4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i4 == 0 {
		goto dI
	}
	oT = m.G20
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	oV = m.Env.PyErr_GivenExceptionMatches(m, i4, oU)
	a = m.M
	if oV == 0 {
		goto at
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dI:
	i5 = Fn8167(m, eB)
	a = m.M
	if i5 == 0 {
		goto at
	}
	V = i5
	goto bf
dF:
	oZ = m.Env.PyObject_GetAttr(m, V, i6)
	a = m.M
	W = oZ
	goto dG
dH:
	i8 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < i8 {
		goto bg
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = i9
	if i9 != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bg:
	o0 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	o1 = m.G32
	if o0 == o1 {
		goto dJ
	}
	a3 = 0
	je = b + 148
	bT = W
	jf = -2147483646
dK:
	o2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = o2
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a3
	jg = 0
	j = Fn8157(m, bT, je, jf, jg)
	a = m.M
	if a3 == jg {
		goto Y
	}
	jh = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < jh {
		goto Y
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = ji
	if ji != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
Y:
	jj = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < jj {
		goto bh
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = jk
	if jk != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
bh:
	if j != 0 {
		goto dL
	}
	jl = 0
	y = 131
	z = jl
	A = jl
	goto a
dJ:
	eC = *(*int32)(unsafe.Add(a, uint32(W)+8))
	eD = *(*int32)(unsafe.Add(a, uint32(W)+12))
	ja = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < ja {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(eD))) = ja + 1
dM:
	jb = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < jb {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(eC))) = jb + 1
dN:
	jc = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < jc {
		goto bi
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = jd
	if jd != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bi:
	a3 = eD
	je = b + 144
	bT = eC
	jf = 3
	goto dK
dL:
	jm = m.G5
	if j == jm {
		a7 = 0
		a8 = jm
		goto g
	}
	jn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < jn {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = jn + 1
dO:
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eE
	o3 = m.G1
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = j
	L = m.Env.PyObject_VectorcallMethod(m, o4, b+144, int32(-2147483647), eE)
	a = m.M
	jo = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < jo {
		goto bj
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = jp
	if jp != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bj:
	if L == 0 {
		y = 132
		z = eE
		A = j
		goto a
	}
	o5 = m.G26
	if L == o5 {
		goto bk
	}
	o6 = m.G14
	if L == o6 {
		goto bk
	}
	o7 = m.G5
	if L != o7 {
		goto dP
	}
bk:
	o8 = m.G26
	kP = base.B2i32(L == o8)
	goto av
dP:
	jq = 0
	jr = m.Env.PyObject_IsTrue(m, L)
	a = m.M
	if jq <= jr {
		kP = jr
		goto av
	}
	js = 0
	eF = jq
	bU = L
	eG = c
	eH = i
	eI = js
	eJ = 132
	eK = js
	eL = j
	eM = g
	eN = f
	eO = d
	goto ai
b9:
	if jw == 0 {
		goto dQ
	}
	pb = m.G1
	pc = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[50])))
	aa = Fn8156(m, pc)
	a = m.M
	if aa != 0 {
		goto dR
	}
	y = 135
	z = c2
	A = 0
	goto a
dQ:
	pm = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[31])))
	pn = *(*int32)(unsafe.Add(a, uint32(k)+4))
	jZ = *(*int32)(unsafe.Add(a, uint32(pn)+72))
	if jZ == 0 {
		goto dS
	}
	po = m.T0[jZ].(func(*base.Module, int32, int32) int32)(m, k, jY)
	a = m.M
	F = po
dT:
	if F == 0 {
		kO = c2
		goto ax
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < j0 {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = j0 + 1
dU:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = f
	pq = m.G1
	pr = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = F
	j1 = 0
	e = m.Env.PyObject_VectorcallMethod(m, pr, b+144, int32(-2147483646), j1)
	a = m.M
	j2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < j2 {
		goto Z
	}
	eW = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eW
	if eW != 0 {
		j4 = eW
		goto dV
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	j3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < j3 {
		goto Z
	}
	j4 = j3
dV:
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = j5
	if j5 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
Z:
	if e == 0 {
		kO = j1
		goto ax
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if bZ < 1073741824 {
		goto dW
	}
	j6 = m.G5
	if e != j6 {
		goto aa
	}
	eX = 0
	u = j6
	v = eX
	w = eX
	x = eX
	goto b
dR:
	pd = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[51])))
	pe = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	jy = *(*int32)(unsafe.Add(a, uint32(pe)+72))
	if jy == 0 {
		goto dX
	}
	pf = m.T0[jy].(func(*base.Module, int32, int32) int32)(m, aa, jx)
	a = m.M
	X = pf
dY:
	if X != 0 {
		goto dZ
	}
	eP = 0
	dD = eP
	dE = c
	dF = i
	dG = 135
	dH = eP
	dI = eP
	dJ = g
	dK = f
	dL = d
	dM = aa
	goto b2
dX:
	pg = m.Env.PyObject_GetAttr(m, aa, jx)
	a = m.M
	X = pg
	goto dY
dZ:
	jz = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < jz {
		goto bl
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = jA
	if jA != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bl:
	ph = *(*int32)(unsafe.Add(a, uint32(X)+4))
	pi = m.G32
	if ph == pi {
		goto d0
	}
	eS = 0
	jF = b + 148
	bV = X
	jG = -2147483647
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eS
	l = Fn8157(m, bV, jF, jG, 0)
	a = m.M
	Fn8127(m, eS)
	a = m.M
	jH = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < jH {
		goto bm
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = jI
	if jI != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
bm:
	if l != 0 {
		goto d2
	}
	jJ = 0
	y = 135
	z = jJ
	A = jJ
	goto a
d0:
	eQ = *(*int32)(unsafe.Add(a, uint32(X)+8))
	eR = *(*int32)(unsafe.Add(a, uint32(X)+12))
	jB = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < jB {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(eR))) = jB + 1
d3:
	jC = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < jC {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(eQ))) = jC + 1
d4:
	jD = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < jD {
		goto bn
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = jE
	if jE != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bn:
	eS = eR
	jF = b + 144
	bV = eQ
	jG = 2
	goto d1
d2:
	jK = 1073741824
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if a4 < jK {
		goto d5
	}
	jL = m.G5
	if l == jL {
		a7 = jL
		a8 = 0
		goto g
	}
bo:
	pk = *(*int32)(unsafe.Add(a, uint32(l)+4))
	pl = m.G32
	if pk == pl {
		goto d6
	}
	c3 = b + 148
	bY = 0
	aq = l
	c4 = -2147483648
ab:
	jT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = jT
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bY
	c5 = Fn8157(m, aq, c3, c4, jT)
	a = m.M
	Fn8127(m, bY)
	a = m.M
	jU = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < jU {
		goto bp
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = jV
	if jV != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bp:
	if c5 != 0 {
		goto d7
	}
	y = 136
	z = l
	A = 0
	goto a
d5:
	*(*int32)(unsafe.Add(a, uint32(l))) = a4 + 1
	if a4 == 1073741823 {
		jN = jK
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = a4
	if a4 != 0 {
		jN = a4
		goto bq
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	jM = m.G5
	if l != jM {
		goto d8
	}
	a7 = jM
	a8 = 0
	goto g
br:
	if 1073741823 < eT {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = eT + 1
	goto bo
d8:
	pj = *(*int32)(unsafe.Add(a, uint32(l)))
	eT = pj
	goto br
bq:
	jO = m.G5
	if l != jO {
		eT = jN
		goto br
	}
	a7 = jO
	a8 = 0
	goto g
d6:
	bW = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(l)+12))
	jP = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < jP {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = jP + 1
d9:
	jQ = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < jQ {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = jQ + 1
ea:
	eU = 1
	eV = b + 144
	jR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < jR {
		c3 = eV
		bY = bX
		aq = bW
		c4 = eU
		goto ab
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = jS
	if jS != 0 {
		c3 = eV
		bY = bX
		aq = bW
		c4 = eU
		goto ab
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	c3 = eV
	bY = bX
	aq = bW
	c4 = eU
	goto ab
d7:
	jW = *(*int32)(unsafe.Add(a, uint32(c5)))
	if !(jW <= 1073741823) {
		a7 = l
		a8 = 0
		goto g
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = jX
	ar = 0
	if jX == ar {
		b0 = c5
		b1 = ar
		b2 = l
		b3 = ar
		b4 = ar
		goto j
	}
	u = ar
	v = l
	w = ar
	x = ar
	goto b
dS:
	pp = m.Env.PyObject_GetAttr(m, k, jY)
	a = m.M
	F = pp
	goto dT
aa:
	c6 = 0
	ps = m.G1
	pt = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[52])))
	j9 = Fn8389(m, g, pt)
	a = m.M
	if c6 <= j9 {
		goto eb
	}
	H = 138
	I = e
	J = c6
	goto c
dW:
	*(*int32)(unsafe.Add(a, uint32(e))) = bZ + 1
	if bZ == 1073741823 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bZ
	if bZ != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j7 = m.G5
	if e != j7 {
		goto aa
	}
	eY = 0
	u = j7
	v = eY
	w = eY
	x = eY
	goto b
bs:
	j8 = m.G5
	if e != j8 {
		goto aa
	}
	eZ = 0
	u = j8
	v = eZ
	w = eZ
	x = eZ
	goto b
eb:
	pu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(pu)+72))
	if j9 == 0 {
		goto ec
	}
	pv = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[32])))
	if c7 == 0 {
		goto ed
	}
	pw = m.T0[c7].(func(*base.Module, int32, int32) int32)(m, e, ka)
	a = m.M
	t = pw
ee:
	if t != 0 {
		goto ef
	}
	H = 139
	I = e
	J = c6
	goto c
ec:
	pO = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[53])))
	if c7 == 0 {
		goto eg
	}
	pP = m.T0[c7].(func(*base.Module, int32, int32) int32)(m, e, kr)
	a = m.M
	G = pP
eh:
	ks = 141
	if G == 0 {
		H = ks
		I = e
		J = c6
		goto c
	}
	kt = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < kt {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = kt + 1
ei:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c9
	pR = m.G1
	pS = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = G
	da = m.Env.PyObject_VectorcallMethod(m, pS, b+144, int32(-2147483647), c9)
	a = m.M
	ku = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ku {
		goto ac
	}
	e2 = ku + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = e2
	if e2 != 0 {
		kw = e2
		goto ej
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	kv = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < kv {
		goto ac
	}
	kw = kv
ej:
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = kx
	if kx != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ac:
	if da == 0 {
		H = ks
		I = e
		J = c9
		goto c
	}
	ky = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < ky {
		goto bt
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = kz
	if kz != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
bt:
	pT = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[32])))
	pU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	kB = *(*int32)(unsafe.Add(a, uint32(pU)+72))
	if kB == 0 {
		goto ek
	}
	pV = m.T0[kB].(func(*base.Module, int32, int32) int32)(m, e, kA)
	a = m.M
	r = pV
el:
	if r != 0 {
		goto em
	}
	H = 142
	I = e
	J = c9
	goto c
ed:
	px = m.Env.PyObject_GetAttr(m, e, ka)
	a = m.M
	t = px
	goto ee
ef:
	kb = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < kb {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = kb + 1
en:
	N = m.Env.PyDict_New(m)
	a = m.M
	if N == 0 {
		e0 = 0
		e5 = e0
		e6 = e0
		e7 = e0
		goto O
	}
	kc = 0
	kd = m.G1
	py = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[33])))
	pz = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[34])))
	pA = m.Env.PyDict_SetItem(m, N, py, pz)
	a = m.M
	if pA < kc {
		e4 = kc
		goto P
	}
	e1 = 0
	pB = m.G1
	pC = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[35])))
	pD = m.Env.PyDict_SetItem(m, N, pC, i)
	a = m.M
	if pD < e1 {
		e4 = e1
		goto P
	}
	ke = *(*int32)(unsafe.Add(a, uint32(d)+4))
	pE = m.G9
	pF = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[36])))
	if ke == pE {
		goto eo
	}
	pG = m.G10
	if ke != pG {
		goto ep
	}
eo:
	pH = Fn8390(m, d, kf)
	a = m.M
	as = pH
eq:
	if as == 0 {
		e4 = e1
		goto P
	}
	kg = 0
	pJ = m.G1
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[37])))
	pL = m.Env.PyDict_SetItem(m, N, pK, as)
	a = m.M
	if pL < kg {
		e5 = as
		e6 = kg
		e7 = N
		goto O
	}
	kh = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < kh {
		goto bu
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ki
	if ki != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = N
	pM = m.G1
	pN = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = t
	c8 = m.Env.PyObject_VectorcallMethod(m, pN, b+144, int32(-2147483646), int32(0))
	a = m.M
	kj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < kj {
		goto bv
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = kk
	if kk != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bv:
	kl = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < kl {
		goto bw
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = km
	if km != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bw:
	kn = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < kn {
		goto bx
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ko
	if ko != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bx:
	if c8 != 0 {
		goto er
	}
	H = 139
	I = e
	J = 0
	goto c
ep:
	pI = m.Env.PyObject_GetItem(m, d, kf)
	a = m.M
	as = pI
	goto eq
er:
	kp = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < kp {
		goto ay
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = kq
	at = 0
	if kq == at {
		b0 = c8
		b1 = e
		b2 = at
		b3 = at
		b4 = at
		goto j
	}
	u = e
	v = at
	w = at
	x = at
	goto b
eg:
	pQ = m.Env.PyObject_GetAttr(m, e, kr)
	a = m.M
	G = pQ
	goto eh
ek:
	pW = m.Env.PyObject_GetAttr(m, e, kA)
	a = m.M
	r = pW
	goto el
em:
	kC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < kC {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = kC + 1
es:
	kD = 142
	au = m.Env.PyDict_New(m)
	a = m.M
	if au == 0 {
		k6 = e
		k7 = kD
		k8 = 0
		e8 = r
		goto as
	}
	kE = 0
	kF = m.G1
	pX = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[33])))
	pY = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[54])))
	pZ = m.Env.PyDict_SetItem(m, au, pX, pY)
	a = m.M
	if !(kE <= pZ) {
		ac = r
		ad = au
		ae = e
		af = c
		ag = i
		ah = 0
		ai = kD
		aj = kE
		ak = g
		al = f
		am = d
		an = r
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = au
	p0 = m.G1
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = r
	db = m.Env.PyObject_VectorcallMethod(m, p1, b+144, int32(-2147483646), int32(0))
	a = m.M
	kG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < kG {
		goto by
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = kH
	if kH != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
by:
	kI = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < kI {
		goto bz
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = kJ
	if kJ != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bz:
	kK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < kK {
		goto bA
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = kL
	if kL != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bA:
	if db == 0 {
		H = 142
		I = e
		J = 0
		goto c
	}
	kM = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < kM {
		goto ay
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = kN
	a5 = 0
	if kN != 0 {
		u = e
		v = a5
		w = a5
		x = a5
		goto b
	}
	b0 = db
	b1 = e
	b2 = a5
	b3 = a5
	b4 = a5
	goto j
b7:
	kU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < kU {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = kU + 1
et:
	*(*int32)(unsafe.Add(a, uint32(av)+16)) = d
	kV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < kV {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = kV + 1
eu:
	*(*int32)(unsafe.Add(a, uint32(av)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = av
	p7 = m.G1
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = j
	dc = m.Env.PyObject_VectorcallMethod(m, p8, b+144, int32(-2147483646), int32(0))
	a = m.M
	kW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < kW {
		goto bB
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = kX
	if kX != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bB:
	kY = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < kY {
		goto bC
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = kZ
	if kZ != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bC:
	if dc == 0 {
		y = 133
		z = 0
		A = j
		goto a
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < k0 {
		goto au
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = k1
	a6 = 0
	if k1 != 0 {
		u = a6
		v = a6
		w = a6
		x = j
		goto b
	}
	b0 = dc
	b1 = a6
	b2 = a6
	b3 = a6
	b4 = j
	goto j
}
func Fn8745(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bP, lt, b, ez, c7, c8, eA, c9, eB, da, eC, lu, lv, eD, lw, bQ int32
	var eE, db, eF, lx, eG, ly, eH, dc, lz, bR, lA, lB, lC, bS, eI, eJ int32
	var bT, eK, eL, bU, eM, dd, de, df, eN, lD, bV, eO, dg, lE, eP, lF int32
	var eQ, d, g, eR, eS, eT, eU, lG, dh, lH, bv, eV, aQ, lI, eW, eX int32
	var eY, lJ, lK, lL, bW, eZ, e0, bX, e1, e2, e3, e4, lM, lN, lO, e5 int32
	var aR, e6, e7, bY, di, lP, lQ, lR, e8, e9, lS, lT, T, fa, fb, fc int32
	var lU, lV, e, fd, dj, fe, ff, fg, lW, bZ, lX, lY, fh, lZ, fi, l4 int32
	var l5, fj, fk, l6, fl, fm, fn, l7, fo, l8, l9, fp, fq, ma, fr, fs int32
	var mb, mc, md, me, mf, ft, mg, fu, mh, mi, mj, mk, b0, fv, dk, ml int32
	var mm, s, fw, fx, mn, fy, mo, mp, fz, fA, b1, fB, mq, fC, dl, fD int32
	var fE, bw, mr, ms, mt, mu, mv, dm, fF, mw, fG, fH, mx, my, mz, mA int32
	var b2, fI, dn, fJ, fK, do, fL, bx, by, fM, fN, mB, S, fO, fP, mC int32
	var dp, au, bz, fQ, mD, mE, mF, fR, fS, fT, fU, fV, U, V, mG, fW int32
	var mH, fX, mI, mJ, fY, fZ, mK, f0, f1, f2, mL, f3, mM, f4, mN, mO int32
	var f5, f6, mP, f7, f8, f9, ga, gb, mQ, mR, mS, mT, gc, gd, mU, dq int32
	var mV, bA, ge, gf, mW, mX, mY, mZ, m0, gg, X, m1, gh, m2, gi, m3 int32
	var m4, Y, m5, bB, gj, gk, m6, m7, dr, ds, gl, gm, gn, gp, gq, bC int32
	var aS, gr, c, gs, gt, gu, gv, gw, m8, m9, na, dt, nb, gx, nc, nd int32
	var ne, nf, aT, ng, gy, nh, ni, bD, gz, gA, nj, du, gB, nk, gC, gD int32
	var aj, b3, gE, gF, nl, nm, gG, x, gH, gI, nn, no, np, nq, nr, gJ int32
	var gK, ns, dv, nt, nu, nv, ak, gL, nw, gM, nx, gN, ny, nz, av, nA int32
	var gO, gP, gQ, nB, gR, gS, nC, gT, nD, gU, nE, nF, al, nG, gV, nH int32
	var gW, nI, gX, nJ, nK, gY, gZ, nL, g0, g1, nM, g2, nN, g3, nO, nP int32
	var am, nQ, g4, nR, g5, nS, g6, nT, nU, g7, g8, nV, g9, ha, hb, hc int32
	var nW, nX, dw, nY, nZ, n0, n1, bE, hd, n2, dx, he, n3, hf, hg, W int32
	var hh, n4, n5, n6, b4, hi, n7, dy, n8, bF, hj, hk, n9, oa, ob, hl int32
	var Z, oc, hm, od, hn, oe, of, aw, ho, hp, hq, hr, hs, ht, hu, og int32
	var dz, oh, bG, hv, hw, oi, oj, ok, hx, aa, ol, hy, om, hz, on, oo int32
	var ax, hA, hB, hC, hD, hE, op, hF, oq, hG, or, os, an, hH, ot, hI int32
	var ou, hJ, ov, ow, ay, hK, dA, dB, hL, aU, b5, hM, hN, hO, hP, ox int32
	var hQ, oy, hR, oz, oA, ao, oB, hS, oC, hT, oD, oE, az, hU, b6, hV int32
	var b7, dC, hW, hX, hY, hZ, h0, h1, h2, b8, dD, oF, oG, h3, oH, oI int32
	var bH, dE, h4, h5, h6, ab, h7, ap, h8, b9, ca, cb, h9, dF, dG, dH int32
	var dI, dJ, ia, aV, aW, cc, ib, aA, ic, oJ, dK, id, oK, oL, C, oM int32
	var oN, ie, ig, oO, ih, oP, dL, cd, ii, q, ij, ik, il, im, oQ, oR int32
	var dM, f, in, io, oS, dN, oT, oU, oV, oW, ip, iq, oX, ir, is, oY int32
	var oZ, it, o0, iu, iv, o1, dO, iw, o2, o3, D, o4, ix, o5, iy, o6 int32
	var iz, iA, o7, o8, dP, A, iB, iC, iD, o9, pa, pb, pc, iE, iF, iG int32
	var pd, iH, pe, iI, pf, pg, aB, ph, pi, E, dQ, iJ, iK, iL, iM, iN int32
	var aX, iO, dR, aC, iP, iQ, pj, pk, iR, iS, dS, aD, ce, iT, iU, iV int32
	var iW, iX, iY, aY, iZ, i0, i1, i2, i3, u, y, v, i4, i5, pl, pm int32
	var dT, w, i6, i7, pn, po, pp, pq, i8, i9, pr, ps, ja, jb, jc, pt int32
	var jd, dU, je, B, cf, pu, pv, jf, pw, px, py, aZ, cg, jg, jh, ji int32
	var jj, a0, pz, pA, pB, a1, jk, jl, ch, jm, jn, jo, jp, jq, jr, js int32
	var jt, bI, pC, ju, jv, jw, ci, dV, dW, dX, dY, dZ, F, P, Q, R int32
	var jx, jy, pD, pE, jz, z, jA, jB, pF, jC, pG, pH, pI, pJ, bJ, d0 int32
	var jD, jE, pK, jF, pL, pM, pN, pO, pP, jG, pQ, jH, pR, bK, jI, pS int32
	var jJ, cj, jK, jL, ck, jM, jN, jO, jP, jQ, jR, jS, jT, jU, G, H int32
	var I, J, r, t, pT, jV, jW, pU, pV, pW, jX, pX, jY, d1, pY, d2 int32
	var pZ, jZ, p0, p1, p2, p3, a2, d3, j0, p4, p5, bL, j1, j2, cl, j3 int32
	var j4, j5, j6, p6, d4, p7, bM, j7, j8, p8, p9, qa, j9, ac, qb, ka int32
	var qc, kb, qd, qe, ad, kc, kd, ke, qf, qg, d5, d6, kf, kg, kh, ki int32
	var kj, kk, bN, a3, aq, kl, km, kn, ko, qh, qi, kp, cm, kq, kr, ae int32
	var aE, ks, kt, a4, ku, kv, kw, kx, qj, ky, qk, kz, ql, qm, kA, qn int32
	var kB, qo, kC, qp, qq, kD, kE, aF, aG, cn, co, cp, cq, cr, cs, ct int32
	var cu, kF, cv, d7, kG, kH, K, L, N, O, d8, h, i, j, k, l int32
	var n, o, p, kI, d9, ea, eb, ec, ed, ee, ef, kJ, kK, kL, qr, qs int32
	var kM, kN, qt, qu, qv, qw, kO, cw, af, ag, ah, ai, eg, cx, cy, cz int32
	var cA, cB, cC, cD, cE, kP, cF, a5, cG, cH, cI, cJ, cK, cL, cM, cN int32
	var kQ, kR, eh, ei, ej, ek, el, em, en, eo, ep, a6, a7, a8, ar, a9 int32
	var ba, bb, bc, bd, be, kS, kT, eq, er, es, et, eu, ev, ew, ex, ey int32
	var cO, cP, cQ, cR, cS, cT, cU, cV, cW, kU, kV, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, bf, bg, bh, bi, bj, bk, bl, bm, kW, kX, cX, cY, cZ int32
	var c0, c1, c2, c3, kY, kZ, k0, k1, k2, k3, k4, k5, bn, bo, bp, bq int32
	var br, bs, bt, bu, k6, k7, k8, k9, la, lb, lc, ld, le, lf, lg, lh int32
	var as, aP, at, li, lj, lk, ll, c4, lm, ln, c5, lo, lp, c6, lq, lr int32
	var bO int32
	var qx, qy int64
	var ls, qz float64
	_, _, _, _, _, _ = lC, lI, lL, mu, mz, qv
	bP = 0
	lt = m.G0
	b = lt - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	ez = m.G1
	qx = *(*int64)(unsafe.Add(a, uint32(ez)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = qx
	qy = *(*int64)(unsafe.Add(a, uint32(ez)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = qy
	if l3 == bP {
		goto U
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if c7 < 0 {
		goto x
	}
	if c7 == 0 {
		goto U
	}
	switch l2 {
	case 0:
		goto V
	case 1:
		goto W
	case 2:
		goto X
	case 3:
		goto bD
	default:
	}
bE:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aQ + 82070
	lI = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto bF
	}
	eW = aQ + 7868
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eW
	if l2 < 1 {
		goto bH
	}
	eX = 3
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eX
	if l2 < 1 {
		goto bJ
	}
	eY = aQ + 29282
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eY
	lJ = m.G16
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	lL = m.Env.PyErr_Format(m, lK, aQ+106922, b)
	a = m.M
l:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bW == 0 {
		goto y
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < eZ {
		goto y
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = e0
	if e0 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
y:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bX == 0 {
		goto z
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < e1 {
		goto z
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = e2
	if e2 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
z:
	e3 = m.G1
	Fn8618(m, e3+81867, 206, e3+1614)
	a = m.M
	bO = 0
m:
	m.G0 = b + 144
	return bO
j:
	li = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < li {
		goto Y
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = lj
	if lj != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
Y:
	if at == 0 {
		goto A
	}
	lk = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < lk {
		goto A
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ll
	if ll != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
A:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if c4 == 0 {
		goto B
	}
	lm = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < lm {
		goto B
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = ln
	if ln != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
B:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if c5 == 0 {
		goto C
	}
	lo = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < lo {
		goto C
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = lp
	if lp != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
C:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if c6 == 0 {
		bO = as
		goto m
	}
	lq = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < lq {
		bO = as
		goto m
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = lr
	if lr != 0 {
		bO = as
		goto m
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
	bO = as
	goto m
D:
	k6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < k6 {
		goto Z
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = k7
	if k7 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Z:
	if bq == 0 {
		goto E
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < k8 {
		goto E
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = k9
	if k9 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
E:
	if bt == 0 {
		goto F
	}
	la = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < la {
		goto F
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = lb
	if lb != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
F:
	if bu == 0 {
		goto G
	}
	lc = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < lc {
		goto G
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = ld
	if ld != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
G:
	if bs == 0 {
		goto H
	}
	le = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < le {
		goto H
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = lf
	if lf != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
H:
	if br == 0 {
		as = bn
		aP = bo
		at = bp
		goto j
	}
	lg = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < lg {
		as = bn
		aP = bo
		at = bp
		goto j
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = lh
	if lh != 0 {
		as = bn
		aP = bo
		at = bp
		goto j
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	as = bn
	aP = bo
	at = bp
	goto j
aa:
	bn = 0
	bo = kZ
	bp = k0
	bq = k1
	br = k2
	bs = k3
	bt = k4
	bu = k5
	goto D
n:
	kY = m.G1
	Fn8618(m, kY+81867, c3, kY+1614)
	a = m.M
	kZ = cX
	k0 = cY
	k1 = cZ
	k2 = 0
	k3 = c0
	k4 = c1
	k5 = c2
	goto aa
o:
	kW = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < kW {
		cX = bg
		cY = bh
		cZ = bi
		c0 = bj
		c1 = bk
		c2 = bl
		c3 = bm
		goto n
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = kX
	if kX != 0 {
		cX = bg
		cY = bh
		cZ = bi
		c0 = bj
		c1 = bk
		c2 = bl
		c3 = bm
		goto n
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	cX = bg
	cY = bh
	cZ = bi
	c0 = bj
	c1 = bk
	c2 = bl
	c3 = bm
	goto n
f:
	if aH == 0 {
		cX = aI
		cY = aJ
		cZ = aK
		c0 = aL
		c1 = aM
		c2 = aN
		c3 = aO
		goto n
	}
	bf = aH
	bg = aI
	bh = aJ
	bi = aK
	bj = aL
	bk = aM
	bl = aN
	bm = aO
	goto o
ab:
	kU = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < kU {
		aH = cO
		aI = cP
		aJ = cQ
		aK = cR
		aL = cS
		aM = cT
		aN = cU
		aO = cW
		goto f
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = kV
	if kV != 0 {
		aH = cO
		aI = cP
		aJ = cQ
		aK = cR
		aL = cS
		aM = cT
		aN = cU
		aO = cW
		goto f
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
	aH = cO
	aI = cP
	aJ = cQ
	aK = cR
	aL = cS
	aM = cT
	aN = cU
	aO = cW
	goto f
ac:
	if ex == 0 {
		aH = eq
		aI = er
		aJ = es
		aK = et
		aL = eu
		aM = ev
		aN = ew
		aO = ey
		goto f
	}
	cO = eq
	cP = er
	cQ = es
	cR = et
	cS = eu
	cT = ev
	cU = ew
	cV = ex
	cW = ey
	goto ab
g:
	kS = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < kS {
		goto ad
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = kT
	if kT != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ad:
	eq = a6
	er = a7
	es = be
	et = a8
	eu = a9
	ev = ba
	ew = bb
	ex = bc
	ey = bd
	goto ac
ae:
	if ei != 0 {
		goto bL
	}
	aH = eh
	aI = ej
	aJ = ep
	aK = ek
	aL = el
	aM = em
	aN = en
	aO = eo
	goto f
p:
	kQ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < kQ {
		goto af
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = kR
	if kR != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
af:
	eh = cF
	ei = cN
	ej = cG
	ek = cH
	el = cI
	em = cJ
	en = cK
	eo = cL
	ep = cM
	goto ae
q:
	kP = 0
	cF = kP
	a5 = cx
	cG = cy
	cH = cz
	cI = cA
	cJ = cB
	cK = cC
	cL = cD
	cM = cE
	cN = kP
	goto p
c:
	eg = 0
	cx = af
	cy = d
	cz = ag
	cA = eg
	cB = eg
	cC = eg
	cD = ah
	cE = ai
	goto q
ag:
	kK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < kK {
		goto ah
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = kL
	if kL != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ah:
	qr = m.G5
	qs = Fn8617(m)
	a = m.M
	if qs != 0 {
		kO = qr
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kJ
	kM = m.G1
	if au != 0 {
		goto bN
	}
	kN = 29282
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kM + kN
	qt = m.G34
	qu = *(*int32)(unsafe.Add(a, uint32(qt)))
	qv = m.Env.PyErr_Format(m, qu, kM+55781, b+64)
	a = m.M
	qw = m.G5
	kO = qw
bM:
	cw = 0
	eq = 0
	er = d
	es = kO
	et = cw
	eu = cw
	ev = cw
	ew = cw
	ex = au
	ey = 249
	goto ac
I:
	ef = 0
	a6 = d9
	a7 = d
	a8 = ef
	ar = ea
	a9 = eb
	ba = ef
	bb = ef
	bc = ec
	bd = ed
	be = ee
	goto g
a:
	kI = m.G1
	Fn8618(m, kI+81867, h, kI+1614)
	a = m.M
	kZ = i
	k0 = j
	k1 = k
	k2 = l
	k3 = n
	k4 = o
	k5 = p
	goto aa
b:
	d8 = 0
	h = K
	i = d
	j = L
	k = N
	l = d8
	n = d8
	o = O
	p = d8
	goto a
ai:
	kH = 0
	K = 254
	L = kG
	N = kH
	O = kH
	goto b
J:
	K = 256
	L = cv
	N = cv
	O = d7
	goto b
aj:
	h = kF
	i = F
	j = R
	k = c
	l = jz
	n = P
	o = f
	p = Q
	goto a
r:
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
	h = co
	i = cp
	j = cq
	k = cr
	l = 0
	n = cs
	o = ct
	p = cu
	goto a
d:
	pT = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[58])))
	if r == jV {
		goto bP
	}
	jW = *(*int32)(unsafe.Add(a, uint32(r)+4))
	pU = m.G27
	if jW != pU {
		goto bQ
	}
	pV = *(*int32)(unsafe.Add(a, uint32(r)+8))
	d1 = pV & 1
ak:
	if d1 == 0 {
		goto bR
	}
bP:
	pY = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[63])))
	pZ = m.G5
	if d2 == pZ {
		goto bS
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	p0 = *(*int32)(unsafe.Add(a, uint32(jZ)+84))
	p1 = m.G33
	if jZ == p1 {
		goto al
	}
	if p0&268435456 == 0 {
		goto al
	}
bS:
	p2 = m.Env.PyNumber_Remainder(m, d2, t)
	a = m.M
	a2 = p2
bT:
	d3 = 303
	if a2 != 0 {
		goto bU
	}
	aF = d3
	aG = 0
h:
	h = aF
	i = t
	j = r
	k = G
	l = aG
	n = H
	o = I
	p = J
	goto a
am:
	m.Env.X_Py_Dealloc(m, jO)
	a = m.M
	G = jP
	H = jQ
	I = jR
	J = jS
	r = jT
	t = jU
	goto d
an:
	aA = *(*int32)(unsafe.Add(a, uint32(x)))
	if ib != 0 {
		goto bV
	}
	if 1073741823 < aA {
		goto ao
	}
	ic = aA + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ic
	if ic != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ao:
	oJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[64])))
	id = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < id {
		C = dK
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = id + 1
	oK = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[64])))
	C = oL
k:
	oM = *(*int32)(unsafe.Add(a, uint32(C)+4))
	oN = m.G27
	if oM != oN {
		goto bW
	}
	ie = *(*int32)(unsafe.Add(a, uint32(C)))
	if ie <= 1073741823 {
		goto bX
	}
	q = C
K:
	ij = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ij {
		goto ap
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ik
	if ik != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ap:
	il = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < il {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = il + 1
bY:
	im = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = oQ
	oR = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	dM = 0
	f = m.Env.PyObject_VectorcallMethod(m, oR, b+112, int32(-2147483646), dM)
	a = m.M
	in = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < in {
		goto aq
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = io
	if io != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aq:
	oS = m.G5
	if f != 0 {
		goto bZ
	}
	dN = 0
	h = 259
	i = q
	j = oS
	k = c
	l = dN
	n = dN
	o = dN
	p = dM
	goto a
i:
	cc = 0
	bn = e
	bo = d
	bp = aV
	bq = aW
	br = cc
	bs = cc
	bt = cc
	bu = cc
	goto D
ar:
	ia = 0
	K = 292
	L = g
	N = ia
	O = ia
	goto b
L:
	dJ = 0
	bf = dF
	bg = d
	bh = dG
	bi = dJ
	bj = dH
	bk = dJ
	bl = dJ
	bm = dI
	goto o
as:
	h9 = 0
	K = 293
	L = g
	N = h9
	O = h9
	goto b
s:
	K = b9
	L = ca
	N = cb
	O = 0
	goto b
t:
	h8 = m.G1
	Fn8618(m, h8+81867, 237, h8+1614)
	a = m.M
	as = 0
	aP = d
	at = g
	goto j
M:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eR
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	e6 = b + 116
	e7 = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[61])))
	di = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	lP = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[62])))
	if di != lP {
		goto b0
	}
	e8 = 24
b1:
	e9 = *(*int32)(unsafe.Add(a, uint32(bY+e8)))
	if e9 == 0 {
		goto at
	}
	lS = m.T0[e9].(func(*base.Module, int32, int32, int32, int32) int32)(m, bY, e6, -2147483646, 0)
	a = m.M
	T = lS
b2:
	fa = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fa {
		goto au
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fb
	if fb != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
au:
	if T == 0 {
		goto t
	}
	fc = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fc {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = fc + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eR
	lU = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = T
	e = m.Env.PyObject_VectorcallMethod(m, lV, b+112, int32(-2147483646), int32(0))
	a = m.M
	fd = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fd {
		goto N
	}
	dj = fd + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dj
	if dj != 0 {
		ff = dj
		goto b4
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	fe = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fe {
		goto N
	}
	ff = fe
b4:
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fg
	if fg != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
N:
	if e == 0 {
		goto t
	}
	lW = m.G5
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if g != lW {
		goto b5
	}
	lX = m.G27
	if bZ != lX {
		goto b6
	}
	lY = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[68])))
	lZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(lZ)+76))
	if fi == 0 {
		goto b7
	}
	l4 = m.T0[fi].(func(*base.Module, int32, int32, int32) int32)(m, e, fh, d)
	a = m.M
	fj = l4
b8:
	fk = 0
	l6 = m.G5
	if fk <= fj {
		goto b9
	}
	K = 241
	L = l6
	N = fk
	O = 0
	goto b
ca:
	e4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e4 == 0 {
		goto cb
	}
	lM = m.G20
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	lO = m.Env.PyErr_GivenExceptionMatches(m, e4, lN)
	a = m.M
	if lO == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cb:
	e5 = Fn8614(m, dh)
	a = m.M
	if e5 == 0 {
		goto t
	}
	aR = e5
	goto M
u:
	eR = *(*int32)(unsafe.Add(a, uint32(b)+128))
	eS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eS {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eS + 1
cc:
	eT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eT {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = eT + 1
cd:
	eU = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[59])))
	dh = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[60])))
	lH = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	bv = m.Env.X_PyDict_GetItem_KnownHash(m, lG, dh, lH)
	a = m.M
	if bv == 0 {
		goto ca
	}
	eV = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < eV {
		aR = bv
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = eV + 1
	aR = bv
	goto M
U:
	switch l2 + -1 {
	case 0:
		dd = 0
		de = bP
		goto av
	case 1:
		eL = bP
		goto aw
	case 2:
		goto ce
	default:
		goto bE
	}
x:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bS == 0 {
		goto l
	}
	eI = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < eI {
		goto l
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = eJ
	if eJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	goto l
V:
	lu = m.G1
	lv = Fn8719(m, l3, l1+l2<<2, b+112, b+128, l2, c7, lu+82070)
	a = m.M
	if lv < 0 {
		goto x
	}
	eD = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if eD != 0 {
		db = eD
		goto cf
	}
	lw = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[58])))
	eE = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < eE {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = eE + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bQ
	db = bQ
cf:
	eF = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if eF != 0 {
		dc = eF
		goto ch
	}
	lx = m.G5
	eG = *(*int32)(unsafe.Add(a, uint32(lx)))
	if 1073741823 < eG {
		goto ci
	}
	ly = m.G5
	*(*int32)(unsafe.Add(a, uint32(ly))) = eG + 1
ci:
	eH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eH
	dc = eH
ch:
	if l2 != 0 {
		d = db
		g = dc
		goto u
	}
	lz = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if lz != 0 {
		d = db
		g = dc
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	bR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bR + 82070
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bR + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bR + 107542
	lA = m.G16
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	lC = m.Env.PyErr_Format(m, lB, bR+106922, b+80)
	a = m.M
	goto x
W:
	da = *(*int32)(unsafe.Add(a, uint32(l1)))
	eC = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < eC {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = eC + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = da
	goto V
X:
	c9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < eB {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = eB + 1
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c9
	goto W
bD:
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eA = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < eA {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = eA + 1
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c8
	goto X
av:
	df = *(*int32)(unsafe.Add(a, uint32(l1)))
	eN = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < eN {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = eN + 1
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = df
	if dd != 0 {
		dg = dd
		goto cn
	}
	lD = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[58])))
	eO = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < eO {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = eO + 1
co:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bV
	dg = bV
cn:
	if de != 0 {
		d = dg
		g = de
		goto u
	}
	lE = m.G5
	eP = *(*int32)(unsafe.Add(a, uint32(lE)))
	if 1073741823 < eP {
		goto cp
	}
	lF = m.G5
	*(*int32)(unsafe.Add(a, uint32(lF))) = eP + 1
cp:
	eQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eQ
	d = dg
	g = eQ
	goto u
aw:
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < eM {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = eM + 1
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bU
	dd = bU
	de = eL
	goto av
ce:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eK = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < eK {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = eK + 1
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bT
	eL = bT
	goto aw
bF:
	eW = aQ + 8549
	goto bG
bH:
	eX = 1
	goto bI
bJ:
	eY = aQ + 107542
	goto bK
at:
	lT = m.Env.PyObject_VectorcallDict(m, bY, e6, int32(-2147483646), int32(0))
	a = m.M
	T = lT
	goto b2
b0:
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(di)+85)))
	if lQ&8 == 0 {
		goto at
	}
	lR = *(*int32)(unsafe.Add(a, uint32(di)+28))
	e8 = lR
	goto b1
b5:
	n4 = m.G27
	if bZ != n4 {
		goto ax
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	n6 = m.G27
	if n5 != n6 {
		goto ax
	}
	b4 = 0
	G = b4
	H = b4
	I = b4
	J = b4
	r = g
	t = d
	goto d
b6:
	md = m.G25
	if bZ == md {
		goto ay
	}
	me = m.G25
	mf = m.Env.PyType_IsSubtype(m, bZ, me)
	a = m.M
	if mf != 0 {
		goto ay
	}
	ft = 0
	mg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(mg)+84))
	if fu < ft {
		gc = fu
		goto az
	}
	mh = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[69])))
	mj = m.Env.PyObject_HasAttrWithError(m, d, mi)
	a = m.M
	mk = m.G5
	b0 = 0
	switch mj + 1 {
	case 0:
		h = 247
		i = d
		j = mk
		k = ft
		l = b0
		n = b0
		o = b0
		p = b0
		goto a
	case 1:
		goto cs
	default:
	}
ay:
	fv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fv {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fv + 1
ct:
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dk
	ml = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	s = m.Env.PyObject_VectorcallMethod(m, mm, b+112, int32(-2147483647), dk)
	a = m.M
	fw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fw {
		goto aA
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fx
	if fx != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aA:
	mn = m.G5
	if s != 0 {
		goto cu
	}
	K = 249
	L = mn
	N = dk
	O = 0
	goto b
b7:
	l5 = m.Env.PyObject_SetAttr(m, e, fh, d)
	a = m.M
	fj = l5
	goto b8
b9:
	fl = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[70])))
	fn = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[71])))
	l7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(l7)+76))
	if fo == 0 {
		goto cv
	}
	l8 = m.T0[fo].(func(*base.Module, int32, int32, int32) int32)(m, e, fn, fm)
	a = m.M
	fp = l8
cw:
	fq = 0
	ma = m.G5
	if fq <= fp {
		goto cx
	}
	K = 242
	L = ma
	N = fq
	O = 0
	goto b
cv:
	l9 = m.Env.PyObject_SetAttr(m, e, fn, fm)
	a = m.M
	fp = l9
	goto cw
cx:
	fr = *(*int32)(unsafe.Add(a, uint32(e)))
	fs = 0
	mb = m.G5
	if 1073741823 < fr {
		aV = mb
		aW = fs
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fr + 1
	mc = m.G5
	aV = mc
	aW = fs
	goto i
az:
	if gc&268435456 == 0 {
		goto cy
	}
	gd = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[59])))
	dq = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[72])))
	mV = *(*int32)(unsafe.Add(a, uint32(dq)+12))
	bA = m.Env.X_PyDict_GetItem_KnownHash(m, mU, dq, mV)
	a = m.M
	if bA == 0 {
		goto cz
	}
	ge = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ge {
		X = bA
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = ge + 1
	X = bA
aB:
	m1 = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[73])))
	m2 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(m2)+72))
	if gi == 0 {
		goto cA
	}
	m3 = m.T0[gi].(func(*base.Module, int32, int32) int32)(m, X, gh)
	a = m.M
	Y = m3
cB:
	m5 = m.G5
	if Y != 0 {
		goto cC
	}
	bB = 0
	cO = bB
	cP = d
	cQ = m5
	cR = bB
	cS = bB
	cT = bB
	cU = bB
	cV = X
	cW = 254
	goto ab
cs:
	mS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mT = *(*int32)(unsafe.Add(a, uint32(mS)+84))
	gc = mT
	goto az
cu:
	fy = *(*int32)(unsafe.Add(a, uint32(s)+4))
	mo = m.G13
	if fy == mo {
		goto cD
	}
	mp = m.G11
	if fy != mp {
		goto cE
	}
	fz = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if fz != 2 {
		bw = fz
		goto aC
	}
	fA = *(*int32)(unsafe.Add(a, uint32(s)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(fA)))
	fB = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < fB {
		fC = fA
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = fB + 1
	mq = *(*int32)(unsafe.Add(a, uint32(s)+12))
	fC = mq
cF:
	dl = *(*int32)(unsafe.Add(a, uint32(fC)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(dl)))
	if fD <= 1073741823 {
		fK = fD
		do = dl
		fL = b1
		goto aD
	}
	bx = dl
	by = b1
aE:
	fM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fM {
		U = bx
		V = by
		goto v
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fN
	if fN == 0 {
		fT = s
		fU = bx
		fV = by
		goto aF
	}
	U = bx
	V = by
v:
	mG = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[68])))
	mH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fX = *(*int32)(unsafe.Add(a, uint32(mH)+76))
	if fX == 0 {
		goto cG
	}
	mI = m.T0[fX].(func(*base.Module, int32, int32, int32) int32)(m, e, fW, V)
	a = m.M
	fY = mI
cH:
	fZ = 0
	mK = m.G5
	f0 = 249
	if fZ <= fY {
		goto cI
	}
	d9 = fZ
	ea = U
	eb = 0
	ec = V
	ed = f0
	ee = mK
	goto I
aF:
	m.Env.X_Py_Dealloc(m, fT)
	a = m.M
	U = fU
	V = fV
	goto v
cE:
	mB = m.G5
	S = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if S != 0 {
		goto cJ
	}
	af = s
	ag = 0
	ah = 249
	ai = mB
	goto c
aD:
	*(*int32)(unsafe.Add(a, uint32(do))) = fK + 1
	bx = do
	by = fL
	goto aE
cK:
	b2 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	fI = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < fI {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = fI + 1
cL:
	dn = *(*int32)(unsafe.Add(a, uint32(s)+20))
	fJ = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741824 <= fJ {
		bx = dn
		by = b2
		goto aE
	}
	fK = fJ
	do = dn
	fL = b2
	goto aD
aC:
	if bw < 3 {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	mr = m.G1
	ms = m.G34
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	mu = m.Env.PyErr_Format(m, mt, mr+107006, b+32)
	a = m.M
	mv = m.G5
	af = s
	ag = 0
	ah = 249
	ai = mv
	goto c
cD:
	fE = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if fE == 2 {
		goto cK
	}
	bw = fE
	goto aC
cM:
	dm = 0
	fF = 249
	mw = m.G5
	if bw < dm {
		af = s
		ag = dm
		ah = fF
		ai = mw
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bw
	fG = m.G1
	if bw == 1 {
		goto cN
	}
	fH = 29282
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fG + fH
	mx = m.G34
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	mz = m.Env.PyErr_Format(m, my, fG+55781, b+48)
	a = m.M
	mA = m.G5
	af = s
	ag = dm
	ah = fF
	ai = mA
	goto c
cN:
	fH = 107542
	goto cO
cJ:
	fO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fO {
		goto aG
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fP
	if fP != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aG:
	mC = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(mC)+112))
	au = m.T0[dp].(func(*base.Module, int32) int32)(m, S)
	a = m.M
	if au == 0 {
		kJ = 0
		goto ag
	}
	bz = m.T0[dp].(func(*base.Module, int32) int32)(m, S)
	a = m.M
	if bz == 0 {
		kJ = 1
		goto ag
	}
	fQ = 0
	mD = m.T0[dp].(func(*base.Module, int32) int32)(m, S)
	a = m.M
	mE = Fn8612(m, mD, 2)
	a = m.M
	mF = m.G5
	if !(fQ <= mE) {
		d9 = S
		ea = bz
		eb = fQ
		ec = au
		ed = 249
		ee = mF
		goto I
	}
	fR = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fR {
		U = bz
		V = au
		goto v
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fS
	if fS != 0 {
		U = bz
		V = au
		goto v
	}
	fT = S
	fU = bz
	fV = au
	goto aF
cG:
	mJ = m.Env.PyObject_SetAttr(m, e, fW, V)
	a = m.M
	fY = mJ
	goto cH
cI:
	f1 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < f1 {
		goto aH
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = f2
	if f2 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aH:
	mL = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[71])))
	mM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(mM)+76))
	if f4 == 0 {
		goto cP
	}
	mN = m.T0[f4].(func(*base.Module, int32, int32, int32) int32)(m, e, f3, U)
	a = m.M
	f5 = mN
cQ:
	f6 = 0
	mP = m.G5
	if f6 <= f5 {
		goto cR
	}
	f7 = 0
	d9 = f6
	ea = U
	eb = f7
	ec = f7
	ed = f0
	ee = mP
	goto I
cP:
	mO = m.Env.PyObject_SetAttr(m, e, f3, U)
	a = m.M
	f5 = mO
	goto cQ
cR:
	f8 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < f8 {
		goto aI
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = f9
	if f9 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aI:
	ga = *(*int32)(unsafe.Add(a, uint32(e)))
	gb = 0
	mQ = m.G5
	if 1073741823 < ga {
		aV = mQ
		aW = gb
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ga + 1
	mR = m.G5
	aV = mR
	aW = gb
	goto i
cy:
	nt = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[74])))
	nv = m.G5
	ak = Fn8602(m, nu)
	a = m.M
	if ak != 0 {
		goto cS
	}
	gL = 0
	K = 280
	L = nv
	N = gL
	O = gL
	goto b
cz:
	gf = m.Env.PyErr_Occurred(m)
	a = m.M
	if gf == 0 {
		goto cT
	}
	mW = m.G20
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	mY = m.G5
	mZ = m.Env.PyErr_GivenExceptionMatches(m, gf, mX)
	a = m.M
	if mZ == 0 {
		kG = mY
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cT:
	m0 = m.G5
	gg = Fn8614(m, dq)
	a = m.M
	if gg == 0 {
		kG = m0
		goto ai
	}
	X = gg
	goto aB
cA:
	m4 = m.Env.PyObject_GetAttr(m, X, gh)
	a = m.M
	Y = m4
	goto cB
cC:
	gj = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gj {
		goto aJ
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gk
	if gk != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aJ:
	m6 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	m7 = m.G32
	if m6 == m7 {
		goto cU
	}
	gq = b + 116
	bC = Y
	aS = 0
	gr = -2147483647
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aS
	c = Fn8604(m, bC, gq, gr)
	a = m.M
	if aS == 0 {
		goto O
	}
	gs = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gs {
		goto O
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = gt
	if gt != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
O:
	gu = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gu {
		goto aK
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gv
	if gv != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
aK:
	gw = 0
	m8 = m.G5
	if c != 0 {
		goto cW
	}
	K = 254
	L = m8
	N = 0
	O = gw
	goto b
cU:
	dr = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	gl = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < gl {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = gl + 1
cX:
	gm = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < gm {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = gm + 1
cY:
	gn = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gn {
		goto aL
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gp
	if gp != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aL:
	gq = b + 112
	bC = dr
	aS = ds
	gr = 2
	goto cV
cW:
	m9 = m.G5
	if c != m9 {
		goto cZ
	}
	na = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[75])))
	nb = m.G5
	if dt == nb {
		goto c0
	}
	gx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	nc = *(*int32)(unsafe.Add(a, uint32(gx)+84))
	nd = m.G33
	if gx == nd {
		goto aM
	}
	if nc&268435456 == 0 {
		goto aM
	}
c0:
	ne = m.Env.PyNumber_Remainder(m, dt, d)
	a = m.M
	aT = ne
c1:
	ng = m.G5
	if aT == 0 {
		cv = ng
		d7 = gw
		goto J
	}
	gy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gy
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aT
	nh = m.G34
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	bD = Fn8604(m, ni, b+116, -2147483647)
	a = m.M
	gz = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < gz {
		goto aN
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = gA
	if gA != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aN:
	nj = m.G5
	if bD == 0 {
		cv = nj
		d7 = gy
		goto J
	}
	du = 0
	Fn8650(m, bD, du, du)
	a = m.M
	gB = *(*int32)(unsafe.Add(a, uint32(bD)))
	nk = m.G5
	if 1073741823 < gB {
		cv = nk
		d7 = du
		goto J
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gC
	gD = 256
	aj = 0
	b3 = m.G5
	if gC == aj {
		cn = bD
		co = gD
		cp = d
		cq = b3
		cr = b3
		cs = aj
		ct = aj
		cu = aj
		goto r
	}
	h = gD
	i = d
	j = b3
	k = b3
	l = aj
	n = aj
	o = aj
	p = aj
	goto a
cZ:
	gE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gE {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gE + 1
c2:
	gF = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = nl
	nm = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	gG = 0
	x = m.Env.PyObject_VectorcallMethod(m, nm, b+112, int32(-2147483646), gG)
	a = m.M
	gH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gH {
		goto aO
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gI
	if gI != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aO:
	nn = m.G5
	if x != 0 {
		goto c3
	}
	K = 258
	L = nn
	N = c
	O = gG
	goto b
aM:
	nf = m.Env.PyUnicode_Format(m, dt, d)
	a = m.M
	aT = nf
	goto c1
c3:
	no = m.G26
	if x == no {
		goto aP
	}
	np = m.G14
	if x == np {
		goto aP
	}
	nq = m.G5
	if x != nq {
		goto c4
	}
aP:
	nr = m.G26
	ib = base.B2i32(x == nr)
	goto an
c4:
	gJ = 0
	gK = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	ns = m.G5
	if gJ <= gK {
		ib = gK
		goto an
	}
	dv = 0
	eh = dv
	ei = x
	ej = d
	ek = c
	el = dv
	em = gJ
	en = dv
	eo = 258
	ep = ns
	goto ae
cS:
	nw = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[77])))
	nx = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(nx)+72))
	if gN == 0 {
		goto c5
	}
	ny = m.T0[gN].(func(*base.Module, int32, int32) int32)(m, ak, gM)
	a = m.M
	av = ny
c6:
	nA = m.G5
	if av != 0 {
		goto c7
	}
	dF = ak
	dG = nA
	dH = 0
	dI = 280
	goto L
c5:
	nz = m.Env.PyObject_GetAttr(m, ak, gM)
	a = m.M
	av = nz
	goto c6
c7:
	gO = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gO {
		goto aQ
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gP
	if gP != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aQ:
	gQ = m.Env.PyObject_IsInstance(m, d, av)
	a = m.M
	nB = m.G5
	if gQ == -1 {
		af = av
		ag = 0
		ah = 280
		ai = nB
		goto c
	}
	gR = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gR {
		goto aR
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = gS
	if gS != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aR:
	if gQ == 0 {
		goto c8
	}
	nC = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[78])))
	nD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(nD)+72))
	if gU == 0 {
		goto c9
	}
	nE = m.T0[gU].(func(*base.Module, int32, int32) int32)(m, d, gT)
	a = m.M
	al = nE
da:
	nG = m.G5
	if al != 0 {
		goto db
	}
	gV = 0
	K = 281
	L = nG
	N = gV
	O = gV
	goto b
c8:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dw
	nY = m.G1
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = nZ
	n0 = m.G16
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	bE = Fn8604(m, n1, b+116, -2147483647)
	a = m.M
	hd = 286
	n2 = m.G5
	if bE == dw {
		b9 = hd
		ca = n2
		cb = dw
		goto s
	}
	dx = 0
	Fn8650(m, bE, dx, dx)
	a = m.M
	he = *(*int32)(unsafe.Add(a, uint32(bE)))
	n3 = m.G5
	if 1073741823 < he {
		b9 = hd
		ca = n3
		cb = dx
		goto s
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = hf
	hg = 286
	W = 0
	hh = m.G5
	if hf == W {
		cn = bE
		co = hg
		cp = d
		cq = hh
		cr = W
		cs = W
		ct = W
		cu = W
		goto r
	}
	h = hg
	i = d
	j = hh
	k = W
	l = W
	n = W
	o = W
	p = W
	goto a
c9:
	nF = m.Env.PyObject_GetAttr(m, d, gT)
	a = m.M
	al = nF
	goto da
db:
	nH = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[68])))
	nI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gX = *(*int32)(unsafe.Add(a, uint32(nI)+76))
	if gX == 0 {
		goto dc
	}
	nJ = m.T0[gX].(func(*base.Module, int32, int32, int32) int32)(m, e, gW, al)
	a = m.M
	gY = nJ
dd:
	gZ = 0
	nL = m.G5
	if gZ <= gY {
		goto de
	}
	af = al
	ag = gZ
	ah = 281
	ai = nL
	goto c
dc:
	nK = m.Env.PyObject_SetAttr(m, e, gW, al)
	a = m.M
	gY = nK
	goto dd
de:
	g0 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < g0 {
		goto aS
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = g1
	if g1 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aS:
	nM = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[80])))
	nN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g3 = *(*int32)(unsafe.Add(a, uint32(nN)+72))
	if g3 == 0 {
		goto df
	}
	nO = m.T0[g3].(func(*base.Module, int32, int32) int32)(m, d, g2)
	a = m.M
	am = nO
dg:
	nQ = m.G5
	if am != 0 {
		goto dh
	}
	g4 = 0
	K = 282
	L = nQ
	N = g4
	O = g4
	goto b
df:
	nP = m.Env.PyObject_GetAttr(m, d, g2)
	a = m.M
	am = nP
	goto dg
dh:
	nR = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[71])))
	nS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g6 = *(*int32)(unsafe.Add(a, uint32(nS)+76))
	if g6 == 0 {
		goto di
	}
	nT = m.T0[g6].(func(*base.Module, int32, int32, int32) int32)(m, e, g5, am)
	a = m.M
	g7 = nT
dj:
	g8 = 0
	nV = m.G5
	if g8 <= g7 {
		goto dk
	}
	af = am
	ag = g8
	ah = 282
	ai = nV
	goto c
di:
	nU = m.Env.PyObject_SetAttr(m, e, g5, am)
	a = m.M
	g7 = nU
	goto dj
dk:
	g9 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < g9 {
		goto aT
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ha
	if ha != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aT:
	hb = *(*int32)(unsafe.Add(a, uint32(e)))
	hc = 0
	nW = m.G5
	if 1073741823 < hb {
		aV = nW
		aW = hc
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = hb + 1
	nX = m.G5
	aV = nX
	aW = hc
	goto i
ax:
	hi = m.G1
	n7 = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[59])))
	dy = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[74])))
	n8 = *(*int32)(unsafe.Add(a, uint32(dy)+12))
	bF = m.Env.X_PyDict_GetItem_KnownHash(m, n7, dy, n8)
	a = m.M
	if bF == 0 {
		goto dl
	}
	hj = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < hj {
		Z = bF
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = hj + 1
	Z = bF
aU:
	oc = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[77])))
	od = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	hn = *(*int32)(unsafe.Add(a, uint32(od)+72))
	if hn == 0 {
		goto dm
	}
	oe = m.T0[hn].(func(*base.Module, int32, int32) int32)(m, Z, hm)
	a = m.M
	aw = oe
dn:
	if aw != 0 {
		goto do
	}
	dA = Z
	dB = 292
aV:
	af = dA
	ag = 0
	ah = dB
	ai = g
	goto c
dl:
	hk = m.Env.PyErr_Occurred(m)
	a = m.M
	if hk == 0 {
		goto dp
	}
	n9 = m.G20
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	ob = m.Env.PyErr_GivenExceptionMatches(m, hk, oa)
	a = m.M
	if ob == 0 {
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dp:
	hl = Fn8614(m, dy)
	a = m.M
	if hl == 0 {
		goto ar
	}
	Z = hl
	goto aU
dm:
	of = m.Env.PyObject_GetAttr(m, Z, hm)
	a = m.M
	aw = of
	goto dn
dq:
	h7 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = h7
	ap = 0
	if h7 != 0 {
		G = ap
		H = ap
		I = ap
		J = ap
		r = b7
		t = aU
		goto d
	}
	jO = g
	jP = ap
	jQ = ap
	jR = ap
	jS = ap
	jT = b7
	jU = aU
	goto am
aW:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dD
	oF = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = oG
	h3 = 299
	oH = m.G16
	oI = *(*int32)(unsafe.Add(a, uint32(oH)))
	bH = Fn8604(m, oI, b+116, -2147483647)
	a = m.M
	if bH == dD {
		b9 = h3
		ca = g
		cb = dD
		goto s
	}
	dE = 0
	Fn8650(m, bH, dE, dE)
	a = m.M
	h4 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < h4 {
		b9 = h3
		ca = g
		cb = dE
		goto s
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = h5
	h6 = 299
	ab = 0
	if h5 != 0 {
		h = h6
		i = d
		j = g
		k = ab
		l = ab
		n = ab
		o = ab
		p = ab
		goto a
	}
	cn = bH
	co = h6
	cp = d
	cq = g
	cr = ab
	cs = ab
	ct = ab
	cu = ab
	goto r
dr:
	hL = 0
	aU = Fn8735(m, an, ay, hL)
	a = m.M
	if aU != 0 {
		goto ds
	}
	b5 = 0
	cF = ay
	a5 = an
	cG = d
	cH = hL
	cI = b5
	cJ = b5
	cK = b5
	cL = hK
	cM = g
	cN = b5
	goto p
do:
	ho = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ho {
		goto aX
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hp
	if hp != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aX:
	hq = 0
	hr = m.Env.PyObject_IsInstance(m, d, aw)
	a = m.M
	if hr == -1 {
		dF = aw
		dG = g
		dH = hq
		dI = 292
		goto L
	}
	hs = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hs {
		goto aY
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ht
	if ht != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aY:
	if hr == 0 {
		goto aW
	}
	hu = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[59])))
	dz = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[74])))
	oh = *(*int32)(unsafe.Add(a, uint32(dz)+12))
	bG = m.Env.X_PyDict_GetItem_KnownHash(m, og, dz, oh)
	a = m.M
	if bG == 0 {
		goto dt
	}
	hv = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < hv {
		aa = bG
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = hv + 1
	aa = bG
aZ:
	ol = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[77])))
	om = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	hz = *(*int32)(unsafe.Add(a, uint32(om)+72))
	if hz == 0 {
		goto du
	}
	on = m.T0[hz].(func(*base.Module, int32, int32) int32)(m, aa, hy)
	a = m.M
	ax = on
dv:
	if ax != 0 {
		goto dw
	}
	dF = aa
	dG = g
	dH = hq
	dI = 293
	goto L
dt:
	hw = m.Env.PyErr_Occurred(m)
	a = m.M
	if hw == 0 {
		goto dx
	}
	oi = m.G20
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	ok = m.Env.PyErr_GivenExceptionMatches(m, hw, oj)
	a = m.M
	if ok == 0 {
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dx:
	hx = Fn8614(m, dz)
	a = m.M
	if hx == 0 {
		goto as
	}
	aa = hx
	goto aZ
du:
	oo = m.Env.PyObject_GetAttr(m, aa, hy)
	a = m.M
	ax = oo
	goto dv
dw:
	hA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hA {
		goto a0
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hB
	if hB != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
a0:
	hC = m.Env.PyObject_IsInstance(m, g, ax)
	a = m.M
	if hC == -1 {
		dA = ax
		dB = 293
		goto aV
	}
	hD = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hD {
		goto a1
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hE
	if hE != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
a1:
	if hC == 0 {
		goto aW
	}
	op = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[78])))
	oq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hG = *(*int32)(unsafe.Add(a, uint32(oq)+72))
	if hG == 0 {
		goto dy
	}
	or = m.T0[hG].(func(*base.Module, int32, int32) int32)(m, d, hF)
	a = m.M
	an = or
dz:
	if an != 0 {
		goto dA
	}
	hH = 0
	K = 295
	L = g
	N = hH
	O = hH
	goto b
dy:
	os = m.Env.PyObject_GetAttr(m, d, hF)
	a = m.M
	an = os
	goto dz
dA:
	ot = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[80])))
	ou = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hJ = *(*int32)(unsafe.Add(a, uint32(ou)+72))
	if hJ == 0 {
		goto dB
	}
	ov = m.T0[hJ].(func(*base.Module, int32, int32) int32)(m, g, hI)
	a = m.M
	ay = ov
dC:
	hK = 295
	if ay != 0 {
		goto dr
	}
	dA = an
	dB = hK
	goto aV
dB:
	ow = m.Env.PyObject_GetAttr(m, g, hI)
	a = m.M
	ay = ow
	goto dC
ds:
	hM = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hM {
		goto a2
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = hN
	if hN != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
a2:
	hO = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < hO {
		goto a3
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = hP
	if hP != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
a3:
	ox = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[78])))
	oy = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hR = *(*int32)(unsafe.Add(a, uint32(oy)+72))
	if hR == 0 {
		goto dD
	}
	oz = m.T0[hR].(func(*base.Module, int32, int32) int32)(m, g, hQ)
	a = m.M
	ao = oz
dE:
	if ao != 0 {
		goto dF
	}
	hU = 0
dG:
	b6 = 0
	a6 = hU
	a7 = d
	a8 = b6
	ar = aU
	a9 = b6
	ba = b6
	bb = b6
	bc = 0
	bd = 296
	be = g
	goto g
dD:
	oA = m.Env.PyObject_GetAttr(m, g, hQ)
	a = m.M
	ao = oA
	goto dE
dH:
	hV = 0
	b7 = Fn8735(m, ao, az, hV)
	a = m.M
	if b7 != 0 {
		goto dI
	}
	dC = 0
	cF = ao
	a5 = az
	cG = d
	cH = hV
	cI = dC
	cJ = dC
	cK = dC
	cL = 296
	cM = g
	cN = aU
	goto p
dF:
	oB = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[80])))
	oC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hT = *(*int32)(unsafe.Add(a, uint32(oC)+72))
	if hT == 0 {
		goto dJ
	}
	oD = m.T0[hT].(func(*base.Module, int32, int32) int32)(m, d, hS)
	a = m.M
	az = oD
dK:
	if az != 0 {
		goto dH
	}
	hU = ao
	goto dG
dJ:
	oE = m.Env.PyObject_GetAttr(m, d, hS)
	a = m.M
	az = oE
	goto dK
dI:
	hW = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < hW {
		goto a4
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = hX
	if hX != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
a4:
	hY = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < hY {
		goto a5
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = hZ
	if hZ != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
a5:
	h0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h0 {
		goto a6
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = h1
	if h1 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a6:
	h2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if h2 <= 1073741823 {
		goto dq
	}
	b8 = 0
	G = b8
	H = b8
	I = b8
	J = b8
	r = b7
	t = aU
	goto d
bV:
	if 1073741823 < aA {
		C = x
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aA + 1
	if aA == 1073741823 {
		C = x
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aA
	if aA != 0 {
		C = x
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	C = x
	goto k
a7:
	if 1073741823 < dL {
		q = cd
		goto K
	}
	ii = dL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ii
	if ii != 0 {
		q = cd
		goto K
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	q = cd
	goto K
bW:
	oO = m.G5
	ih = m.Env.PyNumber_Long(m, C)
	a = m.M
	if ih != 0 {
		goto dL
	}
	af = C
	ag = c
	ah = 258
	ai = oO
	goto c
bX:
	ig = ie + 1
	*(*int32)(unsafe.Add(a, uint32(C))) = ig
	dL = ig
	cd = C
	goto a7
dL:
	oP = *(*int32)(unsafe.Add(a, uint32(C)))
	dL = oP
	cd = ih
	goto a7
bZ:
	oT = m.G26
	if f == oT {
		goto a8
	}
	oU = m.G14
	if f == oU {
		goto a8
	}
	oV = m.G5
	if f != oV {
		goto dM
	}
a8:
	oW = m.G26
	is = base.B2i32(f == oW)
dN:
	if is == 0 {
		goto dO
	}
	oY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	oZ = m.G27
	if oY != oZ {
		goto dP
	}
	it = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < it {
		bI = f
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = it + 1
	bI = f
a9:
	pC = m.G5
	ju = *(*int32)(unsafe.Add(a, uint32(pC)))
	if ju <= 1073741823 {
		goto dQ
	}
	F = q
	P = 0
	Q = 0
	R = bI
e:
	jx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jx {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = jx + 1
dR:
	jy = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = pD
	pE = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	jz = 0
	z = m.Env.PyObject_VectorcallMethod(m, pE, b+112, int32(-2147483646), jz)
	a = m.M
	jA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jA {
		goto ba
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jB
	if jB != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ba:
	if z != 0 {
		goto dS
	}
	kF = 277
	goto aj
dM:
	ip = 0
	iq = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	oX = m.G5
	if ip <= iq {
		is = iq
		goto dN
	}
	ir = 0
	h = 260
	i = q
	j = oX
	k = c
	l = ir
	n = ip
	o = f
	p = ir
	goto a
P:
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
	F = dW
	P = dX
	Q = dY
	R = dZ
	goto e
dO:
	o1 = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[70])))
	iw = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < iw {
		D = dO
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = iw + 1
	o2 = m.G1
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[70])))
	D = o3
dT:
	o4 = m.G5
	ix = *(*int32)(unsafe.Add(a, uint32(o4)))
	if 1073741823 < ix {
		goto bb
	}
	o5 = m.G5
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(o5))) = iy
	if iy != 0 {
		goto bb
	}
	o6 = m.G5
	m.Env.X_Py_Dealloc(m, o6)
	a = m.M
bb:
	iz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iz {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iz + 1
dU:
	iA = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = o7
	o8 = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	dP = 0
	A = m.Env.PyObject_VectorcallMethod(m, o8, b+112, int32(-2147483646), dP)
	a = m.M
	iB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iB {
		goto bc
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = iC
	if iC != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bc:
	if A != 0 {
		goto dV
	}
	iD = 0
	h = 264
	i = q
	j = D
	k = c
	l = iD
	n = dP
	o = f
	p = iD
	goto a
dP:
	o0 = m.G5
	iu = m.Env.PyNumber_Long(m, f)
	a = m.M
	if iu != 0 {
		bI = iu
		goto a9
	}
	iv = 0
	h = 261
	i = q
	j = o0
	k = c
	l = iv
	n = iv
	o = f
	p = dM
	goto a
dV:
	o9 = m.G26
	if A == o9 {
		goto bd
	}
	pa = m.G14
	if A == pa {
		goto bd
	}
	pb = m.G5
	if A != pb {
		goto dW
	}
bd:
	pc = m.G26
	iG = base.B2i32(A == pc)
dX:
	if iG != 0 {
		goto dY
	}
	u = q
	y = A
	v = D
dZ:
	i4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i4 {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i4 + 1
d0:
	i5 = m.G1
	pl = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = pl
	pm = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	dT = 0
	w = m.Env.PyObject_VectorcallMethod(m, pm, b+112, int32(-2147483646), dT)
	a = m.M
	i6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i6 {
		goto be
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i7
	if i7 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
be:
	if w != 0 {
		goto d1
	}
	h = 270
	i = u
	j = v
	k = c
	l = dT
	n = 0
	o = f
	p = y
	goto a
dW:
	iE = 0
	iF = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if iE <= iF {
		iG = iF
		goto dX
	}
	h = 265
	i = q
	j = D
	k = c
	l = iE
	n = 0
	o = f
	p = A
	goto a
bf:
	h = jr
	i = js
	j = D
	k = c
	l = 0
	n = jt
	o = f
	p = E
	goto a
bg:
	jr = jq
	js = q
	jt = 0
	goto bf
dY:
	pd = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[85])))
	pe = *(*int32)(unsafe.Add(a, uint32(A)+4))
	iI = *(*int32)(unsafe.Add(a, uint32(pe)+72))
	if iI == 0 {
		goto d2
	}
	pf = m.T0[iI].(func(*base.Module, int32, int32) int32)(m, A, iH)
	a = m.M
	aB = pf
d3:
	if aB != 0 {
		goto d4
	}
	h = 266
	i = q
	j = D
	k = c
	l = 0
	n = dP
	o = f
	p = A
	goto a
d2:
	pg = m.Env.PyObject_GetAttr(m, A, iH)
	a = m.M
	aB = pg
	goto d3
d4:
	ph = m.G1
	pi = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[86])))
	E = Fn8611(m, aB, pi)
	a = m.M
	if E == 0 {
		dQ = 0
		a6 = dQ
		a7 = q
		a8 = c
		ar = aB
		a9 = dQ
		ba = f
		bb = A
		bc = dQ
		bd = 266
		be = D
		goto g
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < iJ {
		goto bh
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = iK
	if iK != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bh:
	iL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < iL {
		goto bi
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = iM
	if iM != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bi:
	iN = m.Env.PyObject_Size(m, E)
	a = m.M
	if iN == -1 {
		jq = 267
		goto bg
	}
	ls = m.Env.Pow(m, float64(10), base.F64_convert_i32_s(iN))
	a = m.M
	aX = m.Env.PyFloat_FromDouble(m, ls)
	a = m.M
	if aX == 0 {
		jq = 268
		goto bg
	}
	iO = 268
	dR = 0
	aC = Fn8746(m, q, aX, dR)
	a = m.M
	if aC == 0 {
		cx = aX
		cy = q
		cz = c
		cA = dR
		cB = f
		cC = E
		cD = iO
		cE = D
		goto q
	}
	iP = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < iP {
		goto bj
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = iQ
	if iQ != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bj:
	pj = *(*int32)(unsafe.Add(a, uint32(E)+4))
	pk = m.G27
	if pj != pk {
		goto d5
	}
	iR = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < iR {
		aD = E
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = iR + 1
	aD = E
bk:
	ce = Fn8747(m, aC, aD)
	a = m.M
	if ce != 0 {
		goto d6
	}
	cF = 0
	a5 = aD
	cG = q
	cH = c
	cI = dR
	cJ = f
	cK = E
	cL = iO
	cM = D
	cN = aC
	goto p
d5:
	iS = m.Env.PyNumber_Long(m, E)
	a = m.M
	if iS != 0 {
		aD = iS
		goto bk
	}
	dS = 0
	a6 = dS
	a7 = q
	a8 = c
	ar = aC
	a9 = dS
	ba = f
	bb = E
	bc = dS
	bd = 268
	be = D
	goto g
d6:
	iT = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < iT {
		goto bl
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = iU
	if iU != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bl:
	iV = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < iV {
		goto bm
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = iW
	if iW != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bm:
	iX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < iX {
		goto bn
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = iY
	if iY != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bn:
	aY = m.Env.PyFloat_FromDouble(m, ls)
	a = m.M
	if aY == 0 {
		jr = 269
		js = ce
		jt = 0
		goto bf
	}
	iZ = Fn8746(m, D, aY, 1)
	a = m.M
	if iZ == 0 {
		bf = aY
		bg = ce
		bh = D
		bi = c
		bj = 0
		bk = f
		bl = E
		bm = 269
		goto o
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < i0 {
		goto bo
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = i1
	if i1 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bo:
	i2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < i2 {
		goto bp
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = i3
	if i3 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bp:
	u = ce
	y = E
	v = iZ
	goto dZ
d1:
	pn = m.G26
	if w == pn {
		goto bq
	}
	po = m.G14
	if w == po {
		goto bq
	}
	pp = m.G5
	if w != pp {
		goto d7
	}
bq:
	pq = m.G26
	i9 = base.B2i32(w == pq)
d8:
	if i9 != 0 {
		goto d9
	}
	F = u
	P = w
	Q = y
	R = v
	goto e
d7:
	i8 = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if 0 <= i8 {
		i9 = i8
		goto d8
	}
	h = 271
	i = u
	j = v
	k = c
	l = 0
	n = w
	o = f
	p = y
	goto a
d9:
	pr = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ps = m.G27
	if pr != ps {
		goto ea
	}
	ja = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ja {
		B = w
		goto eb
	}
	jb = ja + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = jb
	jd = w
	dU = jb
ec:
	if 1073741823 < dU {
		goto br
	}
	je = dU + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = je
	if je != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
br:
	B = jd
eb:
	cf = 0
	pu = m.G1
	pv = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[58])))
	jf = Fn8725(m, B, pv)
	a = m.M
	if cf <= jf {
		goto ed
	}
	h = 273
	i = u
	j = v
	k = c
	l = cf
	n = B
	o = f
	p = y
	goto a
ea:
	jc = m.Env.PyNumber_Long(m, w)
	a = m.M
	if jc == 0 {
		h = 272
		i = u
		j = v
		k = c
		l = dT
		n = w
		o = f
		p = y
		goto a
	}
	pt = *(*int32)(unsafe.Add(a, uint32(w)))
	jd = jc
	dU = pt
	goto ec
ed:
	if jf == 0 {
		goto ee
	}
	pw = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[87])))
	py = m.G5
	aZ = m.Env.PyNumber_Power(m, px, B, py)
	a = m.M
	if aZ != 0 {
		goto ef
	}
	h = 274
	i = u
	j = v
	k = c
	l = cf
	n = B
	o = f
	p = y
	goto a
ee:
	a0 = m.Env.PyNumber_Negative(m, B)
	a = m.M
	if a0 != 0 {
		goto eg
	}
	h = 276
	i = u
	j = v
	k = c
	l = cf
	n = B
	o = f
	p = y
	goto a
ef:
	cg = Fn8735(m, u, aZ, 1)
	a = m.M
	if cg == 0 {
		cx = aZ
		cy = u
		cz = c
		cA = B
		cB = f
		cC = y
		cD = 274
		cE = v
		goto q
	}
	jg = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < jg {
		goto bs
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = jh
	if jh != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bs:
	ji = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ji {
		F = cg
		P = B
		Q = y
		R = v
		goto e
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = jj
	if jj == 0 {
		dV = u
		dW = cg
		dX = B
		dY = y
		dZ = v
		goto P
	}
	F = cg
	P = B
	Q = y
	R = v
	goto e
eg:
	pz = m.G1
	pA = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[87])))
	pB = m.G5
	a1 = m.Env.PyNumber_Power(m, pA, a0, pB)
	a = m.M
	if a1 == 0 {
		bf = a0
		bg = u
		bh = v
		bi = c
		bj = B
		bk = f
		bl = y
		bm = 276
		goto o
	}
	jk = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < jk {
		goto bt
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = jl
	if jl != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bt:
	ch = Fn8735(m, v, a1, 1)
	a = m.M
	if ch == 0 {
		cx = a1
		cy = u
		cz = c
		cA = B
		cB = f
		cC = y
		cD = 276
		cE = v
		goto q
	}
	jm = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < jm {
		goto bu
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = jn
	if jn != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bu:
	jo = *(*int32)(unsafe.Add(a, uint32(v)))
	if !(jo <= 1073741823) {
		F = u
		P = B
		Q = y
		R = ch
		goto e
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = jp
	if jp != 0 {
		F = u
		P = B
		Q = y
		R = ch
		goto e
	}
	dV = v
	dW = u
	dX = B
	dY = y
	dZ = ch
	goto P
dQ:
	jv = m.G5
	jw = ju + -1
	*(*int32)(unsafe.Add(a, uint32(jv))) = jw
	ci = 0
	if jw != 0 {
		F = q
		P = ci
		Q = ci
		R = bI
		goto e
	}
	dV = jv
	dW = q
	dX = ci
	dY = ci
	dZ = bI
	goto P
dS:
	pF = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[88])))
	if z != jC {
		goto eh
	}
	cj = 1
Q:
	jK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < jK {
		goto bv
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = jL
	if jL != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bv:
	if cj != 0 {
		goto ei
	}
	G = c
	H = P
	I = f
	J = Q
	r = R
	t = F
	goto d
eh:
	pG = m.G5
	if z == pG {
		cj = 0
		goto Q
	}
	pH = *(*int32)(unsafe.Add(a, uint32(z)+4))
	pI = m.G33
	if pH != pI {
		goto ej
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if pJ != 1 {
		goto ek
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(z)+16))
	d0 = bJ & 32
	jD = int32(uint32(bJ)>>2) & 7
	if jD == 1 {
		goto el
	}
	if jD != 2 {
		goto em
	}
	if d0 == 0 {
		goto en
	}
	if bJ&64 != 0 {
		goto eo
	}
	jE = 28
ep:
	pK = int32(*(*uint16)(unsafe.Add(a, uint32(z+jE))))
	bK = pK
w:
	if bK == 45 {
		jI = 1
		goto eq
	}
ek:
	jI = 0
eq:
	cj = jI
	goto Q
ej:
	pS = m.Env.PyObject_RichCompare(m, z, jC, int32(2))
	a = m.M
	jJ = Fn8726(m, pS)
	a = m.M
	if 0 <= jJ {
		cj = jJ
		goto Q
	}
	aH = z
	aI = F
	aJ = R
	aK = c
	aL = P
	aM = f
	aN = Q
	aO = 277
	goto f
em:
	if d0 == 0 {
		goto er
	}
	if bJ&64 != 0 {
		goto es
	}
	jG = 28
et:
	jH = z + jG
eu:
	pR = *(*int32)(unsafe.Add(a, uint32(jH)))
	bK = pR
	goto w
en:
	pO = *(*int32)(unsafe.Add(a, uint32(z)+28))
	pP = int32(*(*uint16)(unsafe.Add(a, uint32(pO))))
	bK = pP
	goto w
el:
	if d0 == 0 {
		goto ev
	}
	if bJ&64 != 0 {
		goto ew
	}
	jF = 28
ex:
	pL = int32(*(*uint8)(unsafe.Add(a, uint32(z+jF))))
	bK = pL
	goto w
eo:
	jE = 20
	goto ep
ev:
	pM = *(*int32)(unsafe.Add(a, uint32(z)+28))
	pN = int32(*(*uint8)(unsafe.Add(a, uint32(pM))))
	bK = pN
	goto w
ew:
	jF = 20
	goto ex
er:
	pQ = *(*int32)(unsafe.Add(a, uint32(z)+28))
	jH = pQ
	goto eu
es:
	jG = 20
	goto et
ei:
	ck = m.Env.PyNumber_Negative(m, F)
	a = m.M
	if ck == 0 {
		kF = 278
		goto aj
	}
	jM = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < jM {
		G = c
		H = P
		I = f
		J = Q
		r = R
		t = ck
		goto d
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = jN
	if jN != 0 {
		G = c
		H = P
		I = f
		J = Q
		r = R
		t = ck
		goto d
	}
	jO = F
	jP = c
	jQ = P
	jR = f
	jS = Q
	jT = R
	jU = ck
	goto am
bR:
	j6 = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[59])))
	d4 = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[89])))
	p7 = *(*int32)(unsafe.Add(a, uint32(d4)+12))
	bM = m.Env.X_PyDict_GetItem_KnownHash(m, p6, d4, p7)
	a = m.M
	if bM == 0 {
		goto ey
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < j7 {
		ac = bM
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = j7 + 1
	ac = bM
bw:
	qb = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[90])))
	qc = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	kb = *(*int32)(unsafe.Add(a, uint32(qc)+72))
	if kb == 0 {
		goto ez
	}
	qd = m.T0[kb].(func(*base.Module, int32, int32) int32)(m, ac, ka)
	a = m.M
	ad = qd
eA:
	if ad != 0 {
		goto eB
	}
	kc = 0
	a6 = kc
	a7 = t
	a8 = G
	ar = ac
	a9 = H
	ba = I
	bb = J
	bc = kc
	bd = 304
	be = r
	goto g
bQ:
	pW = m.G25
	if jW == pW {
		qz = *(*float64)(unsafe.Add(a, uint32(r)+8))
		d1 = base.F64_eq(qz, float64(0))
		goto ak
	}
	jX = 0
	pX = m.Env.PyObject_RichCompare(m, r, jV, int32(2))
	a = m.M
	jY = Fn8726(m, pX)
	a = m.M
	if jX <= jY {
		d1 = jY
		goto ak
	}
	aF = 302
	aG = jX
	goto h
al:
	p3 = m.Env.PyUnicode_Format(m, d2, t)
	a = m.M
	a2 = p3
	goto bT
bU:
	j0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = j0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a2
	p4 = m.G74
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)))
	bL = Fn8604(m, p5, b+116, -2147483647)
	a = m.M
	j1 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < j1 {
		goto bx
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = j2
	if j2 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bx:
	if bL == 0 {
		aF = d3
		aG = j0
		goto h
	}
	cl = 0
	Fn8650(m, bL, cl, cl)
	a = m.M
	j3 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < j3 {
		aF = d3
		aG = cl
		goto h
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = j4
	j5 = 303
	if j4 == 0 {
		cn = bL
		co = j5
		cp = t
		cq = r
		cr = G
		cs = H
		ct = I
		cu = J
		goto r
	}
	h = j5
	i = t
	j = r
	k = G
	l = cl
	n = H
	o = I
	p = J
	goto a
R:
	aF = 304
	aG = 0
	goto h
ey:
	j8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j8 == 0 {
		goto eC
	}
	p8 = m.G20
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)))
	qa = m.Env.PyErr_GivenExceptionMatches(m, j8, p9)
	a = m.M
	if qa == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eC:
	j9 = Fn8614(m, d4)
	a = m.M
	if j9 == 0 {
		goto R
	}
	ac = j9
	goto bw
ez:
	qe = m.Env.PyObject_GetAttr(m, ac, ka)
	a = m.M
	ad = qe
	goto eA
eB:
	kd = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < kd {
		goto by
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ke
	if ke != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
by:
	qf = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	qg = m.G32
	if qf == qg {
		goto eD
	}
	kj = -2147483646
	kk = b + 116
	bN = ad
	a3 = 0
eE:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a3
	aq = Fn8604(m, bN, kk, kj)
	a = m.M
	if a3 == 0 {
		goto S
	}
	kl = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < kl {
		goto S
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = km
	if km != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
S:
	kn = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < kn {
		goto bz
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = ko
	if ko != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
bz:
	if aq == 0 {
		goto R
	}
	qh = m.G1
	qi = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[58])))
	kp = Fn8749(m, r, qi)
	a = m.M
	if 0 <= kp {
		goto eF
	}
	aF = 305
	aG = aq
	goto h
eD:
	d5 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	d6 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	kf = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < kf {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(d6))) = kf + 1
eG:
	kg = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < kg {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(d5))) = kg + 1
eH:
	kh = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < kh {
		goto bA
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ki
	if ki != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bA:
	kj = 3
	kk = b + 112
	bN = d5
	a3 = d6
	goto eE
eF:
	if kp != 0 {
		goto eI
	}
	ae = aq
T:
	aE = m.Env.PyNumber_InPlaceFloorDivide(m, t, ae)
	a = m.M
	if aE != 0 {
		goto eJ
	}
	ku = 307
	kv = t
eK:
	h = ku
	i = kv
	j = r
	k = G
	l = ae
	n = H
	o = I
	p = J
	goto a
eI:
	cm = m.Env.PyNumber_Negative(m, aq)
	a = m.M
	if cm == 0 {
		aF = 306
		aG = aq
		goto h
	}
	kq = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < kq {
		ae = cm
		goto T
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = kr
	if kr != 0 {
		ae = cm
		goto T
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	ae = cm
	goto T
eL:
	kw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < kw {
		goto bB
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = kx
	if kx != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bB:
	qj = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[68])))
	qk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	kz = *(*int32)(unsafe.Add(a, uint32(qk)+76))
	if kz == 0 {
		goto eM
	}
	ql = m.T0[kz].(func(*base.Module, int32, int32, int32) int32)(m, e, ky, aE)
	a = m.M
	kA = ql
eN:
	if 0 <= kA {
		goto eO
	}
	h = 309
	i = aE
	j = a4
	k = G
	l = ae
	n = H
	o = I
	p = J
	goto a
eJ:
	ks = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ks {
		goto bC
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = kt
	if kt != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bC:
	a4 = m.Env.PyNumber_InPlaceFloorDivide(m, r, ae)
	a = m.M
	if a4 != 0 {
		goto eL
	}
	ku = 308
	kv = aE
	goto eK
eM:
	qm = m.Env.PyObject_SetAttr(m, e, ky, aE)
	a = m.M
	kA = qm
	goto eN
eO:
	qn = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[71])))
	qo = *(*int32)(unsafe.Add(a, uint32(e)+4))
	kC = *(*int32)(unsafe.Add(a, uint32(qo)+76))
	if kC == 0 {
		goto eP
	}
	qp = m.T0[kC].(func(*base.Module, int32, int32, int32) int32)(m, e, kB, a4)
	a = m.M
	kD = qp
eQ:
	if 0 <= kD {
		goto eR
	}
	h = 310
	i = aE
	j = a4
	k = G
	l = ae
	n = H
	o = I
	p = J
	goto a
eP:
	qq = m.Env.PyObject_SetAttr(m, e, kB, a4)
	a = m.M
	kD = qq
	goto eQ
eR:
	kE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < kE {
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = kE + 1
eS:
	bn = e
	bo = aE
	bp = a4
	bq = G
	br = ae
	bs = H
	bt = I
	bu = J
	goto D
bN:
	kN = 107542
	goto bO
bL:
	a6 = eh
	a7 = ej
	a8 = ek
	ar = ei
	a9 = el
	ba = em
	bb = en
	bc = 0
	bd = eo
	be = ep
	goto g
}
func Fn9420(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, ln, b, c, lo, lp, d6, lq, lr, ls, d7, d8, lt, cQ, aG, lu int32
	var d9, cR, ea, cS, eb, lv, f, g, h, lw, bK, lx, ec, ed, ly, bL int32
	var cT, aH, lz, lA, ee, lB, lC, ef, eg, lD, eh, ei, ej, ek, el, lE int32
	var em, lF, lG, lH, en, eo, ep, cU, eq, er, es, et, eu, ev, lI, ew int32
	var lJ, lK, lL, ex, ey, ez, bM, eA, eB, eC, eD, eE, eF, eG, eH, eI int32
	var eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, bN int32
	var eY, lM, eZ, lN, lO, e0, e1, lP, cV, lQ, bl, e2, e3, lR, lS, lT int32
	var e4, T, lU, e5, lV, e6, lW, lX, aI, bO, e7, e8, lY, e9, lZ, l3 int32
	var cW, l4, l5, fa, l6, fb, l7, l8, l9, ma, bP, fc, fd, fe, mb, mc int32
	var at, ff, cX, md, fg, me, fh, mf, mg, bQ, fi, fj, cY, cZ, fk, fl int32
	var fm, mh, c0, mi, bm, fn, fo, mj, mk, ml, fp, c1, c2, fq, mm, fr int32
	var aJ, mn, fs, mo, ft, mp, mq, U, bn, c3, fu, fv, fw, mr, c4, ms int32
	var bo, fx, fy, mt, mu, mv, fz, c5, bp, mw, mx, bR, c6, fA, fB, fC int32
	var fD, aK, fE, bq, fF, my, mz, mA, aL, fG, fH, fI, fJ, fK, fL, fM int32
	var fN, fO, fP, c7, ad, fQ, c8, fR, fS, fT, fU, fV, mB, mC, mD, fW int32
	var mE, c9, mF, br, fX, fY, mG, mH, mI, da, aM, mJ, fZ, mK, f0, mL int32
	var mM, bS, f1, f2, db, f3, f4, f5, f6, mN, dc, mO, bs, f7, f8, mP int32
	var mQ, mR, dd, aN, mS, f9, mT, ga, mU, mV, ae, gb, gc, gd, mW, mX int32
	var a3, bt, ge, gf, de, gg, gh, aO, bT, bU, bV, mY, mZ, bW, gi, gj int32
	var gk, gl, au, m0, gm, gn, aP, m1, gp, gq, df, bX, gr, m2, gs, gt int32
	var aQ, gu, gv, gw, bY, m3, aR, gx, m4, bZ, b0, gy, gz, gA, gB, bu int32
	var a4, gC, gD, gE, aS, gF, gG, gH, gI, gJ, gK, gL, m5, dg, aT, m6 int32
	var gM, dh, gN, di, gO, m7, gP, b1, gQ, m8, m9, gR, gS, dj, na, gT int32
	var nb, nc, gU, gV, nd, ne, gW, gX, dk, A, V, W, X, dl, dm, a5 int32
	var dn, do, dp, b2, av, y, aw, B, a6, Y, nf, ng, gY, nh, dq, gZ int32
	var dr, g0, g1, ds, dt, du, g2, bv, b3, g3, g4, ni, dv, aU, nj, g5 int32
	var dw, g6, nk, nl, nm, g7, dx, g8, nn, bw, bx, by, bz, no, np, nq int32
	var nr, g9, ha, a7, hb, hc, ns, nt, Z, hd, he, hf, nu, nv, nw, nx int32
	var hg, hh, hi, hj, hk, hl, hm, b4, ny, hn, nz, af, nA, ho, dy, nB int32
	var hp, nC, nD, a8, nE, nF, a9, bA, hq, hr, dz, hs, ht, b5, aV, b6 int32
	var ax, dA, hu, hv, hw, hx, hy, hz, nG, bB, bC, hA, hB, nH, nI, nJ int32
	var hC, b7, hD, hE, dB, nK, nL, hF, dC, nM, hG, nN, nO, dD, nP, nQ int32
	var nR, b8, hH, hI, hJ, hK, hL, hM, hN, hO, aW, ay, nS, hP, nT, nU int32
	var nV, nW, nX, dE, hQ, hR, dF, nY, hS, dG, hT, nZ, n0, dH, hU, hV int32
	var b9, hW, hX, hY, ca, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9 int32
	var cb, ia, ib, ic, cc, id, ie, az, ig, cd, ih, ii, ij, ik, il, im int32
	var ag, ah, aa, ai, aj, ak, al, am, an, ce, in, io, F, Q, e, G int32
	var H, I, J, K, bD, cf, ip, iq, cg, ir, is, it, ba, bb, bc, bd int32
	var be, n1, iu, n2, n3, n4, iv, n5, n6, n7, n8, R, iw, ix, iy, iz int32
	var n9, oa, ob, oc, od, dI, iA, iB, oe, dJ, iC, iD, iE, iF, iG, iH int32
	var iI, iJ, iK, ch, of, iL, ci, iM, iN, iO, iP, iQ, iR, S, aA, i int32
	var aX, C, D, E, aY, og, iS, oh, iT, oi, oj, ok, iU, ol, om, on int32
	var oo, bf, iV, iW, iX, iY, iZ, op, oq, i0, i1, or, dK, os, bE, i2 int32
	var i3, ot, ou, ov, dL, aZ, ow, i4, ox, i5, oy, oz, ao, i6, i7, i8 int32
	var i9, oA, oB, cj, dM, ja, jb, jc, jd, je, jf, bF, jg, oC, oD, ck int32
	var jh, ji, jj, jk, jl, cl, jm, jn, jo, jp, jq, jr, js, jt, ju, jv int32
	var jw, jx, cm, oE, cn, jy, jz, jA, jB, jC, jD, t, d, u, v, w int32
	var x, aB, co, cp, jE, jF, jG, cq, jH, jI, jJ, cr, jK, jL, jM, ap int32
	var dN, oF, jN, jO, jP, dO, jQ, bG, jR, dP, jS, aq, ar, dQ, oG, oH int32
	var jT, oI, dR, oJ, bH, jU, jV, oK, oL, oM, dS, a0, oN, jW, oO, jX int32
	var oP, oQ, ab, jY, jZ, j0, oR, oS, cs, dT, j1, j2, j3, j4, bg, bI int32
	var j5, j6, oT, bJ, j7, j8, j9, ka, kb, kc, kd, ke, ct, kf, kg, kh int32
	var ki, kj, kk, bh, cu, cv, oU, oV, cw, kl, km, kn, ko, kp, kq, cx int32
	var kr, cy, ks, kt, ku, kv, kw, kx, cz, ky, kz, kA, cA, kB, kC, kD int32
	var cB, kE, kF, kG, k, l, j, n, o, p, q, r, cC, kH, kI, kJ int32
	var kK, kL, dU, dV, cD, dW, dX, dY, dZ, L, z, s, aC, bi, N, O int32
	var cE, kM, kN, kO, cF, kP, kQ, kR, d0, oW, a1, aD, oX, kS, oY, oZ int32
	var o0, o1, o2, d1, kT, d2, kU, o3, kV, d3, kW, o4, o5, d4, kX, kY int32
	var cG, kZ, k0, o6, k1, o7, k2, cH, k3, k4, k5, k6, o8, k7, o9, k8 int32
	var pa, pb, k9, cI, la, lb, lc, ld, le, lf, a2, bj, ac, bk, cJ, lg int32
	var lh, cK, li, lj, cL, lk, ll, d5, pc, lm, as, aE, aF, cM, cN int32
	var cO, cP int64
	_ = oV
	P = 0
	ln = m.G0
	b = ln - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = P
	lo = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch lo {
	case 0:
		goto bH
	case 1:
		goto bI
	case 2:
		goto bJ
	default:
		cM = b
		cN = P
	}
s:
	m.G0 = cM + 48
	return cN
c:
	*(*int32)(unsafe.Add(a, uint32(as)+56)) = -1
	Fn9249(m, as)
	a = m.M
	cM = aE
	cN = aF
	goto s
f:
	cJ = *(*int32)(unsafe.Add(a, uint32(ac)+44))
	if cJ == 0 {
		goto t
	}
	lg = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < lg {
		goto t
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = lh
	if lh != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
t:
	cK = *(*int32)(unsafe.Add(a, uint32(ac)+40))
	if cK == 0 {
		goto u
	}
	li = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < li {
		goto u
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = lj
	if lj != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
u:
	cL = *(*int32)(unsafe.Add(a, uint32(ac)+36))
	if cL == 0 {
		goto v
	}
	lk = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < lk {
		goto v
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = ll
	if ll != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
v:
	d5 = 0
	pc = *(*int32)(unsafe.Add(a, uint32(bj)+88))
	if pc == d5 {
		as = a2
		aE = ac
		aF = d5
		goto c
	}
	lm = m.G1
	Fn9406(m)
	a = m.M
	Fn9238(m, lm+40251, bk, lm+3054)
	a = m.M
	as = a2
	aE = ac
	aF = d5
	goto c
i:
	cE = *(*int32)(unsafe.Add(a, uint32(s)+40))
	if cE == 0 {
		goto w
	}
	kM = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < kM {
		goto w
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = kN
	if kN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
w:
	kO = 0
	*(*int32)(unsafe.Add(a, uint32(s)+40)) = kO
	cF = *(*int32)(unsafe.Add(a, uint32(s)+36))
	if cF == kO {
		goto x
	}
	kP = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < kP {
		goto x
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = kQ
	if kQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
x:
	kR = 0
	*(*int32)(unsafe.Add(a, uint32(s)+36)) = kR
	d0 = *(*int32)(unsafe.Add(a, uint32(z)+88))
	oW = m.G71
	if d0 == kR {
		goto l
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(oW)))
	if a1 != aD {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(z)+88)) = 0
	cG = d0
bL:
	kZ = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < kZ {
		goto y
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = k0
	if k0 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
y:
	o6 = m.G5
	k1 = *(*int32)(unsafe.Add(a, uint32(o6)))
	if 1073741823 < k1 {
		goto bM
	}
	o7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(o7))) = k1 + 1
bM:
	k2 = *(*int32)(unsafe.Add(a, uint32(z)+92))
	cH = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = bi
	if cH == 0 {
		goto z
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < k3 {
		goto z
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = k4
	if k4 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
z:
	if N == 0 {
		goto A
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < k5 {
		goto A
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = k6
	if k6 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
A:
	o8 = m.G5
	if O == 0 {
		as = L
		aE = s
		aF = o8
		goto c
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(O)))
	o9 = m.G5
	if 1073741823 < k7 {
		as = L
		aE = s
		aF = o9
		goto c
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = k8
	pa = m.G5
	if k8 != 0 {
		as = L
		aE = s
		aF = pa
		goto c
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	pb = m.G5
	as = L
	aE = s
	aF = pb
	goto c
B:
	*(*int32)(unsafe.Add(a, uint32(cD)+44)) = 0
	L = dU
	z = dV
	s = cD
	aC = dW
	bi = dX
	N = dY
	O = dZ
	goto i
aG:
	dU = l0
	dV = l1
	cD = b
	dW = 174
	dX = f
	dY = g
	dZ = h
	goto B
a:
	cC = *(*int32)(unsafe.Add(a, uint32(j)+44))
	if cC == 0 {
		goto C
	}
	kH = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < kH {
		goto C
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = kI
	if kI != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
C:
	kJ = 0
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = kJ
	if n == kJ {
		L = k
		z = l
		s = j
		aC = o
		bi = p
		N = q
		O = r
		goto i
	}
	kK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < kK {
		L = k
		z = l
		s = j
		aC = o
		bi = p
		N = q
		O = r
		goto i
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = kL
	if kL != 0 {
		L = k
		z = l
		s = j
		aC = o
		bi = p
		N = q
		O = r
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	L = k
	z = l
	s = j
	aC = o
	bi = p
	N = q
	O = r
	goto i
b:
	aB = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	co = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = co
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = co
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if cp == co {
		goto D
	}
	jE = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < jE {
		goto D
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = jF
	if jF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
D:
	jG = 0
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = jG
	cq = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if cq == jG {
		goto E
	}
	jH = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < jH {
		goto E
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = jI
	if jI != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
E:
	jJ = 0
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = jJ
	cr = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if cr == jJ {
		goto F
	}
	jK = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < jK {
		goto F
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = jL
	if jL != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
F:
	jM = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	ap = *(*int32)(unsafe.Add(a, uint32(jM)))
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(jM))) = dN
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = dN
	if ap == dN {
		goto bN
	}
	oF = m.G5
	if ap != oF {
		goto bO
	}
bN:
	jN = 0
	if ap == jN {
		goto G
	}
	jO = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < jO {
		goto G
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = jP
	if jP != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
G:
	jS = 0
	aq = jS
	ar = jS
	dQ = jN
bP:
	Fn9412(m, aB, d+32, d+24, d+28)
	a = m.M
	oG = *(*int32)(unsafe.Add(a, uint32(u)+28))
	oH = m.G5
	if oG == oH {
		goto bQ
	}
	jT = m.G1
	oI = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[91])))
	dR = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[92])))
	oJ = *(*int32)(unsafe.Add(a, uint32(dR)+12))
	bH = m.Env.X_PyDict_GetItem_KnownHash(m, oI, dR, oJ)
	a = m.M
	if bH == 0 {
		goto bR
	}
	jU = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < jU {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = jU + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = bH
	a0 = bH
bT:
	oN = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[93])))
	oO = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	jX = *(*int32)(unsafe.Add(a, uint32(oO)+72))
	if jX == 0 {
		goto bU
	}
	oP = m.T0[jX].(func(*base.Module, int32, int32) int32)(m, a0, jW)
	a = m.M
	ab = oP
bV:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = ab
	if ab == 0 {
		goto m
	}
	jY = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < jY {
		goto aH
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = jZ
	if jZ != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aH:
	j0 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = j0
	oR = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	oS = m.G32
	if oR == oS {
		goto bW
	}
	bg = j0
	bI = ab
	j5 = -2147483647
	j6 = d + 4
bX:
	*(*int32)(unsafe.Add(a, uint32(d))) = bg
	oT = *(*int32)(unsafe.Add(a, uint32(u)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = oT
	bJ = Fn9231(m, bI, j6, j5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = bJ
	if bg == 0 {
		goto H
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < j7 {
		goto H
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = j8
	if j8 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
H:
	j9 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < j9 {
		goto aI
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = ka
	if ka != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
aI:
	kb = 0
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = kb
	if bJ == kb {
		goto m
	}
	kc = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < kc {
		goto aJ
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = kd
	if kd != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 0
bQ:
	ke = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	ct = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = dQ
	if ct == 0 {
		goto I
	}
	kf = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < kf {
		goto I
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = kg
	if kg != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
I:
	if ar == 0 {
		goto J
	}
	kh = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < kh {
		goto J
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ki
	if ki != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
J:
	if aq == 0 {
		goto K
	}
	kj = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < kj {
		goto K
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = kk
	if kk != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
K:
	bh = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cu = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cv = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if cv == 0 {
		goto aK
	}
	oU = *(*int32)(unsafe.Add(a, uint32(cv)+20))
	if oU == bh {
		goto aK
	}
	oV = m.Env.PyException_SetTraceback(m, cv, bh)
	a = m.M
aK:
	cw = *(*int32)(unsafe.Add(a, uint32(aB)+88))
	*(*int32)(unsafe.Add(a, uint32(aB)+88)) = cv
	if cw == 0 {
		goto L
	}
	kl = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < kl {
		goto L
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = km
	if km != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
L:
	if cu == 0 {
		goto M
	}
	kn = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < kn {
		goto M
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = ko
	if ko != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
M:
	if bh == 0 {
		goto N
	}
	kp = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < kp {
		goto N
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = kq
	if kq != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
N:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = cx
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = cx
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = cx
	k = t
	l = aB
	j = d
	n = cx
	o = 182
	p = v
	q = w
	r = x
	goto a
n:
	jx = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	cm = *(*int32)(unsafe.Add(a, uint32(jx)))
	oE = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(jx))) = oE
	cn = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if cm == 0 {
		goto O
	}
	jy = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < jy {
		goto O
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = jz
	if jz != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
O:
	if H == 0 {
		goto P
	}
	jA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < jA {
		goto P
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = jB
	if jB != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
P:
	if cn == 0 {
		t = F
		d = e
		u = G
		v = I
		w = J
		x = K
		goto b
	}
	jC = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < jC {
		t = F
		d = e
		u = G
		v = I
		w = J
		x = K
		goto b
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = jD
	if jD != 0 {
		t = F
		d = e
		u = G
		v = I
		w = J
		x = K
		goto b
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
	t = F
	d = e
	u = G
	v = I
	w = J
	x = K
	goto b
j:
	aY = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if aY == 0 {
		goto bY
	}
	og = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[94])))
	oh = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	iT = *(*int32)(unsafe.Add(a, uint32(oh)+64))
	if iT != 0 {
		goto bZ
	}
	oi = m.Env.PyObject_Call(m, aY, iS, int32(0))
	a = m.M
	bf = oi
aL:
	iV = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < iV {
		goto aM
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = iW
	if iW != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aM:
	iX = 0
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = iX
	if bf == iX {
		t = S
		d = i
		u = aX
		v = C
		w = D
		x = E
		goto b
	}
	iY = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < iY {
		goto aN
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = iZ
	if iZ != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 0
bY:
	op = *(*int32)(unsafe.Add(a, uint32(aX)+28))
	oq = m.G5
	if op == oq {
		goto aO
	}
	i0 = 0
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = i0
	i1 = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[91])))
	dK = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[92])))
	os = *(*int32)(unsafe.Add(a, uint32(dK)+12))
	bE = m.Env.X_PyDict_GetItem_KnownHash(m, or, dK, os)
	a = m.M
	if bE == i0 {
		goto b0
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < i2 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = i2 + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = bE
	aZ = bE
b2:
	ow = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[93])))
	ox = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	i5 = *(*int32)(unsafe.Add(a, uint32(ox)+72))
	if i5 == 0 {
		goto b3
	}
	oy = m.T0[i5].(func(*base.Module, int32, int32) int32)(m, aZ, i4)
	a = m.M
	ao = oy
b4:
	i6 = 194
	if ao != 0 {
		goto b5
	}
	k = S
	l = aA
	j = i
	n = 0
	o = i6
	p = C
	q = D
	r = E
	goto a
k:
	cf = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if cf == 0 {
		goto Q
	}
	ip = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < ip {
		goto Q
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = iq
	if iq != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
Q:
	cg = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if cg == 0 {
		goto R
	}
	ir = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ir {
		goto R
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = is
	if is != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
R:
	it = m.G1
	Fn9238(m, it+40246, bD, it+3054)
	a = m.M
	Fn9412(m, Q, e+44, e+40, e+36)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(e)+44))
	*(*int32)(unsafe.Add(a, uint32(e))) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(e)+36))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bc
	bd = m.Env.PyTuple_FromArray(m, e, int32(3))
	a = m.M
	if bd == 0 {
		goto n
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)+32))
	n1 = *(*int32)(unsafe.Add(a, uint32(be)+4))
	iu = *(*int32)(unsafe.Add(a, uint32(n1)+64))
	if iu != 0 {
		goto b6
	}
	n2 = m.Env.PyObject_Call(m, be, bd, int32(0))
	a = m.M
	R = n2
aP:
	iw = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < iw {
		goto aQ
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = ix
	if ix != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	iy = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < iy {
		goto aR
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = iz
	if iz != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aR:
	if R == 0 {
		goto n
	}
	n9 = m.G26
	if R == n9 {
		goto aS
	}
	oa = m.G14
	if R == oa {
		goto aS
	}
	ob = m.G5
	if R != ob {
		goto b7
	}
aS:
	oc = m.G26
	dI = base.B2i32(R == oc)
b8:
	iA = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < iA {
		goto aT
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = iB
	if iB != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aT:
	if dI < 0 {
		goto n
	}
	if dI != 0 {
		goto b9
	}
	oe = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn9263(m, oe, ba, bb, bc)
	a = m.M
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = dJ
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = dJ
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = dJ
	goto n
g:
	ce = *(*int32)(unsafe.Add(a, uint32(aa)+44))
	if ce == 0 {
		F = ag
		Q = ah
		e = aa
		G = ai
		H = aj
		I = ak
		J = al
		K = am
		bD = an
		goto k
	}
	in = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < in {
		F = ag
		Q = ah
		e = aa
		G = ai
		H = aj
		I = ak
		J = al
		K = am
		bD = an
		goto k
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = io
	if io != 0 {
		F = ag
		Q = ah
		e = aa
		G = ai
		H = aj
		I = ak
		J = al
		K = am
		bD = an
		goto k
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
	F = ag
	Q = ah
	e = aa
	G = ai
	H = aj
	I = ak
	J = al
	K = am
	bD = an
	goto k
S:
	b2 = dk
	av = dl
	y = dm
	aw = dn
	B = do
	a6 = dp
T:
	switch b2 {
	case 0:
		goto ca
	case 1:
		goto cb
	default:
	}
	if y == 0 {
		goto U
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hJ {
		goto U
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hK
	if hK != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
U:
	if av == 0 {
		goto V
	}
	hL = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < hL {
		goto V
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = hM
	if hM != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
V:
	if B == 0 {
		goto h
	}
	hN = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hN {
		goto h
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hO
	if hO != 0 {
		goto h
	}
cc:
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	b2 = 0
	goto T
e:
	f5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f5
	f6 = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[91])))
	dc = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[92])))
	mO = *(*int32)(unsafe.Add(a, uint32(dc)+12))
	bs = m.Env.X_PyDict_GetItem_KnownHash(m, mN, dc, mO)
	a = m.M
	if bs == f5 {
		goto cd
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < f7 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = f7 + 1
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bs
	aN = bs
cf:
	mS = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[95])))
	mT = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(mT)+72))
	if ga == 0 {
		goto cg
	}
	mU = m.T0[ga].(func(*base.Module, int32, int32) int32)(m, aN, f9)
	a = m.M
	ae = mU
ch:
	if ae == 0 {
		t = l0
		d = b
		u = c
		v = f
		w = g
		x = h
		goto b
	}
	gb = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gb {
		goto aU
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gc
	if gc != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aU:
	gd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gd
	mW = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	mX = m.G32
	if mW == mX {
		goto ci
	}
	aO = ae
	bT = gd
	bU = d8
	bV = -2147483647
W:
	*(*int32)(unsafe.Add(a, uint32(b))) = bT
	mY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = mY
	mZ = Fn9231(m, aO, bU, bV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = mZ
	bW = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bW == 0 {
		goto X
	}
	gi = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < gi {
		goto X
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = gj
	if gj != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	gk = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gk {
		goto aV
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gl
	if gl != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aV:
	au = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if au == 0 {
		t = l0
		d = b
		u = c
		v = f
		w = g
		x = h
		goto b
	}
	m0 = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(au)+4))
	gn = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[96])))
	aP = m.Env.X_PyType_Lookup(m, gm, gn)
	a = m.M
	if aP == 0 {
		goto cj
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(m1)+136))
	if gp != 0 {
		goto ck
	}
	gq = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gq {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = gq + 1
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aP
	bX = aP
cm:
	gr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gr
	m2 = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(au)+4))
	gt = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[97])))
	aQ = m.Env.X_PyType_Lookup(m, gs, gt)
	a = m.M
	if aQ == gr {
		goto cn
	}
	gu = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+136))
	if gv != 0 {
		goto co
	}
	gw = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gw {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gw + 1
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aQ
	aR = aQ
	gx = gu
cq:
	m4 = m.G32
	if gx == m4 {
		goto cr
	}
	bu = aR
	a4 = 0
	gC = -2147483648
	gD = d8
cs:
	gE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gE
	*(*int32)(unsafe.Add(a, uint32(b))) = a4
	aS = Fn9231(m, bu, gD, gC)
	a = m.M
	if a4 == gE {
		goto Y
	}
	gF = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gF {
		goto Y
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = gG
	if gG != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	gH = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < gH {
		goto aW
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = gI
	if gI != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
aW:
	gJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gJ
	if aS == gJ {
		goto Z
	}
	gK = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gK {
		goto aX
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gL
	if gL != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	m5 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	dg = m5
ct:
	aT = *(*int32)(unsafe.Add(a, uint32(dg)))
	if aT == 0 {
		goto cu
	}
	m6 = m.G5
	if aT != m6 {
		goto cv
	}
cu:
	gM = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	if gM != 0 {
		dg = gM
		goto ct
	}
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dh
	gP = dh
	b1 = dh
cw:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	m8 = m.G11
	if gQ == m8 {
		goto cx
	}
	m9 = m.G13
	if gQ != m9 {
		goto cy
	}
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aS
	gR = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gR {
		gS = 0
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = gR + 1
	gS = 0
cz:
	gW = gS
	gX = 0
cA:
	dk = 0
	A = b1
	V = f
	W = g
	X = h
	dl = P
	dm = P
	a5 = gW
	dn = gX
	do = P
	dp = P
	goto S
aY:
	if fl == 0 {
		goto cB
	}
	fm = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[91])))
	c0 = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[92])))
	mi = *(*int32)(unsafe.Add(a, uint32(c0)+12))
	bm = m.Env.X_PyDict_GetItem_KnownHash(m, mh, c0, mi)
	a = m.M
	if bm == 0 {
		goto cC
	}
	fn = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fn {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = fn + 1
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bm
	aJ = bm
cE:
	mn = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[98])))
	mo = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(mo)+72))
	if ft == 0 {
		goto cF
	}
	mp = m.T0[ft].(func(*base.Module, int32, int32) int32)(m, aJ, fs)
	a = m.M
	U = mp
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U
	bn = 170
	c3 = 0
	if U == c3 {
		k = l0
		l = l1
		j = b
		n = c3
		o = bn
		p = f
		q = g
		r = h
		goto a
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fu {
		goto aZ
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fv
	if fv != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aZ:
	fw = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[91])))
	c4 = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[99])))
	ms = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	bo = m.Env.X_PyDict_GetItem_KnownHash(m, mr, c4, ms)
	a = m.M
	if bo == 0 {
		goto cH
	}
	fx = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fx {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = fx + 1
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bo
	bp = bo
cJ:
	mw = *(*int32)(unsafe.Add(a, uint32(U)+4))
	mx = m.G32
	if mw == mx {
		goto cK
	}
	aK = 0
	fE = b | d7
	bq = U
	fF = -2147483646
cL:
	*(*int32)(unsafe.Add(a, uint32(b))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bp
	my = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = my
	mz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = mz
	mA = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[100])))
	if aL == 0 {
		k = l0
		l = l1
		j = b
		n = aK
		o = bn
		p = f
		q = g
		r = h
		goto a
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fG {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = fG + 1
cM:
	fH = m.Env.PyObject_Vectorcall(m, bq, fE, fF, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fH
	if aK == 0 {
		goto aa
	}
	fI = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fI {
		goto aa
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fJ
	if fJ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aa:
	fK = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fK {
		goto a0
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fL
	if fL != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	fM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fM {
		goto a1
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fN
	if fN != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
a1:
	fO = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fO {
		goto a2
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = fP
	if fP != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
a2:
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c7
	if fH == c7 {
		k = l0
		l = l1
		j = b
		n = c7
		o = bn
		p = f
		q = g
		r = h
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fQ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fQ {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = fQ + 1
cN:
	c8 = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = ad
	fR = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < fR {
		goto a3
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = fS
	if fS != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
a3:
	fT = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fT {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = fT + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	fU = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fU {
		goto ab
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fV
	if fV != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ab:
	mB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	mC = *(*int32)(unsafe.Add(a, uint32(mB)+4))
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(mC)+87)))
	if mD&8 == 0 {
		goto e
	}
	fW = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[91])))
	c9 = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[92])))
	mF = *(*int32)(unsafe.Add(a, uint32(c9)+12))
	br = m.Env.X_PyDict_GetItem_KnownHash(m, mE, c9, mF)
	a = m.M
	if br == 0 {
		goto cP
	}
	fX = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fX {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = fX + 1
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = br
	aM = br
cR:
	mJ = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[101])))
	mK = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(mK)+72))
	if f0 == 0 {
		goto cS
	}
	mL = m.T0[f0].(func(*base.Module, int32, int32) int32)(m, aM, fZ)
	a = m.M
	bS = mL
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bS
	if bS != 0 {
		goto cU
	}
	k = l0
	l = l1
	j = b
	n = 0
	o = 174
	p = f
	q = g
	r = h
	goto a
a4:
	bN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if eX == 0 {
		goto cV
	}
	eY = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < eY {
		eZ = bN
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = eY + 1
	lM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eZ = lM
cW:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eZ
	goto e
a5:
	dk = 1
	A = eN
	V = eO
	W = eP
	X = eQ
	dl = eR
	dm = eS
	a5 = eT
	dn = eU
	do = eV
	dp = eW
	goto S
a6:
	dk = 2
	A = eD
	V = eE
	W = eF
	X = eG
	dl = eH
	dm = eI
	a5 = eJ
	dn = eK
	do = eL
	dp = eM
	goto S
bJ:
	et = *(*int32)(unsafe.Add(a, uint32(c)+44))
	eu = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cP = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cP
	ev = *(*int32)(unsafe.Add(a, uint32(c)+48))
	lI = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = cP
	ew = *(*int32)(unsafe.Add(a, uint32(c)+60))
	lJ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = cP
	lK = *(*int32)(unsafe.Add(a, uint32(c)+68))
	lL = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = lI
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = lJ
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = lL
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = lK
	ex = *(*int32)(unsafe.Add(a, uint32(c)+80))
	ey = *(*int32)(unsafe.Add(a, uint32(c)+76))
	ez = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = bM
	eA = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = bM
	eB = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = bM
	eC = 189
	if l2 == bM {
		eN = ew
		eO = et
		eP = eu
		eQ = ev
		eR = eA
		eS = ex
		eT = ey
		eU = ez
		eV = eB
		eW = eC
		goto a5
	}
	eD = ew
	eE = et
	eF = eu
	eG = ev
	eH = eA
	eI = ex
	eJ = ey
	eK = ez
	eL = eB
	eM = eC
	goto a6
bI:
	ej = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ek = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cO = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cO
	el = *(*int32)(unsafe.Add(a, uint32(c)+48))
	lE = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = cO
	em = *(*int32)(unsafe.Add(a, uint32(c)+60))
	lF = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = cO
	lG = *(*int32)(unsafe.Add(a, uint32(c)+68))
	lH = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = cO
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = lE
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = lF
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = lH
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = lG
	en = *(*int32)(unsafe.Add(a, uint32(c)+80))
	eo = *(*int32)(unsafe.Add(a, uint32(c)+76))
	ep = *(*int32)(unsafe.Add(a, uint32(c)+72))
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = cU
	eq = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = cU
	er = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = cU
	es = 187
	if l2 != 0 {
		eD = em
		eE = ej
		eF = ek
		eG = el
		eH = eq
		eI = en
		eJ = eo
		eK = ep
		eL = er
		eM = es
		goto a6
	}
	eN = em
	eO = ej
	eP = ek
	eQ = el
	eR = eq
	eS = en
	eT = eo
	eU = ep
	eV = er
	eW = es
	goto a5
bH:
	lp = m.G5
	if l2 == lp {
		goto cX
	}
	d6 = 164
	if l2 == 0 {
		a2 = l0
		bj = l1
		ac = b
		bk = d6
		goto f
	}
	lq = m.G1
	lr = m.G16
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	m.Env.PyErr_SetString(m, ls, lq+38944)
	a = m.M
	a2 = l0
	bj = l1
	ac = b
	bk = d6
	goto f
cX:
	d7 = 4
	d8 = b + d7
	lt = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cQ = lt
cY:
	aG = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if aG == 0 {
		goto cZ
	}
	lu = m.G5
	if aG != lu {
		goto c0
	}
cZ:
	d9 = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	if d9 != 0 {
		cQ = d9
		goto cY
	}
	cR = 0
	f = cR
	g = cR
	h = cR
c1:
	lw = m.G5
	bK = *(*int32)(unsafe.Add(a, uint32(lw)))
	if bK < 1073741824 {
		goto c2
	}
	lx = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = lx
	bL = c + 28
a7:
	cT = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cT
	aH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	lz = m.G14
	lA = m.G26
	ee = base.B2i32(aH == lA) | (base.B2i32(aH == lz) | base.B2i32(aH == cT))
	lB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cT == lB {
		goto c3
	}
	if ee == 0 {
		goto c4
	}
	lC = m.G26
	fl = base.B2i32(aH == lC)
	goto aY
c0:
	ea = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ea {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = ea + 1
c5:
	cS = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < eb {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = eb + 1
c6:
	lv = m.Env.PyException_GetTraceback(m, aG)
	a = m.M
	f = aG
	g = cS
	h = lv
	goto c1
c2:
	ec = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ec
	*(*int32)(unsafe.Add(a, uint32(ec))) = bK + 1
	ed = c + 28
	if bK == 1073741823 {
		bL = ed
		goto a7
	}
	ly = m.G5
	*(*int32)(unsafe.Add(a, uint32(ly))) = bK + 2
	bL = ed
	goto a7
c3:
	if ee == 0 {
		goto c7
	}
	lD = m.G26
	eX = base.B2i32(aH == lD)
	goto a4
c4:
	ef = 0
	eg = m.Env.PyObject_IsTrue(m, aH)
	a = m.M
	if ef <= eg {
		fl = eg
		goto aY
	}
	k = l0
	l = l1
	j = b
	n = ef
	o = 169
	p = f
	q = g
	r = h
	goto a
c7:
	eh = 0
	ei = m.Env.PyObject_IsTrue(m, aH)
	a = m.M
	if eh <= ei {
		eX = ei
		goto a4
	}
	k = l0
	l = l1
	j = b
	n = eh
	o = 175
	p = f
	q = g
	r = h
	goto a
cV:
	lN = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(lN)+87)))
	if lO&8 == 0 {
		goto c8
	}
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e0
	e1 = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[91])))
	cV = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[92])))
	lQ = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	bl = m.Env.X_PyDict_GetItem_KnownHash(m, lP, cV, lQ)
	a = m.M
	if bl == e0 {
		goto c9
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < e2 {
		T = bl
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = e2 + 1
	T = bl
a8:
	lU = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[102])))
	lV = *(*int32)(unsafe.Add(a, uint32(T)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(lV)+72))
	if e6 == 0 {
		goto da
	}
	lW = m.T0[e6].(func(*base.Module, int32, int32) int32)(m, T, e5)
	a = m.M
	aI = lW
db:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aI
	bO = *(*int32)(unsafe.Add(a, uint32(T)))
	if aI == 0 {
		goto dc
	}
	if 1073741823 < bO {
		goto a9
	}
	e7 = bO + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = e7
	if e7 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	e8 = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = lY
	e9 = b + 4
	lZ = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[104])))
	l3 = m.G42
	cW = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if lZ != cW {
		goto dd
	}
	fa = 24
de:
	l6 = m.G42
	fb = *(*int32)(unsafe.Add(a, uint32(l6+fa)))
	if fb == 0 {
		goto ba
	}
	l7 = m.G42
	l8 = m.T0[fb].(func(*base.Module, int32, int32, int32, int32) int32)(m, l7, e9, -2147483646, 0)
	a = m.M
	bP = l8
df:
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fc
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bP
	fd = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fd {
		goto bb
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fe
	if fe != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if bP != 0 {
		goto dg
	}
	k = l0
	l = l1
	j = b
	n = fc
	o = 178
	p = f
	q = g
	r = h
	goto a
bc:
	k = l0
	l = l1
	j = b
	n = 0
	o = 178
	p = f
	q = g
	r = h
	goto a
dc:
	cY = 178
	cZ = 0
	if 1073741823 < bO {
		k = l0
		l = l1
		j = b
		n = cZ
		o = cY
		p = f
		q = g
		r = h
		goto a
	}
	fk = bO + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fk
	if fk != 0 {
		k = l0
		l = l1
		j = b
		n = cZ
		o = cY
		p = f
		q = g
		r = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	k = l0
	l = l1
	j = b
	n = cZ
	o = cY
	p = f
	q = g
	r = h
	goto a
c8:
	mb = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[92])))
	at = Fn9230(m, mc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = at
	ff = 180
	cX = 0
	if at == cX {
		k = l0
		l = l1
		j = b
		n = cX
		o = ff
		p = f
		q = g
		r = h
		goto a
	}
	md = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[102])))
	me = *(*int32)(unsafe.Add(a, uint32(at)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(me)+72))
	if fh == 0 {
		goto dh
	}
	mf = m.T0[fh].(func(*base.Module, int32, int32) int32)(m, at, fg)
	a = m.M
	bQ = mf
di:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bQ
	if bQ == 0 {
		k = l0
		l = l1
		j = b
		n = cX
		o = ff
		p = f
		q = g
		r = h
		goto a
	}
	fi = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fi {
		goto bd
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fj
	if fj != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bd:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	goto e
c9:
	e3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e3 == 0 {
		goto dj
	}
	lR = m.G20
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	lT = m.Env.PyErr_GivenExceptionMatches(m, e3, lS)
	a = m.M
	if lT == 0 {
		goto bc
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dj:
	e4 = Fn9245(m, cV)
	a = m.M
	if e4 == 0 {
		goto bc
	}
	T = e4
	goto a8
da:
	lX = m.Env.PyObject_GetAttr(m, T, e5)
	a = m.M
	aI = lX
	goto db
ba:
	l9 = m.G42
	ma = m.Env.PyObject_VectorcallDict(m, l9, e9, int32(-2147483646), int32(0))
	a = m.M
	bP = ma
	goto df
dd:
	l4 = int32(*(*uint8)(unsafe.Add(a, uint32(cW)+85)))
	if l4&8 == 0 {
		goto ba
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(cW)+28))
	fa = l5
	goto de
dg:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bP
	goto e
dh:
	mg = m.Env.PyObject_GetAttr(m, at, fg)
	a = m.M
	bQ = mg
	goto di
cB:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fq = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < fq {
		fr = c2
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = fq + 1
	mm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fr = mm
dk:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = fr
	goto ab
cC:
	fo = m.Env.PyErr_Occurred(m)
	a = m.M
	if fo == 0 {
		goto be
	}
	mj = m.G20
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	ml = m.Env.PyErr_GivenExceptionMatches(m, fo, mk)
	a = m.M
	if ml != 0 {
		goto dl
	}
	fp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fp
	k = l0
	l = l1
	j = b
	n = fp
	o = 170
	p = f
	q = g
	r = h
	goto a
be:
	c1 = Fn9245(m, c0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c1
	if c1 != 0 {
		aJ = c1
		goto cE
	}
	k = l0
	l = l1
	j = b
	n = 0
	o = 170
	p = f
	q = g
	r = h
	goto a
dl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto be
cF:
	mq = m.Env.PyObject_GetAttr(m, aJ, fs)
	a = m.M
	U = mq
	goto cG
cH:
	fy = m.Env.PyErr_Occurred(m)
	a = m.M
	if fy == 0 {
		goto bf
	}
	mt = m.G20
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	mv = m.Env.PyErr_GivenExceptionMatches(m, fy, mu)
	a = m.M
	if mv != 0 {
		goto dm
	}
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fz
	k = l0
	l = l1
	j = b
	n = fz
	o = bn
	p = f
	q = g
	r = h
	goto a
bf:
	c5 = Fn9245(m, c4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c5
	if c5 == 0 {
		k = l0
		l = l1
		j = b
		n = c3
		o = bn
		p = f
		q = g
		r = h
		goto a
	}
	bp = c5
	goto cJ
dm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bf
cK:
	bR = *(*int32)(unsafe.Add(a, uint32(U)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	fA = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < fA {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = fA + 1
dn:
	fB = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < fB {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = fB + 1
do:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bR
	fC = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fC {
		goto bg
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fD
	if fD != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bg:
	aK = c6
	fE = b
	bq = bR
	fF = 3
	goto cL
cP:
	fY = m.Env.PyErr_Occurred(m)
	a = m.M
	if fY == 0 {
		goto dp
	}
	mG = m.G20
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	mI = m.Env.PyErr_GivenExceptionMatches(m, fY, mH)
	a = m.M
	if mI == 0 {
		goto aG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dp:
	da = Fn9245(m, c9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = da
	if da == 0 {
		goto aG
	}
	aM = da
	goto cR
cS:
	mM = m.Env.PyObject_GetAttr(m, aM, fZ)
	a = m.M
	bS = mM
	goto cT
cU:
	f1 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < f1 {
		goto bh
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = f2
	if f2 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bh:
	db = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	f3 = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < f3 {
		goto e
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = f4
	if f4 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
	goto e
cd:
	f8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f8 == 0 {
		goto bi
	}
	mP = m.G20
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	mR = m.Env.PyErr_GivenExceptionMatches(m, f8, mQ)
	a = m.M
	if mR != 0 {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	t = l0
	d = b
	u = c
	v = f
	w = g
	x = h
	goto b
bi:
	dd = Fn9245(m, dc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dd
	if dd == 0 {
		t = l0
		d = b
		u = c
		v = f
		w = g
		x = h
		goto b
	}
	aN = dd
	goto cf
dq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bi
cg:
	mV = m.Env.PyObject_GetAttr(m, aN, f9)
	a = m.M
	ae = mV
	goto ch
ci:
	a3 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a3
	bt = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	ge = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ge {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = ge + 1
dr:
	gf = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gf {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = gf + 1
ds:
	de = 2
	gg = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gg {
		aO = bt
		bT = a3
		bU = b
		bV = de
		goto W
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gh
	if gh != 0 {
		aO = bt
		bT = a3
		bU = b
		bV = de
		goto W
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	aO = bt
	bT = a3
	bU = b
	bV = de
	goto W
cj:
	nd = m.G4
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	m.Env.PyErr_SetObject(m, ne, gn)
	a = m.M
	t = l0
	d = b
	u = c
	v = f
	w = g
	x = h
	goto b
ck:
	df = m.T0[gp].(func(*base.Module, int32, int32, int32) int32)(m, aP, au, gm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = df
	if df == 0 {
		t = l0
		d = b
		u = c
		v = f
		w = g
		x = h
		goto b
	}
	bX = df
	goto cm
Z:
	gU = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < gU {
		t = l0
		d = b
		u = c
		v = f
		w = g
		x = h
		goto b
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = gV
	if gV != 0 {
		t = l0
		d = b
		u = c
		v = f
		w = g
		x = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
	t = l0
	d = b
	u = c
	v = f
	w = g
	x = h
	goto b
cn:
	nb = m.G4
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	m.Env.PyErr_SetObject(m, nc, gt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	goto Z
co:
	bY = m.T0[gv].(func(*base.Module, int32, int32, int32) int32)(m, aQ, au, gs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bY
	if bY == 0 {
		goto Z
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	aR = bY
	gx = m3
	goto cq
cr:
	bZ = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	gy = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < gy {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = gy + 1
dt:
	gz = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < gz {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = gz + 1
du:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b0
	gA = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gA {
		goto bj
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = gB
	if gB != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bj:
	bu = b0
	a4 = bZ
	gC = 1
	gD = b
	goto cs
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aT
	gN = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < gN {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = gN + 1
dv:
	di = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	gO = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < gO {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = gO + 1
dw:
	m7 = m.Env.PyException_GetTraceback(m, aT)
	a = m.M
	gP = m7
	b1 = di
	goto cw
cy:
	dj = m.Env.PyObject_GetIter(m, aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dj
	if dj == 0 {
		F = l0
		Q = l1
		e = b
		G = c
		H = b1
		I = f
		J = g
		K = h
		bD = 183
		goto k
	}
	na = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(na)+112))
	if gT != 0 {
		gW = gT
		gX = -1
		goto cA
	}
	ag = l0
	ah = l1
	aa = b
	ai = c
	aj = b1
	ak = f
	al = g
	am = h
	an = 183
	goto g
o:
	ig = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cd = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = av
	if cd == 0 {
		goto ac
	}
	ih = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ih {
		goto ac
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = ii
	if ii != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
ac:
	if y == 0 {
		goto ad
	}
	ij = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ij {
		goto ad
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ik
	if ik != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ad:
	if B == 0 {
		ag = l0
		ah = l1
		aa = b
		ai = c
		aj = A
		ak = V
		al = W
		am = X
		an = a6
		goto g
	}
	il = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < il {
		ag = l0
		ah = l1
		aa = b
		ai = c
		aj = A
		ak = V
		al = W
		am = X
		an = a6
		goto g
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = im
	if im != 0 {
		ag = l0
		ah = l1
		aa = b
		ai = c
		aj = A
		ak = V
		al = W
		am = X
		an = a6
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	ag = l0
	ah = l1
	aa = b
	ai = c
	aj = A
	ak = V
	al = W
	am = X
	an = a6
	goto g
dx:
	b2 = 2
	av = bw
	y = bx
	aw = bv
	B = by
	a6 = hj
	goto T
d:
	b2 = 1
	av = bw
	y = bx
	aw = bv
	B = by
	a6 = az
	goto T
p:
	h5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < h5 {
		goto bk
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = h6
	if h6 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bk:
	h7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h7
	if A == h7 {
		goto ae
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < h8 {
		goto ae
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = h9
	if h9 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ae:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if cb == 0 {
		goto af
	}
	ia = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < ia {
		goto af
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = ib
	if ib != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
af:
	ic = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ic
	cc = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cc == ic {
		goto ag
	}
	id = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < id {
		goto ag
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = ie
	if ie != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	S = l0
	aA = l1
	i = b
	aX = c
	C = V
	D = W
	E = X
	goto j
dy:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
dz:
	aW = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(nK)))
	if aW != ay {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = 0
	b9 = dB
dB:
	hW = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < hW {
		goto ah
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = hX
	if hX != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
ah:
	hY = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ca = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = av
	if ca == 0 {
		goto ai
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < hZ {
		goto ai
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = h0
	if h0 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
ai:
	if y == 0 {
		goto aj
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < h1 {
		goto aj
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = h2
	if h2 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aj:
	if B == 0 {
		goto h
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < h3 {
		goto h
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = h4
	if h4 != 0 {
		goto h
	}
	goto cc
dC:
	nL = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[105])))
	dC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	nM = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	hG = *(*int32)(unsafe.Add(a, uint32(nM)+72))
	if hG == 0 {
		goto dD
	}
	nN = m.T0[hG].(func(*base.Module, int32, int32) int32)(m, dC, hF)
	a = m.M
	dD = nN
dE:
	if dD == 0 {
		az = 189
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = by
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = bw
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = bx
	nP = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = nP
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = W
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = A
	nQ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = nQ
	nR = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = nR
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = a5
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bv
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b8 == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	hH = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < hH {
		goto ak
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = hI
	if hI != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	cM = b
	cN = dD
	goto s
cb:
	hC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hC
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if b7 == hC {
		goto al
	}
	hD = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < hD {
		goto al
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = hE
	if hE != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	dB = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	nK = m.G71
	if dB != 0 {
		goto dz
	}
	goto o
ca:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a5 != 0 {
		goto dF
	}
	nf = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	ng = m.G11
	gY = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if nf != ng {
		goto dG
	}
	if gY <= aw {
		goto p
	}
	nh = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(nh+aw<<2)))
	gZ = *(*int32)(unsafe.Add(a, uint32(dq)))
	if gZ < 1073741824 {
		g1 = gZ
		ds = dq
		goto bl
	}
	dt = dq
bm:
	g2 = dt
	bv = aw + 1
dH:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g2
	if b3 == 0 {
		goto am
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < g3 {
		goto am
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = g4
	if g4 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	ni = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	dv = ni
dI:
	aU = *(*int32)(unsafe.Add(a, uint32(dv)))
	if aU == 0 {
		goto dJ
	}
	nj = m.G5
	if aU != nj {
		goto dK
	}
dJ:
	g5 = *(*int32)(unsafe.Add(a, uint32(dv)+4))
	if g5 != 0 {
		dv = g5
		goto dI
	}
	dw = 0
	bw = dw
	bx = dw
	by = dw
dL:
	bz = *(*int32)(unsafe.Add(a, uint32(c)+20))
	no = m.G26
	if bz == no {
		goto bn
	}
	np = m.G14
	if bz == np {
		goto bn
	}
	nq = m.G5
	if bz != nq {
		goto dM
	}
bn:
	nr = m.G26
	ha = base.B2i32(bz == nr)
dN:
	if ha == 0 {
		goto dO
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	hb = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < hb {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = hb + 1
dP:
	hc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hc
	ns = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a7
	Z = m.Env.PyObject_VectorcallMethod(m, nt, b, int32(-2147483647), hc)
	a = m.M
	hd = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < hd {
		goto bo
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = he
	if he != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bo:
	hf = 185
	if Z == 0 {
		az = hf
		goto d
	}
	nu = m.G26
	if Z == nu {
		goto bp
	}
	nv = m.G14
	if Z == nv {
		goto bp
	}
	nw = m.G5
	if Z != nw {
		goto dQ
	}
bp:
	nx = m.G26
	hi = base.B2i32(Z == nx)
	hj = hf
dR:
	hk = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hk {
		goto bq
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hl
	if hl != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bq:
	hm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hm
	if hi == hm {
		goto dx
	}
dO:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ny = m.G5
	if b4 == ny {
		goto dC
	}
	hn = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < hn {
		af = b4
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = hn + 1
	nz = *(*int32)(unsafe.Add(a, uint32(c)+32))
	af = nz
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af
	nA = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[105])))
	dy = *(*int32)(unsafe.Add(a, uint32(c)+24))
	nB = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	hp = *(*int32)(unsafe.Add(a, uint32(nB)+72))
	if hp == 0 {
		goto dT
	}
	nC = m.T0[hp].(func(*base.Module, int32, int32) int32)(m, dy, ho)
	a = m.M
	a8 = nC
dU:
	if a8 == 0 {
		az = 187
		goto d
	}
	nE = *(*int32)(unsafe.Add(a, uint32(af)+4))
	nF = m.G32
	if nE == nF {
		goto dV
	}
	b5 = b + 4
	aV = af
	b6 = -2147483647
	ax = 0
an:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(b))) = ax
	dA = Fn9231(m, aV, b5, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dA
	if ax == 0 {
		goto ao
	}
	hu = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hu {
		goto ao
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hv
	if hv != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ao:
	hw = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < hw {
		goto br
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = hx
	if hx != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
br:
	hy = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < hy {
		goto bs
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = hz
	if hz != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	if dA != 0 {
		goto dW
	}
	nG = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bB = nG
	bC = 187
dX:
	if bB == 0 {
		az = bC
		goto d
	}
	hA = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hA {
		az = bC
		goto d
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = hB
	if hB != 0 {
		az = bC
		goto d
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	az = bC
	goto d
dK:
	g7 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < g7 {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = g7 + 1
dY:
	dx = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	g8 = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < g8 {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = g8 + 1
dZ:
	nn = m.Env.PyException_GetTraceback(m, aU)
	a = m.M
	bw = aU
	bx = dx
	by = nn
	goto dL
d0:
	g6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g6 == 0 {
		goto p
	}
	nk = m.G15
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	nm = Fn9262(m, g6, nl)
	a = m.M
	if nm != 0 {
		goto dy
	}
	ag = l0
	ah = l1
	aa = b
	ai = c
	aj = A
	ak = V
	al = W
	am = X
	an = 183
	goto g
dF:
	du = m.T0[a5].(func(*base.Module, int32) int32)(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = du
	if du == 0 {
		goto d0
	}
	g2 = du
	bv = aw
	goto dH
bl:
	*(*int32)(unsafe.Add(a, uint32(ds))) = g1 + 1
	dt = ds
	goto bm
dG:
	if gY <= aw {
		goto p
	}
	dr = *(*int32)(unsafe.Add(a, uint32(Y+aw<<2+16)))
	g0 = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < g0 {
		dt = dr
		goto bm
	}
	g1 = g0
	ds = dr
	goto bl
dM:
	g9 = m.Env.PyObject_IsTrue(m, bz)
	a = m.M
	if g9 < 0 {
		az = 185
		goto d
	}
	ha = g9
	goto dN
dW:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = W
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = A
	nH = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = nH
	nI = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = nI
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = by
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = bw
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = bx
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = a5
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bv
	nJ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = nJ
	Fn9260(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	cM = b
	cN = dA
	goto s
dQ:
	hg = 185
	hh = m.Env.PyObject_IsTrue(m, Z)
	a = m.M
	if hh < 0 {
		bB = Z
		bC = hg
		goto dX
	}
	hi = hh
	hj = hg
	goto dR
dT:
	nD = m.Env.PyObject_GetAttr(m, dy, ho)
	a = m.M
	a8 = nD
	goto dU
dV:
	a9 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(af)+12))
	hq = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hq {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = hq + 1
d1:
	hr = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < hr {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = hr + 1
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a9
	dz = 2
	hs = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hs {
		b5 = b
		aV = a9
		b6 = dz
		ax = bA
		goto an
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ht
	if ht != 0 {
		b5 = b
		aV = a9
		b6 = dz
		ax = bA
		goto an
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	b5 = b
	aV = a9
	b6 = dz
	ax = bA
	goto an
dD:
	nO = m.Env.PyObject_GetAttr(m, dC, hF)
	a = m.M
	dD = nO
	goto dE
dA:
	nS = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	hP = *(*int32)(unsafe.Add(a, uint32(nS)+84))
	if hP&67108864 == 0 {
		goto d3
	}
	nT = Fn9398(m, aW, ay)
	a = m.M
	dH = nT
bt:
	if dH == 0 {
		goto o
	}
bu:
	hU = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	hV = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = hV
	if hU == hV {
		goto ah
	}
	b9 = hU
	goto dB
d3:
	nU = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	nV = *(*int32)(unsafe.Add(a, uint32(nU)+84))
	if -1 < nV {
		goto q
	}
	if -1 < hP {
		goto q
	}
	nW = *(*int32)(unsafe.Add(a, uint32(aW)+84))
	if nW&1073741824 == 0 {
		goto q
	}
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+87)))
	if nX&64 == 0 {
		goto q
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aW)+172))
	if dE == 0 {
		goto d4
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(dE)+8))
	if hQ < 1 {
		goto o
	}
	hR = hQ
	dF = dE + 16
d5:
	nY = *(*int32)(unsafe.Add(a, uint32(dF)))
	if nY == ay {
		goto bu
	}
	hS = hR + -1
	if hS == 0 {
		goto o
	}
	hR = hS
	dF = dF + 4
	goto d5
q:
	n0 = m.Env.PyErr_GivenExceptionMatches(m, aW, ay)
	a = m.M
	dH = n0
	goto bt
d4:
	dG = aW
d6:
	if dG == 0 {
		goto d7
	}
	hT = *(*int32)(unsafe.Add(a, uint32(dG)+128))
	if hT != ay {
		dG = hT
		goto d6
	}
	goto bu
d7:
	nZ = m.G23
	dH = base.B2i32(ay == nZ)
	goto bt
b6:
	n3 = m.G1
	n4 = m.Env.Py_EnterRecursiveCall(m, n3+14230)
	a = m.M
	if n4 != 0 {
		goto bv
	}
	iv = m.T0[iu].(func(*base.Module, int32, int32, int32) int32)(m, be, bd, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if iv != 0 {
		R = iv
		goto aP
	}
	n5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if n5 != 0 {
		goto bv
	}
	n6 = m.G1
	n7 = m.G24
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	m.Env.PyErr_SetString(m, n8, n6+53211)
	a = m.M
bv:
	R = 0
	goto aP
b7:
	od = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	dI = od
	goto b8
b9:
	if ba == 0 {
		goto ap
	}
	iC = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < iC {
		goto ap
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = iD
	if iD != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
ap:
	iE = 0
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = iE
	if bb == iE {
		goto aq
	}
	iF = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < iF {
		goto aq
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = iG
	if iG != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aq:
	iH = 0
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = iH
	if bc == iH {
		goto ar
	}
	iI = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < iI {
		goto ar
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = iJ
	if iJ != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
ar:
	iK = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	ch = *(*int32)(unsafe.Add(a, uint32(iK)))
	of = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(iK))) = of
	iL = 0
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = iL
	ci = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if ch == iL {
		goto as
	}
	iM = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < iM {
		goto as
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = iN
	if iN != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
as:
	if H == 0 {
		goto at
	}
	iO = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < iO {
		goto at
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = iP
	if iP != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
at:
	if ci == 0 {
		S = F
		aA = Q
		i = e
		aX = G
		C = I
		D = J
		E = K
		goto j
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < iQ {
		S = F
		aA = Q
		i = e
		aX = G
		C = I
		D = J
		E = K
		goto j
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = iR
	if iR != 0 {
		S = F
		aA = Q
		i = e
		aX = G
		C = I
		D = J
		E = K
		goto j
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
	S = F
	aA = Q
	i = e
	aX = G
	C = I
	D = J
	E = K
	goto j
bZ:
	oj = m.G1
	ok = m.Env.Py_EnterRecursiveCall(m, oj+14230)
	a = m.M
	if ok != 0 {
		goto bw
	}
	iU = m.T0[iT].(func(*base.Module, int32, int32, int32) int32)(m, aY, iS, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if iU != 0 {
		bf = iU
		goto aL
	}
	ol = m.Env.PyErr_Occurred(m)
	a = m.M
	if ol != 0 {
		goto bw
	}
	om = m.G1
	on = m.G24
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	m.Env.PyErr_SetString(m, oo, om+53211)
	a = m.M
bw:
	bf = 0
	goto aL
aO:
	if D == 0 {
		goto au
	}
	jo = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < jo {
		goto au
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = jp
	if jp != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
au:
	if C == 0 {
		goto av
	}
	jq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < jq {
		goto av
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = jr
	if jr != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
av:
	if E == 0 {
		goto aw
	}
	js = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < js {
		goto aw
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = jt
	if jt != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aw:
	ju = m.G5
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	if 1073741823 < jv {
		as = S
		aE = i
		aF = ju
		goto c
	}
	jw = m.G5
	*(*int32)(unsafe.Add(a, uint32(jw))) = jv + 1
	as = S
	aE = i
	aF = jw
	goto c
b0:
	i3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i3 == 0 {
		goto bx
	}
	ot = m.G20
	ou = *(*int32)(unsafe.Add(a, uint32(ot)))
	ov = m.Env.PyErr_GivenExceptionMatches(m, i3, ou)
	a = m.M
	if ov != 0 {
		goto d8
	}
	dU = S
	dV = aA
	cD = i
	dW = 194
	dX = C
	dY = D
	dZ = E
	goto B
bx:
	dL = Fn9245(m, dK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = dL
	if dL != 0 {
		aZ = dL
		goto b2
	}
	dU = S
	dV = aA
	cD = i
	dW = 194
	dX = C
	dY = D
	dZ = E
	goto B
d8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bx
b3:
	oz = m.Env.PyObject_GetAttr(m, aZ, i4)
	a = m.M
	ao = oz
	goto b4
b5:
	i7 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < i7 {
		goto by
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = i8
	if i8 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
by:
	i9 = 0
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = i9
	oA = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	oB = m.G32
	if oA == oB {
		goto d9
	}
	je = i + 4
	jf = i9
	bF = ao
	jg = -2147483647
ea:
	*(*int32)(unsafe.Add(a, uint32(i))) = jf
	oC = *(*int32)(unsafe.Add(a, uint32(aX)+28))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = oC
	oD = Fn9231(m, bF, je, jg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = oD
	ck = *(*int32)(unsafe.Add(a, uint32(i)+40))
	if ck == 0 {
		goto ax
	}
	jh = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < jh {
		goto ax
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = ji
	if ji != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
ax:
	jj = 0
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = jj
	jk = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < jk {
		goto bz
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = jl
	if jl != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
bz:
	cl = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if cl == 0 {
		k = S
		l = aA
		j = i
		n = jj
		o = i6
		p = C
		q = D
		r = E
		goto a
	}
	jm = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < jm {
		goto bA
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = jn
	if jn != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
bA:
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = 0
	goto aO
d9:
	cj = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = cj
	dM = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	ja = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < ja {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = ja + 1
eb:
	jb = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < jb {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = jb + 1
ec:
	jc = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < jc {
		goto bB
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = jd
	if jd != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bB:
	je = i
	jf = cj
	bF = dM
	jg = 2
	goto ea
bO:
	dO = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	jQ = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < jQ {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = jQ + 1
ed:
	bG = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	if bG != 0 {
		goto ee
	}
	dP = 0
bC:
	aq = dP
	ar = dO
	dQ = ap
	goto bP
ee:
	jR = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < jR {
		dP = bG
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = jR + 1
	dP = bG
	goto bC
m:
	kr = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	cy = *(*int32)(unsafe.Add(a, uint32(kr)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = dQ
	if cy == 0 {
		goto ay
	}
	ks = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < ks {
		goto ay
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = kt
	if kt != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
ay:
	if ar == 0 {
		goto az
	}
	ku = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ku {
		goto az
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = kv
	if kv != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
az:
	if aq == 0 {
		goto aA
	}
	kw = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < kw {
		goto aA
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = kx
	if kx != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aA:
	cz = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if cz == 0 {
		goto aB
	}
	ky = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < ky {
		goto aB
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = kz
	if kz != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
aB:
	kA = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = kA
	cA = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if cA == kA {
		goto aC
	}
	kB = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < kB {
		goto aC
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = kC
	if kC != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
aC:
	kD = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = kD
	cB = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if cB == kD {
		goto aD
	}
	kE = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < kE {
		goto aD
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = kF
	if kF != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
aD:
	kG = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = kG
	k = t
	l = aB
	j = d
	n = kG
	o = 194
	p = v
	q = w
	r = x
	goto a
bR:
	jV = m.Env.PyErr_Occurred(m)
	a = m.M
	if jV == 0 {
		goto bD
	}
	oK = m.G20
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	oM = m.Env.PyErr_GivenExceptionMatches(m, jV, oL)
	a = m.M
	if oM != 0 {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	goto m
bD:
	dS = Fn9245(m, dR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = dS
	if dS == 0 {
		goto m
	}
	a0 = dS
	goto bT
ef:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bD
bU:
	oQ = m.Env.PyObject_GetAttr(m, a0, jW)
	a = m.M
	ab = oQ
	goto bV
bW:
	cs = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	dT = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	j1 = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < j1 {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(dT))) = j1 + 1
eg:
	j2 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < j2 {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = j2 + 1
eh:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = cs
	j3 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < j3 {
		goto bE
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = j4
	if j4 != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bE:
	bg = dT
	bI = cs
	j5 = 2
	j6 = d
	goto bX
l:
	k9 = *(*int32)(unsafe.Add(a, uint32(z)+92))
	cI = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(k9))) = bi
	if cI == 0 {
		goto aE
	}
	la = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < la {
		goto aE
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = lb
	if lb != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
aE:
	if N == 0 {
		goto aF
	}
	lc = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < lc {
		goto aF
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ld
	if ld != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aF:
	if O == 0 {
		a2 = L
		bj = z
		ac = s
		bk = aC
		goto f
	}
	le = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < le {
		a2 = L
		bj = z
		ac = s
		bk = aC
		goto f
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = lf
	if lf != 0 {
		a2 = L
		bj = z
		ac = s
		bk = aC
		goto f
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	a2 = L
	bj = z
	ac = s
	bk = aC
	goto f
bK:
	oX = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	kS = *(*int32)(unsafe.Add(a, uint32(oX)+84))
	if kS&67108864 == 0 {
		goto ei
	}
	oY = Fn9398(m, a1, aD)
	a = m.M
	d4 = oY
bF:
	if d4 == 0 {
		goto l
	}
bG:
	kX = *(*int32)(unsafe.Add(a, uint32(z)+88))
	kY = 0
	*(*int32)(unsafe.Add(a, uint32(z)+88)) = kY
	if kX == kY {
		goto y
	}
	cG = kX
	goto bL
ei:
	oZ = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)+84))
	if -1 < o0 {
		goto r
	}
	if -1 < kS {
		goto r
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(a1)+84))
	if o1&1073741824 == 0 {
		goto r
	}
	o2 = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+87)))
	if o2&64 == 0 {
		goto r
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(a1)+172))
	if d1 == 0 {
		goto ej
	}
	kT = *(*int32)(unsafe.Add(a, uint32(d1)+8))
	if kT < 1 {
		goto l
	}
	d2 = d1 + 16
	kU = kT
ek:
	o3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	if o3 == aD {
		goto bG
	}
	kV = kU + -1
	if kV == 0 {
		goto l
	}
	d2 = d2 + 4
	kU = kV
	goto ek
r:
	o5 = m.Env.PyErr_GivenExceptionMatches(m, a1, aD)
	a = m.M
	d4 = o5
	goto bF
ej:
	d3 = a1
el:
	if d3 == 0 {
		goto em
	}
	kW = *(*int32)(unsafe.Add(a, uint32(d3)+128))
	if kW != aD {
		d3 = kW
		goto el
	}
	goto bG
em:
	o4 = m.G23
	d4 = base.B2i32(aD == o4)
	goto bF
}
func Fn10284(m *base.Module, l0 int32) int32 {
	a := m.M
	var ad, k8, b, eB, k9, da, la, bl, eC, eD, lb, lc, ld, eE, ae, le int32
	var eF, lf, eG, lg, lh, P, eH, eI, eJ, li, eK, lj, eL, lk, ll, aS int32
	var lm, ln, cb, cc, eM, eN, eO, eP, bm, eQ, eR, aT, eS, Q, eT, eU int32
	var eV, eW, eX, eY, eZ, lo, lp, lq, lr, e0, e1, cd, e2, e3, e4, e5 int32
	var ls, e6, lt, e7, lu, lv, ap, db, ce, lw, bn, e8, lx, ly, lz, dc int32
	var dd, de, df, bo, e9, lA, fa, lB, fb, lC, lD, N, fc, fd, fe, lE int32
	var lF, aU, ff, dg, fg, fh, fi, O, lG, lH, cf, fj, fk, fl, fm, B int32
	var lI, fn, lJ, fo, lK, lL, cg, fp, lM, fq, lN, fr, lO, lP, K, fs int32
	var ft, fu, lQ, lR, dh, di, fv, dj, fw, fx, fy, dk, dl, bp, af, ch int32
	var fz, lS, lT, e, fA, fB, fC, fD, d, fE, lU, fF, lV, fG, lW, fH int32
	var lX, lY, w, bq, ci, lZ, fI, l1, l2, l3, fJ, l4, l5, fK, l6, fL int32
	var fM, fN, fO, aC, fP, fQ, l7, l8, dm, dn, fR, fS, l9, cj, ck, br int32
	var do, dp, C, fT, fU, fV, fW, dq, aD, f, l, r, x, cl, ma, y int32
	var fX, fY, z, fZ, f0, f1, f2, mb, mc, A, f3, f4, cm, f5, f6, md int32
	var me, f7, dr, f8, f9, ga, mf, mg, mh, gb, mi, mj, aV, gc, mk, ml int32
	var ds, cn, gd, ge, gf, gg, gh, gi, gj, gk, mm, gl, mn, gm, mo, mp int32
	var aE, gn, mq, gp, mr, gq, ms, mt, aF, mu, aG, gr, mv, mw, j, gs int32
	var gt, gu, gv, gw, gx, gy, gz, gA, mx, my, h, gB, gC, mz, mA, gD int32
	var gE, co, gF, mB, dt, cp, gG, mC, gH, du, gI, gJ, bs, mD, mE, mF int32
	var mG, dv, gK, gL, mH, mI, mJ, cq, gM, cr, gN, dw, gO, gP, gQ, gR int32
	var dx, bt, bu, bv, gS, gT, E, gU, gV, mK, mL, cs, dy, gW, mM, ct int32
	var dz, mN, gX, mO, mP, gY, gZ, i, c, g, bw, bx, mQ, mR, R, mS int32
	var g0, mT, g1, mU, mV, aH, mW, g2, mX, g3, mY, mZ, aI, m0, m1, aW int32
	var by, g4, g5, dA, dB, g6, g7, cu, cv, aJ, bz, g8, aK, g9, ha, hb int32
	var hc, hd, he, hf, m2, hg, m3, hh, m4, m5, hi, hj, hk, hl, m6, hm int32
	var m7, hn, m8, m9, aL, ho, hp, na, nb, hq, hr, hs, nc, ht, nd, hu int32
	var ne, nf, F, cw, cx, hv, ng, nh, hw, hx, hy, cy, ni, hz, nj, dC int32
	var cz, cA, cB, hA, G, bA, cC, aq, ag, nk, nl, hB, nm, dD, hC, dE int32
	var hD, hE, dF, dG, hF, hG, nn, no, np, hH, hI, ah, cD, hJ, nq, dH int32
	var bB, nr, ns, bC, hK, hL, nt, nu, hM, cE, hN, hO, hP, hQ, k, cF int32
	var cG, nv, nw, ar, nx, hR, ny, hS, nz, nA, ai, hT, hU, nB, hV, nC int32
	var hW, nD, nE, aM, hX, hY, hZ, h0, h1, h2, h3, bD, nF, nG, cH, h4 int32
	var h5, dI, nH, h6, nI, nJ, nK, nL, nM, nN, nO, nP, nQ, nR, nS, cI int32
	var h7, bE, nT, nU, cJ, h8, h9, ia, ib, ic, id, L, nV, ie, nW, ig int32
	var nX, nY, aN, as, cK, H, ih, ii, dJ, nZ, dK, ij, ik, n0, n1, n2 int32
	var n3, n4, n5, n6, n7, n8, n9, oa, bF, ob, cL, dL, il, im, oc, od int32
	var in, oe, of, io, ip, iq, ir, is, it, iu, iv, dM, iw, ix, cM, cN int32
	var og, oh, bG, iy, iz, iA, aX, iB, iC, dN, dO, dP, dQ, at, au, av int32
	var iD, dR, dS, dT, iE, dU, dV, cO, iF, iG, dW, oi, oj, ok, ol, om int32
	var dX, dY, bH, bI, iH, iI, iJ, dZ, s, t, u, n, o, p, q, v int32
	var bJ, aw, on, oo, iK, bK, op, oq, cP, iL, iM, or, os, ot, ou, ov int32
	var ow, aO, ox, oy, oz, oA, aY, oB, oC, iN, iO, iP, iQ, iR, bL, D int32
	var iS, iT, iU, iV, d0, iW, oD, d1, oE, bM, iX, iY, oF, oG, oH, iZ int32
	var aj, oI, oJ, cQ, d2, i0, i1, i2, i3, bN, i4, i5, i6, i7, oK, cR int32
	var i8, i9, ja, jb, cS, ak, jc, oL, oM, oN, oO, jd, je, jf, jg, jh int32
	var ji, oP, bO, jj, oQ, oR, oS, d3, jk, oT, d4, oU, bP, jl, jm, oV int32
	var oW, oX, jn, al, oY, oZ, d5, d6, jo, jp, jq, jr, bQ, aZ, js, jt int32
	var ju, o0, jv, jw, jx, jy, bR, am, jz, o1, o2, o3, o4, jA, jB, jC int32
	var jD, jE, jF, jG, o5, aP, cT, o6, o7, o8, jH, a0, o9, pa, a1, d7 int32
	var jI, jJ, d8, pb, pc, a2, jK, jL, jM, a3, jN, jO, ax, jP, jQ, pd int32
	var pe, an, jR, jS, jT, cU, jU, pf, pg, jV, jW, d9, ea, eb, ec, ed int32
	var ee, ef, ao, eg, bS, eh, ei, ej, ek, el, em, jX, jY, jZ, j0, j1 int32
	var j2, j3, j4, j5, j6, cV, j7, j8, j9, ka, bT, bU, ph, pi, bV, kb int32
	var kc, cW, pj, pk, a4, kd, ke, a5, kf, kg, bW, a6, bX, bY, kh, ki int32
	var kj, kk, kl, km, kn, ko, kp, kq, kr, ks, kt, a7, a8, cX, cY, cZ int32
	var c0, c1, c2, c3, c4, c5, c6, en, bZ, ku, kv, b0, pl, pm, b1, kw int32
	var kx, a9, pn, po, b2, ky, kz, kA, ba, kB, kC, aQ, aR, kD, ay, az int32
	var aA, aB, c7, b3, b4, b5, b6, b7, b8, b9, ca, eo, ep, eq, er, es int32
	var et, eu, ev, ew, ex, ey, ez, kE, I, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, J, c8, kF, kG, kH, kI, c9, kJ, kK, kL, kM, kN int32
	var eA, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, kO, kP, kQ, kR, kS int32
	var kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6, k7 int32
	_, _, _, _ = l3, mG, mJ, om
	ad = 0
	k8 = m.G0
	b = k8 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	eB = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[107])))
	da = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[108])))
	la = *(*int32)(unsafe.Add(a, uint32(da)+12))
	bl = m.Env.X_PyDict_GetItem_KnownHash(m, k9, da, la)
	a = m.M
	if bl == ad {
		goto bx
	}
	eC = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < eC {
		ae = bl
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = eC + 1
	ae = bl
Y:
	le = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[109])))
	lf = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(lf)+72))
	if eG == 0 {
		goto by
	}
	lg = m.T0[eG].(func(*base.Module, int32, int32) int32)(m, ae, eF)
	a = m.M
	P = lg
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = P
	eH = 1006
	if P != 0 {
		goto bA
	}
	dd = ae
	de = eH
	df = 0
Z:
	bo = 0
	jZ = dd
	j0 = bo
	j1 = de
	j2 = df
	j3 = bo
	j4 = bo
	j5 = bo
	j6 = bo
bB:
	kh = jZ
	ki = j0
	kj = j1
	kk = j2
	kl = j3
	km = j4
	kn = j5
	ko = j6
	kp = 0
bC:
	cX = kh
	cY = ki
	cZ = kj
	c0 = kk
	c1 = kl
	c2 = km
	c3 = 0
	c4 = kn
	c5 = ko
	c6 = kp
n:
	en = 0
	I = cX
	S = cY
	T = cZ
	U = c0
	V = c1
	W = c2
	X = c3
	Y = c4
	Z = c5
	aa = c6
	ab = en
	ac = en
	J = en
b:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if c8 == 0 {
		goto o
	}
	kF = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < kF {
		goto o
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = kG
	if kG != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
o:
	if I == 0 {
		goto p
	}
	kH = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < kH {
		goto p
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = kI
	if kI != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
p:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if c9 == 0 {
		goto q
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < kJ {
		goto q
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = kK
	if kK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
q:
	if J == 0 {
		goto r
	}
	kL = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < kL {
		goto r
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = kM
	if kM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
r:
	kN = m.G1
	Fn10062(m, kN+53382, T, kN+1036)
	a = m.M
	eA = 0
	bb = S
	bc = U
	bd = V
	be = W
	bf = X
	bg = Y
	bh = Z
	bi = aa
	bj = ab
	bk = ac
aa:
	if bc == 0 {
		goto s
	}
	kO = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < kO {
		goto s
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = kP
	if kP != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
s:
	if bb == 0 {
		goto t
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < kQ {
		goto t
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = kR
	if kR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
t:
	if bd == 0 {
		goto u
	}
	kS = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < kS {
		goto u
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = kT
	if kT != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
u:
	if bh == 0 {
		goto v
	}
	kU = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < kU {
		goto v
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = kV
	if kV != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
v:
	if bg == 0 {
		goto w
	}
	kW = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < kW {
		goto w
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = kX
	if kX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
w:
	if be == 0 {
		goto x
	}
	kY = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < kY {
		goto x
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = kZ
	if kZ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
x:
	if bi == 0 {
		goto y
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < k0 {
		goto y
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = k1
	if k1 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
y:
	if bf == 0 {
		goto z
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < k2 {
		goto z
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = k3
	if k3 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
z:
	if bj == 0 {
		goto A
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < k4 {
		goto A
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = k5
	if k5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
A:
	if bk == 0 {
		goto B
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < k6 {
		goto B
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = k7
	if k7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
B:
	m.G0 = b + 128
	return eA
C:
	kE = 0
	I = kE
	S = ep
	T = eq
	U = er
	V = es
	W = et
	X = eu
	Y = ev
	Z = ew
	aa = ex
	ab = ey
	ac = ez
	J = kE
	goto b
g:
	eo = 0
	ep = b3
	eq = b4
	er = b5
	es = b6
	et = b7
	eu = eo
	ev = b8
	ew = b9
	ex = ca
	ey = eo
	ez = eo
	goto C
c:
	c7 = 0
	b3 = ay
	b4 = az
	b5 = aA
	b6 = aB
	b7 = c7
	b8 = c7
	b9 = c7
	ca = c7
	goto g
e:
	kD = 0
	ay = kD
	az = aQ
	aA = aR
	aB = kD
	goto c
ab:
	aQ = 1006
	aR = 0
	goto e
bx:
	eD = m.Env.PyErr_Occurred(m)
	a = m.M
	if eD == 0 {
		goto bD
	}
	lb = m.G20
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	ld = m.Env.PyErr_GivenExceptionMatches(m, eD, lc)
	a = m.M
	if ld == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bD:
	eE = Fn10065(m, da)
	a = m.M
	if eE == 0 {
		goto ab
	}
	ae = eE
	goto Y
by:
	lh = m.Env.PyObject_GetAttr(m, ae, eF)
	a = m.M
	P = lh
	goto bz
ac:
	aQ = eH
	aR = 0
	goto e
ad:
	ku = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ku {
		goto ae
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = kv
	if kv != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ae:
	b0 = 1007
	pl = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[110])))
	b1 = m.Env.PyUnicode_Concat(m, pm, bZ)
	a = m.M
	if b1 == 0 {
		aQ = b0
		aR = ce
		goto e
	}
	kw = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < kw {
		goto af
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = kx
	if kx != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
af:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b1
	pn = m.G34
	po = *(*int32)(unsafe.Add(a, uint32(pn)))
	b2 = Fn10046(m, po, b+100, -2147483647, a9)
	a = m.M
	Fn10029(m, a9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a9
	ky = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ky {
		goto ag
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = kz
	if kz != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
ag:
	if b2 != 0 {
		goto bE
	}
	kA = 0
	ay = kA
	az = b0
	aA = kA
	aB = a9
	goto c
f:
	cX = C
	cY = d
	cZ = a7
	c0 = e
	c1 = y
	c2 = D
	c3 = a8
	c4 = A
	c5 = z
	c6 = 0
	goto n
ah:
	a7 = 1017
	a8 = cm
	goto f
ai:
	kt = 0
	I = C
	S = d
	T = 1017
	U = e
	V = y
	W = D
	X = kq
	Y = A
	Z = z
	aa = kr
	ab = ks
	ac = kt
	J = kt
	goto b
h:
	kh = C
	ki = d
	kj = bX
	kk = e
	kl = y
	km = D
	kn = A
	ko = z
	kp = bY
	goto bC
i:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a6
	bX = bW
	bY = a6
	goto h
aj:
	bU = 1018
	ph = m.G1
	pi = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[111])))
	bV = m.Env.PyUnicode_Concat(m, pi, bT)
	a = m.M
	if bV == 0 {
		a7 = bU
		a8 = cS
		goto f
	}
	kb = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < kb {
		goto ak
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = kc
	if kc != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
ak:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bV
	pj = m.G34
	pk = *(*int32)(unsafe.Add(a, uint32(pj)))
	a4 = Fn10046(m, pk, b+100, -2147483647, cW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a4
	kd = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < kd {
		goto al
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = ke
	if ke != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
al:
	if a4 == 0 {
		bX = bU
		bY = cW
		goto h
	}
	a5 = 0
	Fn10099(m, a4, a5, a5, a5)
	a = m.M
	kf = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < kf {
		bW = bU
		a6 = a5
		goto i
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = kg
	if kg != 0 {
		bW = bU
		a6 = a5
		goto i
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	bW = bU
	a6 = a5
	goto i
am:
	a7 = 1019
	a8 = cS
	goto f
an:
	ka = 0
	I = C
	S = d
	T = 1019
	U = e
	V = y
	W = D
	X = j7
	Y = A
	Z = z
	aa = j8
	ab = j9
	ac = ka
	J = ka
	goto b
D:
	cV = 0
	I = C
	S = d
	T = 1021
	U = e
	V = y
	W = D
	X = bR
	Y = A
	Z = z
	aa = cV
	ab = cV
	ac = cV
	J = cV
	goto b
E:
	jX = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < jX {
		goto ao
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = jY
	if jY != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
ao:
	jZ = eg
	j0 = 0
	j1 = eh
	j2 = ei
	j3 = ej
	j4 = ek
	j5 = el
	j6 = em
	goto bB
ap:
	ao = 0
	if d9 == ao {
		I = ao
		S = ao
		T = ea
		U = eb
		V = ec
		W = ed
		X = ao
		Y = ee
		Z = ef
		aa = ao
		ab = ao
		ac = ao
		J = ao
		goto b
	}
	eg = ao
	bS = d9
	eh = ea
	ei = eb
	ej = ec
	ek = ed
	el = ee
	em = ef
	goto E
bF:
	e9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < e9 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e9 + 1
bG:
	lA = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[112])))
	lB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(lB)+72))
	if fb == 0 {
		goto bH
	}
	lC = m.T0[fb].(func(*base.Module, int32, int32) int32)(m, l0, fa)
	a = m.M
	N = lC
bI:
	fc = 1010
	if N == 0 {
		goto bJ
	}
	fd = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fd {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = fd + 1
bK:
	fe = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lE
	lF = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = N
	aU = m.Env.PyObject_VectorcallMethod(m, lF, b+96, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aU
	ff = *(*int32)(unsafe.Add(a, uint32(N)))
	if ff < 1073741824 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
F:
	if aU != 0 {
		goto bM
	}
bJ:
	O = 0
	I = l0
	S = O
	T = fc
	U = O
	V = O
	W = O
	X = O
	Y = O
	Z = O
	aa = O
	ab = O
	ac = O
	J = O
	goto b
bA:
	eI = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eI {
		goto aq
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eJ
	if eJ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aq:
	li = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[112])))
	lj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(lj)+72))
	if eL == 0 {
		goto bN
	}
	lk = m.T0[eL].(func(*base.Module, int32, int32) int32)(m, l0, eK)
	a = m.M
	aS = lk
bO:
	if aS == 0 {
		goto ac
	}
	lm = *(*int32)(unsafe.Add(a, uint32(P)+4))
	ln = m.G32
	if lm == ln {
		goto bP
	}
	bm = P
	eQ = b + 100
	eR = -2147483647
	aT = 0
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aT
	eS = 0
	Q = Fn10046(m, bm, eQ, eR, eS)
	a = m.M
	if aT == eS {
		goto G
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eT {
		goto G
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eU
	if eU != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	eV = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eV {
		goto ar
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eW
	if eW != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ar:
	eX = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < eX {
		goto as
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = eY
	if eY != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
as:
	eZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eZ
	if Q == eZ {
		goto ac
	}
	lo = m.G26
	if Q == lo {
		goto at
	}
	lp = m.G14
	if Q == lp {
		goto at
	}
	lq = m.G5
	if Q != lq {
		goto bR
	}
at:
	lr = m.G26
	e2 = base.B2i32(Q == lr)
bS:
	e3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < e3 {
		goto au
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = e4
	if e4 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
au:
	if e2 == 0 {
		goto bF
	}
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e5
	ls = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[112])))
	lt = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(lt)+72))
	if e7 == e5 {
		goto bT
	}
	lu = m.T0[e7].(func(*base.Module, int32, int32) int32)(m, l0, e6)
	a = m.M
	ap = lu
bU:
	db = 1008
	ce = 0
	if ap == ce {
		aQ = db
		aR = ce
		goto e
	}
	lw = m.G1
	bn = m.Env.PyObject_Repr(m, ap)
	a = m.M
	if bn != 0 {
		goto bV
	}
	e8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e8
	dd = ap
	de = db
	df = e8
	goto Z
bN:
	ll = m.Env.PyObject_GetAttr(m, l0, eK)
	a = m.M
	aS = ll
	goto bO
bP:
	cb = *(*int32)(unsafe.Add(a, uint32(P)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(P)+8))
	eM = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < eM {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = eM + 1
bW:
	eN = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < eN {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = eN + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cc
	eO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eO {
		goto av
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eP
	if eP != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
av:
	bm = cc
	eQ = b + 96
	eR = 2
	aT = cb
	goto bQ
bR:
	e0 = 0
	e1 = m.Env.PyObject_IsTrue(m, Q)
	a = m.M
	if e0 <= e1 {
		e2 = e1
		goto bS
	}
	cd = 0
	d9 = Q
	ea = 1006
	eb = cd
	ec = cd
	ed = e0
	ee = cd
	ef = cd
	goto ap
bT:
	lv = m.Env.PyObject_GetAttr(m, l0, e6)
	a = m.M
	ap = lv
	goto bU
bV:
	lx = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[115])))
	ly = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	lz = m.G33
	if ly == lz {
		*(*int32)(unsafe.Add(a, uint32(b)+124)) = bn
		bZ = bn
		goto ad
	}
	dc = Fn10165(m, bn, lx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dc
	if dc != 0 {
		bZ = dc
		goto ad
	}
	dd = ap
	de = db
	df = ce
	goto Z
bH:
	lD = m.Env.PyObject_GetAttr(m, l0, fa)
	a = m.M
	N = lD
	goto bI
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aU
	lG = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l0
	cf = m.Env.PyObject_VectorcallMethod(m, lH, b+96, int32(-2147483646), int32(0))
	a = m.M
	fj = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fj {
		goto aw
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = fk
	if fk != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aw:
	fl = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fl {
		goto ax
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fm
	if fm != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
ax:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = B
	if cf == B {
		I = B
		S = B
		T = fc
		U = B
		V = B
		W = B
		X = B
		Y = B
		Z = B
		aa = B
		ab = B
		ac = B
		J = B
		goto b
	}
	lI = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[117])))
	lJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(lJ)+72))
	if fo == 0 {
		goto bY
	}
	lK = m.T0[fo].(func(*base.Module, int32, int32) int32)(m, l0, fn)
	a = m.M
	cg = lK
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cg
	fp = 0
	if cg != 0 {
		goto b0
	}
	dk = 1011
	dl = fp
ay:
	bp = 0
	eg = bp
	bS = cf
	eh = dk
	ei = dl
	ej = bp
	ek = bp
	el = bp
	em = bp
	goto E
bL:
	dg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dg
	if dg == 0 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	fh = dg
b2:
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fi
	if fi != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto F
b1:
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	fg = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fg {
		goto F
	}
	fh = fg
	goto b2
bY:
	lL = m.Env.PyObject_GetAttr(m, l0, fn)
	a = m.M
	cg = lL
	goto bZ
b3:
	af = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = af
	if af != 0 {
		goto b4
	}
	ch = 0
	eg = di
	bS = cf
	eh = 1010
	ei = dh
	ej = ch
	ek = ch
	el = ch
	em = ch
	goto E
b0:
	lM = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[118])))
	lN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(lN)+72))
	if fr == 0 {
		goto b5
	}
	lO = m.T0[fr].(func(*base.Module, int32, int32) int32)(m, l0, fq)
	a = m.M
	K = lO
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = K
	fs = 1012
	if K == 0 {
		dk = fs
		dl = fp
		goto ay
	}
	ft = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ft {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ft + 1
b7:
	fu = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lQ
	lR = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	dh = 0
	di = m.Env.PyObject_VectorcallMethod(m, lR, b+96, int32(-2147483646), dh)
	a = m.M
	fv = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fv {
		goto H
	}
	dj = fv + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dj
	if dj != 0 {
		fx = dj
		goto b8
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	fw = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fw {
		goto H
	}
	fx = fw
b8:
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fy
	if fy != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if di != 0 {
		goto b3
	}
	dk = fs
	dl = dh
	goto ay
b5:
	lP = m.Env.PyObject_GetAttr(m, l0, fq)
	a = m.M
	K = lP
	goto b6
b4:
	*(*int32)(unsafe.Add(a, uint32(af)+24)) = di
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = cg
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = cf
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fz
	lS = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[120])))
	e = m.Env.PyNumber_Remainder(m, lT, af)
	a = m.M
	if e == 0 {
		fA = 0
		ay = fz
		az = 1009
		aA = fA
		aB = fA
		goto c
	}
	fB = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fB {
		goto az
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fC
	if fC != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
az:
	fD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fD
	d = m.Env.PyList_New(m, int32(1))
	a = m.M
	if d == 0 {
		ay = 0
		az = 1013
		aA = e
		aB = fD
		goto c
	}
	fE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fE {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fE + 1
b9:
	lU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(lU))) = e
	fF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fF
	lV = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[121])))
	lW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fH = *(*int32)(unsafe.Add(a, uint32(lW)+72))
	if fH == fF {
		goto ca
	}
	lX = m.T0[fH].(func(*base.Module, int32, int32) int32)(m, l0, fG)
	a = m.M
	w = lX
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = w
	bq = 1014
	ci = 0
	if w == ci {
		ay = d
		az = bq
		aA = e
		aB = ci
		goto c
	}
	lZ = m.G5
	if w != lZ {
		goto cc
	}
	fI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = fI + 21364
	l1 = m.G4
	l2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	l3 = m.Env.PyErr_Format(m, l2, fI+107182, b)
	a = m.M
	ay = d
	az = bq
	aA = e
	aB = ci
	goto c
ca:
	lY = m.Env.PyObject_GetAttr(m, l0, fG)
	a = m.M
	w = lY
	goto cb
cc:
	fJ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	l4 = m.G9
	l5 = m.G1
	if fJ == l4 {
		goto cd
	}
	fK = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[122])))
	l6 = m.G10
	if fJ != l6 {
		goto ce
	}
cd:
	fL = m.Env.PyDict_Size(m, w)
	a = m.M
	fM = *(*int32)(unsafe.Add(a, uint32(w)))
	if fM <= 1073741823 {
		goto cf
	}
	br = w
	do = fL
	dp = 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = br
	if br == 0 {
		ay = d
		az = bq
		aA = e
		aB = ci
		goto c
	}
	C = br
	fT = do
	fU = dp
cg:
	fV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fV {
		goto aB
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fW
	if fW != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aB:
	dq = b + 100
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aD
	f = aD
	l = aD
	r = aD
	x = aD
ch:
	cl = 0
	ma = Fn10045(m, C, fT, b+116, b+120, b+124, fU)
	a = m.M
	switch ma + 1 {
	case 0:
		I = C
		S = d
		T = bq
		U = e
		V = f
		W = l
		X = cl
		Y = r
		Z = x
		aa = aD
		ab = cl
		ac = cl
		J = cl
		goto b
	case 1:
		goto ci
	default:
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if f == 0 {
		goto I
	}
	fX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fX {
		goto I
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fY
	if fY != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	z = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if x == 0 {
		goto J
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fZ {
		goto J
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = f0
	if f0 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
J:
	f1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < f1 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = f1 + 1
cj:
	f2 = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mb
	mc = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = y
	A = m.Env.PyObject_VectorcallMethod(m, mc, b+96, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = A
	f3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < f3 {
		goto aC
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = f4
	if f4 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aC:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cm
	if A != 0 {
		goto ck
	}
	cX = C
	cY = d
	cZ = 1015
	c0 = e
	c1 = y
	c2 = l
	c3 = cm
	c4 = r
	c5 = z
	c6 = 0
	goto n
aD:
	C = aC
	fT = 0
	fU = fO
	goto cg
ce:
	if fK == 0 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = w
	fO = 0
	aC = m.Env.PyObject_VectorcallMethod(m, fK, b+96, int32(-2147483647), fO)
	a = m.M
	if aC != 0 {
		goto cm
	}
	fP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fP
	ay = d
	az = bq
	aA = e
	aB = fP
	goto c
cf:
	fN = 1
	*(*int32)(unsafe.Add(a, uint32(w))) = fM + fN
	br = w
	do = fL
	dp = fN
	goto aA
j:
	br = cj
	do = ck
	dp = 0
	goto aA
cl:
	l9 = m.Env.PyObject_GetIter(m, w)
	a = m.M
	cj = l9
	ck = 0
	goto j
cm:
	fQ = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	l7 = m.G13
	if fQ == l7 {
		goto aD
	}
	l8 = m.G11
	if fQ == l8 {
		goto aD
	}
	dm = m.Env.PyObject_GetIter(m, aC)
	a = m.M
	dn = 0
	fR = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fR {
		cj = dm
		ck = dn
		goto j
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fS
	if fS != 0 {
		cj = dm
		ck = dn
		goto j
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	cj = dm
	ck = dn
	goto j
K:
	oI = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	oJ = m.G32
	if oI == oJ {
		goto cn
	}
	bN = aj
	i4 = 0
	i5 = -2147483647
	i6 = dq
co:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i4
	i7 = 0
	oK = Fn10046(m, bN, i6, i5, i7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = oK
	cR = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if cR == i7 {
		goto L
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < i8 {
		goto L
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = i9
	if i9 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	ja = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < ja {
		goto aE
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = jb
	if jb != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
aE:
	cS = 0
	ak = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ak != 0 {
		goto cp
	}
	jc = 0
	kq = cS
	kr = jc
	ks = jc
	goto ai
cq:
	iY = m.Env.PyErr_Occurred(m)
	a = m.M
	if iY == 0 {
		goto cr
	}
	oF = m.G20
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	oH = m.Env.PyErr_GivenExceptionMatches(m, iY, oG)
	a = m.M
	if oH == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cr:
	iZ = Fn10065(m, d1)
	a = m.M
	if iZ == 0 {
		goto ah
	}
	aj = iZ
	goto K
aF:
	cX = C
	cY = d
	cZ = 1016
	c0 = e
	c1 = y
	c2 = l
	c3 = cm
	c4 = A
	c5 = z
	c6 = 0
	goto n
aG:
	D = m.Env.PyUnicode_AsLatin1String(m, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = D
	if D == 0 {
		goto aF
	}
	iS = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < iS {
		goto aH
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = iT
	if iT != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
aH:
	if l == 0 {
		goto M
	}
	iU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < iU {
		goto M
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = iV
	if iV != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
M:
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d0
	iW = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[107])))
	d1 = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[124])))
	oE = *(*int32)(unsafe.Add(a, uint32(d1)+12))
	bM = m.Env.X_PyDict_GetItem_KnownHash(m, oD, d1, oE)
	a = m.M
	if bM == d0 {
		goto cq
	}
	iX = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < iX {
		aj = bM
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = iX + 1
	aj = bM
	goto K
ci:
	f8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < f8 {
		goto aI
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = f9
	if f9 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aI:
	ga = 0
	mf = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[125])))
	mh = Fn10181(m, d, mg)
	a = m.M
	if mh != -1 {
		goto cs
	}
	b3 = d
	b4 = 1022
	b5 = e
	b6 = f
	b7 = l
	b8 = r
	b9 = x
	ca = ga
	goto g
ck:
	if r == 0 {
		goto N
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < f5 {
		goto N
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = f6
	if f6 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
N:
	md = *(*int32)(unsafe.Add(a, uint32(z)+4))
	me = m.G33
	if md != me {
		goto ct
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < f7 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = f7 + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = z
	bL = z
	goto aG
ct:
	dr = m.Env.PyObject_Str(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dr
	if dr != 0 {
		bL = dr
		goto aG
	}
	goto aF
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l0
	gb = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gb {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = gb + 1
cv:
	mi = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[126])))
	aV = m.Env.PyBytes_Join(m, mj, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aV
	gc = 1026
	if aV == 0 {
		b3 = d
		b4 = gc
		b5 = e
		b6 = f
		b7 = l
		b8 = r
		b9 = x
		ca = ga
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l0
	mk = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aV
	ds = 0
	cn = m.Env.PyObject_VectorcallMethod(m, ml, b+96, int32(-2147483646), ds)
	a = m.M
	Fn10029(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ds
	gd = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gd {
		goto aJ
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ge
	if ge != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aJ:
	gf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gf
	if cn == gf {
		b3 = d
		b4 = gc
		b5 = e
		b6 = f
		b7 = l
		b8 = r
		b9 = x
		ca = ds
		goto g
	}
	gg = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < gg {
		goto aK
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = gh
	if gh != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
aK:
	gi = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gi {
		goto aL
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gj
	if gj != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l0
	gk = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gk {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = gk + 1
cw:
	mm = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[128])))
	mn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gm = *(*int32)(unsafe.Add(a, uint32(mn)+72))
	if gm == 0 {
		goto cx
	}
	mo = m.T0[gm].(func(*base.Module, int32, int32) int32)(m, l0, gl)
	a = m.M
	aE = mo
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aE
	gn = 0
	if aE == gn {
		goto aM
	}
	mq = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[129])))
	mr = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(mr)+72))
	if gq == 0 {
		goto cz
	}
	ms = m.T0[gq].(func(*base.Module, int32, int32) int32)(m, l0, gp)
	a = m.M
	aF = ms
cA:
	if aF == 0 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l0
	mu = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[130])))
	if aG == 0 {
		gy = aF
		goto cB
	}
	gr = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gr {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = gr + 1
cC:
	mv = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[131])))
	j = m.Env.PyObject_VectorcallMethod(m, mw, b+96, int32(-2147483646), aG)
	a = m.M
	Fn10029(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	gs = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gs {
		goto aN
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gt
	if gt != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	gu = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < gu {
		goto aO
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = gv
	if gv != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aO:
	gw = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gw {
		goto aP
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = gx
	if gx != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aP:
	if j != 0 {
		goto cD
	}
	gy = 0
cB:
	d9 = gy
	ea = 1029
	eb = e
	ec = f
	ed = l
	ee = r
	ef = x
	goto ap
cx:
	mp = m.Env.PyObject_GetAttr(m, l0, gl)
	a = m.M
	aE = mp
	goto cy
aM:
	b3 = gn
	b4 = 1029
	b5 = e
	b6 = f
	b7 = l
	b8 = r
	b9 = x
	ca = 0
	goto g
cz:
	mt = m.Env.PyObject_GetAttr(m, l0, gp)
	a = m.M
	aF = mt
	goto cA
cD:
	gz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gz {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = gz + 1
cE:
	gA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gA
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j
	mx = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[132])))
	h = m.Env.PyObject_VectorcallMethod(m, my, b+96, int32(-2147483647), gA)
	a = m.M
	Fn10029(m, j)
	a = m.M
	if h != 0 {
		goto cF
	}
	gB = 0
	bH = gB
	bI = gB
k:
	iH = bH
	iI = 0
	iJ = bI
cG:
	dZ = 0
	s = iH
	t = iI
	u = 1031
	n = f
	o = dZ
	p = dZ
	q = dZ
	v = iJ
a:
	bJ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aw
	Fn10029(m, t)
	a = m.M
	on = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn10029(m, on)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aw
	Fn10029(m, s)
	a = m.M
	oo = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn10029(m, oo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aw
	Fn10029(m, v)
	a = m.M
	Fn10173(m, bJ, b+80, b+76, b+72)
	a = m.M
	Fn10164(m, bJ, b+92, b+88, b+84)
	a = m.M
	iK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < iK {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = iK + 1
cH:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	op = m.G1
	oq = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[133])))
	cP = m.Env.PyObject_VectorcallMethod(m, oq, b+64, int32(-2147483647), bK)
	a = m.M
	Fn10029(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bK
	if cP == bK {
		goto cI
	}
	iL = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < iL {
		goto aQ
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = iM
	if iM != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
aQ:
	or = *(*int32)(unsafe.Add(a, uint32(b)+80))
	os = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ot = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn10061(m, bJ, or, os, ot)
	a = m.M
	ou = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ov = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ow = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn10075(m, bJ, ou, ov, ow)
	a = m.M
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aO
	ep = aO
	eq = u
	er = e
	es = n
	et = l
	eu = o
	ev = r
	ew = x
	ex = j
	ey = p
	ez = q
	goto C
aR:
	ep = iN
	eq = 1044
	er = e
	es = iO
	et = l
	eu = iP
	ev = r
	ew = x
	ex = j
	ey = iQ
	ez = iR
	goto C
cF:
	gC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	mz = m.G13
	if gC == mz {
		goto cJ
	}
	mA = m.G11
	if gC != mA {
		goto cK
	}
	gD = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if gD != 3 {
		bs = gD
		goto aS
	}
	gE = *(*int32)(unsafe.Add(a, uint32(h)+12))
	co = *(*int32)(unsafe.Add(a, uint32(gE)))
	gF = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < gF {
		dt = gE
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = gF + 1
	mB = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dt = mB
cL:
	cp = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < gG {
		gH = dt
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = gG + 1
	mC = *(*int32)(unsafe.Add(a, uint32(h)+12))
	gH = mC
cM:
	du = *(*int32)(unsafe.Add(a, uint32(gH)+8))
	gI = *(*int32)(unsafe.Add(a, uint32(du)))
	if gI <= 1073741823 {
		gP = gI
		gQ = co
		gR = cp
		dx = du
		goto aT
	}
	bt = co
	bu = cp
	bv = du
aU:
	gS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gS {
		i = bt
		c = bu
		g = bv
		goto O
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gT
	if gT != 0 {
		i = bt
		c = bu
		g = bv
		goto O
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	i = bt
	c = bu
	g = bv
O:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bw
	bx = 1033
	mQ = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[134])))
	R = Fn10043(m, mR)
	a = m.M
	if R == bw {
		dR = bw
		dS = bx
		dT = f
		goto P
	}
	mS = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[135])))
	mT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(mT)+72))
	if g1 == 0 {
		goto cN
	}
	mU = m.T0[g1].(func(*base.Module, int32, int32) int32)(m, j, g0)
	a = m.M
	aH = mU
cO:
	if aH != 0 {
		goto cP
	}
	s = bw
	t = R
	u = bx
	n = f
	o = i
	p = c
	q = g
	v = 0
	goto a
Q:
	iH = dX
	iI = dY
	iJ = dy
	goto cG
R:
	iF = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < iF {
		goto aV
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = iG
	if iG != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aV:
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dW
	oi = Fn10066(m)
	a = m.M
	if oi != 0 {
		dX = dW
		dY = cO
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dV
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dU
	oj = m.G1
	ok = m.G34
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	om = m.Env.PyErr_Format(m, ol, oj+55781, b+48)
	a = m.M
	dX = dW
	dY = cO
	goto Q
cK:
	E = m.Env.PyObject_GetIter(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = E
	if E != 0 {
		goto cQ
	}
	bH = h
	bI = 0
	goto k
aT:
	*(*int32)(unsafe.Add(a, uint32(dx))) = gP + 1
	bt = gQ
	bu = gR
	bv = dx
	goto aU
cR:
	cq = *(*int32)(unsafe.Add(a, uint32(h)+16))
	gM = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < gM {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = gM + 1
cS:
	cr = *(*int32)(unsafe.Add(a, uint32(h)+20))
	gN = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < gN {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = gN + 1
cT:
	dw = *(*int32)(unsafe.Add(a, uint32(h)+24))
	gO = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741824 <= gO {
		bt = cq
		bu = cr
		bv = dw
		goto aU
	}
	gP = gO
	gQ = cq
	gR = cr
	dx = dw
	goto aT
aS:
	if bs < 4 {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3
	mD = m.G1
	mE = m.G34
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	mG = m.Env.PyErr_Format(m, mF, mD+107006, b+16)
	a = m.M
	bH = h
	bI = 0
	goto k
cJ:
	gJ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if gJ == 3 {
		goto cR
	}
	bs = gJ
	goto aS
cU:
	dv = 0
	if bs < dv {
		bH = h
		bI = dv
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bs
	gK = m.G1
	if bs == 1 {
		goto cV
	}
	gL = 29282
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gK + gL
	mH = m.G34
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	mJ = m.Env.PyErr_Format(m, mI, gK+55781, b+32)
	a = m.M
	bH = h
	bI = dv
	goto k
cV:
	gL = 107542
	goto cW
cQ:
	gU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gU {
		goto aW
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gV
	if gV != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aW:
	mK = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(mL)+112))
	dy = m.T0[cs].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	if dy == 0 {
		gW = 0
		dU = mK + 29282
		dV = gW
		cO = gW
		goto R
	}
	mM = m.G1
	ct = m.T0[cs].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	if ct == 0 {
		dU = mM + 107542
		dV = 1
		cO = 0
		goto R
	}
	dz = m.T0[cs].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dz
	mN = m.G1
	if dz == 0 {
		dU = mN + 29282
		dV = 2
		cO = ct
		goto R
	}
	gX = 0
	mO = m.T0[cs].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	mP = Fn10161(m, mO, 3)
	a = m.M
	if mP < gX {
		dX = gX
		dY = ct
		goto Q
	}
	gY = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gY {
		goto aX
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gZ
	if gZ != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	i = dy
	c = ct
	g = dz
	goto O
P:
	iE = 0
	s = dR
	t = iE
	u = dS
	n = dT
	o = i
	p = c
	q = g
	v = iE
	goto a
cN:
	mV = m.Env.PyObject_GetAttr(m, j, g0)
	a = m.M
	aH = mV
	goto cO
cP:
	mW = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[136])))
	mX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g3 = *(*int32)(unsafe.Add(a, uint32(mX)+72))
	if g3 == 0 {
		goto cX
	}
	mY = m.T0[g3].(func(*base.Module, int32, int32) int32)(m, l0, g2)
	a = m.M
	aI = mY
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aI
	if aI == 0 {
		s = bw
		t = R
		u = bx
		n = f
		o = i
		p = c
		q = g
		v = aH
		goto a
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	m1 = m.G32
	if m0 == m1 {
		goto cZ
	}
	cu = -2147483646
	cv = dq
	aJ = R
	bz = 0
S:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aH
	g8 = 0
	aK = Fn10046(m, aJ, cv, cu, g8)
	a = m.M
	Fn10029(m, bz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < g9 {
		goto aY
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ha
	if ha != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aY:
	hb = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hb {
		goto aZ
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = hc
	if hc != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aZ:
	hd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < he {
		goto a0
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = hf
	if hf != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
a0:
	if aK == 0 {
		at = bx
		au = f
		av = hd
		goto d
	}
	m2 = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[137])))
	m3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(m3)+76))
	if hh == 0 {
		goto c0
	}
	m4 = m.T0[hh].(func(*base.Module, int32, int32, int32) int32)(m, l0, hg, aK)
	a = m.M
	hi = m4
c1:
	hj = 0
	if hj <= hi {
		goto c2
	}
	s = aK
	t = 0
	u = bx
	n = f
	o = i
	p = c
	q = g
	v = hj
	goto a
cX:
	mZ = m.Env.PyObject_GetAttr(m, l0, g2)
	a = m.M
	aI = mZ
	goto cY
cZ:
	aW = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aW
	by = *(*int32)(unsafe.Add(a, uint32(R)+8))
	g4 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < g4 {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = g4 + 1
c3:
	g5 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < g5 {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = g5 + 1
c4:
	dA = 3
	dB = b + 96
	g6 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < g6 {
		cu = dA
		cv = dB
		aJ = by
		bz = aW
		goto S
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = g7
	if g7 != 0 {
		cu = dA
		cv = dB
		aJ = by
		bz = aW
		goto S
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	cu = dA
	cv = dB
	aJ = by
	bz = aW
	goto S
d:
	iD = 0
	s = iD
	t = iD
	u = at
	n = au
	o = i
	p = c
	q = g
	v = av
	goto a
c0:
	m5 = m.Env.PyObject_SetAttr(m, l0, hg, aK)
	a = m.M
	hi = m5
	goto c1
c2:
	hk = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < hk {
		goto a1
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = hl
	if hl != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
a1:
	m6 = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[138])))
	m7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hn = *(*int32)(unsafe.Add(a, uint32(m7)+72))
	if hn == 0 {
		goto c5
	}
	m8 = m.T0[hn].(func(*base.Module, int32, int32) int32)(m, l0, hm)
	a = m.M
	aL = m8
c6:
	ho = 1035
	if aL != 0 {
		goto c7
	}
	at = ho
	au = f
	av = 0
	goto d
c5:
	m9 = m.Env.PyObject_GetAttr(m, l0, hm)
	a = m.M
	aL = m9
	goto c6
c7:
	hp = 0
	na = m.G1
	nb = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[139])))
	hq = Fn10192(m, aL, nb)
	a = m.M
	if !(hp <= hq) {
		s = aL
		t = 0
		u = ho
		n = f
		o = i
		p = c
		q = g
		v = hp
		goto a
	}
	hr = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < hr {
		goto a2
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = hs
	if hs != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
a2:
	if hq == 0 {
		k = f
		goto l
	}
	nc = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[137])))
	nd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hu = *(*int32)(unsafe.Add(a, uint32(nd)+72))
	if hu == 0 {
		goto c8
	}
	ne = m.T0[hu].(func(*base.Module, int32, int32) int32)(m, l0, ht)
	a = m.M
	F = ne
c9:
	cw = 0
	cx = 1036
	if F == cw {
		at = cx
		au = f
		av = cw
		goto d
	}
	hv = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ng = m.G11
	if hv == ng {
		goto da
	}
	nh = m.G13
	if hv != nh {
		goto db
	}
da:
	hw = *(*int32)(unsafe.Add(a, uint32(F)))
	if hw <= 1073741823 {
		goto dc
	}
	G = F
	bA = 0
	cC = 0
T:
	aq = f
	ag = cC
U:
	if bA != 0 {
		goto dd
	}
	nk = *(*int32)(unsafe.Add(a, uint32(G)+4))
	nl = m.G11
	hB = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if nk != nl {
		goto de
	}
	if hB <= ag {
		goto m
	}
	nm = *(*int32)(unsafe.Add(a, uint32(G)+12))
	dD = *(*int32)(unsafe.Add(a, uint32(nm+ag<<2)))
	hC = *(*int32)(unsafe.Add(a, uint32(dD)))
	if hC < 1073741824 {
		hE = hC
		dF = dD
		goto a3
	}
	dG = dD
a4:
	ah = dG
	cD = ag + 1
df:
	Fn10029(m, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ah
	hJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < hJ {
		dH = ah
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = hJ + 1
	nq = *(*int32)(unsafe.Add(a, uint32(b)+124))
	dH = nq
dg:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dH
	nr = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[140])))
	bC = m.Env.PyObject_VectorcallMethod(m, ns, b+96, int32(-2147483647), bB)
	a = m.M
	Fn10029(m, dH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bB
	if bC == bB {
		goto a5
	}
	hK = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = hK
	hL = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = nt
	nu = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bC
	hM = 0
	cE = Fn10046(m, nu, b+100, -2147483646, hM)
	a = m.M
	Fn10029(m, hK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < hN {
		goto a6
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = hO
	if hO != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
a6:
	if cE == 0 {
		goto a5
	}
	hP = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < hP {
		aq = ah
		ag = cD
		goto U
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = hQ
	if hQ != 0 {
		aq = ah
		ag = cD
		goto U
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
	aq = ah
	ag = cD
	goto U
a5:
	s = 0
	t = G
	u = 1037
	n = ah
	o = i
	p = c
	q = g
	v = bB
	goto a
V:
	s = 0
	t = dN
	u = dO
	n = dP
	o = i
	p = c
	q = g
	v = dQ
	goto a
l:
	cF = 0
	cG = 1039
	nv = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[143])))
	ar = Fn10043(m, nw)
	a = m.M
	if ar == cF {
		at = cG
		au = k
		av = cF
		goto d
	}
	nx = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[144])))
	ny = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	hS = *(*int32)(unsafe.Add(a, uint32(ny)+72))
	if hS == 0 {
		goto dh
	}
	nz = m.T0[hS].(func(*base.Module, int32, int32) int32)(m, ar, hR)
	a = m.M
	ai = nz
di:
	if ai == 0 {
		dN = ar
		dO = cG
		dP = k
		dQ = cF
		goto V
	}
	hT = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hT {
		goto a7
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hU
	if hU != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
a7:
	nB = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[145])))
	nC = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	hW = *(*int32)(unsafe.Add(a, uint32(nC)+72))
	if hW == 0 {
		goto dj
	}
	nD = m.T0[hW].(func(*base.Module, int32, int32) int32)(m, ai, hV)
	a = m.M
	aM = nD
dk:
	if aM != 0 {
		goto dl
	}
	s = ai
	t = 0
	u = cG
	n = k
	o = i
	p = c
	q = g
	v = cF
	goto a
c8:
	nf = m.Env.PyObject_GetAttr(m, l0, ht)
	a = m.M
	F = nf
	goto c9
a8:
	if 1073741823 < dC {
		G = cz
		bA = cA
		cC = cB
		goto T
	}
	hA = dC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hA
	if hA != 0 {
		G = cz
		bA = cA
		cC = cB
		goto T
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	G = cz
	bA = cA
	cC = cB
	goto T
db:
	cy = m.Env.PyObject_GetIter(m, F)
	a = m.M
	if cy != 0 {
		goto dm
	}
	s = F
	t = 0
	u = cx
	n = f
	o = i
	p = c
	q = g
	v = cw
	goto a
dc:
	hx = hw + 1
	*(*int32)(unsafe.Add(a, uint32(F))) = hx
	hy = 0
	dC = hx
	cz = F
	cA = hy
	cB = hy
	goto a8
dm:
	ni = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	hz = *(*int32)(unsafe.Add(a, uint32(ni)+112))
	if hz == 0 {
		s = F
		t = cy
		u = cx
		n = f
		o = i
		p = c
		q = g
		v = cw
		goto a
	}
	nj = *(*int32)(unsafe.Add(a, uint32(F)))
	dC = nj
	cz = cy
	cA = hz
	cB = -1
	goto a8
m:
	hH = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hH {
		k = aq
		goto l
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hI
	if hI != 0 {
		k = aq
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	k = aq
	goto l
dd:
	hF = m.T0[bA].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	if hF != 0 {
		ah = hF
		cD = ag
		goto df
	}
	hG = m.Env.PyErr_Occurred(m)
	a = m.M
	if hG == 0 {
		goto m
	}
	nn = m.G15
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	np = Fn10090(m, hG, no)
	a = m.M
	if np != 0 {
		goto dn
	}
	dN = G
	dO = cx
	dP = aq
	dQ = 0
	goto V
a3:
	*(*int32)(unsafe.Add(a, uint32(dF))) = hE + 1
	dG = dF
	goto a4
de:
	if hB <= ag {
		goto m
	}
	dE = *(*int32)(unsafe.Add(a, uint32(G+16+ag<<2)))
	hD = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < hD {
		dG = dE
		goto a4
	}
	hE = hD
	dF = dE
	goto a3
dn:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
dh:
	nA = m.Env.PyObject_GetAttr(m, ar, hR)
	a = m.M
	ai = nA
	goto di
dj:
	nE = m.Env.PyObject_GetAttr(m, ai, hV)
	a = m.M
	aM = nE
	goto dk
dl:
	hX = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hX {
		goto a9
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hY
	if hY != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
a9:
	hZ = 0
	h0 = Fn10199(m, c, aM)
	a = m.M
	if h0 < hZ {
		dN = aM
		dO = cG
		dP = k
		dQ = hZ
		goto V
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < h1 {
		goto ba
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = h2
	if h2 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ba:
	if h0 == 0 {
		goto do
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < h3 {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = h3 + 1
dp:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l0
	nF = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[133])))
	cH = m.Env.PyObject_VectorcallMethod(m, nG, b+96, int32(-2147483647), bD)
	a = m.M
	Fn10029(m, l0)
	a = m.M
	if cH != 0 {
		goto dq
	}
	dR = bD
	dS = 1040
	dT = k
	goto P
W:
	nV = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[146])))
	nW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ig = *(*int32)(unsafe.Add(a, uint32(nW)+72))
	if ig == 0 {
		goto dr
	}
	nX = m.T0[ig].(func(*base.Module, int32, int32) int32)(m, g, ie)
	a = m.M
	aN = nX
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aN
	as = 1041
	if aN != 0 {
		goto dt
	}
	s = bD
	t = 0
	u = as
	n = k
	o = i
	p = c
	q = g
	v = L
	goto a
do:
	h7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < h7 {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = h7 + 1
du:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j
	nT = m.G1
	nU = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[133])))
	cJ = m.Env.PyObject_VectorcallMethod(m, nU, b+96, int32(-2147483647), bE)
	a = m.M
	Fn10029(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bE
	if cJ == bE {
		iN = bE
		iO = k
		iP = i
		iQ = c
		iR = g
		goto aR
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < h8 {
		goto bb
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = h9
	if h9 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
bb:
	ia = 0
	ib = m.G5
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	if 1073741823 < ic {
		eA = ib
		bb = ia
		bc = e
		bd = k
		be = l
		bf = i
		bg = r
		bh = x
		bi = j
		bj = c
		bk = g
		goto aa
	}
	id = m.G5
	*(*int32)(unsafe.Add(a, uint32(id))) = ic + 1
	eA = id
	bb = ia
	bc = e
	bd = k
	be = l
	bf = i
	bg = r
	bh = x
	bi = j
	bj = c
	bk = g
	goto aa
dq:
	h4 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < h4 {
		goto bc
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = h5
	if h5 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
bc:
	dI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nH = m.G33
	if dI != nH {
		goto dv
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h6 {
		L = c
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h6 + 1
	L = c
	goto W
dv:
	nI = m.G27
	if dI != nI {
		goto dw
	}
	nJ = m.G27
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)+44))
	nL = m.T0[nK].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	cI = nL
bd:
	if cI != 0 {
		L = cI
		goto W
	}
	dR = bD
	dS = 1041
	dT = k
	goto P
dw:
	nM = m.G25
	if dI == nM {
		nN = m.G25
		nO = *(*int32)(unsafe.Add(a, uint32(nN)+44))
		nP = m.T0[nO].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		cI = nP
		goto bd
	}
	nQ = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[115])))
	nS = m.Env.PyObject_Format(m, c, nR)
	a = m.M
	cI = nS
	goto bd
dr:
	nY = m.Env.PyObject_GetAttr(m, g, ie)
	a = m.M
	aN = nY
	goto ds
dt:
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	cK = 0
	H = Fn10046(m, aN, b+96|4, -2147483648, cK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = H
	if H == 0 {
		s = cK
		t = 0
		u = as
		n = k
		o = i
		p = c
		q = g
		v = L
		goto a
	}
	ih = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ih {
		goto be
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ii
	if ii != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
be:
	dJ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	nZ = m.G33
	if dJ != nZ {
		goto dx
	}
	dK = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dK {
		ik = dK
		goto dy
	}
	ij = dK + 1
	*(*int32)(unsafe.Add(a, uint32(H))) = ij
	ik = ij
dy:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = H
	cL = H
	dL = ik
dz:
	if 1073741823 < dL {
		goto bf
	}
	il = dL + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = il
	if il != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bf:
	im = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = oc
	od = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = od
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	in = *(*int32)(unsafe.Add(a, uint32(L)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cL
	oe = *(*int32)(unsafe.Add(a, uint32(L)+8))
	of = *(*int32)(unsafe.Add(a, uint32(cL)+8))
	io = *(*int32)(unsafe.Add(a, uint32(cL)+16))
	ip = 25
	iq = 31
	ir = 2
	is = 7
	it = Fn10166(m, b+96, 4, oe+of+27, io<<(uint(ip)%32)>>(uint(iq)%32)+int32(uint32(io)>>(uint(ir)%32))&is|(in<<(uint(ip)%32)>>(uint(iq)%32)+int32(uint32(in)>>(uint(ir)%32))&is))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = it
	if it != 0 {
		goto dA
	}
	s = cK
	t = 0
	u = as
	n = k
	o = i
	p = c
	q = g
	v = L
	goto a
dx:
	n0 = m.G27
	if dJ != n0 {
		goto dB
	}
	n1 = m.G27
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)+44))
	n3 = m.T0[n2].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	bF = n3
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bF
	if bF != 0 {
		goto dC
	}
	s = cK
	t = 0
	u = as
	n = k
	o = i
	p = c
	q = g
	v = L
	goto a
dB:
	n4 = m.G25
	if dJ == n4 {
		n5 = m.G25
		n6 = *(*int32)(unsafe.Add(a, uint32(n5)+44))
		n7 = m.T0[n6].(func(*base.Module, int32) int32)(m, H)
		a = m.M
		bF = n7
		goto bg
	}
	n8 = m.G1
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[115])))
	oa = m.Env.PyObject_Format(m, H, n9)
	a = m.M
	bF = oa
	goto bg
dC:
	ob = *(*int32)(unsafe.Add(a, uint32(H)))
	cL = bF
	dL = ob
	goto dz
dA:
	iu = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < iu {
		goto bh
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = iv
	if iv != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bh:
	dM = *(*int32)(unsafe.Add(a, uint32(b)+120))
	iw = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < iw {
		goto bi
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = ix
	if ix != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
bi:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cN
	og = m.G71
	oh = *(*int32)(unsafe.Add(a, uint32(og)))
	bG = Fn10046(m, oh, b+68, -2147483647, cM)
	a = m.M
	iy = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < iy {
		goto bj
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = iz
	if iz != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
bj:
	iA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = iA
	if bG == iA {
		at = as
		au = k
		av = cM
		goto d
	}
	aX = 0
	Fn10099(m, bG, aX, aX, aX)
	a = m.M
	iB = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < iB {
		at = as
		au = k
		av = aX
		goto d
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = iC
	if iC != 0 {
		at = as
		au = k
		av = aX
		goto d
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	at = as
	au = k
	av = aX
	goto d
cI:
	ox = *(*int32)(unsafe.Add(a, uint32(b)+80))
	oy = *(*int32)(unsafe.Add(a, uint32(b)+76))
	oz = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn10061(m, bJ, ox, oy, oz)
	a = m.M
	oA = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn10029(m, oA)
	a = m.M
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aY
	oB = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn10029(m, oB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aY
	oC = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn10029(m, oC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aY
	iN = bK
	iO = n
	iP = o
	iQ = p
	iR = q
	goto aR
cn:
	cQ = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cQ
	d2 = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	i0 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < i0 {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = i0 + 1
dD:
	i1 = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < i1 {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(d2))) = i1 + 1
dE:
	i2 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < i2 {
		goto bk
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = i3
	if i3 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bk:
	bN = d2
	i4 = cQ
	i5 = 2
	i6 = b + 96
	goto co
cp:
	oL = m.G26
	if ak == oL {
		goto bl
	}
	oM = m.G14
	if ak == oM {
		goto bl
	}
	oN = m.G5
	if ak != oN {
		goto dF
	}
bl:
	oO = m.G26
	jg = base.B2i32(ak == oO)
dG:
	jh = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < jh {
		goto bm
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ji
	if ji != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if jg != 0 {
		goto dH
	}
	oP = m.G1
	bO = m.Env.PyObject_Repr(m, A)
	a = m.M
	if bO != 0 {
		goto dI
	}
	jj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = jj
	bX = 1018
	bY = jj
	goto h
dF:
	jd = 0
	je = m.Env.PyObject_IsTrue(m, ak)
	a = m.M
	if jd <= je {
		jg = je
		goto dG
	}
	jf = 0
	kq = jf
	kr = jf
	ks = jd
	goto ai
dH:
	jk = m.G1
	oT = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[107])))
	d4 = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[149])))
	oU = *(*int32)(unsafe.Add(a, uint32(d4)+12))
	bP = m.Env.X_PyDict_GetItem_KnownHash(m, oT, d4, oU)
	a = m.M
	if bP == 0 {
		goto dJ
	}
	jl = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < jl {
		al = bP
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = jl + 1
	al = bP
bn:
	oY = *(*int32)(unsafe.Add(a, uint32(al)+4))
	oZ = m.G32
	if oY == oZ {
		goto dK
	}
	bQ = al
	aZ = 0
	js = -2147483647
	jt = dq
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aZ
	ju = 0
	o0 = Fn10046(m, bQ, jt, js, ju)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = o0
	if aZ == ju {
		goto X
	}
	jv = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < jv {
		goto X
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = jw
	if jw != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
X:
	jx = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < jx {
		goto bo
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = jy
	if jy != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
bo:
	bR = 0
	am = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if am != 0 {
		goto dM
	}
	jz = 0
	j7 = bR
	j8 = jz
	j9 = jz
	goto an
dI:
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[115])))
	oR = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	oS = m.G33
	if oR == oS {
		*(*int32)(unsafe.Add(a, uint32(b)+124)) = bO
		bT = bO
		goto aj
	}
	d3 = Fn10165(m, bO, oQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d3
	if d3 != 0 {
		bT = d3
		goto aj
	}
	a7 = 1018
	a8 = cS
	goto f
dJ:
	jm = m.Env.PyErr_Occurred(m)
	a = m.M
	if jm == 0 {
		goto dN
	}
	oV = m.G20
	oW = *(*int32)(unsafe.Add(a, uint32(oV)))
	oX = m.Env.PyErr_GivenExceptionMatches(m, jm, oW)
	a = m.M
	if oX == 0 {
		goto am
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dN:
	jn = Fn10065(m, d4)
	a = m.M
	if jn == 0 {
		goto am
	}
	al = jn
	goto bn
dK:
	d5 = *(*int32)(unsafe.Add(a, uint32(al)+8))
	d6 = *(*int32)(unsafe.Add(a, uint32(al)+12))
	jo = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < jo {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(d6))) = jo + 1
dO:
	jp = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < jp {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(d5))) = jp + 1
dP:
	jq = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < jq {
		goto bp
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = jr
	if jr != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bp:
	bQ = d5
	aZ = d6
	js = 2
	jt = b + 96
	goto dL
dM:
	o1 = m.G26
	if am == o1 {
		goto bq
	}
	o2 = m.G14
	if am == o2 {
		goto bq
	}
	o3 = m.G5
	if am != o3 {
		goto dQ
	}
bq:
	o4 = m.G26
	jD = base.B2i32(am == o4)
dR:
	jE = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < jE {
		goto br
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = jF
	if jF != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
br:
	jG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = jG
	if jD == jG {
		goto dS
	}
	o5 = m.G1
	aP = 1020
	cT = m.Env.PyObject_Repr(m, D)
	a = m.M
	if cT == 0 {
		a7 = aP
		a8 = bR
		goto f
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[115])))
	o7 = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	o8 = m.G33
	if o7 == o8 {
		a0 = cT
		goto dT
	}
	jH = Fn10165(m, cT, o6)
	a = m.M
	if jH == 0 {
		a7 = aP
		a8 = bR
		goto f
	}
	a0 = jH
dT:
	o9 = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[150])))
	a1 = m.Env.PyUnicode_Concat(m, pa, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a1
	if a1 != 0 {
		goto dU
	}
	d7 = 0
	I = C
	S = d
	T = aP
	U = e
	V = y
	W = D
	X = bR
	Y = A
	Z = z
	aa = d7
	ab = d7
	ac = d7
	J = a0
	goto b
dQ:
	jA = 0
	jB = m.Env.PyObject_IsTrue(m, am)
	a = m.M
	if jA <= jB {
		jD = jB
		goto dR
	}
	jC = 0
	j7 = jC
	j8 = jC
	j9 = jA
	goto an
dS:
	ax = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ax
	if ax == 0 {
		goto D
	}
	jP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jP {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = jP + 1
dV:
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = A
	jQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < jQ {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = jQ + 1
dW:
	*(*int32)(unsafe.Add(a, uint32(ax)+20)) = D
	pd = m.G1
	pe = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[151])))
	an = m.Env.PyNumber_Remainder(m, pe, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = an
	if an == 0 {
		goto D
	}
	jR = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < jR {
		goto bs
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = jS
	if jS != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	jT = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if jT <= cU {
		goto bt
	}
	if cU <= jT>>1 {
		goto bt
	}
	jU = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < jU {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = jU + 1
dX:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cU + 1
	pf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(pf+cU<<2))) = an
dY:
	jV = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < jV {
		goto bu
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = jW
	if jW != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	f = y
	l = D
	r = A
	x = z
	goto ch
dU:
	jI = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < jI {
		goto bv
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = jJ
	if jJ != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bv:
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d8
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a1
	pb = m.G34
	pc = *(*int32)(unsafe.Add(a, uint32(pb)))
	a2 = Fn10046(m, pc, b+100, -2147483647, d8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a2
	jK = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < jK {
		goto bw
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = jL
	if jL != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bw:
	jM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = jM
	if a2 == jM {
		bX = aP
		bY = d8
		goto h
	}
	a3 = 0
	Fn10099(m, a2, a3, a3, a3)
	a = m.M
	jN = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < jN {
		bW = aP
		a6 = a3
		goto i
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = jO
	if jO != 0 {
		bW = aP
		a6 = a3
		goto i
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	bX = aP
	bY = a3
	goto h
bt:
	pg = m.Env.PyList_Append(m, d, an)
	a = m.M
	if pg == -1 {
		goto D
	}
	goto dY
bE:
	ba = 0
	Fn10099(m, b2, ba, ba, ba)
	a = m.M
	kB = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < kB {
		aQ = b0
		aR = ba
		goto e
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = kC
	if kC != 0 {
		aQ = b0
		aR = ba
		goto e
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	aQ = b0
	aR = ba
	goto e
}
