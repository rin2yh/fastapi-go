//go:build !arm64 && !amd64

package p44

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p43"
	"unsafe"
)

func Fn422(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var aB, k0, b, dV, k1, dW, dX, k2, ct, k3, a0, dY, dZ, k4, k5, k6 int32
	var d0, k7, cu, k8, d, k9, la, lb, lc, d1, ld, d2, le, lf, bx, d3 int32
	var d4, c, O, lg, lh, li, lj, d5, lk, d6, ll, lm, aC, d7, d8, P int32
	var ln, lo, lp, lq, d9, lr, ea, ls, lt, aD, eb, ec, Q, lu, lv, lw int32
	var lx, ed, ly, ee, lz, lA, aE, ef, eg, R, lB, lC, lD, lE, eh, lF int32
	var ei, lG, lH, aF, ej, ek, by, w, el, e, S, lI, lJ, lK, lL, em int32
	var lM, en, lN, lO, t, bz, eo, ep, lP, lQ, aG, eq, cv, er, es, et int32
	var cw, g, eu, ev, cx, lR, cy, ew, ex, cz, lS, ey, ez, cA, aH, cB int32
	var aI, lT, f, eA, eB, lU, lV, eC, eD, bA, eE, lW, eF, cC, eG, eH int32
	var a1, lX, lY, lZ, l7, eI, cD, eJ, eK, eL, l8, l9, ma, a2, eM, cE int32
	var eN, cF, eO, eP, bB, i, eQ, eR, eS, cG, mb, cH, aJ, eT, eU, eV int32
	var eW, cI, mc, eX, eY, eZ, md, me, e0, e1, A, e2, e3, e4, a3, e5 int32
	var e6, e7, e8, mf, cJ, mg, a4, e9, fa, mh, mi, mj, fb, cK, fc, fd int32
	var mk, ml, mm, a5, B, fe, ff, fg, fh, mn, cL, mo, fi, mp, mq, mr int32
	var fj, ms, aj, cM, fk, mt, ak, fl, mu, mv, a6, fm, fn, fo, fp, fq int32
	var fr, a7, mw, cN, al, mx, fs, cO, ft, cP, fu, my, am, h, j, fv int32
	var mz, cQ, mA, a8, fw, fx, mB, mC, mD, cR, T, mE, mF, bC, cS, fy int32
	var fz, fA, fB, U, fC, x, fD, mG, V, fE, fF, fG, fH, fI, fJ, fK int32
	var fL, an, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, bD, fY int32
	var fZ, f0, f1, f2, f3, f4, f5, f6, f7, mH, bE, ao, W, mI, f8, mJ int32
	var mK, mL, mM, mN, cT, f9, cU, ga, mO, gb, cV, gc, mP, mQ, cW, gd int32
	var k, ge, gf, gg, mR, ap, gh, mS, mT, bF, gi, gj, gk, gl, gm, gn int32
	var bG, gp, gq, gr, gs, gt, bH, gu, gv, gw, bI, gx, gy, gz, gA, gB int32
	var gC, gD, a9, gE, C, cX, mU, gF, gG, cY, gH, ba, gI, cZ, gJ, bb int32
	var gK, bc, gL, gM, gN, bJ, gO, gP, gQ, gR, gS, gT, aK, bK, bL, mV int32
	var mW, bM, gU, gV, gW, gX, gY, gZ, c0, X, g0, bN, g1, g2, g3, g4 int32
	var g5, g6, c1, mX, Y, g7, mY, mZ, bd, g8, g9, ha, hb, hc, m0, m1 int32
	var c2, hd, he, hf, Z, m2, m3, m4, hg, hh, m5, c3, m6, be, hi, hj int32
	var m7, m8, m9, c4, c5, c6, na, nb, nc, nd, hk, hl, ne, c7, nf, bf int32
	var hm, hn, ng, nh, ni, c8, c9, ho, bO, nj, hp, nk, da, nl, bg, hq int32
	var hr, nm, nn, no, db, dc, hs, np, ht, nq, hu, nr, ns, D, hv, nt int32
	var dd, nu, hw, nv, nw, nx, ny, aL, de, hx, hy, bh, nz, nA, aM, hz int32
	var hA, bP, bQ, bR, hB, hC, hD, aa, nB, nC, bS, df, hE, hF, hG, hH int32
	var bi, aq, hI, hJ, nD, ar, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT int32
	var dg, hU, hV, hW, ab, nE, nF, bT, bU, hX, hY, hZ, h0, bj, aN, h1 int32
	var h2, h3, as, h4, h5, aO, h6, h7, bV, h8, u, nG, nH, dh, h9, ia int32
	var di, nI, bk, dj, ib, ic, id, ie, ig, ih, nJ, dk, nK, bW, ii, ij int32
	var nL, nM, nN, ik, il, nO, nP, nQ, nR, im, in, io, dl, dm, dn, ip int32
	var iq, v, nS, nT, ir, is, it, nU, do, bX, iu, ac, iv, iw, ix, iy int32
	var nV, dp, iz, nW, nX, at, aP, au, nY, nZ, bY, dq, iA, iB, iC, iD int32
	var av, iE, bl, iF, n0, aw, iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP int32
	var iQ, iR, dr, iS, iT, bZ, ds, iU, n1, dt, n2, bm, iV, iW, n3, n4 int32
	var n5, iX, E, n6, n7, b0, du, iY, iZ, i0, i1, i2, i3, aQ, i4, n8 int32
	var ax, i5, n9, b1, i6, i7, i8, i9, ja, jb, b2, jc, jd, oa, ob, ad int32
	var oc, od, dv, dw, je, jf, jg, jh, aR, b3, ji, jj, oe, ae, jk, bn int32
	var jl, jm, jn, jo, jp, dx, dy, jq, jr, js, jt, ju, jv, jw, jx, dz int32
	var dA, dB, ay, az, jy, b4, b5, b6, b7, jz, af, of, og, b8, b9, jA int32
	var jB, jC, jD, bo, jE, jF, aS, oh, ag, jG, ca, jH, jI, jJ, jK, jL int32
	var jM, bp, jN, jO, cb, dC, jP, jQ, jR, jS, jT, jU, l, n, o, jV int32
	var jW, jX, jY, dD, cc, cd, ce, cf, cg, ch, ci, dE, jZ, j0, j1, j2 int32
	var j3, j4, j5, j6, j7, j8, j9, ka, kb, y, z, cj, aT, aU, aV, dF int32
	var dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, ah, oi, oj, ck, cl, kc int32
	var kd, ke, kf, bq, kg, kh, aW, ok, aA, ki, kj, kk, kl, km, kn, ko int32
	var kp, ol, dQ, kq, kr, ks, kt, dR, ku, kv, kw, kx, aX, aY, aZ, ai int32
	var F, p, G, q, H, r, s, I, J, K, L, N, cm, ky, kz, cn int32
	var kA, kB, co, kC, kD, kE, kF, kG, kH, kI, kJ, kK, dS, kL, br, bs int32
	var bt, bu, bv, bw, kM, kN, kO, kP, kQ, kR, kS, kT, kU, kV, kW, kX int32
	var kY, om, dT, cp, dU, cq, kZ, cr, cs int32
	_, _, _, _ = l7, ma, mm, mW
	aB = 0
	k0 = m.G0
	b = k0 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aB
	dV = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dV {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dV + 1
bI:
	k1 = m.G5
	if l0 != k1 {
		goto bJ
	}
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dW
	dX = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[0])))
	ct = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[1])))
	k3 = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	a0 = m.Env.X_PyDict_GetItem_KnownHash(m, k2, ct, k3)
	a = m.M
	if a0 == dW {
		goto bK
	}
	dY = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dY {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = dY + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a0
	ah = a0
bM:
	oi = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	oj = m.G32
	if oi == oj {
		goto bN
	}
	bq = ah
	kg = -2147483648
	kh = b + 48 | 4
	aW = 0
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aW
	ok = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[2])))
	if aA == 0 {
		goto bP
	}
	ki = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ki {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = ki + 1
bQ:
	kj = m.Env.PyObject_Vectorcall(m, bq, kh, kg, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = kj
	if aW == 0 {
		goto p
	}
	kk = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < kk {
		goto p
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = kl
	if kl != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	km = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < km {
		goto al
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = kn
	if kn != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
al:
	ko = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ko {
		goto am
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = kp
	if kp != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	if kj != 0 {
		goto bR
	}
bP:
	ol = m.G5
	kv = ol
bS:
	kw = kv
	kx = 0
bT:
	aX = kw
	aY = kx
	aZ = 97
i:
	ai = 0
	F = aX
	p = b
	G = ai
	q = aY
	H = aZ
	r = ai
	s = ai
	I = ai
	J = ai
	K = ai
	L = ai
	N = ai
d:
	cm = *(*int32)(unsafe.Add(a, uint32(p)+108))
	if cm == 0 {
		goto q
	}
	ky = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < ky {
		goto q
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = kz
	if kz != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
q:
	cn = *(*int32)(unsafe.Add(a, uint32(p)+104))
	if cn == 0 {
		goto r
	}
	kA = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < kA {
		goto r
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = kB
	if kB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
r:
	co = *(*int32)(unsafe.Add(a, uint32(p)+100))
	if co == 0 {
		goto s
	}
	kC = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < kC {
		goto s
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = kD
	if kD != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
s:
	if s == 0 {
		goto t
	}
	kE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < kE {
		goto t
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = kF
	if kF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	if r == 0 {
		goto u
	}
	kG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < kG {
		goto u
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = kH
	if kH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	if q == 0 {
		goto v
	}
	kI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < kI {
		goto v
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = kJ
	if kJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
v:
	kK = m.G1
	Fn277(m, kK+22653, H, kK+2009)
	a = m.M
	dS = F
	kL = p
	br = G
	bs = I
	bt = J
	bu = K
	bv = L
	bw = N
	kM = 0
bU:
	if br == 0 {
		goto w
	}
	kN = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < kN {
		goto w
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = kO
	if kO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
w:
	if bw == 0 {
		goto x
	}
	kP = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < kP {
		goto x
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = kQ
	if kQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
x:
	if bv == 0 {
		goto y
	}
	kR = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < kR {
		goto y
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = kS
	if kS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
y:
	if bu == 0 {
		goto z
	}
	kT = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < kT {
		goto z
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = kU
	if kU != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
z:
	if bt == 0 {
		goto A
	}
	kV = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < kV {
		goto A
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = kW
	if kW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
A:
	if bs == 0 {
		goto B
	}
	kX = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < kX {
		goto B
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = kY
	if kY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
B:
	om = *(*int32)(unsafe.Add(a, uint32(dS)))
	dT = dS
	cp = kL
	dU = om
	cq = kM
bV:
	if 1073741823 < dU {
		cr = cp
		cs = cq
		goto C
	}
	kZ = dU + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = kZ
	if kZ != 0 {
		cr = cp
		cs = cq
		goto C
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
	cr = cp
	cs = cq
C:
	m.G0 = cr + 112
	return cs
bJ:
	d = 0
	k9 = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[3])))
	lb = m.Env.PyObject_HasAttrWithError(m, l0, la)
	a = m.M
	switch lb + 1 {
	case 0:
		F = l0
		p = b
		G = d
		q = d
		H = 101
		r = d
		s = d
		I = d
		J = d
		K = d
		L = d
		N = d
		goto d
	case 1:
		c = l0
		goto an
	default:
	}
	lc = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[3])))
	ld = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(ld)+72))
	if d2 == 0 {
		goto bW
	}
	le = m.T0[d2].(func(*base.Module, int32, int32) int32)(m, l0, d1)
	a = m.M
	bx = le
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bx
	if bx != 0 {
		goto bY
	}
	aX = l0
	aY = d
	aZ = 102
	goto i
bK:
	dZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dZ == 0 {
		goto ao
	}
	k4 = m.G20
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	k6 = m.Env.PyErr_GivenExceptionMatches(m, dZ, k5)
	a = m.M
	if k6 != 0 {
		goto bZ
	}
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d0
	k7 = m.G5
	kw = k7
	kx = d0
	goto bT
ao:
	cu = Fn278(m, ct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cu
	k8 = m.G5
	if cu != 0 {
		ah = cu
		goto bM
	}
	kv = k8
	goto bS
bZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ao
an:
	O = 0
	lg = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[4])))
	li = m.Env.PyObject_HasAttrWithError(m, c, lh)
	a = m.M
	switch li + 1 {
	case 0:
		F = c
		p = b
		G = O
		q = d
		H = 104
		r = O
		s = O
		I = O
		J = O
		K = O
		L = O
		N = O
		goto d
	case 1:
		goto b0
	default:
	}
	lj = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[4])))
	lk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(lk)+72))
	if d6 == 0 {
		goto b1
	}
	ll = m.T0[d6].(func(*base.Module, int32, int32) int32)(m, c, d5)
	a = m.M
	aC = ll
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aC
	if aC != 0 {
		goto b3
	}
	aX = c
	aY = d
	aZ = 105
	goto i
bW:
	lf = m.Env.PyObject_GetAttr(m, l0, d1)
	a = m.M
	bx = lf
	goto bX
bY:
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < d3 {
		goto ap
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d4
	if d4 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	c = bx
	goto an
aq:
	S = 0
	lI = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[5])))
	lK = m.Env.PyObject_HasAttrWithError(m, e, lJ)
	a = m.M
	switch lK + 1 {
	case 0:
		F = el
		p = b
		G = S
		q = d
		H = 113
		r = S
		s = S
		I = S
		J = S
		K = S
		L = S
		N = S
		goto d
	case 1:
		goto b4
	default:
	}
	lL = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[5])))
	lM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	en = *(*int32)(unsafe.Add(a, uint32(lM)+72))
	if en == 0 {
		goto b5
	}
	lN = m.T0[en].(func(*base.Module, int32, int32) int32)(m, e, em)
	a = m.M
	t = lN
b6:
	bz = 114
	if t == 0 {
		bP = d
		bQ = bz
		goto l
	}
	eo = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eo {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = eo + 1
b7:
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ep
	lP = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t
	aG = m.Env.PyObject_VectorcallMethod(m, lQ, b+48, int32(-2147483647), ep)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aG
	eq = *(*int32)(unsafe.Add(a, uint32(t)))
	if eq < 1073741824 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
D:
	cw = 0
	if aG == cw {
		bP = cw
		bQ = bz
		goto l
	}
	g = m.Env.PySequence_List(m, aG)
	a = m.M
	if g == 0 {
		bP = cw
		bQ = bz
		goto l
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eu {
		goto ar
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ev
	if ev != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ar:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cx
	lR = m.Env.PyList_Sort(m, g)
	a = m.M
	if cx <= lR {
		goto b9
	}
	jV = cx
	jW = bz
	jX = 0
	jY = g
ca:
	dD = 0
	cc = jV
	cd = jW
	ce = jX
	cf = jY
	cg = dD
	ch = dD
	ci = dD
E:
	dE = 0
	dG = dE
	dH = cc
	dI = cd
	dJ = ce
	dK = cf
	dL = cg
	dM = ch
	dN = ci
	dO = dE
	dP = dE
as:
	F = e
	p = b
	G = dG
	q = dH
	H = dI
	r = dJ
	s = dK
	I = dL
	J = dM
	K = dN
	L = dO
	N = dP
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	el = w
	e = w
	goto aq
m:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	w = by
	goto c
b0:
	P = 0
	ln = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[7])))
	lp = m.Env.PyObject_HasAttrWithError(m, c, lo)
	a = m.M
	switch lp + 1 {
	case 0:
		F = c
		p = b
		G = P
		q = d
		H = 106
		r = P
		s = P
		I = P
		J = P
		K = P
		L = P
		N = P
		goto d
	case 1:
		goto cb
	default:
	}
	lq = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[7])))
	lr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(lr)+72))
	if ea == 0 {
		goto cc
	}
	ls = m.T0[ea].(func(*base.Module, int32, int32) int32)(m, c, d9)
	a = m.M
	aD = ls
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aD
	if aD != 0 {
		goto ce
	}
	aX = c
	aY = d
	aZ = 107
	goto i
b1:
	lm = m.Env.PyObject_GetAttr(m, c, d5)
	a = m.M
	aC = lm
	goto b2
b3:
	d7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d7 {
		w = aC
		goto c
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d8
	if d8 == 0 {
		by = aC
		goto m
	}
	w = aC
	goto c
cb:
	Q = 0
	lu = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[8])))
	lw = m.Env.PyObject_HasAttrWithError(m, c, lv)
	a = m.M
	switch lw + 1 {
	case 0:
		F = c
		p = b
		G = Q
		q = d
		H = 108
		r = Q
		s = Q
		I = Q
		J = Q
		K = Q
		L = Q
		N = Q
		goto d
	case 1:
		goto cf
	default:
	}
	lx = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[8])))
	ly = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(ly)+72))
	if ee == 0 {
		goto cg
	}
	lz = m.T0[ee].(func(*base.Module, int32, int32) int32)(m, c, ed)
	a = m.M
	aE = lz
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aE
	if aE != 0 {
		goto ci
	}
	aX = c
	aY = d
	aZ = 109
	goto i
cc:
	lt = m.Env.PyObject_GetAttr(m, c, d9)
	a = m.M
	aD = lt
	goto cd
ce:
	eb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eb {
		w = aD
		goto c
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ec
	if ec == 0 {
		by = aD
		goto m
	}
	w = aD
	goto c
cf:
	R = 0
	lB = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[9])))
	lD = m.Env.PyObject_HasAttrWithError(m, c, lC)
	a = m.M
	switch lD + 1 {
	case 0:
		F = c
		p = b
		G = R
		q = d
		H = 110
		r = R
		s = R
		I = R
		J = R
		K = R
		L = R
		N = R
		goto d
	case 1:
		el = c
		e = c
		goto aq
	default:
	}
	lE = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[9])))
	lF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(lF)+72))
	if ei == 0 {
		goto cj
	}
	lG = m.T0[ei].(func(*base.Module, int32, int32) int32)(m, c, eh)
	a = m.M
	aF = lG
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aF
	if aF != 0 {
		goto cl
	}
	aX = c
	aY = d
	aZ = 111
	goto i
cg:
	lA = m.Env.PyObject_GetAttr(m, c, ed)
	a = m.M
	aE = lA
	goto ch
ci:
	ef = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ef {
		w = aE
		goto c
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eg
	if eg == 0 {
		by = aE
		goto m
	}
	w = aE
	goto c
cj:
	lH = m.Env.PyObject_GetAttr(m, c, eh)
	a = m.M
	aF = lH
	goto ck
cl:
	ej = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ej {
		w = aF
		goto c
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ek
	if ek != 0 {
		w = aF
		goto c
	}
	by = aF
	goto m
e:
	dF = 0
	dG = g
	dH = aT
	dI = aU
	dJ = aV
	dK = g
	dL = dF
	dM = dF
	dN = dF
	dO = aI
	dP = aH
	goto as
b:
	cj = 0
	dG = g
	dH = y
	dI = z
	dJ = cj
	dK = g
	dL = cj
	dM = cj
	dN = cj
	dO = a3
	dP = A
	goto as
at:
	j8 = m.G5
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	if 1073741823 < j9 {
		kb = j8
		goto cm
	}
	ka = m.G5
	*(*int32)(unsafe.Add(a, uint32(ka))) = j9 + 1
	kb = ka
cm:
	dS = j7
	kL = j0
	br = j1
	bs = j2
	bt = j3
	bu = j4
	bv = j5
	bw = j6
	kM = kb
	goto bU
F:
	jZ = 0
	j0 = b
	j1 = g
	j2 = cz
	j3 = jZ
	j4 = jZ
	j5 = hd
	j6 = he
	j7 = e
	goto at
a:
	jV = l
	jW = n
	jX = o
	jY = 0
	goto ca
G:
	jU = 0
	l = jU
	n = 124
	o = jU
	goto a
au:
	jT = 0
	j0 = b
	j1 = jT
	j2 = jP
	j3 = jQ
	j4 = jR
	j5 = jS
	j6 = jT
	j7 = e
	goto at
n:
	dC = 0
	jP = cb
	jQ = dC
	jR = dC
	jS = dC
	goto au
av:
	of = *(*int32)(unsafe.Add(a, uint32(af)+4))
	og = m.G32
	if of == og {
		goto cn
	}
	bo = af
	jE = -2147483647
	jF = b + 48 | 4
	aS = 0
co:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aS
	oh = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ag
	if ag == 0 {
		goto G
	}
	jG = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < jG {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = jG + 1
cp:
	ca = m.Env.PyObject_Vectorcall(m, bo, jF, jE, ag)
	a = m.M
	if aS == 0 {
		goto H
	}
	jH = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < jH {
		goto H
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = jI
	if jI != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	jJ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < jJ {
		goto aw
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = jK
	if jK != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	jL = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < jL {
		goto ax
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = jM
	if jM != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
ax:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bp
	if ca == bp {
		goto G
	}
	jN = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < jN {
		cb = bp
		goto n
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = jO
	if jO != 0 {
		cb = bp
		goto n
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
	cb = bp
	goto n
ay:
	nE = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	nF = m.G32
	if nE == nF {
		goto cq
	}
	bj = ab
	aN = 0
	h1 = -2147483647
	h2 = b + 52
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aN
	h3 = 0
	as = Fn261(m, bj, h2, h1, h3)
	a = m.M
	if aN == h3 {
		goto I
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < h4 {
		goto I
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = h5
	if h5 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
I:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aO
	h6 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < h6 {
		goto az
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = h7
	if h7 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	if as != 0 {
		goto cs
	}
	l = aO
	n = 126
	o = 0
	goto a
aA:
	nB = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	nC = m.G32
	if nB == nC {
		goto ct
	}
	bi = aa
	aq = 0
	hI = -2147483647
	hJ = b + 48 | 4
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aq
	nD = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[10])))
	if ar == 0 {
		hT = aq
		goto cv
	}
	hK = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hK {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = hK + 1
cw:
	hL = m.Env.PyObject_Vectorcall(m, bi, hJ, hI, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hL
	if aq == 0 {
		goto J
	}
	hM = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hM {
		goto J
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hN
	if hN != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
J:
	hO = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hO {
		goto aB
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hP
	if hP != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aB:
	hQ = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < hQ {
		goto aC
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = hR
	if hR != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
aC:
	hS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hS
	if hL != 0 {
		goto cx
	}
	hT = hS
cv:
	l = hT
	n = 135
	o = 0
	goto a
cy:
	bR = 0
	Fn265(m, aM, bR, bR, bR)
	a = m.M
	hB = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < hB {
		goto aD
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = hC
	if hC != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aD:
	hD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hD
	l = bR
	n = de
	o = hD
	goto a
l:
	l = bP
	n = bQ
	o = 0
	goto a
b4:
	Z = 0
	m2 = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[11])))
	m4 = m.Env.PyObject_HasAttrWithError(m, e, m3)
	a = m.M
	switch m4 + 1 {
	case 0:
		F = e
		p = b
		G = Z
		q = d
		H = 123
		r = Z
		s = Z
		I = Z
		J = Z
		K = Z
		L = Z
		N = Z
		goto d
	case 1:
		goto cz
	default:
	}
	hg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hg
	hh = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[0])))
	c3 = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[12])))
	m6 = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	be = m.Env.X_PyDict_GetItem_KnownHash(m, m5, c3, m6)
	a = m.M
	if be == hg {
		goto cA
	}
	hi = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < hi {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = hi + 1
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = be
	af = be
	goto av
b5:
	lO = m.Env.PyObject_GetAttr(m, e, em)
	a = m.M
	t = lO
	goto b6
b8:
	cv = eq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cv
	if cv == 0 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	es = cv
cD:
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = et
	if et != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto D
cC:
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	er = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < er {
		goto D
	}
	es = er
	goto cD
b9:
	cy = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cy {
		ex = cy
		goto cE
	}
	ew = cy + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ew
	ex = ew
cE:
	cz = 0
	lS = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if lS < 1 {
		c2 = ex
		hd = cz
		he = cz
		goto aE
	}
	ey = b + 48 | 4
	ez = b + 52
	cA = 0
	aH = cA
	cB = cA
	aI = cA
cF:
	lT = *(*int32)(unsafe.Add(a, uint32(g)+12))
	f = *(*int32)(unsafe.Add(a, uint32(lT+cB<<2)))
	eA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eA {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = eA + 1
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f
	eB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	lU = m.G13
	if eB == lU {
		goto cH
	}
	lV = m.G11
	if eB != lV {
		goto cI
	}
	eC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if eC != 2 {
		a1 = eC
		goto aF
	}
	eD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(eD)))
	eE = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < eE {
		eF = eD
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = eE + 1
	lW = *(*int32)(unsafe.Add(a, uint32(f)+12))
	eF = lW
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bA
	cC = *(*int32)(unsafe.Add(a, uint32(eF)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < eG {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = eG + 1
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cC
	cF = bA
aG:
	eO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eO {
		goto aH
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eP
	if eP != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	A = cF
K:
	if aH == 0 {
		goto L
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < e2 {
		goto L
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = e3
	if e3 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
L:
	e4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e4
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aI == e4 {
		goto M
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < e5 {
		goto M
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = e6
	if e6 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
M:
	e7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e7
	e8 = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[0])))
	cJ = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[13])))
	mg = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	a4 = m.Env.X_PyDict_GetItem_KnownHash(m, mf, cJ, mg)
	a = m.M
	if a4 == e7 {
		goto cL
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < e9 {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = e9 + 1
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a4
	a5 = a4
cN:
	B = 0
	fe = m.Env.PyObject_IsInstance(m, a3, a5)
	a = m.M
	if fe == -1 {
		fj = B
		goto aI
	}
	ff = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ff {
		goto aJ
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fg
	if fg != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aJ:
	fh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fh
	if fe == fh {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	mn = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[14])))
	mo = m.G5
	if cL == mo {
		goto cO
	}
	fi = *(*int32)(unsafe.Add(a, uint32(A)+4))
	mp = *(*int32)(unsafe.Add(a, uint32(fi)+84))
	mq = m.G33
	if fi == mq {
		goto aL
	}
	if mp&268435456 == 0 {
		goto aL
	}
cO:
	mr = m.Env.PyNumber_Remainder(m, cL, A)
	a = m.M
	aj = mr
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aj
	cM = 117
	if aj == 0 {
		y = B
		z = cM
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fk
	mt = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[15])))
	if ak == fk {
		y = B
		z = cM
		goto b
	}
	fl = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fl {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = fl + 1
cQ:
	mu = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[16])))
	a6 = m.Env.PyObject_Vectorcall(m, mv, ez, int32(-2147483647), ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a6
	fm = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fm {
		goto aM
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fn
	if fn != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	fo = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fo {
		goto aN
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fp
	if fp != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aN:
	if a6 == 0 {
		y = B
		z = cM
		goto b
	}
	fq = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fq {
		goto aO
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fr
	if fr != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	a7 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	mw = *(*int32)(unsafe.Add(a, uint32(a7)+92))
	cN = mw
cR:
	al = *(*int32)(unsafe.Add(a, uint32(cN)))
	if al == 0 {
		goto cS
	}
	mx = m.G5
	if al != mx {
		goto cT
	}
cS:
	fs = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	if fs != 0 {
		cN = fs
		goto cR
	}
	cO = 0
	am = cO
	h = cO
	j = cO
cU:
	fv = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[0])))
	cQ = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[17])))
	mA = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	a8 = m.Env.X_PyDict_GetItem_KnownHash(m, mz, cQ, mA)
	a = m.M
	if a8 == 0 {
		goto cV
	}
	fw = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fw {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = fw + 1
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a8
	T = a8
cX:
	mE = *(*int32)(unsafe.Add(a, uint32(T)+4))
	mF = m.G32
	if mE == mF {
		goto cY
	}
	U = T
	fC = -2147483647
	x = 0
	fD = ey
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = x
	mG = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = V
	if V == 0 {
		goto c0
	}
	fE = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fE {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = fE + 1
c1:
	fF = m.Env.PyObject_Vectorcall(m, U, fD, fC, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fF
	if x == 0 {
		goto N
	}
	fG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fG {
		goto N
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fH
	if fH != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
N:
	fI = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fI {
		goto aP
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fJ
	if fJ != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	fK = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fK {
		goto aQ
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fL
	if fL != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aQ:
	an = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if fF == 0 {
		goto c2
	}
	fM = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fM {
		goto aR
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fN
	if fN != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aR:
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fO
	if h == fO {
		goto O
	}
	fP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fP {
		goto O
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fQ
	if fQ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
O:
	if am == 0 {
		goto P
	}
	fR = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fR {
		goto P
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fS
	if fS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
P:
	if j == 0 {
		goto f
	}
	fT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fT {
		goto f
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fU
	if fU != 0 {
		goto f
	}
c3:
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c1
	mX = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
	if Y == c1 {
		goto c4
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < g7 {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = g7 + 1
c5:
	mY = m.G1
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[16])))
	bd = m.Env.PyObject_Vectorcall(m, mZ, ez, int32(-2147483648), Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bd
	g8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < g8 {
		goto aS
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = g9
	if g9 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if bd != 0 {
		goto c6
	}
c4:
	y = B
	z = 122
	goto b
aE:
	if 1073741823 < c2 {
		goto F
	}
	hf = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hf
	if hf != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto F
c7:
	m1 = *(*int32)(unsafe.Add(a, uint32(g)))
	c2 = m1
	hd = a3
	he = A
	goto aE
aK:
	hc = cB + 1
	m0 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if hc < m0 {
		aH = A
		cB = hc
		aI = a3
		goto cF
	}
	goto c7
aL:
	ms = m.Env.PyUnicode_Format(m, cL, A)
	a = m.M
	aj = ms
	goto cP
aI:
	y = fj
	z = 116
	goto b
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eU
	fc = m.G1
	if aJ != 0 {
		goto c9
	}
	fd = 29282
da:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fc + fd
	mk = m.G34
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	mm = m.Env.PyErr_Format(m, ml, fc+56102, b+32)
	a = m.M
	aT = cI
	aU = bB
	aV = 0
	goto e
db:
	eZ = 0
	md = m.T0[cH].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	me = Fn409(m, md, 2)
	a = m.M
	if me < eZ {
		aT = eZ
		aU = bB
		aV = i
		goto e
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < e0 {
		A = aJ
		goto K
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = e1
	if e1 != 0 {
		A = aJ
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	A = aJ
	goto K
aT:
	aT = eX
	aU = eY
	aV = 0
	goto e
cI:
	bB = 115
	i = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if i != 0 {
		goto dc
	}
	eQ = 0
	aT = eQ
	aU = bB
	aV = eQ
	goto e
dd:
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a2
	eM = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < eM {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = eM + 1
de:
	cE = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cE
	eN = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < eN {
		cF = a2
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = eN + 1
	cF = a2
	goto aG
aF:
	if a1 < 3 {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	lX = m.G1
	lY = m.G34
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	l7 = m.Env.PyErr_Format(m, lZ, lX+107363, b)
	a = m.M
	eI = 0
	aT = eI
	aU = 115
	aV = eI
	goto e
cH:
	eH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if eH == 2 {
		goto dd
	}
	a1 = eH
	goto aF
df:
	cD = 0
	eJ = 115
	if a1 < cD {
		eX = cD
		eY = eJ
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a1
	eK = m.G1
	if a1 == 1 {
		goto dg
	}
	eL = 29282
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eK + eL
	l8 = m.G34
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	ma = m.Env.PyErr_Format(m, l9, eK+56102, b+16)
	a = m.M
	aT = cD
	aU = eJ
	aV = 0
	goto e
dg:
	eL = 107899
	goto dh
dc:
	eR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eR {
		goto aU
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eS
	if eS != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aU:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cG
	mb = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(mb)+112))
	aJ = m.T0[cH].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aJ
	if aJ == cG {
		eU = cG
		goto di
	}
	eT = m.T0[cH].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eT
	if eT != 0 {
		goto db
	}
	eU = 1
di:
	eV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eV {
		goto aV
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eW
	if eW != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aV:
	cI = 0
	mc = Fn281(m)
	a = m.M
	if mc == cI {
		goto c8
	}
	eX = cI
	eY = bB
	goto aT
cL:
	fa = m.Env.PyErr_Occurred(m)
	a = m.M
	if fa == 0 {
		goto aW
	}
	mh = m.G20
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	mj = m.Env.PyErr_GivenExceptionMatches(m, fa, mi)
	a = m.M
	if mj != 0 {
		goto dj
	}
	fb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fb
	y = fb
	z = 116
	goto b
aW:
	cK = Fn278(m, cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cK
	if cK != 0 {
		a5 = cK
		goto cN
	}
	fj = 0
	goto aI
dj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aW
c9:
	fd = 107899
	goto da
cT:
	ft = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ft {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = ft + 1
dk:
	cP = *(*int32)(unsafe.Add(a, uint32(al)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < fu {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = fu + 1
dl:
	my = m.Env.PyException_GetTraceback(m, al)
	a = m.M
	am = al
	h = cP
	j = my
	goto cU
j:
	f7 = *(*int32)(unsafe.Add(a, uint32(a7)+88))
	mH = m.G16
	bE = 119
	if f7 == 0 {
		X = bE
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f7)+4))
	W = *(*int32)(unsafe.Add(a, uint32(mH)))
	if ao == W {
		goto Q
	}
	mI = *(*int32)(unsafe.Add(a, uint32(W)+4))
	f8 = *(*int32)(unsafe.Add(a, uint32(mI)+84))
	if f8&67108864 == 0 {
		goto dm
	}
	mJ = Fn412(m, ao, W)
	a = m.M
	cW = mJ
aX:
	if cW == 0 {
		X = bE
		goto k
	}
Q:
	gd = m.G1
	Fn277(m, gd+22653, 119, gd+2009)
	a = m.M
	Fn423(m, a7, b+108, b+100, b+104)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ge = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ge {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ge + 1
dn:
	gf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gf
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	gg = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mR
	ap = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[15])))
	if ap == gf {
		goto aY
	}
	gh = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gh {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = gh + 1
do:
	mS = m.G1
	mT = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[16])))
	bF = m.Env.PyObject_Vectorcall(m, mT, ey, int32(-2147483646), ap)
	a = m.M
	gi = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gi {
		goto aZ
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gj
	if gj != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aZ:
	if bF == 0 {
		goto aY
	}
	gk = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gk {
		goto a0
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = gl
	if gl != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
a0:
	gm = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gm {
		goto a1
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gn
	if gn != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a1:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bG == 0 {
		goto R
	}
	gp = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < gp {
		goto R
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = gq
	if gq != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	gr = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gr {
		goto a2
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gs
	if gs != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a2:
	gt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gt
	bH = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bH == gt {
		goto S
	}
	gu = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gu {
		goto S
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gv
	if gv != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
S:
	gw = *(*int32)(unsafe.Add(a, uint32(a7)+92))
	bI = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = am
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gx
	if bI == gx {
		goto T
	}
	gy = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < gy {
		goto T
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = gz
	if gz != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
T:
	if h == 0 {
		goto U
	}
	gA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gA {
		goto U
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gB
	if gB != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
U:
	if j == 0 {
		goto f
	}
	gC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gC {
		goto f
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gD
	if gD == 0 {
		goto c3
	}
	goto f
c0:
	f1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < f2 {
		goto a3
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = f3
	if f3 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
a3:
	f4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f4
	if x == f4 {
		goto j
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < f5 {
		goto j
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = f6
	if f6 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto j
g:
	fX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fX
	bD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bD == fX {
		goto V
	}
	fY = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < fY {
		goto V
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = fZ
	if fZ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
V:
	f0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f0
	goto j
cV:
	fx = m.Env.PyErr_Occurred(m)
	a = m.M
	if fx == 0 {
		goto dp
	}
	mB = m.G20
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	mD = m.Env.PyErr_GivenExceptionMatches(m, fx, mC)
	a = m.M
	if mD == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dp:
	cR = Fn278(m, cQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cR
	if cR == 0 {
		goto g
	}
	T = cR
	goto cX
cY:
	bC = *(*int32)(unsafe.Add(a, uint32(T)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(T)+12))
	fy = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < fy {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = fy + 1
dq:
	fz = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < fz {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = fz + 1
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bC
	fA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fA {
		goto a4
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fB
	if fB != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
a4:
	U = bC
	fC = 2
	x = cS
	fD = b + 48
	goto cZ
c2:
	if an == 0 {
		goto g
	}
	fV = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fV {
		goto g
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fW
	if fW != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	goto g
k:
	g0 = *(*int32)(unsafe.Add(a, uint32(a7)+92))
	bN = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = am
	if bN == 0 {
		goto W
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < g1 {
		goto W
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = g2
	if g2 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
W:
	if h == 0 {
		goto X
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < g3 {
		goto X
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = g4
	if g4 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
X:
	if j == 0 {
		y = B
		z = X
		goto b
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < g5 {
		y = B
		z = X
		goto b
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = g6
	if g6 != 0 {
		y = B
		z = X
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	y = B
	z = X
	goto b
dm:
	mK = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+84))
	if -1 < mL {
		goto o
	}
	if -1 < f8 {
		goto o
	}
	mM = *(*int32)(unsafe.Add(a, uint32(ao)+84))
	if mM&1073741824 == 0 {
		goto o
	}
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(W)+87)))
	if mN&64 == 0 {
		goto o
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ao)+172))
	if cT == 0 {
		goto ds
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(cT)+8))
	if f9 < 1 {
		X = bE
		goto k
	}
	cU = cT + 16
	ga = f9
dt:
	mO = *(*int32)(unsafe.Add(a, uint32(cU)))
	if mO == W {
		goto Q
	}
	gb = ga + -1
	if gb == 0 {
		X = bE
		goto k
	}
	cU = cU + 4
	ga = gb
	goto dt
o:
	mQ = m.Env.PyErr_GivenExceptionMatches(m, ao, W)
	a = m.M
	cW = mQ
	goto aX
ds:
	cV = ao
du:
	if cV == 0 {
		goto dv
	}
	gc = *(*int32)(unsafe.Add(a, uint32(cV)+128))
	if gc != W {
		cV = gc
		goto du
	}
	goto Q
dv:
	mP = m.G23
	cW = base.B2i32(W == mP)
	goto aX
aY:
	a9 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gE = *(*int32)(unsafe.Add(a, uint32(a9)+92))
	C = *(*int32)(unsafe.Add(a, uint32(gE)))
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(gE))) = cX
	if C == cX {
		goto dw
	}
	mU = m.G5
	if C != mU {
		goto dx
	}
dw:
	if C == 0 {
		goto Y
	}
	gF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gF {
		goto Y
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gG
	if gG != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
Y:
	gJ = 0
	bb = gJ
	gK = cX
	bc = gJ
dy:
	Fn423(m, a9, b+96, b+92, b+88)
	a = m.M
	gL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gL {
		goto a5
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gM
	if gM != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a5:
	gN = *(*int32)(unsafe.Add(a, uint32(a9)+92))
	bJ = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gK
	if bJ == 0 {
		goto Z
	}
	gO = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < gO {
		goto Z
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = gP
	if gP != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
Z:
	if bc == 0 {
		goto aa
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gQ {
		goto aa
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gR
	if gR != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aa:
	if bb == 0 {
		goto ab
	}
	gS = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gS {
		goto ab
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gT
	if gT != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
ab:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bL == 0 {
		goto a6
	}
	mV = *(*int32)(unsafe.Add(a, uint32(bL)+20))
	if mV == aK {
		goto a6
	}
	mW = m.Env.PyException_SetTraceback(m, bL, aK)
	a = m.M
a6:
	bM = *(*int32)(unsafe.Add(a, uint32(a9)+88))
	*(*int32)(unsafe.Add(a, uint32(a9)+88)) = bL
	if bM == 0 {
		goto ac
	}
	gU = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < gU {
		goto ac
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = gV
	if gV != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
ac:
	if bK == 0 {
		goto ad
	}
	gW = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < gW {
		goto ad
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = gX
	if gX != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
ad:
	if aK == 0 {
		goto ae
	}
	gY = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gY {
		goto ae
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gZ
	if gZ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ae:
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c0
	X = 121
	goto k
dx:
	cY = *(*int32)(unsafe.Add(a, uint32(C)+4))
	gH = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < gH {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = gH + 1
dz:
	ba = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if ba != 0 {
		goto dA
	}
	cZ = 0
a7:
	bb = cZ
	gK = C
	bc = cY
	goto dy
dA:
	gI = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gI {
		cZ = ba
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = gI + 1
	cZ = ba
	goto a7
c6:
	ha = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ha {
		goto a8
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = hb
	if hb != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	goto aK
cz:
	c6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	na = *(*int32)(unsafe.Add(a, uint32(c6)+84))
	nb = m.G38
	if c6 == nb {
		goto a9
	}
	if na&134217728 != 0 {
		goto a9
	}
	nc = m.G38
	nd = m.Env.PyType_IsSubtype(m, c6, nc)
	a = m.M
	if nd == 0 {
		goto dB
	}
a9:
	hk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hk
	hl = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[0])))
	c7 = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[19])))
	nf = *(*int32)(unsafe.Add(a, uint32(c7)+12))
	bf = m.Env.X_PyDict_GetItem_KnownHash(m, ne, c7, nf)
	a = m.M
	if bf == hk {
		goto dC
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < hm {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = hm + 1
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bf
	ab = bf
	goto ay
cA:
	hj = m.Env.PyErr_Occurred(m)
	a = m.M
	if hj == 0 {
		goto ba
	}
	m7 = m.G20
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	m9 = m.Env.PyErr_GivenExceptionMatches(m, hj, m8)
	a = m.M
	if m9 != 0 {
		goto dE
	}
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c4
	l = c4
	n = 124
	o = c4
	goto a
ba:
	c5 = Fn278(m, c3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c5
	if c5 != 0 {
		af = c5
		goto av
	}
	goto G
dE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ba
dB:
	bO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+87)))
	if nj&16 == 0 {
		goto dF
	}
	hp = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[0])))
	da = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[20])))
	nl = *(*int32)(unsafe.Add(a, uint32(da)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, nk, da, nl)
	a = m.M
	if bg == 0 {
		goto dG
	}
	hq = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < hq {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = hq + 1
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bg
	aa = bg
	goto aA
dC:
	hn = m.Env.PyErr_Occurred(m)
	a = m.M
	if hn == 0 {
		goto bb
	}
	ng = m.G20
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	ni = m.Env.PyErr_GivenExceptionMatches(m, hn, nh)
	a = m.M
	if ni != 0 {
		goto dI
	}
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c8
	l = c8
	n = 126
	o = c8
	goto a
bb:
	c9 = Fn278(m, c7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c9
	if c9 != 0 {
		ab = c9
		goto ay
	}
	ho = 0
	l = ho
	n = 126
	o = ho
	goto a
dI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bb
dF:
	hs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hs
	np = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[21])))
	nq = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	hu = *(*int32)(unsafe.Add(a, uint32(nq)+72))
	if hu == hs {
		goto dJ
	}
	nr = m.T0[hu].(func(*base.Module, int32, int32) int32)(m, bO, ht)
	a = m.M
	D = nr
dK:
	hv = 0
	if D != 0 {
		goto dL
	}
	l = hv
	n = 138
	o = 0
	goto a
dG:
	hr = m.Env.PyErr_Occurred(m)
	a = m.M
	if hr == 0 {
		goto bc
	}
	nm = m.G20
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	no = m.Env.PyErr_GivenExceptionMatches(m, hr, nn)
	a = m.M
	if no != 0 {
		goto dM
	}
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = db
	l = db
	n = 135
	o = db
	goto a
bc:
	dc = Fn278(m, da)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dc
	if dc != 0 {
		aa = dc
		goto aA
	}
	l = d
	n = 135
	o = 0
	goto a
dM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bc
dJ:
	ns = m.Env.PyObject_GetAttr(m, bO, ht)
	a = m.M
	D = ns
	goto dK
dL:
	nt = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[22])))
	nu = m.G5
	if dd == nu {
		goto dN
	}
	hw = *(*int32)(unsafe.Add(a, uint32(D)+4))
	nv = *(*int32)(unsafe.Add(a, uint32(hw)+84))
	nw = m.G33
	if hw == nw {
		goto bd
	}
	if nv&268435456 == 0 {
		goto bd
	}
dN:
	nx = m.Env.PyNumber_Remainder(m, dd, D)
	a = m.M
	aL = nx
dO:
	de = 137
	if aL == 0 {
		l = hv
		n = de
		o = D
		goto a
	}
	hx = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hx {
		goto be
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hy
	if hy != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
be:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aL
	nz = m.G16
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	aM = Fn261(m, nA, b+52, -2147483647, bh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aM
	Fn236(m, bh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bh
	hz = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < hz {
		goto bf
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = hA
	if hA != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bf:
	if aM != 0 {
		goto cy
	}
	bP = bh
	bQ = de
	goto l
bd:
	ny = m.Env.PyUnicode_Format(m, dd, D)
	a = m.M
	aL = ny
	goto dO
ct:
	bS = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	df = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	hE = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < hE {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = hE + 1
dP:
	hF = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < hF {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = hF + 1
dQ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bS
	hG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hG {
		goto bg
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hH
	if hH != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bg:
	bi = bS
	aq = df
	hI = 2
	hJ = b + 48
	goto cu
cx:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+100))
	hU = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < hU {
		goto bh
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = hV
	if hV != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
bh:
	hW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hW
	cb = hW
	goto n
cq:
	bT = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	hX = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < hX {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = hX + 1
dR:
	hY = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < hY {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = hY + 1
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bU
	hZ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < hZ {
		goto bi
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = h0
	if h0 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bi:
	bj = bU
	aN = bT
	h1 = 2
	h2 = b + 48
	goto cr
cs:
	bV = 127
	h8 = m.Env.PyObject_Size(m, as)
	a = m.M
	if h8 == -1 {
		ay = aO
		az = bV
		goto h
	}
	u = m.Env.PyLong_FromSsize_t(m, h8)
	a = m.M
	if u == 0 {
		ay = aO
		az = bV
		goto h
	}
	nG = *(*int32)(unsafe.Add(a, uint32(u)+4))
	nH = m.G33
	if nG != nH {
		goto dT
	}
	dh = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dh {
		ia = dh
		goto dU
	}
	h9 = dh + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = h9
	ia = h9
dU:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	bk = u
	dj = ia
dV:
	if 1073741823 < dj {
		goto bj
	}
	ib = dj + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ib
	if ib != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bj:
	ic = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	if ic == -1 {
		ay = aO
		az = bV
		goto h
	}
	id = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < id {
		goto bk
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = ie
	if ie != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bk:
	ig = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ig
	ih = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[0])))
	dk = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[23])))
	nK = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	bW = m.Env.X_PyDict_GetItem_KnownHash(m, nJ, dk, nK)
	a = m.M
	if bW == ig {
		goto dW
	}
	ii = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < ii {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = ii + 1
dX:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bW
dY:
	nO = m.G26
	if l5 == nO {
		goto bl
	}
	nP = m.G14
	if l5 == nP {
		goto bl
	}
	nQ = m.G5
	if l5 != nQ {
		goto dZ
	}
bl:
	nR = m.G26
	io = base.B2i32(l5 == nR)
d0:
	if io == 0 {
		goto d1
	}
	dl = 0
	dm = 129
	dn = m.Env.PyObject_Size(m, e)
	a = m.M
	if dn == -1 {
		goto af
	}
	ip = 10001
	if ip < dn {
		goto d2
	}
	iq = ip
d3:
	v = m.Env.PyLong_FromSsize_t(m, iq+-2)
	a = m.M
	if v == 0 {
		goto af
	}
	nS = *(*int32)(unsafe.Add(a, uint32(v)+4))
	nT = m.G33
	if nS != nT {
		goto d4
	}
	ir = *(*int32)(unsafe.Add(a, uint32(v)))
	if ir <= 1073741823 {
		goto d5
	}
	ac = v
ag:
	iv = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if iv == -1 {
		dz = ac
		dA = dm
		dB = dl
		goto ah
	}
	iw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < iw {
		goto bm
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ix
	if ix != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bm:
	iy = m.Env.PyLong_FromSsize_t(m, iv)
	a = m.M
	if iy == 0 {
		goto af
	}
	at = iy
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = at
	aP = m.Env.PyLong_FromSsize_t(m, ic+4)
	a = m.M
	if aP != 0 {
		goto d6
	}
	ay = 0
	az = 130
h:
	jy = 0
	b4 = ay
	b5 = az
	b6 = jy
	b7 = jy
ai:
	jz = 0
	cc = b4
	cd = b5
	ce = b6
	cf = b7
	cg = jz
	ch = jz
	ci = as
	goto E
ah:
	b4 = dz
	b5 = dA
	b6 = 0
	b7 = dB
	goto ai
dT:
	di = m.Env.PyObject_Str(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = di
	if di == 0 {
		dz = aO
		dA = bV
		dB = u
		goto ah
	}
	nI = *(*int32)(unsafe.Add(a, uint32(u)))
	bk = di
	dj = nI
	goto dV
dW:
	ij = m.Env.PyErr_Occurred(m)
	a = m.M
	if ij == 0 {
		goto bo
	}
	nL = m.G20
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	nN = m.Env.PyErr_GivenExceptionMatches(m, ij, nM)
	a = m.M
	if nN != 0 {
		goto d7
	}
	ik = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ik
	ay = ik
	az = 128
	goto h
bo:
	il = Fn278(m, dk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = il
	if il != 0 {
		goto dY
	}
	ay = 0
	az = 128
	goto h
d7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bo
dZ:
	im = 0
	in = m.Env.PyObject_IsTrue(m, l5)
	a = m.M
	if im <= in {
		io = in
		goto d0
	}
	ay = im
	az = 129
	goto h
af:
	dz = 0
	dA = dm
	dB = dl
	goto ah
d1:
	nV = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[24])))
	iz = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < iz {
		at = dp
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = iz + 1
	nW = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[24])))
	at = nX
	goto bn
d2:
	iq = dn
	goto d3
bp:
	if 1073741823 < do {
		ac = bX
		goto ag
	}
	iu = do + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = iu
	if iu != 0 {
		ac = bX
		goto ag
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	ac = bX
	goto ag
d4:
	it = m.Env.PyObject_Str(m, v)
	a = m.M
	if it != 0 {
		goto d8
	}
	b4 = 0
	b5 = dm
	b6 = v
	b7 = dl
	goto ai
d5:
	is = ir + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = is
	do = is
	bX = v
	goto bp
d8:
	nU = *(*int32)(unsafe.Add(a, uint32(v)))
	do = nU
	bX = it
	goto bp
d6:
	au = *(*int32)(unsafe.Add(a, uint32(b)+108))
	nY = *(*int32)(unsafe.Add(a, uint32(au)+4))
	nZ = m.G32
	if nY == nZ {
		goto d9
	}
	av = 0
	iE = b + 48 | 4
	bl = au
	iF = -2147483648
ea:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = av
	n0 = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[25])))
	if aw == 0 {
		iS = aP
		iT = av
		goto eb
	}
	iG = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < iG {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = iG + 1
ec:
	iH = m.Env.PyObject_Vectorcall(m, bl, iE, iF, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = iH
	if av == 0 {
		goto aj
	}
	iI = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < iI {
		goto aj
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = iJ
	if iJ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aj:
	iK = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < iK {
		goto bq
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = iL
	if iL != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	iM = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < iM {
		goto br
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = iN
	if iN != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
br:
	iO = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < iO {
		goto bs
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = iP
	if iP != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bs:
	iQ = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < iQ {
		goto bt
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = iR
	if iR != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bt:
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dr
	if iH != 0 {
		goto ed
	}
	iS = dr
	iT = dr
eb:
	b4 = iS
	b5 = 128
	b6 = 0
	b7 = iT
	goto ai
d9:
	bY = *(*int32)(unsafe.Add(a, uint32(au)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(au)+12))
	iA = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < iA {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = iA + 1
ee:
	iB = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < iB {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = iB + 1
ef:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bY
	iC = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < iC {
		goto bu
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = iD
	if iD != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bu:
	av = dq
	iE = b + 48
	bl = bY
	iF = 1
	goto ea
ed:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ds
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ds
	iU = m.G1
	n1 = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[0])))
	dt = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[26])))
	n2 = *(*int32)(unsafe.Add(a, uint32(dt)+12))
	bm = m.Env.X_PyDict_GetItem_KnownHash(m, n1, dt, n2)
	a = m.M
	if bm == ds {
		goto eg
	}
	iV = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < iV {
		E = bm
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = iV + 1
	E = bm
bv:
	n6 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	n7 = m.G32
	if n6 == n7 {
		goto eh
	}
	i2 = 0
	i3 = b + 52
	aQ = E
	i4 = -2147483648
ei:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i2
	n8 = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[27])))
	if ax == 0 {
		jc = aQ
		goto ej
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < i5 {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = i5 + 1
ek:
	n9 = m.Env.PyObject_Vectorcall(m, aQ, i3, i4, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = n9
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if b1 == 0 {
		goto ak
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < i6 {
		goto ak
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = i7
	if i7 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	i8 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < i8 {
		goto bw
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = i9
	if i9 != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bw:
	ja = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ja {
		goto bx
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = jb
	if jb != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bx:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if b2 != 0 {
		goto el
	}
	jc = 0
ej:
	ju = 0
	jv = 132
	jw = jc
em:
	jx = 0
	cc = ju
	cd = jv
	ce = jw
	cf = jx
	cg = jx
	ch = bZ
	ci = as
	goto E
by:
	jt = 0
	ju = jt
	jv = 132
	jw = jt
	goto em
eg:
	iW = m.Env.PyErr_Occurred(m)
	a = m.M
	if iW == 0 {
		goto en
	}
	n3 = m.G20
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	n5 = m.Env.PyErr_GivenExceptionMatches(m, iW, n4)
	a = m.M
	if n5 == 0 {
		goto by
	}
	m.Env.PyErr_Clear(m)
	a = m.M
en:
	iX = Fn278(m, dt)
	a = m.M
	if iX == 0 {
		goto by
	}
	E = iX
	goto bv
eh:
	b0 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b0
	du = *(*int32)(unsafe.Add(a, uint32(E)+8))
	iY = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < iY {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = iY + 1
eo:
	iZ = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < iZ {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = iZ + 1
ep:
	i0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < i0 {
		goto bz
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = i1
	if i1 != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bz:
	i2 = b0
	i3 = b + 48
	aQ = du
	i4 = 1
	goto ei
el:
	jd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = jd
	oa = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[28])))
	ad = Fn259(m, ob)
	a = m.M
	if ad != 0 {
		goto eq
	}
	dx = jd
	dy = 0
bA:
	cc = dx
	cd = 133
	ce = dy
	cf = 0
	cg = b2
	ch = bZ
	ci = as
	goto E
er:
	jq = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < jq {
		goto bB
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = jr
	if jr != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bB:
	js = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = js
	jP = b2
	jQ = bZ
	jR = as
	jS = js
	goto au
eq:
	oc = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	od = m.G32
	if oc == od {
		goto es
	}
	aR = ad
	b3 = 0
	ji = -2147483647
	jj = b + 48 | 4
et:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b3
	oe = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ae
	if ae != 0 {
		goto eu
	}
	dx = aR
	dy = b3
	goto bA
es:
	dv = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	je = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < je {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = je + 1
ev:
	jf = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < jf {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = jf + 1
ew:
	jg = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < jg {
		goto bC
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = jh
	if jh != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bC:
	aR = dv
	b3 = dw
	ji = 2
	jj = b + 48
	goto et
eu:
	jk = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < jk {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = jk + 1
ex:
	bn = m.Env.PyObject_Vectorcall(m, aR, jj, ji, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bn
	Fn236(m, b3)
	a = m.M
	jl = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < jl {
		goto bD
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = jm
	if jm != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bD:
	jn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = jn
	jo = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < jo {
		goto bE
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = jp
	if jp != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bE:
	if bn != 0 {
		goto er
	}
	dx = jn
	dy = 0
	goto bA
cn:
	b8 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	jA = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < jA {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = jA + 1
ey:
	jB = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < jB {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = jB + 1
ez:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b9
	jC = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < jC {
		goto bF
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = jD
	if jD != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bF:
	bo = b9
	jE = 2
	jF = b + 48
	aS = b8
	goto co
bN:
	ck = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	kc = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < kc {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = kc + 1
eA:
	kd = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < kd {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = kd + 1
eB:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cl
	ke = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ke {
		goto bG
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = kf
	if kf != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bG:
	bq = cl
	kg = 1
	kh = b + 48
	aW = ck
	goto bO
bR:
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	kq = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < kq {
		goto bH
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = kr
	if kr != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	ks = m.G5
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	if 1073741823 < kt {
		cr = b
		cs = ks
		goto C
	}
	dR = m.G5
	ku = kt + 1
	*(*int32)(unsafe.Add(a, uint32(dR))) = ku
	dT = dR
	cp = b
	dU = ku
	cq = dR
	goto bV
}
func Fn1093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dx, jU, b, jV, ci, cj, dy, ck, jW, jX, ai, bn, jY, jZ, j0, bo int32
	var dz, s, dA, dB, dC, j1, cl, j2, aI, dD, bp, j3, j4, j5, dE, dF int32
	var dG, j6, j7, j8, dH, cm, dI, W, j9, ka, bq, br, dJ, dK, dL, dM int32
	var dN, aJ, aq, dO, dP, d, dQ, dR, dS, dT, dU, cn, aK, aL, ar, bs int32
	var dV, kb, co, kc, aM, dW, dX, kd, ke, kf, dY, cp, aN, dZ, d0, d1 int32
	var d2, d3, d4, d5, d6, d7, kg, cq, kh, aO, d8, d9, ki, kj, kk, ea int32
	var cr, X, kl, km, bt, bu, eb, ec, ed, ee, aP, as, ef, eg, i, eh int32
	var ei, bv, ej, ek, el, Y, em, kn, ko, en, eo, bw, ep, kp, eq, bx int32
	var er, es, aQ, kq, kr, ks, kt, cs, et, eu, ku, kv, kw, aR, ev, aS int32
	var ew, ct, cu, ex, ey, v, ez, eA, cv, kx, cw, at, aT, eB, eC, eD int32
	var eE, ky, eF, eG, kz, kA, kB, eH, kC, kD, cx, eI, eJ, r, O, eK int32
	var eL, kE, kF, eM, by, eN, kG, eO, kH, kI, kJ, cy, bz, eP, eQ, e int32
	var c, eR, eS, kK, kL, eT, K, eU, eV, eW, eX, kM, kN, kO, kP, eY int32
	var eZ, e0, e1, e2, e3, e4, Z, kQ, cz, aj, kR, e5, cA, e6, cB, e7 int32
	var kS, ak, L, N, e8, e9, kT, cC, kU, aU, fa, fb, kV, kW, kX, cD int32
	var cE, cF, aa, kY, kZ, bA, bB, fc, fd, fe, ff, aV, fg, au, fh, j int32
	var fi, fj, bC, fk, fl, fm, k0, k1, fn, fo, bD, fp, k2, fq, cG, fr int32
	var fs, aW, k3, k4, k5, k6, cH, ft, fu, k7, k8, k9, cI, aX, fv, cJ int32
	var fw, cK, fx, fy, fz, w, fA, fB, cL, la, cM, P, fC, fD, fE, fF int32
	var fG, lb, fH, fI, lc, ld, le, lf, lg, fJ, fK, al, fL, fM, bE, fN int32
	var fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, lh, cN, li, aY, fY, fZ int32
	var lj, lk, ll, f0, cO, ab, lm, ln, bF, bG, f1, f2, f3, f4, f5, aZ int32
	var av, f6, k, f7, f8, bH, f9, ga, gb, ac, gc, lo, lp, gd, ge, bI int32
	var gf, lq, gg, cP, gh, gi, a0, lr, ls, lt, lu, cQ, gj, gk, lv, lw int32
	var lx, a1, gl, cR, gm, cS, gn, gp, x, gq, gr, cT, ly, cU, aw, gs int32
	var gt, gu, gv, gw, lz, gx, gy, lA, lB, lC, gz, lD, lE, gA, gB, bJ int32
	var gC, gD, lF, gE, gF, E, F, bK, gG, gH, gI, gJ, bL, gK, gL, gM int32
	var gN, ad, cV, gO, ax, gP, ay, gQ, Q, f, gR, lG, cW, lH, a2, gS int32
	var gT, lI, lJ, lK, gU, R, lL, gV, lM, gW, lN, lO, h, cX, gX, gY int32
	var lP, lQ, lR, lS, gZ, lT, g0, cY, g1, cZ, c0, g2, g3, c1, g4, lU int32
	var a3, g5, c2, c3, g6, lV, g7, c4, az, lW, lX, lY, bM, c5, g8, c6 int32
	var g9, lZ, ha, c7, hb, l4, hc, a4, c8, l5, bN, hd, he, l6, l7, bO int32
	var hf, hg, hh, hi, hj, hk, a5, bP, l8, c9, l9, a6, hl, hm, ma, mb int32
	var mc, hn, S, md, me, da, db, ho, hp, hq, hr, a7, aA, hs, ht, l int32
	var hu, hv, hw, hx, dc, a8, hy, mf, mg, hz, hA, bQ, hB, mh, hC, dd int32
	var hD, hE, a9, mi, mj, mk, ml, de, hF, hG, mm, mn, mo, bR, hH, df int32
	var hI, dg, hJ, hK, ba, bb, hL, hM, y, bS, hN, hO, hP, mp, dh, ae int32
	var bc, hQ, mq, mr, hR, hS, hT, hU, hV, bd, be, hW, hX, ms, di, mt int32
	var mu, g, n, mv, mw, hY, bT, hZ, mx, h0, my, mz, mA, dj, bU, h1 int32
	var h2, mB, mC, mD, mE, h3, h4, h5, bf, aB, bV, h6, mF, dk, mG, bg int32
	var h7, h8, mH, mI, mJ, h9, dl, bh, ia, ib, ic, id, ie, ig, ih, ii int32
	var mK, dm, mL, bi, ij, ik, mM, mN, mO, il, dn, af, mP, mQ, bW, bX int32
	var im, in, io, ip, bj, aC, iq, ir, o, is, it, bY, iu, iv, iw, ag int32
	var ix, mR, mS, iy, iz, bZ, iA, mT, iB, do, iC, iD, bk, mU, mV, mW int32
	var mX, dp, iE, iF, mY, mZ, m0, bl, iG, dq, iH, dr, iI, iJ, z, iK int32
	var iL, ds, m1, dt, aD, iM, iN, iO, iP, iQ, m2, iR, iS, m3, m4, m5 int32
	var iT, m6, m7, iU, iV, aE, iW, iX, iY, iZ, i0, i1, m8, am, b0, b1 int32
	var b2, i2, i3, m9, du, dv, i4, p, q, i5, i6, i7, i8, i9, ja, jb int32
	var jc, jd, na, je, jf, nb, nc, nd, jg, aF, aG, aH, jh, b3, b4, b5 int32
	var b6, b7, ji, b8, jj, jk, jl, jm, jn, jo, jp, A, B, C, D, jq int32
	var jr, js, jt, ju, jv, jw, t, u, b9, T, G, U, H, V, ah, I int32
	var J, ca, jx, jy, cb, jz, jA, cc, jB, jC, jD, jE, jF, jG, jH, jI int32
	var jJ, jK, jL, dw, cd, ce, cf, cg, jM, jN, an, ao, ap, jO, jP, jQ int32
	var jR, ch, jS, jT, bm int32
	var ne int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = j0, j5, kt, kw, kB, k6, k9, le, lu, lx, lC, l7, ml, mo, mX, m0
	_, _ = m5, nd
	dx = 0
	jU = m.G0
	b = jU - 320
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = dx
	jV = m.G1
	ne = *(*int64)(unsafe.Add(a, uint32(jV)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ne
	if l3 == dx {
		goto af
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ci < 0 {
		goto f
	}
	if ci == 0 {
		goto af
	}
	switch l2 {
	case 0:
		goto ag
	case 1:
		goto bx
	default:
	}
by:
	*(*int32)(unsafe.Add(a, uint32(b+256))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 1
	bp = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bp + 51747
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bp + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bp + 107899
	j3 = m.G16
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	j5 = m.Env.PyErr_Format(m, j4, bp+107279, b+240)
	a = m.M
f:
	dI = m.G1
	Fn780(m, dI+51720, 1388, dI+2244)
	a = m.M
	bm = 0
m:
	m.G0 = b + 320
	return bm
n:
	if ap == 0 {
		goto s
	}
	jO = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < jO {
		goto s
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = jP
	if jP != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
s:
	if ao == 0 {
		goto t
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < jQ {
		goto t
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = jR
	if jR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
t:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if ch == 0 {
		bm = an
		goto m
	}
	jS = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < jS {
		bm = an
		goto m
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = jT
	if jT != 0 {
		bm = an
		goto m
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
	bm = an
	goto m
ah:
	jM = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < jM {
		an = ce
		ao = cf
		ap = cg
		goto n
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = jN
	if jN != 0 {
		an = ce
		ao = cf
		ap = cg
		goto n
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
	an = ce
	ao = cf
	ap = cg
	goto n
d:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if ca == 0 {
		goto u
	}
	jx = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < jx {
		goto u
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = jy
	if jy != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
u:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if cb == 0 {
		goto v
	}
	jz = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < jz {
		goto v
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = jA
	if jA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
v:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if cc == 0 {
		goto w
	}
	jB = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < jB {
		goto w
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = jC
	if jC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
w:
	if J == 0 {
		goto x
	}
	jD = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < jD {
		goto x
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = jE
	if jE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
x:
	if I == 0 {
		goto y
	}
	jF = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < jF {
		goto y
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = jG
	if jG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
y:
	if G == 0 {
		goto z
	}
	jH = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < jH {
		goto z
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = jI
	if jI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
z:
	if H == 0 {
		goto A
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < jJ {
		goto A
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = jK
	if jK != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
A:
	jL = m.G1
	Fn780(m, jL+51720, ah, jL+2244)
	a = m.M
	dw = 0
	if T == dw {
		an = dw
		ao = U
		ap = V
		goto n
	}
	cd = T
	ce = dw
	cf = U
	cg = V
	goto ah
bz:
	aL = 0
	ar = Fn948(m, s, aL, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = ar
	bs = 1395
	if ar == aL {
		t = aL
		u = bs
		goto b
	}
	dV = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[31])))
	co = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[32])))
	kc = *(*int32)(unsafe.Add(a, uint32(co)+12))
	aM = m.Env.X_PyDict_GetItem_KnownHash(m, kb, co, kc)
	a = m.M
	if aM == 0 {
		goto bA
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dW {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = dW + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = aM
	aN = aM
bC:
	dZ = 0
	d0 = m.Env.PySequence_Contains(m, aN, ar)
	a = m.M
	if d0 < dZ {
		t = dZ
		u = bs
		goto b
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < d1 {
		goto ai
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = d2
	if d2 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ai:
	d3 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < d3 {
		goto aj
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = d4
	if d4 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aj:
	d5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = d5
	if d0 == 1 {
		goto bD
	}
	e = d5
	c = s
h:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = c
	eR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eR {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eR + 1
bE:
	eS = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = kK
	kL = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = c
	eT = 0
	K = m.Env.PyObject_VectorcallMethod(m, kL, b+312, int32(-2147483646), eT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = K
	eU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eU {
		goto ak
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eV
	if eV != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ak:
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = eW
	eX = 1398
	if K == eW {
		A = eT
		B = e
		C = c
		D = eX
		goto c
	}
	kM = m.G26
	if K == kM {
		goto al
	}
	kN = m.G14
	if K == kN {
		goto al
	}
	kO = m.G5
	if K != kO {
		goto bF
	}
al:
	kP = m.G26
	e0 = base.B2i32(K == kP)
bG:
	e1 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < e1 {
		goto am
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = e2
	if e2 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
am:
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = e3
	if e0 == e3 {
		goto bH
	}
	e4 = b + 316
	Z = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	kQ = *(*int32)(unsafe.Add(a, uint32(Z)+92))
	cz = kQ
bI:
	aj = *(*int32)(unsafe.Add(a, uint32(cz)))
	if aj == 0 {
		goto bJ
	}
	kR = m.G5
	if aj != kR {
		goto bK
	}
bJ:
	e5 = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	if e5 != 0 {
		cz = e5
		goto bI
	}
	cA = 0
	ak = cA
	L = cA
	N = cA
bL:
	e8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = e8
	e9 = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[31])))
	cC = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[35])))
	kU = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, kT, cC, kU)
	a = m.M
	if aU == e8 {
		goto bM
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fa {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = fa + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aU
	aa = aU
bO:
	kY = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	kZ = m.G32
	if kY == kZ {
		goto bP
	}
	aV = aa
	fg = -2147483647
	au = 0
	fh = e4
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = au
	j = Fn772(m, aV, fh, fg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = j
	if au == 0 {
		goto B
	}
	fi = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fi {
		goto B
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fj
	if fj != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
B:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bC
	fk = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fk {
		goto an
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fl
	if fl != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
an:
	if j == 0 {
		cI = bC
		goto C
	}
	fm = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k0 = m.G13
	if fm == k0 {
		goto bR
	}
	k1 = m.G11
	if fm != k1 {
		goto bS
	}
	fn = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if fn != 2 {
		aW = fn
		goto ao
	}
	fo = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(fo)))
	fp = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < fp {
		fq = fo
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = fp + 1
	k2 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	fq = k2
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bD
	cG = *(*int32)(unsafe.Add(a, uint32(fq)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < fr {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = fr + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = cG
	cK = bD
ap:
	fx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fx {
		goto aq
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fy
	if fy != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	al = cK
D:
	if e == 0 {
		goto E
	}
	fL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fL {
		goto E
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fM
	if fM != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 0
	bE = *(*int32)(unsafe.Add(a, uint32(b)+308))
	fN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fN {
		goto ar
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fO
	if fO != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ar:
	fP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = fP
	if L == fP {
		goto F
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fQ {
		goto F
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fR
	if fR != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
F:
	if ak == 0 {
		goto G
	}
	fS = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fS {
		goto G
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fT
	if fT != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
G:
	if N == 0 {
		g = bE
		n = al
		goto i
	}
	fU = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fU {
		g = bE
		n = al
		goto i
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fV
	if fV != 0 {
		g = bE
		n = al
		goto i
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	g = bE
	n = al
i:
	mv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mw = m.G11
	if mv != mw {
		goto bV
	}
	hY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if hY <= bT {
		goto as
	}
	if bT <= hY>>1 {
		goto as
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hZ {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = hZ + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bT + 1
	mx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(mx+bT<<2))) = n
o:
	mB = m.G26
	if g == mB {
		goto at
	}
	mC = m.G14
	if g == mC {
		goto at
	}
	mD = m.G5
	if g != mD {
		goto bX
	}
at:
	mE = m.G26
	h5 = base.B2i32(g == mE)
bY:
	if h5 != 0 {
		goto bZ
	}
	am = g
	b0 = n
au:
	b1 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = b1
	if b1 != 0 {
		goto b0
	}
	b2 = 0
	T = d
	G = b2
	U = am
	H = b2
	V = b0
	ah = 1411
	I = b2
	J = b2
	goto d
H:
	aK = 0
	T = aK
	G = aK
	U = s
	H = cn
	V = aK
	ah = 1394
	I = aK
	J = aK
	goto d
av:
	j9 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	ka = m.G32
	if j9 == ka {
		goto b1
	}
	dN = b + 316
	aJ = W
	aq = 0
	dO = -2147483648
b2:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = dP
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aq
	d = Fn772(m, aJ, dN, dO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = d
	if aq == dP {
		goto I
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dQ {
		goto I
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dR
	if dR != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
I:
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dT {
		goto aw
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dU
	if dU != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	if d != 0 {
		goto bz
	}
	cn = dS
	goto H
b3:
	dG = m.Env.PyErr_Occurred(m)
	a = m.M
	if dG == 0 {
		goto ax
	}
	j6 = m.G20
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	j8 = m.Env.PyErr_GivenExceptionMatches(m, dG, j7)
	a = m.M
	if j8 != 0 {
		goto b4
	}
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = dH
	cn = dH
	goto H
b5:
	if ai == 0 {
		goto f
	}
	dE = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dE {
		goto f
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dF
	if dF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto f
J:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 0
	dA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dA {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = dA + 1
b6:
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = dB
	dC = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[31])))
	cl = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[36])))
	j2 = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, j1, cl, j2)
	a = m.M
	if aI == dB {
		goto b3
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dD {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = dD + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = aI
	W = aI
	goto av
af:
	if l2 != 1 {
		goto by
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l1)))
	dz = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < dz {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = dz + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bo
	s = bo
	goto J
ag:
	ck = 0
	jW = m.G1
	jX = Fn927(m, l3, l1+l2<<2, b+312, ck, b+296, l2, ci, jW+51747, ck)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if jX < ck {
		goto b5
	}
	if l2 != 0 {
		s = ai
		goto J
	}
	if ai != 0 {
		s = ai
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b+288))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = 1
	bn = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bn + 51747
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bn + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bn + 107899
	jY = m.G16
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	j0 = m.Env.PyErr_Format(m, jZ, bn+107279, b+272)
	a = m.M
	goto f
bx:
	cj = *(*int32)(unsafe.Add(a, uint32(l1)))
	dy = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < dy {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = dy + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cj
	goto ag
ax:
	cm = Fn783(m, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = cm
	if cm != 0 {
		W = cm
		goto av
	}
	cn = 0
	goto H
b4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ax
b1:
	bq = *(*int32)(unsafe.Add(a, uint32(W)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(W)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < dJ {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = dJ + 1
ca:
	dK = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < dK {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = dK + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = br
	dL = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dL {
		goto ay
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dM
	if dM != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ay:
	dN = b + 312
	aJ = br
	aq = bq
	dO = 1
	goto b2
b:
	b9 = 0
	T = d
	G = b9
	U = s
	H = t
	V = b9
	ah = u
	I = b9
	J = b9
	goto d
bA:
	dX = m.Env.PyErr_Occurred(m)
	a = m.M
	if dX == 0 {
		goto az
	}
	kd = m.G20
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	kf = m.Env.PyErr_GivenExceptionMatches(m, dX, ke)
	a = m.M
	if kf != 0 {
		goto cc
	}
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = dY
	t = dY
	u = bs
	goto b
az:
	cp = Fn783(m, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = cp
	if cp == 0 {
		t = aL
		u = bs
		goto b
	}
	aN = cp
	goto bC
cc:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto az
aA:
	T = d
	G = jr
	U = ju
	H = js
	V = jt
	ah = jv
	I = jw
	J = 0
	goto d
c:
	jq = 0
	jr = jq
	js = A
	jt = B
	ju = C
	jv = D
	jw = jq
	goto aA
aB:
	A = jp
	B = r
	C = O
	D = 1397
	goto c
bD:
	d6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = d6
	d7 = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[31])))
	cq = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[37])))
	kh = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, kg, cq, kh)
	a = m.M
	if aO == d6 {
		goto cd
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < d8 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = d8 + 1
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aO
	X = aO
cf:
	kl = *(*int32)(unsafe.Add(a, uint32(X)+4))
	km = m.G32
	if kl == km {
		goto cg
	}
	aP = X
	as = 0
	ef = b + 316
	eg = -2147483647
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = as
	i = Fn772(m, aP, ef, eg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = i
	if as == 0 {
		goto K
	}
	eh = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eh {
		goto K
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ei
	if ei != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
K:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bv
	ej = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ej {
		goto aC
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ek
	if ek != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aC:
	el = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = el
	Y = 1396
	if i == el {
		t = bv
		u = Y
		goto b
	}
	em = *(*int32)(unsafe.Add(a, uint32(i)+4))
	kn = m.G13
	if em == kn {
		goto ci
	}
	ko = m.G11
	if em != ko {
		goto cj
	}
	en = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if en != 2 {
		aQ = en
		goto aD
	}
	eo = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ep {
		eq = eo
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = ep + 1
	kp = *(*int32)(unsafe.Add(a, uint32(i)+12))
	eq = kp
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(eq)+4))
	er = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < er {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = er + 1
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bx
	ct = bw
	cu = bx
aE:
	ex = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ex {
		goto aF
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ey
	if ey != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	r = ct
	O = cu
L:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 0
	eK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eK {
		goto aG
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eL
	if eL != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 0
	kE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	kF = m.G11
	if kE != kF {
		goto cm
	}
	eM = *(*int32)(unsafe.Add(a, uint32(d)+16))
	by = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if eM <= by {
		goto aH
	}
	if by <= eM>>1 {
		goto aH
	}
	eN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eN {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = eN + 1
cn:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = by + 1
	kG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(kG+by<<2))) = r
	e = r
	c = O
	goto h
cd:
	d9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d9 == 0 {
		goto aI
	}
	ki = m.G20
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	kk = m.Env.PyErr_GivenExceptionMatches(m, d9, kj)
	a = m.M
	if kk != 0 {
		goto co
	}
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ea
	t = ea
	u = 1396
	goto b
aI:
	cr = Fn783(m, cq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cr
	if cr != 0 {
		X = cr
		goto cf
	}
	t = 0
	u = 1396
	goto b
co:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aI
cg:
	bt = *(*int32)(unsafe.Add(a, uint32(X)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(X)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < eb {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = eb + 1
cp:
	ec = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ec {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = ec + 1
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bu
	ed = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ed {
		goto aJ
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ee
	if ee != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aJ:
	aP = bu
	as = bt
	ef = b + 312
	eg = 2
	goto ch
cj:
	v = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if v == 0 {
		t = bv
		u = Y
		goto b
	}
	ez = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ez {
		goto aK
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eA
	if eA != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aK:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = cv
	kx = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(kx)+112))
	at = m.T0[cw].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = at
	if at == cv {
		eB = cv
		goto cr
	}
	aT = m.T0[cw].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = aT
	if aT != 0 {
		goto cs
	}
	eB = 1
cr:
	eC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eC {
		goto aL
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eD
	if eD != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aL:
	eE = 0
	ky = Fn1035(m)
	a = m.M
	if ky != 0 {
		t = eE
		u = Y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = eB
	eF = m.G1
	if at != 0 {
		goto ct
	}
	eG = 29282
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = eF + eG
	kz = m.G34
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	kB = m.Env.PyErr_Format(m, kA, eF+56102, b+224)
	a = m.M
	t = eE
	u = Y
	goto b
cv:
	aR = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aR
	ev = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ev {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = ev + 1
cw:
	aS = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = aS
	ew = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ew {
		ct = aR
		cu = aS
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = ew + 1
	ct = aR
	cu = aS
	goto aE
aD:
	if aQ < 3 {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 2
	kq = m.G1
	kr = m.G34
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	kt = m.Env.PyErr_Format(m, ks, kq+107363, b+192)
	a = m.M
	t = bv
	u = Y
	goto b
ci:
	es = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if es == 2 {
		goto cv
	}
	aQ = es
	goto aD
cx:
	cs = 0
	if aQ < cs {
		t = cs
		u = Y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aQ
	et = m.G1
	if aQ == 1 {
		goto cy
	}
	eu = 29282
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = et + eu
	ku = m.G34
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	kw = m.Env.PyErr_Format(m, kv, et+56102, b+208)
	a = m.M
	t = cs
	u = Y
	goto b
cy:
	eu = 107899
	goto cz
cs:
	eH = 0
	kC = m.T0[cw].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	kD = Fn1038(m, kC, 2)
	a = m.M
	if eH <= kD {
		goto cA
	}
	cx = 0
	T = d
	G = cx
	U = s
	H = eH
	V = cx
	ah = Y
	I = cx
	J = v
	goto d
ct:
	eG = 107899
	goto cu
cA:
	eI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eI {
		r = at
		O = aT
		goto L
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eJ
	if eJ != 0 {
		r = at
		O = aT
		goto L
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	r = at
	O = aT
	goto L
cm:
	kI = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = d
	cy = 0
	bz = m.Env.PyObject_VectorcallMethod(m, kJ, b+312, int32(-2147483646), cy)
	a = m.M
	if bz == cy {
		jp = cy
		goto aB
	}
	eP = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < eP {
		e = r
		c = O
		goto h
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = eQ
	if eQ != 0 {
		e = r
		c = O
		goto h
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	e = r
	c = O
	goto h
aH:
	eO = 0
	kH = m.Env.PyList_Append(m, d, r)
	a = m.M
	if eO <= kH {
		e = r
		c = O
		goto h
	}
	jp = eO
	goto aB
bF:
	eY = 0
	eZ = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	if eZ < eY {
		A = eY
		B = e
		C = c
		D = eX
		goto c
	}
	e0 = eZ
	goto bG
p:
	ji = *(*int32)(unsafe.Add(a, uint32(Z)+92))
	b8 = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = ak
	if b8 == 0 {
		goto M
	}
	jj = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < jj {
		goto M
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = jk
	if jk != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
M:
	if L == 0 {
		goto N
	}
	jl = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < jl {
		goto N
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = jm
	if jm != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
N:
	if N == 0 {
		goto O
	}
	jn = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < jn {
		goto O
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = jo
	if jo != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
O:
	T = d
	G = b7
	U = c
	H = b3
	V = e
	ah = b4
	I = b5
	J = b6
	goto d
g:
	jh = 0
	b3 = aF
	b4 = aG
	b5 = jh
	b6 = jh
	b7 = aH
	goto p
aM:
	jg = 0
	aF = jg
	aG = 1401
	aH = jg
	goto g
aN:
	aF = a5
	aG = 1404
	aH = 0
	goto g
aO:
	jb = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < jb {
		goto aP
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = jc
	if jc != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aP:
	jd = 0
	na = Fn1035(m)
	a = m.M
	if na != 0 {
		aF = jd
		aG = a8
		aH = ae
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ja
	je = m.G1
	if ae != 0 {
		goto cB
	}
	jf = 29282
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = je + jf
	nb = m.G34
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	nd = m.Env.PyErr_Format(m, nc, je+56102, b+128)
	a = m.M
	aF = jd
	aG = a8
	aH = ae
	goto g
e:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if bK == 0 {
		goto P
	}
	gG = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < gG {
		goto P
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = gH
	if gH != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
P:
	if F == 0 {
		goto Q
	}
	gI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gI {
		goto Q
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gJ
	if gJ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
Q:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if bL == 0 {
		goto R
	}
	gK = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < gK {
		goto R
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = gL
	if gL != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
R:
	if E == 0 {
		goto S
	}
	gM = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gM {
		goto S
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gN
	if gN != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
S:
	ad = *(*int32)(unsafe.Add(a, uint32(Z)+88))
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(Z)+88)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = ad
	if ad != 0 {
		goto cD
	}
	gO = 0
	Q = gO
	f = gO
T:
	gR = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[31])))
	cW = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[39])))
	lH = *(*int32)(unsafe.Add(a, uint32(cW)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, lG, cW, lH)
	a = m.M
	if a2 == 0 {
		goto cE
	}
	gS = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gS {
		R = a2
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = gS + 1
	R = a2
aQ:
	lL = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[40])))
	lM = *(*int32)(unsafe.Add(a, uint32(R)+4))
	gW = *(*int32)(unsafe.Add(a, uint32(lM)+72))
	if gW == 0 {
		goto cF
	}
	lN = m.T0[gW].(func(*base.Module, int32, int32) int32)(m, R, gV)
	a = m.M
	h = lN
cG:
	if h != 0 {
		goto cH
	}
	cX = 0
	b3 = cX
	b4 = 1401
	b5 = cX
	b6 = R
	b7 = cX
	goto p
bH:
	fW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = fW
	fX = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[31])))
	cN = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[41])))
	li = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, lh, cN, li)
	a = m.M
	if aY == fW {
		goto cI
	}
	fY = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fY {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = fY + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aY
	ab = aY
cK:
	lm = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ln = m.G32
	if lm == ln {
		goto cL
	}
	f5 = b + 316
	aZ = ab
	av = 0
	f6 = -2147483647
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = av
	k = Fn772(m, aZ, f5, f6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = k
	if av == 0 {
		goto U
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < f7 {
		goto U
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = f8
	if f8 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
U:
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bH
	f9 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < f9 {
		goto aR
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ga
	if ga != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aR:
	gb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = gb
	ac = 1406
	if k == gb {
		A = bH
		B = e
		C = c
		D = ac
		goto c
	}
	gc = *(*int32)(unsafe.Add(a, uint32(k)+4))
	lo = m.G13
	if gc == lo {
		goto cN
	}
	lp = m.G11
	if gc != lp {
		goto cO
	}
	gd = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if gd != 2 {
		a0 = gd
		goto aS
	}
	ge = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(ge)))
	gf = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < gf {
		gg = ge
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = gf + 1
	lq = *(*int32)(unsafe.Add(a, uint32(k)+12))
	gg = lq
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bI
	cP = *(*int32)(unsafe.Add(a, uint32(gg)+4))
	gh = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < gh {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = gh + 1
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = cP
	cS = bI
aT:
	gn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gn {
		goto aU
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gp
	if gp != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	bJ = cS
V:
	if e == 0 {
		goto W
	}
	gC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gC {
		goto W
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gD
	if gD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 0
	lF = *(*int32)(unsafe.Add(a, uint32(b)+308))
	gE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gE {
		goto aV
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gF
	if gF != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 0
	g = lF
	n = bJ
	goto i
bK:
	e6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < e6 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = e6 + 1
cR:
	cB = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < e7 {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = e7 + 1
cS:
	kS = m.Env.PyException_GetTraceback(m, aj)
	a = m.M
	ak = aj
	L = cB
	N = kS
	goto bL
bM:
	fb = m.Env.PyErr_Occurred(m)
	a = m.M
	if fb == 0 {
		goto aW
	}
	kV = m.G20
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	kX = m.Env.PyErr_GivenExceptionMatches(m, fb, kW)
	a = m.M
	if kX != 0 {
		goto cT
	}
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cD
	E = cD
	F = cD
	goto e
aW:
	cE = Fn783(m, cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cE
	cF = 0
	if cE == cF {
		E = cF
		F = cF
		goto e
	}
	aa = cE
	goto bO
cT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aW
bP:
	bA = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	fc = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < fc {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = fc + 1
cU:
	fd = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < fd {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = fd + 1
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bB
	fe = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fe {
		goto aX
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ff
	if ff != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aX:
	aV = bB
	fg = 2
	au = bA
	fh = b + 312
	goto bQ
bS:
	fz = 0
	w = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if w == fz {
		E = fz
		F = bC
		goto e
	}
	fA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fA {
		goto aY
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fB
	if fB != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aY:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = cL
	la = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(la)+112))
	P = m.T0[cM].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = P
	if P == cL {
		fD = cL
		goto cW
	}
	fC = m.T0[cM].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = fC
	if fC != 0 {
		goto cX
	}
	fD = 1
cW:
	fE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fE {
		goto aZ
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fF
	if fF != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aZ:
	fG = 0
	lb = Fn1035(m)
	a = m.M
	if lb != 0 {
		E = fG
		F = P
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fD
	fH = m.G1
	if P != 0 {
		goto cY
	}
	fI = 29282
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fH + fI
	lc = m.G34
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	le = m.Env.PyErr_Format(m, ld, fH+56102, b+176)
	a = m.M
	E = fG
	F = P
	goto e
c0:
	aX = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aX
	fv = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fv {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = fv + 1
c1:
	cJ = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = cJ
	fw = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < fw {
		cK = aX
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = fw + 1
	cK = aX
	goto ap
C:
	E = 0
	F = cI
	goto e
ao:
	if aW < 3 {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 2
	k3 = m.G1
	k4 = m.G34
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	k6 = m.Env.PyErr_Format(m, k5, k3+107363, b+144)
	a = m.M
	E = 0
	F = bC
	goto e
bR:
	fs = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if fs == 2 {
		goto c0
	}
	aW = fs
	goto ao
c2:
	cH = 0
	if aW < cH {
		cI = cH
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aW
	ft = m.G1
	if aW == 1 {
		goto c3
	}
	fu = 29282
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ft + fu
	k7 = m.G34
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k9 = m.Env.PyErr_Format(m, k8, ft+56102, b+160)
	a = m.M
	cI = cH
	goto C
c3:
	fu = 107899
	goto c4
cX:
	lf = m.T0[cM].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	lg = Fn1038(m, lf, 2)
	a = m.M
	if 0 <= lg {
		goto c5
	}
	E = w
	F = P
	goto e
cY:
	fI = 107899
	goto cZ
c5:
	fJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fJ {
		al = P
		goto D
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fK
	if fK != 0 {
		al = P
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	al = P
	goto D
cI:
	fZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if fZ == 0 {
		goto a0
	}
	lj = m.G20
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	ll = m.Env.PyErr_GivenExceptionMatches(m, fZ, lk)
	a = m.M
	if ll != 0 {
		goto c6
	}
	f0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = f0
	A = f0
	B = e
	C = c
	D = 1406
	goto c
a0:
	cO = Fn783(m, cN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cO
	if cO != 0 {
		ab = cO
		goto cK
	}
	A = 0
	B = e
	C = c
	D = 1406
	goto c
c6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a0
cL:
	bF = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	f1 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < f1 {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = f1 + 1
c7:
	f2 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < f2 {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = f2 + 1
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bG
	f3 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < f3 {
		goto a1
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = f4
	if f4 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
a1:
	f5 = b + 312
	aZ = bG
	av = bF
	f6 = 2
	goto cM
cO:
	x = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if x == 0 {
		A = bH
		B = e
		C = c
		D = ac
		goto c
	}
	gq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gq {
		goto a2
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gr
	if gr != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a2:
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = cT
	ly = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(ly)+112))
	aw = m.T0[cU].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aw
	if aw == cT {
		gt = cT
		goto c9
	}
	gs = m.T0[cU].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = gs
	if gs != 0 {
		goto da
	}
	gt = 1
c9:
	gu = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gu {
		goto a3
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gv
	if gv != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
a3:
	gw = 0
	lz = Fn1035(m)
	a = m.M
	if lz != 0 {
		A = gw
		B = e
		C = c
		D = ac
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gt
	gx = m.G1
	if aw != 0 {
		goto db
	}
	gy = 29282
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gx + gy
	lA = m.G34
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	lC = m.Env.PyErr_Format(m, lB, gx+56102, b+80)
	a = m.M
	A = gw
	B = e
	C = c
	D = ac
	goto c
dd:
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = a1
	gl = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gl {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = gl + 1
de:
	cR = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = cR
	gm = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < gm {
		cS = a1
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = gm + 1
	cS = a1
	goto aT
aS:
	if a0 < 3 {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	lr = m.G1
	ls = m.G34
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	lu = m.Env.PyErr_Format(m, lt, lr+107363, b+48)
	a = m.M
	A = bH
	B = e
	C = c
	D = ac
	goto c
cN:
	gi = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if gi == 2 {
		goto dd
	}
	a0 = gi
	goto aS
df:
	cQ = 0
	if a0 < cQ {
		A = cQ
		B = e
		C = c
		D = ac
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a0
	gj = m.G1
	if a0 == 1 {
		goto dg
	}
	gk = 29282
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gj + gk
	lv = m.G34
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	lx = m.Env.PyErr_Format(m, lw, gj+56102, b+64)
	a = m.M
	A = cQ
	B = e
	C = c
	D = ac
	goto c
dg:
	gk = 107899
	goto dh
da:
	gz = 0
	lD = m.T0[cU].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	lE = Fn1038(m, lD, 2)
	a = m.M
	if gz <= lE {
		goto di
	}
	jr = 0
	js = gz
	jt = e
	ju = c
	jv = ac
	jw = x
	goto aA
db:
	gy = 107899
	goto dc
di:
	gA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gA {
		bJ = aw
		goto V
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gB
	if gB != 0 {
		bJ = aw
		goto V
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	bJ = aw
	goto V
cD:
	ax = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ax
	gP = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gP {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = gP + 1
dj:
	ay = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ay
	if ay == 0 {
		Q = 0
		f = ax
		goto T
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gQ {
		Q = ay
		f = ax
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = gQ + 1
	Q = ay
	f = ax
	goto T
cE:
	gT = m.Env.PyErr_Occurred(m)
	a = m.M
	if gT == 0 {
		goto dk
	}
	lI = m.G20
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	lK = m.Env.PyErr_GivenExceptionMatches(m, gT, lJ)
	a = m.M
	if lK == 0 {
		goto aM
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dk:
	gU = Fn783(m, cW)
	a = m.M
	if gU == 0 {
		goto aM
	}
	R = gU
	goto aQ
cF:
	lO = m.Env.PyObject_GetAttr(m, R, gV)
	a = m.M
	h = lO
	goto cG
cH:
	gX = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gX {
		goto a4
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gY
	if gY != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
a4:
	if f == h {
		bN = 1
		goto X
	}
	lP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)+84))
	if -1 < lQ {
		goto Y
	}
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if lR&64 == 0 {
		goto Y
	}
	lS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gZ = *(*int32)(unsafe.Add(a, uint32(lS)+84))
	if -1 < gZ {
		goto a5
	}
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if lT&64 == 0 {
		goto a5
	}
	g0 = 1
	if f == h {
		a3 = g0
		goto j
	}
	cY = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if cY == 0 {
		goto dl
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(cY)+8))
	if 1 <= g1 {
		goto dm
	}
	g5 = 0
dn:
	bN = g5
X:
	hd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hd {
		goto a6
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = he
	if he != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a6:
	if ad == 0 {
		goto a7
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	if l6 == Q {
		goto a7
	}
	l7 = m.Env.PyException_SetTraceback(m, ad, Q)
	a = m.M
a7:
	bO = *(*int32)(unsafe.Add(a, uint32(Z)+88))
	*(*int32)(unsafe.Add(a, uint32(Z)+88)) = ad
	if bO == 0 {
		goto Z
	}
	hf = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hf {
		goto Z
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = hg
	if hg != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
Z:
	if f == 0 {
		goto aa
	}
	hh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hh {
		goto aa
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hi
	if hi != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aa:
	if Q == 0 {
		goto ab
	}
	hj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hj {
		goto ab
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = hk
	if hk != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ab:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = a5
	if bN != 0 {
		goto do
	}
	aF = a5
	aG = 1400
	aH = 0
	goto g
Y:
	l5 = m.Env.PyErr_GivenExceptionMatches(m, f, h)
	a = m.M
	bN = l5
	goto X
a5:
	if gZ&67108864 == 0 {
		goto Y
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 1 <= c2 {
		goto dp
	}
	c8 = 0
a8:
	bN = c8
	goto X
j:
	g5 = a3
	goto dn
dl:
	c1 = f
dq:
	if c1 == 0 {
		goto dr
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(c1)+128))
	if g4 != h {
		c1 = g4
		goto dq
	}
	a3 = g0
	goto j
dm:
	cZ = cY + 16
	c0 = g1 + -1
ds:
	g2 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	g3 = base.B2i32(g2 == h)
	if g2 == h {
		a3 = g3
		goto j
	}
	if c0 != 0 {
		cZ = cZ + 4
		c0 = c0 + -1
		goto ds
	}
	a3 = g3
	goto j
dr:
	lU = m.G23
	a3 = base.B2i32(h == lU)
	goto j
dp:
	c3 = h + 16
	g6 = c2
dt:
	lV = *(*int32)(unsafe.Add(a, uint32(c3)))
	if f == lV {
		goto du
	}
	g7 = g6 + -1
	if g7 != 0 {
		c3 = c3 + 4
		g6 = g7
		goto dt
	}
	c4 = 0
dv:
	az = *(*int32)(unsafe.Add(a, uint32(h+16+c4<<2)))
	lW = *(*int32)(unsafe.Add(a, uint32(az)+4))
	lX = *(*int32)(unsafe.Add(a, uint32(lW)+84))
	if -1 < lX {
		goto k
	}
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(az)+87)))
	if lY&64 == 0 {
		goto k
	}
	bM = 1
	if f == az {
		a4 = bM
		goto l
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if c5 == 0 {
		goto dw
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(c5)+8))
	if g8 < 1 {
		goto k
	}
	c6 = c5 + 16
	g9 = g8
dx:
	lZ = *(*int32)(unsafe.Add(a, uint32(c6)))
	if lZ == az {
		a4 = bM
		goto l
	}
	ha = g9 + -1
	if ha == 0 {
		goto k
	}
	c6 = c6 + 4
	g9 = ha
	goto dx
du:
	c8 = 1
	goto a8
l:
	c8 = a4
	goto a8
dy:
	a4 = 0
	goto l
k:
	hc = c4 + 1
	if hc != c2 {
		c4 = hc
		goto dv
	}
	goto dy
dw:
	c7 = f
dz:
	if c7 == 0 {
		goto dA
	}
	hb = *(*int32)(unsafe.Add(a, uint32(c7)+128))
	if hb != az {
		c7 = hb
		goto dz
	}
	a4 = bM
	goto l
dA:
	l4 = m.G23
	if az == l4 {
		a4 = bM
		goto l
	}
	goto k
do:
	bP = m.G1
	Fn780(m, bP+51720, 1400, bP+2244)
	a = m.M
	Fn941(m, Z, b+304, b+308, b+300)
	a = m.M
	l8 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[31])))
	c9 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[41])))
	l9 = *(*int32)(unsafe.Add(a, uint32(c9)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, l8, c9, l9)
	a = m.M
	if a6 == 0 {
		goto dB
	}
	hl = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < hl {
		S = a6
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = hl + 1
	S = a6
a9:
	md = *(*int32)(unsafe.Add(a, uint32(S)+4))
	me = m.G32
	if md == me {
		goto dC
	}
	a7 = S
	aA = 0
	hs = -2147483647
	ht = e4
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aA
	l = Fn772(m, a7, ht, hs)
	a = m.M
	if aA == 0 {
		goto ac
	}
	hu = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < hu {
		goto ac
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = hv
	if hv != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ac:
	hw = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < hw {
		goto ba
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = hx
	if hx != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
ba:
	dc = 0
	a8 = 1404
	if l != 0 {
		goto dE
	}
	aF = dc
	aG = a8
	aH = 0
	goto g
dB:
	hm = m.Env.PyErr_Occurred(m)
	a = m.M
	if hm == 0 {
		goto dF
	}
	ma = m.G20
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	mc = m.Env.PyErr_GivenExceptionMatches(m, hm, mb)
	a = m.M
	if mc == 0 {
		goto aN
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dF:
	hn = Fn783(m, c9)
	a = m.M
	if hn == 0 {
		goto aN
	}
	S = hn
	goto a9
dC:
	da = *(*int32)(unsafe.Add(a, uint32(S)+8))
	db = *(*int32)(unsafe.Add(a, uint32(S)+12))
	ho = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < ho {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = ho + 1
dG:
	hp = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < hp {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = hp + 1
dH:
	hq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hq {
		goto bb
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hr
	if hr != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bb:
	a7 = da
	aA = db
	hs = 2
	ht = b + 312
	goto dD
dE:
	hy = *(*int32)(unsafe.Add(a, uint32(l)+4))
	mf = m.G13
	if hy == mf {
		goto dI
	}
	mg = m.G11
	if hy != mg {
		goto dJ
	}
	hz = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if hz != 2 {
		a9 = hz
		goto bc
	}
	hA = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(hA)))
	hB = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hB {
		hC = hA
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hB + 1
	mh = *(*int32)(unsafe.Add(a, uint32(l)+12))
	hC = mh
dK:
	dd = *(*int32)(unsafe.Add(a, uint32(hC)+4))
	hD = *(*int32)(unsafe.Add(a, uint32(dd)))
	if hD <= 1073741823 {
		dg = dd
		hJ = hD
		hK = bQ
		goto bd
	}
	ba = dd
	bb = bQ
be:
	hL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hL {
		bd = ba
		be = bb
		goto q
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hM
	if hM == 0 {
		hT = ba
		hU = l
		hV = bb
		goto bf
	}
	bd = ba
	be = bb
q:
	Fn746(m, e)
	a = m.M
	hW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hW {
		goto bg
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hX
	if hX != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bg:
	ms = *(*int32)(unsafe.Add(a, uint32(b)+304))
	Fn746(m, ms)
	a = m.M
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = di
	mt = *(*int32)(unsafe.Add(a, uint32(b)+308))
	Fn746(m, mt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = di
	mu = *(*int32)(unsafe.Add(a, uint32(b)+300))
	Fn746(m, mu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = di
	Fn1040(m, Z, L, ak, N)
	a = m.M
	g = bd
	n = be
	goto i
bf:
	m.Env.X_Py_Dealloc(m, hU)
	a = m.M
	bd = hT
	be = hV
	goto q
dL:
	hO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hO {
		goto bh
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hP
	if hP != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bh:
	mp = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(mp)+112))
	ae = m.T0[dh].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if ae != 0 {
		goto dM
	}
	ja = 0
	goto aO
r:
	hN = 0
	b3 = bS
	b4 = a8
	b5 = l
	b6 = hN
	b7 = hN
	goto p
dJ:
	y = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if y != 0 {
		goto dL
	}
	bS = dc
	goto r
bd:
	*(*int32)(unsafe.Add(a, uint32(dg))) = hJ + 1
	ba = dg
	bb = hK
	goto be
dN:
	bR = *(*int32)(unsafe.Add(a, uint32(l)+16))
	hH = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < hH {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = hH + 1
dO:
	df = *(*int32)(unsafe.Add(a, uint32(l)+20))
	hI = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741824 <= hI {
		ba = df
		bb = bR
		goto be
	}
	dg = df
	hJ = hI
	hK = bR
	goto bd
bc:
	if a9 < 3 {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	mi = m.G1
	mj = m.G34
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	ml = m.Env.PyErr_Format(m, mk, mi+107363, b+96)
	a = m.M
	bS = dc
	goto r
dI:
	hE = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if hE == 2 {
		goto dN
	}
	a9 = hE
	goto bc
dP:
	de = 0
	if a9 < de {
		bS = de
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a9
	hF = m.G1
	if a9 == 1 {
		goto dQ
	}
	hG = 29282
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hF + hG
	mm = m.G34
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	mo = m.Env.PyErr_Format(m, mn, hF+56102, b+112)
	a = m.M
	bS = de
	goto r
dQ:
	hG = 107899
	goto dR
dM:
	bc = m.T0[dh].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if bc == 0 {
		ja = 1
		goto aO
	}
	hQ = 0
	mq = m.T0[dh].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	mr = Fn1038(m, mq, 2)
	a = m.M
	if !(hQ <= mr) {
		b3 = y
		b4 = a8
		b5 = hQ
		b6 = bc
		b7 = ae
		goto p
	}
	hR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hR {
		bd = bc
		be = ae
		goto q
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hS
	if hS != 0 {
		bd = bc
		be = ae
		goto q
	}
	hT = bc
	hU = y
	hV = ae
	goto bf
bi:
	T = d
	G = i6
	U = g
	H = i7
	V = n
	ah = i8
	I = i9
	J = 0
	goto d
a:
	i5 = 0
	i6 = i5
	i7 = p
	i8 = q
	i9 = i5
	goto bi
bj:
	p = i4
	q = 1407
	goto a
bV:
	mz = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = d
	dj = 0
	bU = m.Env.PyObject_VectorcallMethod(m, mA, b+312, int32(-2147483646), dj)
	a = m.M
	if bU == dj {
		i4 = dj
		goto bj
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < h1 {
		goto o
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = h2
	if h2 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
	goto o
as:
	h0 = 0
	my = m.Env.PyList_Append(m, d, n)
	a = m.M
	if h0 <= my {
		goto o
	}
	i4 = h0
	goto bj
bX:
	h3 = 0
	h4 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if h3 <= h4 {
		h5 = h4
		goto bY
	}
	p = h3
	q = 1408
	goto a
dS:
	dv = 0
	T = d
	G = dv
	U = iZ
	H = iY
	V = aE
	ah = 1410
	I = dv
	J = dv
	goto d
bZ:
	bf = 0
	aB = Fn948(m, g, bf, bf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = aB
	bV = 1408
	if aB == bf {
		p = bf
		q = bV
		goto a
	}
	h6 = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[31])))
	dk = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[32])))
	mG = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, mF, dk, mG)
	a = m.M
	if bg == 0 {
		goto dT
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < h7 {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = h7 + 1
dU:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bg
	bh = bg
dV:
	ia = 0
	ib = m.Env.PySequence_Contains(m, bh, aB)
	a = m.M
	if ib < ia {
		p = ia
		q = bV
		goto a
	}
	ic = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ic {
		goto bk
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = id
	if id != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	ie = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ie {
		goto bl
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = ig
	if ig != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 0
	if ib == 1 {
		goto dW
	}
	am = g
	b0 = n
	goto au
dT:
	h8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h8 == 0 {
		goto bm
	}
	mH = m.G20
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	mJ = m.Env.PyErr_GivenExceptionMatches(m, h8, mI)
	a = m.M
	if mJ != 0 {
		goto dX
	}
	h9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = h9
	p = h9
	q = bV
	goto a
bm:
	dl = Fn783(m, dk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = dl
	if dl == 0 {
		p = bf
		q = bV
		goto a
	}
	bh = dl
	goto dV
dX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bm
dW:
	ih = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ih
	ii = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[31])))
	dm = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[37])))
	mL = *(*int32)(unsafe.Add(a, uint32(dm)+12))
	bi = m.Env.X_PyDict_GetItem_KnownHash(m, mK, dm, mL)
	a = m.M
	if bi == ih {
		goto dY
	}
	ij = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ij {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = ij + 1
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bi
	af = bi
d0:
	mP = *(*int32)(unsafe.Add(a, uint32(af)+4))
	mQ = m.G32
	if mP == mQ {
		goto d1
	}
	bj = af
	aC = 0
	iq = b + 316
	ir = -2147483647
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aC
	o = Fn772(m, bj, iq, ir)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = o
	if aC == 0 {
		goto ad
	}
	is = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < is {
		goto ad
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = it
	if it != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ad:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = bY
	iu = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < iu {
		goto bn
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = iv
	if iv != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bn:
	iw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = iw
	ag = 1409
	if o == iw {
		p = bY
		q = ag
		goto a
	}
	ix = *(*int32)(unsafe.Add(a, uint32(o)+4))
	mR = m.G13
	if ix == mR {
		goto d3
	}
	mS = m.G11
	if ix != mS {
		goto d4
	}
	iy = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if iy != 2 {
		bk = iy
		goto bo
	}
	iz = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(iz)))
	iA = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < iA {
		iB = iz
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = iA + 1
	mT = *(*int32)(unsafe.Add(a, uint32(o)+12))
	iB = mT
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bZ
	do = *(*int32)(unsafe.Add(a, uint32(iB)+4))
	iC = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < iC {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = iC + 1
d6:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = do
	dr = bZ
bp:
	iI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < iI {
		goto bq
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = iJ
	if iJ != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 0
	aE = dr
ae:
	iW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < iW {
		goto br
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = iX
	if iX != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
br:
	iY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = iY
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+300))
	i0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < i0 {
		goto bs
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = i1
	if i1 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	m8 = Fn1026(m, d, aE)
	a = m.M
	if m8 == -1 {
		goto dS
	}
	am = iZ
	b0 = aE
	goto au
dY:
	ik = m.Env.PyErr_Occurred(m)
	a = m.M
	if ik == 0 {
		goto bt
	}
	mM = m.G20
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	mO = m.Env.PyErr_GivenExceptionMatches(m, ik, mN)
	a = m.M
	if mO != 0 {
		goto d7
	}
	il = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = il
	p = il
	q = 1409
	goto a
bt:
	dn = Fn783(m, dm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = dn
	if dn != 0 {
		af = dn
		goto d0
	}
	p = 0
	q = 1409
	goto a
d7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bt
d1:
	bW = *(*int32)(unsafe.Add(a, uint32(af)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(af)+8))
	im = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < im {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = im + 1
d8:
	in = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < in {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = in + 1
d9:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bX
	io = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < io {
		goto bu
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ip
	if ip != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bu:
	bj = bX
	aC = bW
	iq = b + 312
	ir = 2
	goto d2
d4:
	z = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if z == 0 {
		p = bY
		q = ag
		goto a
	}
	iK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < iK {
		goto bv
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = iL
	if iL != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bv:
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = ds
	m1 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(m1)+112))
	aD = m.T0[dt].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aD
	if aD == ds {
		iN = ds
		goto ea
	}
	iM = m.T0[dt].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = iM
	if iM != 0 {
		goto eb
	}
	iN = 1
ea:
	iO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < iO {
		goto bw
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = iP
	if iP != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bw:
	iQ = 0
	m2 = Fn1035(m)
	a = m.M
	if m2 != 0 {
		p = iQ
		q = ag
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = iN
	iR = m.G1
	if aD != 0 {
		goto ec
	}
	iS = 29282
ed:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = iR + iS
	m3 = m.G34
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	m5 = m.Env.PyErr_Format(m, m4, iR+56102, b+32)
	a = m.M
	p = iQ
	q = ag
	goto a
ee:
	bl = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bl
	iG = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < iG {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = iG + 1
ef:
	dq = *(*int32)(unsafe.Add(a, uint32(o)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = dq
	iH = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < iH {
		dr = bl
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = iH + 1
	dr = bl
	goto bp
bo:
	if bk < 3 {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	mU = m.G1
	mV = m.G34
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	mX = m.Env.PyErr_Format(m, mW, mU+107363, b)
	a = m.M
	p = bY
	q = ag
	goto a
d3:
	iD = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if iD == 2 {
		goto ee
	}
	bk = iD
	goto bo
eg:
	dp = 0
	if bk < dp {
		p = dp
		q = ag
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bk
	iE = m.G1
	if bk == 1 {
		goto eh
	}
	iF = 29282
ei:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iE + iF
	mY = m.G34
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	m0 = m.Env.PyErr_Format(m, mZ, iE+56102, b+16)
	a = m.M
	p = dp
	q = ag
	goto a
eh:
	iF = 107899
	goto ei
eb:
	iT = 0
	m6 = m.T0[dt].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	m7 = Fn1038(m, m6, 2)
	a = m.M
	if iT <= m7 {
		goto ej
	}
	i6 = 0
	i7 = iT
	i8 = ag
	i9 = z
	goto bi
ec:
	iS = 107899
	goto ed
ej:
	iU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < iU {
		aE = aD
		goto ae
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = iV
	if iV != 0 {
		aE = aD
		goto ae
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	aE = aD
	goto ae
b0:
	i2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i2 {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = i2 + 1
ek:
	*(*int32)(unsafe.Add(a, uint32(b1)+16)) = d
	i3 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < i3 {
		du = b1
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = i3 + 1
	m9 = *(*int32)(unsafe.Add(a, uint32(b)+308))
	du = m9
el:
	*(*int32)(unsafe.Add(a, uint32(du)+20)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 0
	cd = d
	ce = du
	cf = am
	cg = b0
	goto ah
cB:
	jf = 107899
	goto cC
}
func Fn2639(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn8804(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	qx = *(*int64)(unsafe.Add(a, uint32(ez)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = qx
	qy = *(*int64)(unsafe.Add(a, uint32(ez)+uint32(_consts[43])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aQ + 82427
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
	lL = m.Env.PyErr_Format(m, lK, aQ+107279, b)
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
	Fn8677(m, e3+82224, 206, e3+1614)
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
	Fn8677(m, kY+82224, c3, kY+1614)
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
	qs = Fn8676(m)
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
	qv = m.Env.PyErr_Format(m, qu, kM+56102, b+64)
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
	Fn8677(m, kI+82224, h, kI+1614)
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
	jV = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[44])))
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
	d2 = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[49])))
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
	dK = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[50])))
	id = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < id {
		C = dK
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = id + 1
	oK = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[50])))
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
	oQ = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = oQ
	oR = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[52])))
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
	Fn8677(m, h8+82224, 237, h8+1614)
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
	bY = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[47])))
	di = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	lP = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[48])))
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
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[53])))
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
	fh = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[54])))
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
	e5 = Fn8673(m, dh)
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
	lG = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[45])))
	dh = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[46])))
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
	lv = Fn8778(m, l3, l1+l2<<2, b+112, b+128, l2, c7, lu+82427)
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
	bQ = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[44])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bR + 82427
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bR + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bR + 107899
	lA = m.G16
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	lC = m.Env.PyErr_Format(m, lB, bR+107279, b+80)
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
	bV = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[44])))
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
	eY = aQ + 107899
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
	mi = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[55])))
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
	mm = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[55])))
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
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[56])))
	fn = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[57])))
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
	mU = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[45])))
	dq = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[58])))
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
	gh = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[59])))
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
	fW = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[54])))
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
	mu = m.Env.PyErr_Format(m, mt, mr+107363, b+32)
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
	mz = m.Env.PyErr_Format(m, my, fG+56102, b+48)
	a = m.M
	mA = m.G5
	af = s
	ag = dm
	ah = fF
	ai = mA
	goto c
cN:
	fH = 107899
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
	mE = Fn8671(m, mD, 2)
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
	f3 = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[57])))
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
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[60])))
	nv = m.G5
	ak = Fn8661(m, nu)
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
	gg = Fn8673(m, dq)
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
	c = Fn8663(m, bC, gq, gr)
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
	dt = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[61])))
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
	bD = Fn8663(m, ni, b+116, -2147483647)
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
	Fn8709(m, bD, du, du)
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
	nl = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = nl
	nm = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[52])))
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
	gM = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[63])))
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
	gT = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[64])))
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
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = nZ
	n0 = m.G16
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	bE = Fn8663(m, n1, b+116, -2147483647)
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
	Fn8709(m, bE, dx, dx)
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
	gW = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[54])))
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
	g2 = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[66])))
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
	g5 = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[57])))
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
	n7 = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[45])))
	dy = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[60])))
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
	hm = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[63])))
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
	hl = Fn8673(m, dy)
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
	oG = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = oG
	h3 = 299
	oH = m.G16
	oI = *(*int32)(unsafe.Add(a, uint32(oH)))
	bH = Fn8663(m, oI, b+116, -2147483647)
	a = m.M
	if bH == dD {
		b9 = h3
		ca = g
		cb = dD
		goto s
	}
	dE = 0
	Fn8709(m, bH, dE, dE)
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
	aU = Fn8794(m, an, ay, hL)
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
	og = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[45])))
	dz = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[60])))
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
	hy = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[63])))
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
	hx = Fn8673(m, dz)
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
	hF = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[64])))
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
	hI = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[66])))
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
	hQ = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[64])))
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
	b7 = Fn8794(m, ao, az, hV)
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
	hS = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[66])))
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
	pD = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = pD
	pE = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[52])))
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
	dO = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[56])))
	iw = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < iw {
		D = dO
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = iw + 1
	o2 = m.G1
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[56])))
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
	o7 = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = o7
	o8 = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[52])))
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
	pl = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = pl
	pm = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[52])))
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
	iH = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[71])))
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
	pi = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[72])))
	E = Fn8670(m, aB, pi)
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
	aC = Fn8805(m, q, aX, dR)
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
	ce = Fn8806(m, aC, aD)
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
	iZ = Fn8805(m, D, aY, 1)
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
	pv = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[44])))
	jf = Fn8784(m, B, pv)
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
	px = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[73])))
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
	cg = Fn8794(m, u, aZ, 1)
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
	pA = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[73])))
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
	ch = Fn8794(m, v, a1, 1)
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
	jC = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[74])))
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
	jJ = Fn8785(m, pS)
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
	p6 = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[45])))
	d4 = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[75])))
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
	ka = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[76])))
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
	jY = Fn8785(m, pX)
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
	bL = Fn8663(m, p5, b+116, -2147483647)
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
	Fn8709(m, bL, cl, cl)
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
	j9 = Fn8673(m, d4)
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
	aq = Fn8663(m, bN, kk, kj)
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
	qi = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[44])))
	kp = Fn8808(m, r, qi)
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
	ky = *(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[54])))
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
	kB = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[57])))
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
	kN = 107899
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
func Fn9479(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn9308(m, as)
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
	Fn9465(m)
	a = m.M
	Fn9297(m, lm+40251, bk, lm+3054)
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
	Fn9471(m, aB, d+32, d+24, d+28)
	a = m.M
	oG = *(*int32)(unsafe.Add(a, uint32(u)+28))
	oH = m.G5
	if oG == oH {
		goto bQ
	}
	jT = m.G1
	oI = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[77])))
	dR = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[78])))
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
	jW = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[79])))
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
	bJ = Fn9290(m, bI, j6, j5)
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
	iS = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[80])))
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
	or = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[77])))
	dK = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[78])))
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
	i4 = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[79])))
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
	Fn9297(m, it+40246, bD, it+3054)
	a = m.M
	Fn9471(m, Q, e+44, e+40, e+36)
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
	Fn9322(m, oe, ba, bb, bc)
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
	mN = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[77])))
	dc = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[78])))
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
	f9 = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[81])))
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
	mZ = Fn9290(m, aO, bU, bV)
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
	gn = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[82])))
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
	gt = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[83])))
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
	aS = Fn9290(m, bu, gD, gC)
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
	mh = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[77])))
	c0 = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[78])))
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
	fs = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[84])))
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
	mr = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[77])))
	c4 = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[85])))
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
	aL = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[86])))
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
	mE = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[77])))
	c9 = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[78])))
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
	fZ = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[87])))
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
	lP = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[77])))
	cV = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[78])))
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
	e5 = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[88])))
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
	lY = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = lY
	e9 = b + 4
	lZ = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[90])))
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
	mc = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[78])))
	at = Fn9289(m, mc)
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
	fg = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[88])))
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
	e4 = Fn9304(m, cV)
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
	c1 = Fn9304(m, c0)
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
	c5 = Fn9304(m, c4)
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
	da = Fn9304(m, c9)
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
	dd = Fn9304(m, dc)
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
	hF = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[91])))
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
	nt = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[92])))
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
	ho = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[91])))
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
	dA = Fn9290(m, aV, b5, b6)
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
	nm = Fn9321(m, g6, nl)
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
	Fn9319(m, l0+16)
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
	nT = Fn9457(m, aW, ay)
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
	m.Env.PyErr_SetString(m, n8, n6+53532)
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
	m.Env.PyErr_SetString(m, oo, om+53532)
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
	dL = Fn9304(m, dK)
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
	oD = Fn9290(m, bF, je, jg)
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
	dS = Fn9304(m, dR)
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
	oY = Fn9457(m, a1, aD)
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
func Fn10343(m *base.Module, l0 int32) int32 {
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
	k9 = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[93])))
	da = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[94])))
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
	eF = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[95])))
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
	Fn10121(m, kN+53703, T, kN+1036)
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
	eE = Fn10124(m, da)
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
	pm = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[96])))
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
	b2 = Fn10105(m, po, b+100, -2147483647, a9)
	a = m.M
	Fn10088(m, a9)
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
	pi = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[97])))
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
	a4 = Fn10105(m, pk, b+100, -2147483647, cW)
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
	Fn10158(m, a4, a5, a5, a5)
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
	fa = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[98])))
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
	lE = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lE
	lF = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[100])))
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
	eK = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[98])))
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
	Q = Fn10105(m, bm, eQ, eR, eS)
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
	e6 = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[98])))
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
	lx = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[101])))
	ly = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	lz = m.G33
	if ly == lz {
		*(*int32)(unsafe.Add(a, uint32(b)+124)) = bn
		bZ = bn
		goto ad
	}
	dc = Fn10224(m, bn, lx)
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
	lH = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[102])))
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
	fn = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[103])))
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
	fq = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[104])))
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
	lQ = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lQ
	lR = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[100])))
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
	lT = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[106])))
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
	fG = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[107])))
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
	l3 = m.Env.PyErr_Format(m, l2, fI+107539, b)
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
	fK = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[108])))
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
	ma = Fn10104(m, C, fT, b+116, b+120, b+124, fU)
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
	mb = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mb
	mc = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[100])))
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
	oK = Fn10105(m, bN, i6, i5, i7)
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
	iZ = Fn10124(m, d1)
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
	oD = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[93])))
	d1 = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[110])))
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
	mg = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[111])))
	mh = Fn10240(m, d, mg)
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
	mj = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[112])))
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
	ml = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aV
	ds = 0
	cn = m.Env.PyObject_VectorcallMethod(m, ml, b+96, int32(-2147483646), ds)
	a = m.M
	Fn10088(m, l0)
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
	gl = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[114])))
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
	gp = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[115])))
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
	aG = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[116])))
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
	mw = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[117])))
	j = m.Env.PyObject_VectorcallMethod(m, mw, b+96, int32(-2147483646), aG)
	a = m.M
	Fn10088(m, l0)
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
	my = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[118])))
	h = m.Env.PyObject_VectorcallMethod(m, my, b+96, int32(-2147483647), gA)
	a = m.M
	Fn10088(m, j)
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
	Fn10088(m, t)
	a = m.M
	on = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn10088(m, on)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aw
	Fn10088(m, s)
	a = m.M
	oo = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn10088(m, oo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aw
	Fn10088(m, v)
	a = m.M
	Fn10232(m, bJ, b+80, b+76, b+72)
	a = m.M
	Fn10223(m, bJ, b+92, b+88, b+84)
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
	oq = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[119])))
	cP = m.Env.PyObject_VectorcallMethod(m, oq, b+64, int32(-2147483647), bK)
	a = m.M
	Fn10088(m, j)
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
	Fn10120(m, bJ, or, os, ot)
	a = m.M
	ou = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ov = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ow = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn10134(m, bJ, ou, ov, ow)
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
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[120])))
	R = Fn10102(m, mR)
	a = m.M
	if R == bw {
		dR = bw
		dS = bx
		dT = f
		goto P
	}
	mS = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[121])))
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
	oi = Fn10125(m)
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
	om = m.Env.PyErr_Format(m, ol, oj+56102, b+48)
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
	mG = m.Env.PyErr_Format(m, mF, mD+107363, b+16)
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
	mJ = m.Env.PyErr_Format(m, mI, gK+56102, b+32)
	a = m.M
	bH = h
	bI = dv
	goto k
cV:
	gL = 107899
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
		dU = mM + 107899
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
	mP = Fn10220(m, mO, 3)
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
	g2 = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[122])))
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
	aK = Fn10105(m, aJ, cv, cu, g8)
	a = m.M
	Fn10088(m, bz)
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
	hg = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[123])))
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
	hm = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[124])))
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
	nb = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[125])))
	hq = Fn10251(m, aL, nb)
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
	ht = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[123])))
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
	Fn10088(m, aq)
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
	ns = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[126])))
	bC = m.Env.PyObject_VectorcallMethod(m, ns, b+96, int32(-2147483647), bB)
	a = m.M
	Fn10088(m, dH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bB
	if bC == bB {
		goto a5
	}
	hK = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = hK
	hL = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = nt
	nu = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bC
	hM = 0
	cE = Fn10105(m, nu, b+100, -2147483646, hM)
	a = m.M
	Fn10088(m, hK)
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
	nw = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[129])))
	ar = Fn10102(m, nw)
	a = m.M
	if ar == cF {
		at = cG
		au = k
		av = cF
		goto d
	}
	nx = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[130])))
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
	hV = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[131])))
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
	np = Fn10149(m, hG, no)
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
	h0 = Fn10258(m, c, aM)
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
	nG = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[119])))
	cH = m.Env.PyObject_VectorcallMethod(m, nG, b+96, int32(-2147483647), bD)
	a = m.M
	Fn10088(m, l0)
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
	ie = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[132])))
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
	nU = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[119])))
	cJ = m.Env.PyObject_VectorcallMethod(m, nU, b+96, int32(-2147483647), bE)
	a = m.M
	Fn10088(m, j)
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
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[101])))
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
	H = Fn10105(m, aN, b+96|4, -2147483648, cK)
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
	oc = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = oc
	od = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[134])))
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
	it = Fn10225(m, b+96, 4, oe+of+27, io<<(uint(ip)%32)>>(uint(iq)%32)+int32(uint32(io)>>(uint(ir)%32))&is|(in<<(uint(ip)%32)>>(uint(iq)%32)+int32(uint32(in)>>(uint(ir)%32))&is))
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
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[101])))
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
	bG = Fn10105(m, oh, b+68, -2147483647, cM)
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
	Fn10158(m, bG, aX, aX, aX)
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
	Fn10120(m, bJ, ox, oy, oz)
	a = m.M
	oA = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn10088(m, oA)
	a = m.M
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aY
	oB = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn10088(m, oB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aY
	oC = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn10088(m, oC)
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
	oT = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[93])))
	d4 = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[135])))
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
	o0 = Fn10105(m, bQ, jt, js, ju)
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
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[101])))
	oR = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	oS = m.G33
	if oR == oS {
		*(*int32)(unsafe.Add(a, uint32(b)+124)) = bO
		bT = bO
		goto aj
	}
	d3 = Fn10224(m, bO, oQ)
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
	jn = Fn10124(m, d4)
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
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[101])))
	o7 = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	o8 = m.G33
	if o7 == o8 {
		a0 = cT
		goto dT
	}
	jH = Fn10224(m, cT, o6)
	a = m.M
	if jH == 0 {
		a7 = aP
		a8 = bR
		goto f
	}
	a0 = jH
dT:
	o9 = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[136])))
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
	pe = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[137])))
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
	a2 = Fn10105(m, pc, b+100, -2147483647, d8)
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
	Fn10158(m, a2, a3, a3, a3)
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
	Fn10158(m, b2, ba, ba, ba)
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
