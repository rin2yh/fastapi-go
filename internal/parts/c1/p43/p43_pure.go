//go:build !arm64 && !amd64

package p43

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p42"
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
	Fn277(m, kK+22457, H, kK+2009)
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
	fd = 29060
da:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fc + fd
	mk = m.G34
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	mm = m.Env.PyErr_Format(m, ml, fc+55889, b+32)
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
	l7 = m.Env.PyErr_Format(m, lZ, lX+106887, b)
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
	eL = 29060
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eK + eL
	l8 = m.G34
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	ma = m.Env.PyErr_Format(m, l9, eK+55889, b+16)
	a = m.M
	aT = cD
	aU = eJ
	aV = 0
	goto e
dg:
	eL = 107423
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
	fd = 107423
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
	Fn277(m, gd+22457, 119, gd+2009)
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
func Fn1287(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, mf, b, az, mg, en, mh, eo, mi, mj, ep, eq, dg, er, es, et int32
	var bL, mk, ml, cO, eu, ev, ew, ex, mm, ey, mn, ez, mo, mp, d, mq int32
	var eA, mr, eB, ms, mt, e, cP, eC, dh, mu, mv, c, eD, eE, di, eF int32
	var dj, mw, mx, cQ, eG, eH, eI, eJ, dk, f, my, eK, mz, eL, mA, mB int32
	var ar, mC, eM, mD, eN, mE, mF, aA, eO, dl, eP, eQ, eR, bb, eS, eT int32
	var eU, eV, eW, eX, mG, mH, mI, mJ, eY, eZ, mK, e0, mL, e1, mM, mN int32
	var O, e2, mO, e3, mP, e4, mQ, mR, X, e5, e6, e7, e8, e9, mS, mT int32
	var mU, mV, Y, fa, fb, fc, fd, mW, fe, ff, fg, fh, fi, fj, fk, mX int32
	var fl, fm, mY, mZ, fn, fo, m0, fp, m1, fq, m2, m3, fr, fs, ft, cR int32
	var m4, m5, N, m6, m7, as, m8, fu, m9, fv, na, nb, T, fw, fx, nc int32
	var fy, nd, fz, ne, nf, bc, ng, nh, dm, dn, fA, fB, fC, fD, bM, do int32
	var fE, fF, dp, fG, fH, fI, fJ, bN, dq, fK, bO, ni, fL, fM, dr, nj int32
	var fN, fO, nk, nl, P, fP, nm, fQ, nn, fR, no, np, Z, fS, fT, fU int32
	var fV, fW, nq, nr, ns, nt, v, fX, fY, fZ, f0, f1, nu, f2, nv, nw int32
	var nx, ny, bP, ds, f3, f4, nz, f5, nA, nB, nC, nD, nE, f6, nF, f7 int32
	var nG, bQ, f8, f9, nH, ga, cS, gb, gc, dt, bR, gd, ge, nI, gf, nJ int32
	var gg, nK, nL, aB, gh, gi, gj, nM, gk, nN, gl, nO, nP, aC, nQ, nR int32
	var gm, aD, gn, gp, nS, gq, nT, gr, nU, nV, gs, gt, gu, gv, y, nW int32
	var gw, nX, gx, nY, nZ, U, n0, gy, n1, gz, n2, n3, aE, cT, cU, gA int32
	var gB, gC, bd, gD, gE, gF, gG, gH, gI, gJ, gK, n4, n5, cV, gL, gM int32
	var gN, gO, gP, n6, gQ, n7, gR, n8, n9, at, be, gS, gT, gU, gV, gW int32
	var gX, oa, gY, ob, gZ, oc, od, Q, oe, g0, of, g1, og, oh, aa, g2 int32
	var du, g3, g4, g5, g6, oi, oj, ok, ol, w, g7, g8, g9, ha, om, hb int32
	var on, oo, op, oq, bS, dv, hc, hd, or, he, os, ot, ou, ov, ow, hf int32
	var ox, hg, oy, bT, hh, hi, oz, hj, dw, cW, hk, hl, hm, hn, oA, oB int32
	var bf, ho, hp, oC, hq, oD, hr, oE, oF, aF, oG, oH, hs, aG, cX, ht int32
	var hu, oI, hv, oJ, hw, oK, oL, hx, hy, hz, hA, bU, hB, cY, hC, hD int32
	var hE, hF, oM, hG, oN, hH, oO, oP, au, hI, oQ, hJ, oR, hK, oS, oT int32
	var aH, hL, hM, z, cZ, c0, c1, c2, hN, hO, hP, hQ, hR, oU, hS, oV int32
	var oW, oX, oY, bV, dx, hT, hU, oZ, hV, o0, o1, o2, o3, o4, hW, o5 int32
	var hX, o6, bW, hY, hZ, o7, h0, c3, h1, h2, h3, bg, o8, o9, r, pa int32
	var h4, pb, h5, pc, pd, R, pe, pf, pg, ph, h6, h7, pi, pj, pk, pl int32
	var h8, h9, ia, pm, pn, av, po, ib, pp, ic, pq, pr, V, id, ie, ps int32
	var ig, pt, ih, pu, pv, bh, pw, px, dy, dz, ii, ij, ik, il, dA, im int32
	var in, bX, c4, io, ip, iq, ir, dB, dC, bY, bZ, py, is, it, b0, pz int32
	var iu, pA, iv, pB, pC, aw, iw, pD, ix, pE, iy, pF, pG, aI, aJ, iz int32
	var iA, iB, iC, iD, pH, iE, pI, iF, pJ, pK, aK, iG, iH, iI, iJ, iK int32
	var iL, iM, pL, iN, pM, iO, pN, pO, aL, iP, pP, pQ, iQ, aM, iR, iS int32
	var pR, iT, pS, iU, pT, pU, iV, iW, iX, iY, c5, iZ, dD, dE, dF, dG int32
	var dH, dI, i0, i1, i2, i3, i4, pV, pW, A, pX, i5, pY, i6, pZ, p0 int32
	var ab, i7, i8, p1, p2, dJ, dK, i9, ja, jb, jc, jd, b1, dL, je, bi int32
	var jf, jg, p3, p4, ax, jh, ji, p5, jj, p6, jk, p7, p8, aN, jl, jm int32
	var p9, qa, bj, jn, jo, jp, jq, jr, js, jt, ju, bk, jv, jw, jx, jy int32
	var qb, qc, dM, jz, jA, b2, jB, b3, qd, jC, jD, dN, qe, jE, qf, jF int32
	var qg, qh, ac, jG, jH, jI, qi, qj, dO, dP, jJ, jK, jL, jM, b4, jN int32
	var dQ, jO, dR, jP, jQ, b5, jR, b6, qk, jS, jT, dS, jU, jV, jW, dT int32
	var dU, dV, bl, bm, dW, dX, dY, dZ, d0, d1, d2, d3, d4, jX, d5, d6 int32
	var d7, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8, j9, ka, ql, d8 int32
	var qm, b7, kb, kc, qn, qo, qp, kd, ad, qq, ke, qr, kf, qs, qt, W int32
	var kg, kh, qu, ki, qv, kj, qw, qx, bn, kk, qy, qz, d9, ea, kl, km int32
	var kn, ko, bo, b8, kp, kq, c6, kr, ks, kt, ku, kv, kw, c7, kx, eb int32
	var b9, c8, c9, da, db, ky, ca, qA, kz, dc, kA, kB, dd, aO, aP, aQ int32
	var aR, t, u, s, kC, kD, qB, qC, de, kE, kF, kG, kH, qD, kI, qE int32
	var kJ, qF, qG, ae, qH, kK, qI, kL, qJ, qK, aS, kM, kN, kO, bp, kP int32
	var kQ, kR, kS, kT, kU, qL, kV, qM, kW, qN, qO, S, qP, kX, qQ, kY int32
	var qR, qS, af, kZ, k0, k1, k2, k3, k4, qT, qU, qV, qW, x, ec, ed int32
	var ee, ef, k5, k6, k7, k8, k9, la, lb, lc, ld, le, lf, qX, lg, qY int32
	var qZ, q0, q1, cb, eg, lh, li, q2, lj, q3, q4, q5, q6, q7, lk, q8 int32
	var ll, q9, cc, lm, ln, ra, lo, df, lp, lq, rb, lr, rc, ls, rd, re int32
	var L, lt, rf, rg, bq, eh, lu, lv, lw, rh, ri, rj, rk, rl, rm, rn int32
	var ro, lx, ly, rp, br, ay, lz, lA, rq, lB, rr, lC, rs, rt, lD, lE int32
	var lF, lG, lH, ei, ej, ek, lI, lJ, lK, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, cd, ce, cf, cg, ch, ci, cj, ck, cl, lL, cm, cn, co, cp, cq int32
	var cr, cs, ct, cu, cv, cw, lM, lN, cx, cy, cz, cA, cB, cC, cD, cE int32
	var cF, cG, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, lO, lP, bs, bt int32
	var bu, bv, bw, bx, by, bz, bA, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, lQ, lR, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, B, C int32
	var D, E, F, G, H, I, J, K, lS, lT, lU, lV, lW, el, em, cH int32
	var h, i, j, k, l, n, o, p, q, lX, lY, lZ, cI, cJ, cK, cL int32
	var cM, cN, l1, l2, l3, l4, l5, l6, l7, l8, l9, ma, mb, mc int32
	var ru, rv, md, me int64
	var rw float64
	g = 0
	mf = m.G0
	b = mf - 16
	m.G0 = b
	az = m.Env.PyList_New(m, g)
	a = m.M
	if az != 0 {
		goto bJ
	}
	el = 276
	em = 0
O:
	cH = 0
	h = b
	i = g
	j = el
	k = em
	l = cH
	n = cH
	o = cH
	p = cH
	q = cH
a:
	lX = m.G1
	Fn1193(m, lX+18194, j, lX+2429)
	a = m.M
	lY = h
	lZ = i
	cI = k
	cJ = l
	cK = n
	cL = o
	cM = p
	cN = q
bK:
	if cJ == 0 {
		goto u
	}
	l1 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < l1 {
		goto u
	}
	l2 = l1 + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = l2
	if l2 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
u:
	if cK == 0 {
		goto v
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < l3 {
		goto v
	}
	l4 = l3 + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = l4
	if l4 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
v:
	if cL == 0 {
		goto w
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < l5 {
		goto w
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = l6
	if l6 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
w:
	if cM == 0 {
		goto x
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < l7 {
		goto x
	}
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = l8
	if l8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
x:
	if cN == 0 {
		goto y
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < l9 {
		goto y
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = ma
	if ma != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
y:
	if cI == 0 {
		goto z
	}
	mb = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < mb {
		goto z
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = mc
	if mc != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
z:
	m.G0 = lY + 16
	return lZ
bJ:
	mg = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[30])))
	mh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(mh)+76))
	if eo == 0 {
		goto bL
	}
	mi = m.T0[eo].(func(*base.Module, int32, int32, int32) int32)(m, l0, en, az)
	a = m.M
	ep = mi
bM:
	eq = 0
	if eq <= ep {
		goto bN
	}
	dg = 0
	dD = az
	dE = 276
	dF = eq
	dG = dg
	dH = dg
	dI = dg
P:
	i0 = 0
	aT = dD
	aU = dE
	aV = i0
	aW = dF
	aX = dG
	aY = dH
	aZ = dI
	a0 = i0
e:
	cd = aT
	ce = aU
	cf = aV
	cg = aW
	ch = aX
	ci = aY
	cj = aZ
	ck = a0
	cl = 0
j:
	lL = 0
	cm = cd
	cn = ce
	co = cf
	cp = lL
	cq = cg
	cr = ch
	cs = ci
	ct = cj
	cu = ck
	cv = cl
	cw = lL
Q:
	lM = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < lM {
		cx = cn
		cy = co
		cz = cp
		cA = cq
		cB = cr
		cC = cs
		cD = ct
		cE = cu
		cF = cv
		cG = cw
		goto A
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = lN
	if lN != 0 {
		cx = cn
		cy = co
		cz = cp
		cA = cq
		cB = cr
		cC = cs
		cD = ct
		cE = cu
		cF = cv
		cG = cw
		goto A
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
	cx = cn
	cy = co
	cz = cp
	cA = cq
	cB = cr
	cC = cs
	cD = ct
	cE = cu
	cF = cv
	cG = cw
A:
	if cF == 0 {
		bs = cx
		bt = cy
		bu = cz
		bv = cA
		bw = cB
		bx = cC
		by = cD
		bz = cE
		bA = cG
		goto k
	}
	a1 = cx
	a2 = cy
	a3 = cz
	a4 = cA
	a5 = cB
	a6 = cC
	a7 = cD
	a8 = cE
	a9 = cF
	ba = cG
l:
	lO = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < lO {
		bs = a1
		bt = a2
		bu = a3
		bv = a4
		bw = a5
		bx = a6
		by = a7
		bz = a8
		bA = ba
		goto k
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = lP
	if lP != 0 {
		bs = a1
		bt = a2
		bu = a3
		bv = a4
		bw = a5
		bx = a6
		by = a7
		bz = a8
		bA = ba
		goto k
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	bs = a1
	bt = a2
	bu = a3
	bv = a4
	bw = a5
	bx = a6
	by = a7
	bz = a8
	bA = ba
k:
	if bA == 0 {
		bB = b
		bC = g
		bD = bs
		bE = bt
		bF = bu
		bG = bv
		bH = bw
		bI = bx
		bJ = by
		bK = bz
		goto m
	}
	ag = b
	ah = g
	ai = bs
	aj = bt
	ak = bu
	al = bv
	am = bw
	an = bx
	ao = by
	ap = bz
	aq = bA
f:
	lQ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < lQ {
		bB = ag
		bC = ah
		bD = ai
		bE = aj
		bF = ak
		bG = al
		bH = am
		bI = an
		bJ = ao
		bK = ap
		goto m
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = lR
	if lR != 0 {
		bB = ag
		bC = ah
		bD = ai
		bE = aj
		bF = ak
		bG = al
		bH = am
		bI = an
		bJ = ao
		bK = ap
		goto m
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	bB = ag
	bC = ah
	bD = ai
	bE = aj
	bF = ak
	bG = al
	bH = am
	bI = an
	bJ = ao
	bK = ap
m:
	if bF == 0 {
		h = bB
		i = bC
		j = bD
		k = bE
		l = bG
		n = bH
		o = bI
		p = bJ
		q = bK
		goto a
	}
	B = bB
	C = bC
	D = bD
	E = bE
	F = bF
	G = bG
	H = bH
	I = bI
	J = bJ
	K = bK
c:
	lS = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < lS {
		h = B
		i = C
		j = D
		k = E
		l = G
		n = H
		o = I
		p = J
		q = K
		goto a
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = lT
	if lT != 0 {
		h = B
		i = C
		j = D
		k = E
		l = G
		n = H
		o = I
		p = J
		q = K
		goto a
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	h = B
	i = C
	j = D
	k = E
	l = G
	n = H
	o = I
	p = J
	q = K
	goto a
bL:
	mj = m.Env.PyObject_SetAttr(m, l0, en, az)
	a = m.M
	ep = mj
	goto bM
R:
	lW = 0
	h = b
	i = g
	j = lU
	k = lV
	l = d
	n = e
	o = c
	p = lW
	q = lW
	goto a
S:
	aT = ar
	aU = eO
	aV = 0
	aW = d
	aX = e
	aY = c
	aZ = f
	a0 = dl
	goto e
T:
	cd = ar
	ce = eO
	cf = 0
	cg = d
	ch = e
	ci = c
	cj = f
	ck = lJ
	cl = lK
	goto j
B:
	lI = 0
	h = b
	i = g
	j = 289
	k = lI
	l = d
	n = e
	o = c
	p = f
	q = lI
	goto a
C:
	ek = 0
	ag = b
	ah = g
	ai = ei
	aj = ek
	ak = ek
	al = d
	am = e
	an = c
	ao = f
	ap = ek
	aq = ej
	goto f
U:
	ei = 289
	ej = lH
	goto C
V:
	h = b
	i = g
	j = 329
	k = t
	l = d
	n = e
	o = c
	p = s
	q = u
	goto a
W:
	B = b
	C = g
	D = 329
	E = t
	F = ae
	G = d
	H = e
	I = c
	J = s
	K = u
	goto c
h:
	lG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < lG {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = lG + 1
bO:
	lY = b
	lZ = s
	cI = t
	cJ = d
	cK = e
	cL = c
	cM = s
	cN = u
	goto bK
bP:
	lc = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < lc {
		goto X
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ld
	if ld != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
X:
	le = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < le {
		goto Y
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = lf
	if lf != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
Y:
	qX = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[31])))
	if x != lg {
		goto bQ
	}
	df = 1
D:
	lp = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < lp {
		goto Z
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = lq
	if lq != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Z:
	if df == 0 {
		goto h
	}
	rb = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[32])))
	rc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ls = *(*int32)(unsafe.Add(a, uint32(rc)+72))
	if ls == 0 {
		goto bR
	}
	rd = m.T0[ls].(func(*base.Module, int32, int32) int32)(m, l0, lr)
	a = m.M
	L = rd
bS:
	if L != 0 {
		goto bT
	}
	h = b
	i = g
	j = 330
	k = t
	l = d
	n = e
	o = c
	p = s
	q = u
	goto a
aa:
	cm = k5
	cn = k6
	co = k7
	cp = k8
	cq = d
	cr = e
	cs = c
	ct = k9
	cu = la
	cv = lb
	cw = 0
	goto Q
b:
	kC = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < kC {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = kC + 1
bU:
	kD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = kD
	qB = m.G1
	qC = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	de = m.Env.PyObject_VectorcallMethod(m, qC, b+8, int32(-2147483647), kD)
	a = m.M
	kE = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < kE {
		goto ab
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = kF
	if kF != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
ab:
	if de != 0 {
		goto bV
	}
	h = b
	i = g
	j = 328
	k = t
	l = d
	n = e
	o = c
	p = s
	q = u
	goto a
d:
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	t = aO
	u = aQ
	s = aR
	goto b
bW:
	kB = kz + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = kB
	dd = 0
	if kB != 0 {
		t = dd
		u = dd
		s = ca
		goto b
	}
	aO = dd
	aP = f
	aQ = dd
	aR = ca
	goto d
n:
	kA = 0
	t = kA
	u = kA
	s = dc
	goto b
bX:
	*(*int32)(unsafe.Add(a, uint32(b9)+20)) = eb
	*(*int32)(unsafe.Add(a, uint32(b9)+16)) = c6
	ca = m.Env.PyList_New(m, int32(1))
	a = m.M
	if ca == 0 {
		lH = b9
		goto U
	}
	qA = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	*(*int32)(unsafe.Add(a, uint32(qA))) = b9
	kz = *(*int32)(unsafe.Add(a, uint32(f)))
	if kz <= 1073741823 {
		goto bW
	}
	dc = ca
	goto n
o:
	ky = 0
	a1 = c8
	a2 = c9
	a3 = da
	a4 = d
	a5 = e
	a6 = c
	a7 = f
	a8 = ky
	a9 = db
	ba = ky
	goto l
bY:
	ka = m.G1
	ql = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[34])))
	d8 = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[35])))
	qm = *(*int32)(unsafe.Add(a, uint32(d8)+12))
	b7 = m.Env.X_PyDict_GetItem_KnownHash(m, ql, d8, qm)
	a = m.M
	if b7 == 0 {
		goto bZ
	}
	kb = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < kb {
		ad = b7
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = kb + 1
	ad = b7
ac:
	qq = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[36])))
	qr = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	kf = *(*int32)(unsafe.Add(a, uint32(qr)+72))
	if kf == 0 {
		goto b0
	}
	qs = m.T0[kf].(func(*base.Module, int32, int32) int32)(m, ad, ke)
	a = m.M
	W = qs
b1:
	if W == 0 {
		lH = ad
		goto U
	}
	kg = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < kg {
		goto ad
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = kh
	if kh != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ad:
	qu = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[30])))
	qv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kj = *(*int32)(unsafe.Add(a, uint32(qv)+72))
	if kj == 0 {
		goto b2
	}
	qw = m.T0[kj].(func(*base.Module, int32, int32) int32)(m, l0, ki)
	a = m.M
	bn = qw
b3:
	if bn != 0 {
		goto b4
	}
	kk = 0
	B = b
	C = g
	D = 289
	E = kk
	F = W
	G = d
	H = e
	I = c
	J = f
	K = kk
	goto c
E:
	j9 = 0
	t = j9
	u = j9
	s = f
	goto b
ae:
	if j8 != 0 {
		goto bY
	}
	goto E
af:
	j7 = 0
	ag = b
	ah = g
	ai = j4
	aj = j7
	ak = j5
	al = d
	am = e
	an = c
	ao = f
	ap = j7
	aq = j6
	goto f
ag:
	aT = j3
	aU = 297
	aV = 0
	aW = d
	aX = e
	aY = c
	aZ = f
	a0 = N
	goto e
ah:
	h = b
	i = g
	j = j1
	k = j2
	l = d
	n = e
	o = c
	p = bR
	q = 0
	goto a
ai:
	B = b
	C = g
	D = jY
	E = jZ
	F = j0
	G = d
	H = e
	I = c
	J = bR
	K = 0
	goto c
F:
	aT = d5
	aU = d6
	aV = 0
	aW = d
	aX = e
	aY = c
	aZ = y
	a0 = d7
	goto e
G:
	jX = 0
	k5 = d0
	k6 = d1
	k7 = jX
	k8 = d2
	k9 = d3
	la = d4
	lb = jX
	goto aa
H:
	d0 = dW
	d1 = dX
	d2 = dY
	d3 = y
	d4 = dZ
	goto G
g:
	h = b
	i = g
	j = bl
	k = bm
	l = d
	n = e
	o = c
	p = y
	q = 0
	goto a
I:
	B = b
	C = g
	D = dT
	E = dU
	F = dV
	G = d
	H = e
	I = c
	J = y
	K = 0
	goto c
aj:
	aT = jV
	aU = jW
	aV = r
	aW = d
	aX = e
	aY = c
	aZ = f
	a0 = 0
	goto e
ak:
	jV = jU
	jW = 317
	goto aj
b5:
	if A != 0 {
		goto b6
	}
	h = b
	i = g
	j = 320
	k = r
	l = d
	n = e
	o = c
	p = f
	q = bg
	goto a
b7:
	jt = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < jt {
		goto al
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ju
	if ju != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
al:
	bk = m.Env.PyNumber_Add(m, ax, bj)
	a = m.M
	if bk != 0 {
		goto b8
	}
	ag = b
	ah = g
	ai = 317
	aj = r
	ak = bj
	al = d
	am = e
	an = c
	ao = f
	ap = 0
	aq = ax
	goto f
am:
	js = 0
	cm = jn
	cn = jo
	co = jp
	cp = js
	cq = d
	cr = e
	cs = c
	ct = f
	cu = jq
	cv = js
	cw = jr
	goto Q
an:
	i3 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < i3 {
		goto ao
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = i4
	if i4 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ao:
	pV = m.G1
	pW = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[35])))
	A = Fn1190(m, pW)
	a = m.M
	if i2 == 0 {
		goto b5
	}
	if A != 0 {
		goto b9
	}
	h = b
	i = g
	j = 317
	k = r
	l = d
	n = e
	o = c
	p = f
	q = bg
	goto a
ap:
	i1 = 0
	h = b
	i = g
	j = 324
	k = i1
	l = d
	n = e
	o = c
	p = f
	q = i1
	goto a
bN:
	er = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < er {
		goto aq
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = es
	if es != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aq:
	et = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < et {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = et + 1
ca:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bL
	mk = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	cO = m.Env.PyObject_VectorcallMethod(m, ml, b+8, int32(-2147483647), bL)
	a = m.M
	eu = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < eu {
		goto ar
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ev
	if ev != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
ar:
	if cO == 0 {
		el = 277
		em = bL
		goto O
	}
	ew = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < ew {
		goto as
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = ex
	if ex != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
as:
	mm = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[32])))
	mn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(mn)+72))
	if ez == 0 {
		goto cb
	}
	mo = m.T0[ez].(func(*base.Module, int32, int32) int32)(m, l0, ey)
	a = m.M
	d = mo
cc:
	if d != 0 {
		goto cd
	}
	el = 279
	em = bL
	goto O
cb:
	mp = m.Env.PyObject_GetAttr(m, l0, ey)
	a = m.M
	d = mp
	goto cc
cd:
	mq = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[30])))
	mr = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(mr)+72))
	if eB == 0 {
		goto ce
	}
	ms = m.T0[eB].(func(*base.Module, int32, int32) int32)(m, l0, eA)
	a = m.M
	e = ms
cf:
	if e != 0 {
		goto cg
	}
	cP = 0
	h = b
	i = g
	j = 280
	k = bL
	l = d
	n = cP
	o = cP
	p = cP
	q = cP
	goto a
ce:
	mt = m.Env.PyObject_GetAttr(m, l0, eA)
	a = m.M
	e = mt
	goto cf
cg:
	eC = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < eC {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = eC + 1
ch:
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dh
	mu = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	c = m.Env.PyObject_VectorcallMethod(m, mv, b+8, int32(-2147483647), dh)
	a = m.M
	eD = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < eD {
		goto at
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = eE
	if eE != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
at:
	if c == 0 {
		di = 0
		h = b
		i = g
		j = 281
		k = dh
		l = d
		n = e
		o = di
		p = di
		q = di
		goto a
	}
	eF = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < eF {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = eF + 1
ci:
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dj
	mw = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	cQ = m.Env.PyObject_VectorcallMethod(m, mx, b+8, int32(-2147483647), dj)
	a = m.M
	eG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < eG {
		goto au
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = eH
	if eH != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
au:
	if cQ == 0 {
		lU = 283
		lV = dj
		goto R
	}
	eI = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < eI {
		goto av
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = eJ
	if eJ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
av:
	dk = 0
	f = m.Env.PyList_New(m, dk)
	a = m.M
	if f == 0 {
		lU = 284
		lV = dk
		goto R
	}
	my = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[32])))
	mz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(mz)+72))
	if eL == 0 {
		goto cj
	}
	mA = m.T0[eL].(func(*base.Module, int32, int32) int32)(m, l0, eK)
	a = m.M
	ar = mA
ck:
	if ar != 0 {
		goto cl
	}
	h = b
	i = g
	j = 286
	k = dk
	l = d
	n = e
	o = c
	p = f
	q = 0
	goto a
cj:
	mB = m.Env.PyObject_GetAttr(m, l0, eK)
	a = m.M
	ar = mB
	goto ck
cl:
	mC = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[38])))
	mD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(mD)+72))
	if eN == 0 {
		goto cm
	}
	mE = m.T0[eN].(func(*base.Module, int32, int32) int32)(m, l0, eM)
	a = m.M
	aA = mE
cn:
	eO = 286
	dl = 0
	if aA == dl {
		goto S
	}
	eP = m.Env.PyObject_Size(m, aA)
	a = m.M
	if eP == -1 {
		lJ = dl
		lK = aA
		goto T
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eQ {
		goto aw
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eR
	if eR != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aw:
	bb = m.Env.PyLong_FromSsize_t(m, eP)
	a = m.M
	if bb == 0 {
		goto S
	}
	eS = 0
	eT = Fn1250(m, ar, bb)
	a = m.M
	if eT < eS {
		lJ = eS
		lK = bb
		goto T
	}
	eU = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eU {
		goto ax
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eV
	if eV != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ax:
	eW = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eW {
		goto ay
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = eX
	if eX != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
ay:
	if eT == 0 {
		goto co
	}
	mG = m.G26
	if c == mG {
		goto az
	}
	mH = m.G14
	if c == mH {
		goto az
	}
	mI = m.G5
	if c != mI {
		goto cp
	}
az:
	mJ = m.G26
	j8 = base.B2i32(c == mJ)
	goto ae
cm:
	mF = m.Env.PyObject_GetAttr(m, l0, eM)
	a = m.M
	aA = mF
	goto cn
co:
	mK = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[38])))
	mL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(mL)+72))
	if e1 == 0 {
		goto cq
	}
	mM = m.T0[e1].(func(*base.Module, int32, int32) int32)(m, l0, e0)
	a = m.M
	O = mM
cr:
	if O != 0 {
		goto cs
	}
	e2 = 0
	h = b
	i = g
	j = 291
	k = e2
	l = d
	n = e
	o = c
	p = f
	q = e2
	goto a
cp:
	eY = 0
	eZ = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if eY <= eZ {
		j8 = eZ
		goto ae
	}
	h = b
	i = g
	j = 288
	k = eY
	l = d
	n = e
	o = c
	p = f
	q = 0
	goto a
cq:
	mN = m.Env.PyObject_GetAttr(m, l0, e0)
	a = m.M
	O = mN
	goto cr
cs:
	mO = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[32])))
	mP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(mP)+72))
	if e4 == 0 {
		goto ct
	}
	mQ = m.T0[e4].(func(*base.Module, int32, int32) int32)(m, l0, e3)
	a = m.M
	X = mQ
cu:
	if X != 0 {
		goto cv
	}
	e5 = 0
	B = b
	C = g
	D = 291
	E = e5
	F = O
	G = d
	H = e
	I = c
	J = f
	K = e5
	goto c
ct:
	mR = m.Env.PyObject_GetAttr(m, l0, e3)
	a = m.M
	X = mR
	goto cu
cv:
	e6 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+52))
	e8 = *(*int32)(unsafe.Add(a, uint32(e6)+56))
	if e8 == 0 {
		goto aA
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+4))
	if e9 == 0 {
		goto aA
	}
	mS = m.T0[e9].(func(*base.Module, int32, int32) int32)(m, O, X)
	a = m.M
	Y = mS
aB:
	if Y != 0 {
		goto cw
	}
	j4 = 291
	j5 = O
	j6 = X
	goto af
aA:
	if e7 == 0 {
		goto cx
	}
	mT = *(*int32)(unsafe.Add(a, uint32(e7)+12))
	if mT != 0 {
		mU = Fn1275(m, O, X)
		a = m.M
		Y = mU
		goto aB
	}
cx:
	mV = Fn1276(m, O, X)
	a = m.M
	Y = mV
	goto aB
cw:
	fa = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fa {
		goto aC
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fb
	if fb != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aC:
	fc = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fc {
		goto aD
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fd
	if fd != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aD:
	mW = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[39])))
	if Y != fe {
		goto cy
	}
	fh = 0
cz:
	fi = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fi {
		goto aE
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fj
	if fj != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aE:
	fk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if fh != 0 {
		goto cA
	}
	mX = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[32])))
	fm = *(*int32)(unsafe.Add(a, uint32(fk)+76))
	if fm == 0 {
		goto cB
	}
	mY = m.T0[fm].(func(*base.Module, int32, int32, int32) int32)(m, l0, fl, d)
	a = m.M
	fn = mY
cC:
	fo = 0
	if fo <= fn {
		goto cD
	}
	h = b
	i = g
	j = 294
	k = fo
	l = d
	n = e
	o = c
	p = f
	q = 0
	goto a
cE:
	hO = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hO {
		goto aF
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hP
	if hP != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aF:
	hQ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < hQ {
		goto aG
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = hR
	if hR != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aG:
	oU = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[40])))
	if z != hS {
		goto cF
	}
	c3 = 1
J:
	h1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < h1 {
		goto aH
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = h2
	if h2 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aH:
	if c3 == 0 {
		goto cG
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < h3 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = h3 + 1
cH:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	o8 = m.G1
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[41])))
	r = m.Env.PyObject_VectorcallMethod(m, o9, b+8, int32(-2147483647), bg)
	a = m.M
	Fn1179(m, l0)
	a = m.M
	if r != 0 {
		goto cI
	}
	h = b
	i = g
	j = 314
	k = 0
	l = d
	n = e
	o = c
	p = f
	q = bg
	goto a
p:
	hN = 0
	a1 = cZ
	a2 = hN
	a3 = c0
	a4 = d
	a5 = e
	a6 = c
	a7 = f
	a8 = hN
	a9 = c1
	ba = c2
	goto l
cy:
	ff = 0
	fg = m.Env.PyUnicode_Contains(m, fe, Y)
	a = m.M
	if !(fg < ff) {
		fh = base.B2i32(fg != 1)
		goto cz
	}
	cZ = 291
	c0 = ff
	c1 = Y
	c2 = 0
	goto p
cA:
	nj = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[38])))
	fO = *(*int32)(unsafe.Add(a, uint32(fk)+72))
	if fO == 0 {
		goto cJ
	}
	nk = m.T0[fO].(func(*base.Module, int32, int32) int32)(m, l0, fN)
	a = m.M
	P = nk
cK:
	if P != 0 {
		goto cL
	}
	fP = 0
	h = b
	i = g
	j = 299
	k = fP
	l = d
	n = e
	o = c
	p = f
	q = fP
	goto a
cB:
	mZ = m.Env.PyObject_SetAttr(m, l0, fl, d)
	a = m.M
	fn = mZ
	goto cC
cD:
	m0 = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[30])))
	m1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(m1)+76))
	if fq == 0 {
		goto cM
	}
	m2 = m.T0[fq].(func(*base.Module, int32, int32, int32) int32)(m, l0, fp, e)
	a = m.M
	fr = m2
cN:
	fs = 0
	if fs <= fr {
		goto cO
	}
	h = b
	i = g
	j = 295
	k = fs
	l = d
	n = e
	o = c
	p = f
	q = 0
	goto a
cM:
	m3 = m.Env.PyObject_SetAttr(m, l0, fp, e)
	a = m.M
	fr = m3
	goto cN
cO:
	ft = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ft {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ft + 1
cP:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cR
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	m4 = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[42])))
	N = m.Env.PyObject_VectorcallMethod(m, m5, b+8, int32(-2147483647), cR)
	a = m.M
	Fn1179(m, l0)
	a = m.M
	if N == 0 {
		h = b
		i = g
		j = 296
		k = cR
		l = d
		n = e
		o = c
		p = f
		q = 0
		goto a
	}
	m6 = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[35])))
	as = Fn1190(m, m7)
	a = m.M
	if as == 0 {
		h = b
		i = g
		j = 297
		k = cR
		l = d
		n = e
		o = c
		p = f
		q = N
		goto a
	}
	m8 = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[36])))
	m9 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(m9)+72))
	if fv == 0 {
		goto cQ
	}
	na = m.T0[fv].(func(*base.Module, int32, int32) int32)(m, as, fu)
	a = m.M
	T = na
cR:
	if T != 0 {
		goto cS
	}
	B = b
	C = g
	D = 297
	E = 0
	F = as
	G = d
	H = e
	I = c
	J = f
	K = N
	goto c
cQ:
	nb = m.Env.PyObject_GetAttr(m, as, fu)
	a = m.M
	T = nb
	goto cR
cS:
	fw = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fw {
		goto aI
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fx
	if fx != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aI:
	nc = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[30])))
	nd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(nd)+72))
	if fz == 0 {
		goto cT
	}
	ne = m.T0[fz].(func(*base.Module, int32, int32) int32)(m, l0, fy)
	a = m.M
	bc = ne
cU:
	if bc == 0 {
		j3 = T
		goto ag
	}
	ng = *(*int32)(unsafe.Add(a, uint32(T)+4))
	nh = m.G32
	if ng == nh {
		goto cV
	}
	bM = T
	do = 0
	fE = b + 12
	fF = -2147483647
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = do
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bc
	dp = Fn1200(m, bM, fE, fF)
	a = m.M
	Fn1179(m, do)
	a = m.M
	fG = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fG {
		goto aJ
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fH
	if fH != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aJ:
	fI = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < fI {
		goto aK
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = fJ
	if fJ != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
aK:
	if dp != 0 {
		goto cX
	}
	h = b
	i = g
	j = 297
	k = 0
	l = d
	n = e
	o = c
	p = f
	q = N
	goto a
cT:
	nf = m.Env.PyObject_GetAttr(m, l0, fy)
	a = m.M
	bc = nf
	goto cU
cV:
	dm = *(*int32)(unsafe.Add(a, uint32(T)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(T)+12))
	fA = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < fA {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(dn))) = fA + 1
cY:
	fB = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < fB {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = fB + 1
cZ:
	fC = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fC {
		goto aL
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fD
	if fD != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aL:
	bM = dm
	do = dn
	fE = b + 8
	fF = 2
	goto cW
cX:
	bN = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bN == 0 {
		dq = 0
		a1 = 297
		a2 = dq
		a3 = dq
		a4 = d
		a5 = e
		a6 = c
		a7 = f
		a8 = N
		a9 = dp
		ba = dq
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(bN)+16)) = dp
	fK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fK {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = fK + 1
c0:
	*(*int32)(unsafe.Add(a, uint32(bN)+20)) = N
	bO = m.Env.PyList_New(m, int32(1))
	a = m.M
	if bO == 0 {
		j3 = bN
		goto ag
	}
	ni = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	*(*int32)(unsafe.Add(a, uint32(ni))) = bN
	fL = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(fL <= 1073741823) {
		t = 0
		u = N
		s = bO
		goto b
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fM
	dr = 0
	if fM == dr {
		aO = dr
		aP = f
		aQ = N
		aR = bO
		goto d
	}
	t = dr
	u = N
	s = bO
	goto b
cJ:
	nl = m.Env.PyObject_GetAttr(m, l0, fN)
	a = m.M
	P = nl
	goto cK
cL:
	nm = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[32])))
	nn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(nn)+72))
	if fR == 0 {
		goto c1
	}
	no = m.T0[fR].(func(*base.Module, int32, int32) int32)(m, l0, fQ)
	a = m.M
	Z = no
c2:
	if Z != 0 {
		goto c3
	}
	fS = 0
	cZ = 299
	c0 = fS
	c1 = P
	c2 = fS
	goto p
c1:
	np = m.Env.PyObject_GetAttr(m, l0, fQ)
	a = m.M
	Z = np
	goto c2
c3:
	fT = *(*int32)(unsafe.Add(a, uint32(P)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+52))
	fV = *(*int32)(unsafe.Add(a, uint32(fT)+56))
	if fV == 0 {
		goto aM
	}
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+4))
	if fW == 0 {
		goto aM
	}
	nq = m.T0[fW].(func(*base.Module, int32, int32) int32)(m, P, Z)
	a = m.M
	v = nq
aN:
	if v != 0 {
		goto c4
	}
	fX = 0
	cd = Z
	ce = 299
	cf = fX
	cg = d
	ch = e
	ci = c
	cj = f
	ck = fX
	cl = P
	goto j
aM:
	if fU == 0 {
		goto c5
	}
	nr = *(*int32)(unsafe.Add(a, uint32(fU)+12))
	if nr != 0 {
		ns = Fn1275(m, P, Z)
		a = m.M
		v = ns
		goto aN
	}
c5:
	nt = Fn1276(m, P, Z)
	a = m.M
	v = nt
	goto aN
c4:
	fY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fY {
		goto aO
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fZ
	if fZ != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aO:
	f0 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < f0 {
		goto aP
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = f1
	if f1 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aP:
	nu = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[43])))
	if v != f2 {
		goto c6
	}
	cS = 1
K:
	gb = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gb {
		goto aQ
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gc
	if gc != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aQ:
	if cS == 0 {
		goto c7
	}
	dt = 0
	bR = m.Env.PyList_New(m, dt)
	a = m.M
	if bR != 0 {
		goto c8
	}
	h = b
	i = g
	j = 301
	k = dt
	l = d
	n = e
	o = c
	p = f
	q = 0
	goto a
c6:
	nv = m.G5
	if v == nv {
		cS = 0
		goto K
	}
	nw = *(*int32)(unsafe.Add(a, uint32(v)+4))
	nx = m.G33
	if nw != nx {
		goto c9
	}
	ny = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if ny != 1 {
		goto da
	}
	bP = *(*int32)(unsafe.Add(a, uint32(v)+16))
	ds = bP & 32
	f3 = int32(uint32(bP)>>2) & 7
	if f3 == 1 {
		goto db
	}
	if f3 != 2 {
		goto dc
	}
	if ds == 0 {
		goto dd
	}
	if bP&64 != 0 {
		goto de
	}
	f4 = 28
df:
	nz = int32(*(*uint16)(unsafe.Add(a, uint32(v+f4))))
	bQ = nz
q:
	if bQ == 58 {
		f8 = 2
		goto dg
	}
da:
	f8 = 3
dg:
	cS = base.B2i32(2 == f8)
	goto K
c9:
	f9 = 0
	nH = m.Env.PyObject_RichCompare(m, v, f2, int32(2))
	a = m.M
	ga = Fn1252(m, nH)
	a = m.M
	if f9 <= ga {
		cS = ga
		goto K
	}
	bB = b
	bC = g
	bD = 299
	bE = 0
	bF = v
	bG = d
	bH = e
	bI = c
	bJ = f
	bK = f9
	goto m
dc:
	if ds == 0 {
		goto dh
	}
	if bP&64 != 0 {
		goto di
	}
	f6 = 28
dj:
	f7 = v + f6
dk:
	nG = *(*int32)(unsafe.Add(a, uint32(f7)))
	bQ = nG
	goto q
dd:
	nD = *(*int32)(unsafe.Add(a, uint32(v)+28))
	nE = int32(*(*uint16)(unsafe.Add(a, uint32(nD))))
	bQ = nE
	goto q
db:
	if ds == 0 {
		goto dl
	}
	if bP&64 != 0 {
		goto dm
	}
	f5 = 28
dn:
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(v+f5))))
	bQ = nA
	goto q
de:
	f4 = 20
	goto df
dl:
	nB = *(*int32)(unsafe.Add(a, uint32(v)+28))
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(nB))))
	bQ = nC
	goto q
dm:
	f5 = 20
	goto dn
dh:
	nF = *(*int32)(unsafe.Add(a, uint32(v)+28))
	f7 = nF
	goto dk
di:
	f6 = 20
	goto dj
c7:
	oM = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[38])))
	oN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hH = *(*int32)(unsafe.Add(a, uint32(oN)+72))
	if hH == 0 {
		goto do
	}
	oO = m.T0[hH].(func(*base.Module, int32, int32) int32)(m, l0, hG)
	a = m.M
	au = oO
dp:
	if au != 0 {
		goto dq
	}
	hI = 0
	h = b
	i = g
	j = 312
	k = hI
	l = d
	n = e
	o = c
	p = f
	q = hI
	goto a
c8:
	gd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gd {
		goto aR
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ge
	if ge != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aR:
	nI = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[38])))
	nJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gg = *(*int32)(unsafe.Add(a, uint32(nJ)+72))
	if gg == 0 {
		goto dr
	}
	nK = m.T0[gg].(func(*base.Module, int32, int32) int32)(m, l0, gf)
	a = m.M
	aB = nK
ds:
	if aB != 0 {
		goto dt
	}
	j1 = 303
	j2 = dt
	goto ah
dr:
	nL = m.Env.PyObject_GetAttr(m, l0, gf)
	a = m.M
	aB = nL
	goto ds
dt:
	gh = m.Env.PyObject_Size(m, aB)
	a = m.M
	if gh == -1 {
		jY = 303
		jZ = 0
		j0 = aB
		goto ai
	}
	gi = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gi {
		goto aS
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gj
	if gj != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aS:
	nM = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[32])))
	nN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(nN)+72))
	if gl == 0 {
		goto du
	}
	nO = m.T0[gl].(func(*base.Module, int32, int32) int32)(m, l0, gk)
	a = m.M
	aC = nO
dv:
	if aC != 0 {
		goto dw
	}
	j1 = 304
	j2 = 0
	goto ah
du:
	nP = m.Env.PyObject_GetAttr(m, l0, gk)
	a = m.M
	aC = nP
	goto dv
dw:
	nQ = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[44])))
	gm = 1
	aD = Fn1259(m, aC, nR, gm, gm)
	a = m.M
	if aD == 0 {
		jY = 304
		jZ = 0
		j0 = aC
		goto ai
	}
	gn = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gn {
		goto aT
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = gp
	if gp != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aT:
	nS = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[32])))
	nT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(nT)+76))
	if gr == 0 {
		goto dx
	}
	nU = m.T0[gr].(func(*base.Module, int32, int32, int32) int32)(m, l0, gq, aD)
	a = m.M
	gs = nU
dy:
	gt = 0
	if gt <= gs {
		goto dz
	}
	aT = aD
	aU = 304
	aV = 0
	aW = d
	aX = e
	aY = c
	aZ = bR
	a0 = gt
	goto e
dx:
	nV = m.Env.PyObject_SetAttr(m, l0, gq, aD)
	a = m.M
	gs = nV
	goto dy
dz:
	gu = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gu {
		goto aU
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gv
	if gv != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aU:
	y = bR
L:
	nW = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[32])))
	nX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(nX)+72))
	if gx == 0 {
		goto dA
	}
	nY = m.T0[gx].(func(*base.Module, int32, int32) int32)(m, l0, gw)
	a = m.M
	U = nY
dB:
	if U != 0 {
		goto dC
	}
	bl = 305
	bm = 0
	goto g
dA:
	nZ = m.Env.PyObject_GetAttr(m, l0, gw)
	a = m.M
	U = nZ
	goto dB
dC:
	n0 = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[38])))
	n1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gz = *(*int32)(unsafe.Add(a, uint32(n1)+72))
	if gz == 0 {
		goto dD
	}
	n2 = m.T0[gz].(func(*base.Module, int32, int32) int32)(m, l0, gy)
	a = m.M
	aE = n2
dE:
	cT = 305
	cU = 0
	if aE == cU {
		d5 = U
		d6 = cT
		d7 = cU
		goto F
	}
	gA = m.Env.PyObject_Size(m, aE)
	a = m.M
	if gA == -1 {
		dW = U
		dX = cT
		dY = aE
		dZ = cU
		goto H
	}
	gB = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gB {
		goto aV
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gC
	if gC != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aV:
	bd = m.Env.PyLong_FromSsize_t(m, gA)
	a = m.M
	if bd == 0 {
		d5 = U
		d6 = cT
		d7 = cU
		goto F
	}
	gD = 0
	gE = Fn1263(m, U, bd)
	a = m.M
	if gE < gD {
		dW = U
		dX = cT
		dY = bd
		dZ = gD
		goto H
	}
	gF = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gF {
		goto aW
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gG
	if gG != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aW:
	gH = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gH {
		goto aX
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gI
	if gI != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aX:
	if gE == 0 {
		dc = y
		goto n
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gJ {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = gJ + 1
dF:
	gK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gK
	n4 = m.G1
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	cV = m.Env.PyObject_VectorcallMethod(m, n5, b+8, int32(-2147483647), gK)
	a = m.M
	gL = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gL {
		goto aY
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = gM
	if gM != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aY:
	gN = 0
	if cV != 0 {
		goto dG
	}
	bl = 306
	bm = gN
	goto g
dD:
	n3 = m.Env.PyObject_GetAttr(m, l0, gy)
	a = m.M
	aE = n3
	goto dE
dG:
	gO = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < gO {
		goto aZ
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = gP
	if gP != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
aZ:
	n6 = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[32])))
	n7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(n7)+72))
	if gR == 0 {
		goto dH
	}
	n8 = m.T0[gR].(func(*base.Module, int32, int32) int32)(m, l0, gQ)
	a = m.M
	at = n8
dI:
	if at != 0 {
		goto dJ
	}
	bl = 307
	bm = gN
	goto g
dH:
	n9 = m.Env.PyObject_GetAttr(m, l0, gQ)
	a = m.M
	at = n9
	goto dI
dJ:
	be = m.Env.PyLong_FromSsize_t(m, gh)
	a = m.M
	if be == 0 {
		dT = 307
		dU = 0
		dV = at
		goto I
	}
	gS = 0
	gT = Fn1263(m, at, be)
	a = m.M
	if !(gS <= gT) {
		d0 = be
		d1 = 307
		d2 = at
		d3 = y
		d4 = gS
		goto G
	}
	gU = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gU {
		goto a0
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gV
	if gV != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
a0:
	gW = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gW {
		goto a1
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gX
	if gX != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
a1:
	if gT == 0 {
		goto a2
	}
	oa = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[38])))
	ob = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gZ = *(*int32)(unsafe.Add(a, uint32(ob)+72))
	if gZ == 0 {
		goto dK
	}
	oc = m.T0[gZ].(func(*base.Module, int32, int32) int32)(m, l0, gY)
	a = m.M
	Q = oc
dL:
	if Q != 0 {
		goto dM
	}
	bl = 307
	bm = 0
	goto g
dN:
	hB = 0
	cY = Fn1251(m, y, bf, hB)
	a = m.M
	if cY != 0 {
		goto dO
	}
	dT = 310
	dU = hB
	dV = bf
	goto I
dP:
	oC = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[32])))
	oD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hr = *(*int32)(unsafe.Add(a, uint32(oD)+72))
	if hr == 0 {
		goto dQ
	}
	oE = m.T0[hr].(func(*base.Module, int32, int32) int32)(m, l0, hq)
	a = m.M
	aF = oE
dR:
	if aF != 0 {
		goto dS
	}
	bl = 308
	bm = 0
	goto g
a2:
	hm = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hm {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = hm + 1
dT:
	hn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = hn
	oA = m.G1
	oB = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	bf = m.Env.PyObject_VectorcallMethod(m, oB, b+8, int32(-2147483647), hn)
	a = m.M
	ho = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ho {
		goto a3
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = hp
	if hp != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
a3:
	if bf != 0 {
		goto dN
	}
	bl = 310
	bm = 0
	goto g
dK:
	od = m.Env.PyObject_GetAttr(m, l0, gY)
	a = m.M
	Q = od
	goto dL
dM:
	oe = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[32])))
	of = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(of)+72))
	if g1 == 0 {
		goto dU
	}
	og = m.T0[g1].(func(*base.Module, int32, int32) int32)(m, l0, g0)
	a = m.M
	aa = og
dV:
	g2 = 307
	du = 0
	if aa == du {
		d5 = Q
		d6 = g2
		d7 = du
		goto F
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)+52))
	g5 = *(*int32)(unsafe.Add(a, uint32(g3)+56))
	if g5 == 0 {
		goto a4
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)+4))
	if g6 == 0 {
		goto a4
	}
	oi = m.T0[g6].(func(*base.Module, int32, int32) int32)(m, Q, aa)
	a = m.M
	w = oi
a5:
	if w == 0 {
		dW = Q
		dX = g2
		dY = aa
		dZ = du
		goto H
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < g7 {
		goto a6
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = g8
	if g8 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
a6:
	g9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < g9 {
		goto a7
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ha
	if ha != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
a7:
	om = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[46])))
	if w != hb {
		goto dW
	}
	cW = 1
M:
	hk = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hk {
		goto a8
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hl
	if hl != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
a8:
	if cW != 0 {
		goto dP
	}
	goto a2
dU:
	oh = m.Env.PyObject_GetAttr(m, l0, g0)
	a = m.M
	aa = oh
	goto dV
a4:
	if g4 == 0 {
		goto dX
	}
	oj = *(*int32)(unsafe.Add(a, uint32(g4)+12))
	if oj != 0 {
		ok = Fn1275(m, Q, aa)
		a = m.M
		w = ok
		goto a5
	}
dX:
	ol = Fn1276(m, Q, aa)
	a = m.M
	w = ol
	goto a5
dW:
	on = m.G5
	if w == on {
		cW = 0
		goto M
	}
	oo = *(*int32)(unsafe.Add(a, uint32(w)+4))
	op = m.G33
	if oo != op {
		goto dY
	}
	oq = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if oq != 1 {
		goto dZ
	}
	bS = *(*int32)(unsafe.Add(a, uint32(w)+16))
	dv = bS & 32
	hc = int32(uint32(bS)>>2) & 7
	if hc == 1 {
		goto d0
	}
	if hc != 2 {
		goto d1
	}
	if dv == 0 {
		goto d2
	}
	if bS&64 != 0 {
		goto d3
	}
	hd = 28
d4:
	or = int32(*(*uint16)(unsafe.Add(a, uint32(w+hd))))
	bT = or
r:
	if bT == 59 {
		hh = 2
		goto d5
	}
dZ:
	hh = 3
d5:
	cW = base.B2i32(2 == hh)
	goto M
dY:
	hi = 0
	oz = m.Env.PyObject_RichCompare(m, w, hb, int32(2))
	a = m.M
	hj = Fn1252(m, oz)
	a = m.M
	if hi <= hj {
		cW = hj
		goto M
	}
	dw = 0
	cx = 307
	cy = dw
	cz = dw
	cA = d
	cB = e
	cC = c
	cD = y
	cE = hi
	cF = w
	cG = dw
	goto A
d1:
	if dv == 0 {
		goto d6
	}
	if bS&64 != 0 {
		goto d7
	}
	hf = 28
d8:
	hg = w + hf
d9:
	oy = *(*int32)(unsafe.Add(a, uint32(hg)))
	bT = oy
	goto r
d2:
	ov = *(*int32)(unsafe.Add(a, uint32(w)+28))
	ow = int32(*(*uint16)(unsafe.Add(a, uint32(ov))))
	bT = ow
	goto r
d0:
	if dv == 0 {
		goto ea
	}
	if bS&64 != 0 {
		goto eb
	}
	he = 28
ec:
	os = int32(*(*uint8)(unsafe.Add(a, uint32(w+he))))
	bT = os
	goto r
d3:
	hd = 20
	goto d4
ea:
	ot = *(*int32)(unsafe.Add(a, uint32(w)+28))
	ou = int32(*(*uint8)(unsafe.Add(a, uint32(ot))))
	bT = ou
	goto r
eb:
	he = 20
	goto ec
d6:
	ox = *(*int32)(unsafe.Add(a, uint32(w)+28))
	hg = ox
	goto d9
d7:
	hf = 20
	goto d8
dQ:
	oF = m.Env.PyObject_GetAttr(m, l0, hq)
	a = m.M
	aF = oF
	goto dR
dS:
	oG = m.G1
	oH = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[44])))
	hs = 1
	aG = Fn1259(m, aF, oH, hs, hs)
	a = m.M
	if aG == 0 {
		cX = 0
		a1 = 308
		a2 = cX
		a3 = cX
		a4 = d
		a5 = e
		a6 = c
		a7 = y
		a8 = cX
		a9 = aF
		ba = cX
		goto l
	}
	ht = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ht {
		goto a9
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = hu
	if hu != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
a9:
	oI = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[32])))
	oJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(oJ)+76))
	if hw == 0 {
		goto ed
	}
	oK = m.T0[hw].(func(*base.Module, int32, int32, int32) int32)(m, l0, hv, aG)
	a = m.M
	hx = oK
ee:
	hy = 0
	if hy <= hx {
		goto ef
	}
	dT = 308
	dU = hy
	dV = aG
	goto I
ed:
	oL = m.Env.PyObject_SetAttr(m, l0, hv, aG)
	a = m.M
	hx = oL
	goto ee
ef:
	hz = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < hz {
		dc = y
		goto n
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = hA
	bU = 0
	if hA == bU {
		aO = bU
		aP = aG
		aQ = bU
		aR = y
		goto d
	}
	t = bU
	u = bU
	s = y
	goto b
dO:
	hC = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < hC {
		goto ba
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = hD
	if hD != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
ba:
	hE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hE {
		y = cY
		goto L
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hF
	if hF != 0 {
		y = cY
		goto L
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	y = cY
	goto L
do:
	oP = m.Env.PyObject_GetAttr(m, l0, hG)
	a = m.M
	au = oP
	goto dp
dq:
	oQ = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[32])))
	oR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hK = *(*int32)(unsafe.Add(a, uint32(oR)+72))
	if hK == 0 {
		goto eg
	}
	oS = m.T0[hK].(func(*base.Module, int32, int32) int32)(m, l0, hJ)
	a = m.M
	aH = oS
eh:
	hL = 0
	hM = 312
	if aH != 0 {
		goto ei
	}
	cZ = hM
	c0 = 0
	c1 = au
	c2 = hL
	goto p
eg:
	oT = m.Env.PyObject_GetAttr(m, l0, hJ)
	a = m.M
	aH = oT
	goto eh
ei:
	z = Fn1264(m, au, aH)
	a = m.M
	if z != 0 {
		goto cE
	}
	cZ = hM
	c0 = aH
	c1 = au
	c2 = hL
	goto p
cF:
	oV = m.G5
	if z == oV {
		c3 = 0
		goto J
	}
	oW = *(*int32)(unsafe.Add(a, uint32(z)+4))
	oX = m.G33
	if oW != oX {
		goto ej
	}
	oY = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if oY != 1 {
		goto ek
	}
	bV = *(*int32)(unsafe.Add(a, uint32(z)+16))
	dx = bV & 32
	hT = int32(uint32(bV)>>2) & 7
	if hT == 1 {
		goto el
	}
	if hT != 2 {
		goto em
	}
	if dx == 0 {
		goto en
	}
	if bV&64 != 0 {
		goto eo
	}
	hU = 28
ep:
	oZ = int32(*(*uint16)(unsafe.Add(a, uint32(z+hU))))
	bW = oZ
s:
	if bW == 60 {
		hY = 2
		goto eq
	}
ek:
	hY = 3
eq:
	c3 = base.B2i32(2 == hY)
	goto J
ej:
	hZ = 0
	o7 = m.Env.PyObject_RichCompare(m, z, hS, int32(2))
	a = m.M
	h0 = Fn1252(m, o7)
	a = m.M
	if hZ <= h0 {
		c3 = h0
		goto J
	}
	aT = z
	aU = 312
	aV = 0
	aW = d
	aX = e
	aY = c
	aZ = f
	a0 = hZ
	goto e
em:
	if dx == 0 {
		goto er
	}
	if bV&64 != 0 {
		goto es
	}
	hW = 28
et:
	hX = z + hW
eu:
	o6 = *(*int32)(unsafe.Add(a, uint32(hX)))
	bW = o6
	goto s
en:
	o3 = *(*int32)(unsafe.Add(a, uint32(z)+28))
	o4 = int32(*(*uint16)(unsafe.Add(a, uint32(o3))))
	bW = o4
	goto s
el:
	if dx == 0 {
		goto ev
	}
	if bV&64 != 0 {
		goto ew
	}
	hV = 28
ex:
	o0 = int32(*(*uint8)(unsafe.Add(a, uint32(z+hV))))
	bW = o0
	goto s
eo:
	hU = 20
	goto ep
ev:
	o1 = *(*int32)(unsafe.Add(a, uint32(z)+28))
	o2 = int32(*(*uint8)(unsafe.Add(a, uint32(o1))))
	bW = o2
	goto s
ew:
	hV = 20
	goto ex
er:
	o5 = *(*int32)(unsafe.Add(a, uint32(z)+28))
	hX = o5
	goto eu
es:
	hW = 20
	goto et
cG:
	pi = m.G26
	if c == pi {
		goto bb
	}
	pj = m.G14
	if c == pj {
		goto bb
	}
	pk = m.G5
	if c != pk {
		goto ey
	}
bb:
	pl = m.G26
	ia = base.B2i32(c == pl)
ez:
	if ia == 0 {
		goto eA
	}
	pm = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[35])))
	av = Fn1190(m, pn)
	a = m.M
	if av == 0 {
		goto ap
	}
	po = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[36])))
	pp = *(*int32)(unsafe.Add(a, uint32(av)+4))
	ic = *(*int32)(unsafe.Add(a, uint32(pp)+72))
	if ic == 0 {
		goto eB
	}
	pq = m.T0[ic].(func(*base.Module, int32, int32) int32)(m, av, ib)
	a = m.M
	V = pq
eC:
	if V == 0 {
		iZ = av
		goto bc
	}
	id = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < id {
		goto bd
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ie
	if ie != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bd:
	ps = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[30])))
	pt = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ih = *(*int32)(unsafe.Add(a, uint32(pt)+72))
	if ih == 0 {
		goto eD
	}
	pu = m.T0[ih].(func(*base.Module, int32, int32) int32)(m, l0, ig)
	a = m.M
	bh = pu
eE:
	if bh != 0 {
		goto eF
	}
	ei = 324
	ej = V
	goto C
cI:
	pa = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[30])))
	pb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h5 = *(*int32)(unsafe.Add(a, uint32(pb)+72))
	if h5 == 0 {
		goto eG
	}
	pc = m.T0[h5].(func(*base.Module, int32, int32) int32)(m, l0, h4)
	a = m.M
	R = pc
eH:
	if R != 0 {
		goto eI
	}
	h = b
	i = g
	j = 316
	k = r
	l = d
	n = e
	o = c
	p = f
	q = bg
	goto a
eG:
	pd = m.Env.PyObject_GetAttr(m, l0, h4)
	a = m.M
	R = pd
	goto eH
eI:
	pe = m.G26
	if R == pe {
		goto be
	}
	pf = m.G14
	if R == pf {
		goto be
	}
	pg = m.G5
	if R != pg {
		goto eJ
	}
be:
	ph = m.G26
	i2 = base.B2i32(R == ph)
	goto an
eJ:
	h6 = 0
	h7 = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	if h6 <= h7 {
		i2 = h7
		goto an
	}
	cd = R
	ce = 316
	cf = r
	cg = d
	ch = e
	ci = c
	cj = f
	ck = 0
	cl = h6
	goto j
ey:
	h8 = 0
	h9 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if h8 <= h9 {
		ia = h9
		goto ez
	}
	h = b
	i = g
	j = 323
	k = h8
	l = d
	n = e
	o = c
	p = f
	q = 0
	goto a
bc:
	dD = iZ
	dE = 324
	dF = d
	dG = e
	dH = c
	dI = f
	goto P
eA:
	pz = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[38])))
	pA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iv = *(*int32)(unsafe.Add(a, uint32(pA)+72))
	if iv == 0 {
		goto eK
	}
	pB = m.T0[iv].(func(*base.Module, int32, int32) int32)(m, l0, iu)
	a = m.M
	aw = pB
eL:
	if aw != 0 {
		goto eM
	}
	iw = 0
	h = b
	i = g
	j = 325
	k = iw
	l = d
	n = e
	o = c
	p = f
	q = iw
	goto a
eB:
	pr = m.Env.PyObject_GetAttr(m, av, ib)
	a = m.M
	V = pr
	goto eC
eD:
	pv = m.Env.PyObject_GetAttr(m, l0, ig)
	a = m.M
	bh = pv
	goto eE
eF:
	pw = *(*int32)(unsafe.Add(a, uint32(V)+4))
	px = m.G32
	if pw == px {
		goto eN
	}
	dA = 0
	im = b + 12
	in = -2147483647
	bX = V
eO:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dA
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bh
	c4 = Fn1200(m, bX, im, in)
	a = m.M
	Fn1179(m, dA)
	a = m.M
	io = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < io {
		goto bf
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = ip
	if ip != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
bf:
	iq = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < iq {
		goto bg
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = ir
	if ir != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
bg:
	if c4 == 0 {
		goto ap
	}
	dB = 0
	dC = Fn1235(m, c, dB, dB)
	a = m.M
	if dC != 0 {
		goto eP
	}
	B = b
	C = g
	D = 324
	E = dB
	F = c4
	G = d
	H = e
	I = c
	J = f
	K = 0
	goto c
eN:
	dy = *(*int32)(unsafe.Add(a, uint32(V)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(V)+12))
	ii = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < ii {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = ii + 1
eQ:
	ij = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < ij {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = ij + 1
eR:
	ik = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ik {
		goto bh
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = il
	if il != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bh:
	dA = dz
	im = b + 8
	in = 2
	bX = dy
	goto eO
eP:
	bY = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bY == 0 {
		j4 = 324
		j5 = c4
		j6 = dC
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(bY)+20)) = dC
	*(*int32)(unsafe.Add(a, uint32(bY)+16)) = c4
	bZ = m.Env.PyList_New(m, int32(1))
	a = m.M
	if bZ == 0 {
		iZ = bY
		goto bc
	}
	py = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	*(*int32)(unsafe.Add(a, uint32(py))) = bY
	is = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < is {
		dc = bZ
		goto n
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = it
	b0 = 0
	if it == b0 {
		aO = b0
		aP = f
		aQ = b0
		aR = bZ
		goto d
	}
	t = b0
	u = b0
	s = bZ
	goto b
eK:
	pC = m.Env.PyObject_GetAttr(m, l0, iu)
	a = m.M
	aw = pC
	goto eL
eM:
	pD = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[32])))
	pE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iy = *(*int32)(unsafe.Add(a, uint32(pE)+72))
	if iy == 0 {
		goto eS
	}
	pF = m.T0[iy].(func(*base.Module, int32, int32) int32)(m, l0, ix)
	a = m.M
	aI = pF
eT:
	if aI != 0 {
		goto eU
	}
	ei = 325
	ej = aw
	goto C
eS:
	pG = m.Env.PyObject_GetAttr(m, l0, ix)
	a = m.M
	aI = pG
	goto eT
eU:
	aJ = Fn1264(m, aw, aI)
	a = m.M
	if aJ == 0 {
		iz = 0
		jn = aI
		jo = 325
		jp = iz
		jq = iz
		jr = aw
		goto am
	}
	iA = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < iA {
		goto bi
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = iB
	if iB != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bi:
	iC = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < iC {
		goto bj
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = iD
	if iD != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bj:
	pH = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[47])))
	pI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iF = *(*int32)(unsafe.Add(a, uint32(pI)+72))
	if iF == 0 {
		goto eV
	}
	pJ = m.T0[iF].(func(*base.Module, int32, int32) int32)(m, l0, iE)
	a = m.M
	aK = pJ
eW:
	if aK != 0 {
		goto eX
	}
	iG = 0
	B = b
	C = g
	D = 325
	E = iG
	F = aJ
	G = d
	H = e
	I = c
	J = f
	K = iG
	goto c
eV:
	pK = m.Env.PyObject_GetAttr(m, l0, iE)
	a = m.M
	aK = pK
	goto eW
eX:
	iH = 0
	iI = m.Env.PySequence_Contains(m, aK, aJ)
	a = m.M
	if !(iH <= iI) {
		d0 = aK
		d1 = 325
		d2 = aJ
		d3 = f
		d4 = iH
		goto G
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < iJ {
		goto bk
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = iK
	if iK != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bk:
	iL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < iL {
		goto bl
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = iM
	if iM != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bl:
	if iI != 1 {
		goto E
	}
	pL = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[32])))
	pM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iO = *(*int32)(unsafe.Add(a, uint32(pM)+72))
	if iO == 0 {
		goto eY
	}
	pN = m.T0[iO].(func(*base.Module, int32, int32) int32)(m, l0, iN)
	a = m.M
	aL = pN
eZ:
	if aL != 0 {
		goto e0
	}
	iP = 0
	h = b
	i = g
	j = 326
	k = iP
	l = d
	n = e
	o = c
	p = f
	q = iP
	goto a
eY:
	pO = m.Env.PyObject_GetAttr(m, l0, iN)
	a = m.M
	aL = pO
	goto eZ
e0:
	pP = m.G1
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[44])))
	iQ = 1
	aM = Fn1259(m, aL, pQ, iQ, iQ)
	a = m.M
	if aM == 0 {
		dD = aL
		dE = 326
		dF = d
		dG = e
		dH = c
		dI = f
		goto P
	}
	iR = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < iR {
		goto bm
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = iS
	if iS != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bm:
	pR = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[32])))
	pS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iU = *(*int32)(unsafe.Add(a, uint32(pS)+76))
	if iU == 0 {
		goto e1
	}
	pT = m.T0[iU].(func(*base.Module, int32, int32, int32) int32)(m, l0, iT, aM)
	a = m.M
	iV = pT
e2:
	iW = 0
	if iW <= iV {
		goto e3
	}
	B = b
	C = g
	D = 326
	E = iW
	F = aM
	G = d
	H = e
	I = c
	J = f
	K = 0
	goto c
e1:
	pU = m.Env.PyObject_SetAttr(m, l0, iT, aM)
	a = m.M
	iV = pU
	goto e2
e3:
	iX = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < iX {
		goto E
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = iY
	c5 = 0
	if iY != 0 {
		t = c5
		u = c5
		s = f
		goto b
	}
	aO = c5
	aP = aM
	aQ = c5
	aR = f
	goto d
b9:
	pX = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[36])))
	pY = *(*int32)(unsafe.Add(a, uint32(A)+4))
	i6 = *(*int32)(unsafe.Add(a, uint32(pY)+72))
	if i6 == 0 {
		goto e4
	}
	pZ = m.T0[i6].(func(*base.Module, int32, int32) int32)(m, A, i5)
	a = m.M
	ab = pZ
e5:
	if ab != 0 {
		goto e6
	}
	c8 = 317
	c9 = r
	da = 0
	db = A
	goto o
e4:
	p0 = m.Env.PyObject_GetAttr(m, A, i5)
	a = m.M
	ab = p0
	goto e5
e6:
	i7 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < i7 {
		goto bn
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = i8
	if i8 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bn:
	p1 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	p2 = m.G32
	if p1 == p2 {
		goto e7
	}
	jd = b + 12
	b1 = ab
	dL = 0
	je = -2147483647
e8:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dL
	bi = Fn1200(m, b1, jd, je)
	a = m.M
	Fn1179(m, dL)
	a = m.M
	jf = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < jf {
		goto bo
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = jg
	if jg != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
bo:
	if bi != 0 {
		goto e9
	}
	h = b
	i = g
	j = 317
	k = r
	l = d
	n = e
	o = c
	p = f
	q = 0
	goto a
e7:
	dJ = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	i9 = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < i9 {
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = i9 + 1
fa:
	ja = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < ja {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = ja + 1
fb:
	jb = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < jb {
		goto bp
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = jc
	if jc != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bp:
	jd = b + 8
	b1 = dJ
	dL = dK
	je = 2
	goto e8
e9:
	p3 = m.G1
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[48])))
	ax = m.Env.PyNumber_Add(m, bi, p4)
	a = m.M
	if ax == 0 {
		jU = bi
		goto ak
	}
	jh = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < jh {
		goto bq
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = ji
	if ji != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
bq:
	p5 = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[30])))
	p6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jk = *(*int32)(unsafe.Add(a, uint32(p6)+72))
	if jk == 0 {
		goto fc
	}
	p7 = m.T0[jk].(func(*base.Module, int32, int32) int32)(m, l0, jj)
	a = m.M
	aN = p7
fd:
	if aN != 0 {
		goto fe
	}
	jl = 0
	ag = b
	ah = g
	ai = 318
	aj = r
	ak = jl
	al = d
	am = e
	an = c
	ao = f
	ap = jl
	aq = ax
	goto f
fc:
	p8 = m.Env.PyObject_GetAttr(m, l0, jj)
	a = m.M
	aN = p8
	goto fd
fe:
	jm = 318
	p9 = m.G1
	qa = *(*int32)(unsafe.Add(a, uint32(p9)+uint32(_consts[49])))
	bj = m.Env.PyUnicode_Join(m, qa, aN)
	a = m.M
	if bj != 0 {
		goto b7
	}
	jn = aN
	jo = jm
	jp = r
	jq = 0
	jr = ax
	goto am
b8:
	jv = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < jv {
		goto br
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = jw
	if jw != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
br:
	jx = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < jx {
		goto bs
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = jy
	if jy != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bs:
	qb = m.G1
	qc = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[50])))
	dM = m.Env.PyNumber_Add(m, bk, qc)
	a = m.M
	if dM == 0 {
		jV = bk
		jW = jm
		goto aj
	}
	jz = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < jz {
		goto bt
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = jA
	if jA != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bt:
	b2 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if b2 == 0 {
		B = b
		C = g
		D = 317
		E = r
		F = dM
		G = d
		H = e
		I = c
		J = f
		K = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b2)+16)) = dM
	jB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < jB {
		goto ff
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = jB + 1
ff:
	*(*int32)(unsafe.Add(a, uint32(b2)+20)) = r
	b3 = m.Env.PyList_New(m, int32(1))
	a = m.M
	if b3 == 0 {
		jU = b2
		goto ak
	}
	qd = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	*(*int32)(unsafe.Add(a, uint32(qd))) = b2
	jC = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(jC <= 1073741823) {
		t = r
		u = 0
		s = b3
		goto b
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = jD
	dN = 0
	if jD == dN {
		aO = r
		aP = f
		aQ = dN
		aR = b3
		goto d
	}
	t = r
	u = dN
	s = b3
	goto b
b6:
	qe = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[36])))
	qf = *(*int32)(unsafe.Add(a, uint32(A)+4))
	jF = *(*int32)(unsafe.Add(a, uint32(qf)+72))
	if jF == 0 {
		goto fg
	}
	qg = m.T0[jF].(func(*base.Module, int32, int32) int32)(m, A, jE)
	a = m.M
	ac = qg
fh:
	if ac != 0 {
		goto fi
	}
	jG = 0
	ag = b
	ah = g
	ai = 320
	aj = r
	ak = jG
	al = d
	am = e
	an = c
	ao = f
	ap = jG
	aq = A
	goto f
fg:
	qh = m.Env.PyObject_GetAttr(m, A, jE)
	a = m.M
	ac = qh
	goto fh
fi:
	jH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jH {
		goto bu
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = jI
	if jI != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bu:
	qi = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	qj = m.G32
	if qi == qj {
		goto fj
	}
	b4 = ac
	jN = b + 12
	dQ = 0
	jO = -2147483647
fk:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dQ
	dR = Fn1200(m, b4, jN, jO)
	a = m.M
	Fn1179(m, dQ)
	a = m.M
	jP = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < jP {
		goto bv
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = jQ
	if jQ != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
bv:
	if dR != 0 {
		goto fl
	}
	h = b
	i = g
	j = 320
	k = r
	l = d
	n = e
	o = c
	p = f
	q = 0
	goto a
fj:
	dO = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	jJ = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < jJ {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(dP))) = jJ + 1
fm:
	jK = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < jK {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = jK + 1
fn:
	jL = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < jL {
		goto bw
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = jM
	if jM != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bw:
	b4 = dO
	jN = b + 8
	dQ = dP
	jO = 2
	goto fk
fl:
	b5 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if b5 == 0 {
		B = b
		C = g
		D = 320
		E = r
		F = dR
		G = d
		H = e
		I = c
		J = f
		K = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b5)+16)) = dR
	jR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < jR {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = jR + 1
fo:
	*(*int32)(unsafe.Add(a, uint32(b5)+20)) = r
	b6 = m.Env.PyList_New(m, int32(1))
	a = m.M
	if b6 == 0 {
		c8 = 320
		c9 = r
		da = 0
		db = b5
		goto o
	}
	qk = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	*(*int32)(unsafe.Add(a, uint32(qk))) = b5
	jS = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(jS <= 1073741823) {
		t = r
		u = 0
		s = b6
		goto b
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = jT
	dS = 0
	if jT == dS {
		aO = r
		aP = f
		aQ = dS
		aR = b6
		goto d
	}
	t = r
	u = dS
	s = b6
	goto b
bZ:
	kc = m.Env.PyErr_Occurred(m)
	a = m.M
	if kc == 0 {
		goto fp
	}
	qn = m.G20
	qo = *(*int32)(unsafe.Add(a, uint32(qn)))
	qp = m.Env.PyErr_GivenExceptionMatches(m, kc, qo)
	a = m.M
	if qp == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fp:
	kd = Fn1199(m, d8)
	a = m.M
	if kd == 0 {
		goto B
	}
	ad = kd
	goto ac
b0:
	qt = m.Env.PyObject_GetAttr(m, ad, ke)
	a = m.M
	W = qt
	goto b1
b2:
	qx = m.Env.PyObject_GetAttr(m, l0, ki)
	a = m.M
	bn = qx
	goto b3
b4:
	qy = *(*int32)(unsafe.Add(a, uint32(W)+4))
	qz = m.G32
	if qy == qz {
		goto fq
	}
	bo = 0
	b8 = W
	kp = b + 12
	kq = -2147483647
fr:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bo
	c6 = Fn1200(m, b8, kp, kq)
	a = m.M
	if bo == 0 {
		goto N
	}
	kr = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < kr {
		goto N
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = ks
	if ks != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
N:
	kt = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < kt {
		goto bx
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = ku
	if ku != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bx:
	kv = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < kv {
		goto by
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = kw
	if kw != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
by:
	if c6 == 0 {
		goto B
	}
	c7 = 0
	kx = 289
	eb = Fn1235(m, c, c7, c7)
	a = m.M
	if eb != 0 {
		goto fs
	}
	c8 = kx
	c9 = c7
	da = 0
	db = c6
	goto o
fq:
	d9 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(W)+12))
	kl = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < kl {
		goto ft
	}
	*(*int32)(unsafe.Add(a, uint32(ea))) = kl + 1
ft:
	km = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < km {
		goto fu
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = km + 1
fu:
	kn = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < kn {
		goto bz
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ko
	if ko != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bz:
	bo = ea
	b8 = d9
	kp = b + 8
	kq = 2
	goto fr
fs:
	b9 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if b9 != 0 {
		goto bX
	}
	c8 = kx
	c9 = c7
	da = eb
	db = c6
	goto o
bV:
	kG = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < kG {
		goto bA
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = kH
	if kH != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
bA:
	qD = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[32])))
	qE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kJ = *(*int32)(unsafe.Add(a, uint32(qE)+72))
	if kJ == 0 {
		goto fv
	}
	qF = m.T0[kJ].(func(*base.Module, int32, int32) int32)(m, l0, kI)
	a = m.M
	ae = qF
fw:
	if ae == 0 {
		goto V
	}
	qH = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(qH)+uint32(_consts[38])))
	qI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kL = *(*int32)(unsafe.Add(a, uint32(qI)+72))
	if kL == 0 {
		goto fx
	}
	qJ = m.T0[kL].(func(*base.Module, int32, int32) int32)(m, l0, kK)
	a = m.M
	aS = qJ
fy:
	if aS == 0 {
		goto W
	}
	kM = m.Env.PyObject_Size(m, aS)
	a = m.M
	if kM != -1 {
		goto fz
	}
	ec = aS
	ed = 329
	ee = ae
	ef = 0
bB:
	k5 = ec
	k6 = ed
	k7 = t
	k8 = ee
	k9 = s
	la = u
	lb = ef
	goto aa
fv:
	qG = m.Env.PyObject_GetAttr(m, l0, kI)
	a = m.M
	ae = qG
	goto fw
fx:
	qK = m.Env.PyObject_GetAttr(m, l0, kK)
	a = m.M
	aS = qK
	goto fy
fz:
	kN = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < kN {
		goto bC
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = kO
	if kO != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bC:
	bp = m.Env.PyLong_FromSsize_t(m, kM)
	a = m.M
	if bp == 0 {
		goto W
	}
	kP = 0
	kQ = Fn1263(m, ae, bp)
	a = m.M
	if !(kP <= kQ) {
		ec = bp
		ed = 329
		ee = ae
		ef = kP
		goto bB
	}
	kR = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < kR {
		goto bD
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = kS
	if kS != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bD:
	kT = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < kT {
		goto bE
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = kU
	if kU != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
bE:
	if kQ == 0 {
		goto h
	}
	qL = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(qL)+uint32(_consts[38])))
	qM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kW = *(*int32)(unsafe.Add(a, uint32(qM)+72))
	if kW == 0 {
		goto fA
	}
	qN = m.T0[kW].(func(*base.Module, int32, int32) int32)(m, l0, kV)
	a = m.M
	S = qN
fB:
	if S == 0 {
		goto V
	}
	qP = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[32])))
	qQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kY = *(*int32)(unsafe.Add(a, uint32(qQ)+72))
	if kY == 0 {
		goto fC
	}
	qR = m.T0[kY].(func(*base.Module, int32, int32) int32)(m, l0, kX)
	a = m.M
	af = qR
fD:
	kZ = 329
	k0 = 0
	if af != 0 {
		goto fE
	}
	cd = S
	ce = kZ
	cf = t
	cg = d
	ch = e
	ci = c
	cj = s
	ck = u
	cl = k0
	goto j
fA:
	qO = m.Env.PyObject_GetAttr(m, l0, kV)
	a = m.M
	S = qO
	goto fB
fC:
	qS = m.Env.PyObject_GetAttr(m, l0, kX)
	a = m.M
	af = qS
	goto fD
fE:
	k1 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)+52))
	k3 = *(*int32)(unsafe.Add(a, uint32(k1)+56))
	if k3 == 0 {
		goto bF
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)+4))
	if k4 == 0 {
		goto bF
	}
	qT = m.T0[k4].(func(*base.Module, int32, int32) int32)(m, S, af)
	a = m.M
	x = qT
bG:
	if x != 0 {
		goto bP
	}
	ec = S
	ed = kZ
	ee = af
	ef = k0
	goto bB
bF:
	if k2 == 0 {
		goto fF
	}
	qU = *(*int32)(unsafe.Add(a, uint32(k2)+12))
	if qU != 0 {
		qV = Fn1275(m, S, af)
		a = m.M
		x = qV
		goto bG
	}
fF:
	qW = Fn1276(m, S, af)
	a = m.M
	x = qW
	goto bG
bQ:
	qY = m.G5
	if x == qY {
		df = 0
		goto D
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	q0 = m.G33
	if qZ != q0 {
		goto fG
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if q1 != 1 {
		goto fH
	}
	cb = *(*int32)(unsafe.Add(a, uint32(x)+16))
	eg = cb & 32
	lh = int32(uint32(cb)>>2) & 7
	if lh == 1 {
		goto fI
	}
	if lh != 2 {
		goto fJ
	}
	if eg == 0 {
		goto fK
	}
	if cb&64 != 0 {
		goto fL
	}
	li = 28
fM:
	q2 = int32(*(*uint16)(unsafe.Add(a, uint32(x+li))))
	cc = q2
t:
	if cc == 44 {
		lm = 2
		goto fN
	}
fH:
	lm = 3
fN:
	df = base.B2i32(2 == lm)
	goto D
fG:
	ln = 0
	ra = m.Env.PyObject_RichCompare(m, x, lg, int32(2))
	a = m.M
	lo = Fn1252(m, ra)
	a = m.M
	if ln <= lo {
		df = lo
		goto D
	}
	bs = 329
	bt = t
	bu = ln
	bv = d
	bw = e
	bx = c
	by = s
	bz = u
	bA = x
	goto k
fJ:
	if eg == 0 {
		goto fO
	}
	if cb&64 != 0 {
		goto fP
	}
	lk = 28
fQ:
	ll = x + lk
fR:
	q9 = *(*int32)(unsafe.Add(a, uint32(ll)))
	cc = q9
	goto t
fK:
	q6 = *(*int32)(unsafe.Add(a, uint32(x)+28))
	q7 = int32(*(*uint16)(unsafe.Add(a, uint32(q6))))
	cc = q7
	goto t
fI:
	if eg == 0 {
		goto fS
	}
	if cb&64 != 0 {
		goto fT
	}
	lj = 28
fU:
	q3 = int32(*(*uint8)(unsafe.Add(a, uint32(x+lj))))
	cc = q3
	goto t
fL:
	li = 20
	goto fM
fS:
	q4 = *(*int32)(unsafe.Add(a, uint32(x)+28))
	q5 = int32(*(*uint8)(unsafe.Add(a, uint32(q4))))
	cc = q5
	goto t
fT:
	lj = 20
	goto fU
fO:
	q8 = *(*int32)(unsafe.Add(a, uint32(x)+28))
	ll = q8
	goto fR
fP:
	lk = 20
	goto fQ
bR:
	re = m.Env.PyObject_GetAttr(m, l0, lr)
	a = m.M
	L = re
	goto bS
bT:
	lt = *(*int32)(unsafe.Add(a, uint32(L)+4))
	rf = m.G27
	rg = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(rg)+uint32(_consts[44])))
	if lt != rf {
		goto fV
	}
	eh = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if eh&1 == 0 {
		goto fW
	}
	lu = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < lu {
		ay = bq
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = lu + 1
	ay = bq
bH:
	lz = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < lz {
		goto bI
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = lA
	if lA != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bI:
	rq = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[32])))
	rr = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lC = *(*int32)(unsafe.Add(a, uint32(rr)+76))
	if lC == 0 {
		goto fX
	}
	rs = m.T0[lC].(func(*base.Module, int32, int32, int32) int32)(m, l0, lB, ay)
	a = m.M
	lD = rs
fY:
	if 0 <= lD {
		goto fZ
	}
	B = b
	C = g
	D = 330
	E = t
	F = ay
	G = d
	H = e
	I = c
	J = s
	K = u
	goto c
i:
	if br != 0 {
		ay = br
		goto bH
	}
	ag = b
	ah = g
	ai = 330
	aj = t
	ak = 0
	al = d
	am = e
	an = c
	ao = s
	ap = u
	aq = L
	goto f
f0:
	lx = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if lv != 0 {
		goto f1
	}
	ly = lx
f2:
	rp = m.Env.PyLong_FromLong(m, ly+1)
	a = m.M
	br = rp
	goto i
fV:
	rm = m.G25
	if lt != rm {
		goto f3
	}
	rw = *(*float64)(unsafe.Add(a, uint32(L)+8))
	rn = m.Env.PyFloat_FromDouble(m, base.F64_add(rw, float64(1)))
	a = m.M
	br = rn
	goto i
fW:
	lv = eh & 2
	lw = int32(uint32(eh) >> 3)
	if lw == 1 {
		goto f0
	}
	if lw != 2 {
		goto f4
	}
	ru = int64(*(*uint32)(unsafe.Add(a, uint32(L)+16)))
	rv = int64(*(*uint32)(unsafe.Add(a, uint32(L)+12)))
	md = ru<<30 | rv
	if lv != 0 {
		goto f5
	}
	me = md
f6:
	rh = m.Env.PyLong_FromLongLong(m, me+1)
	a = m.M
	br = rh
	goto i
f4:
	ri = m.G27
	rj = *(*int32)(unsafe.Add(a, uint32(ri)+48))
	rk = *(*int32)(unsafe.Add(a, uint32(rj)))
	rl = m.T0[rk].(func(*base.Module, int32, int32) int32)(m, L, bq)
	a = m.M
	br = rl
	goto i
f5:
	me = 0 - md
	goto f6
f3:
	ro = m.Env.PyNumber_InPlaceAdd(m, L, bq)
	a = m.M
	br = ro
	goto i
f1:
	ly = 0 - lx
	goto f2
fX:
	rt = m.Env.PyObject_SetAttr(m, l0, lB, ay)
	a = m.M
	lD = rt
	goto fY
fZ:
	lE = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < lE {
		goto h
	}
	lF = lE + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = lF
	if lF != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto h
}
func Fn6957(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cM, i9, b, ja, S, bM, bN, cN, bO, cO, bP, cP, bQ, jb, jc, jd int32
	var bR, cQ, je, jf, cR, jg, jh, ji, jj, cS, jk, jl, jm, jn, cT, jo int32
	var jp, jq, jr, cU, js, jt, ju, jv, cV, jw, jx, jy, jz, bS, cW, jA int32
	var jB, cX, jC, jD, jE, jF, cY, jG, jH, jI, jJ, cZ, jK, jL, jM, jN int32
	var c0, jO, jP, jQ, jR, c1, jS, jT, jU, jV, c2, jW, jX, jY, jZ, c3 int32
	var j0, j1, j2, j3, c4, j4, j5, j6, j7, c5, j8, j9, ka, kb, c6, kc int32
	var kd, ke, kf, c7, kg, kh, ki, bT, c8, kj, kk, c9, kl, km, kn, ko int32
	var da, kp, kq, kr, ks, db, kt, ku, kv, kw, dc, kx, ky, kz, bU, dd int32
	var de, bb, df, as, dg, kA, dh, kB, di, at, dj, kC, dk, kD, dl, au int32
	var kE, bV, kF, bW, kG, bX, dm, bY, dn, bZ, do, kH, b0, dp, kI, kJ int32
	var dq, kK, kL, kM, kN, dr, kO, kP, kQ, kR, ds, kS, kT, kU, kV, dt int32
	var kW, kX, kY, kZ, du, k0, k1, k2, k3, b1, dv, k4, k5, dw, k6, k7 int32
	var k8, k9, dx, la, lb, lc, ld, dy, le, lf, lg, lh, dz, li, lj, lk int32
	var ll, dA, lm, ln, lo, lp, dB, lq, lr, ls, lt, dC, lu, lv, lw, lx int32
	var dD, ly, lz, lA, lB, dE, lC, lD, lE, lF, dF, lG, lH, lI, lJ, dG int32
	var lK, lL, lM, b2, dH, lN, lO, dI, lP, lQ, lR, lS, dJ, lT, lU, lV int32
	var lW, dK, lX, lY, lZ, l4, dL, l5, l6, l7, b3, dM, dN, bc, dO, b4 int32
	var dP, l8, dQ, l9, dR, b5, dS, ma, dT, mb, dU, bd, mc, md, me, ac int32
	var ad, U, mf, mg, ae, N, mh, mi, O, mj, mk, ml, mm, mn, mo, mp int32
	var mq, P, mr, ms, mt, af, ag, mu, mv, mw, mx, c, l, dV, my, mz int32
	var mA, mB, dW, dX, dY, mC, dZ, mD, d0, mE, mF, C, av, k, mG, mH int32
	var mI, mJ, d1, d2, d3, d4, d5, d6, ah, aw, mK, d7, b6, d8, D, mL int32
	var d9, mM, ea, mN, mO, o, b7, mP, mQ, mR, mS, mT, mU, mV, mW, be int32
	var eb, ec, ed, b8, mX, bf, ee, ef, eg, q, eh, ei, ej, p, mY, mZ int32
	var ek, b9, m0, m1, m2, m3, m4, m5, m6, m7, m8, el, m9, ca, na, ax int32
	var em, en, nb, nc, nd, eo, E, ne, ep, nf, eq, ng, nh, ai, bg, ni int32
	var nj, cb, cc, er, es, et, eu, ay, aj, ev, ew, ex, n, ey, ez, eA int32
	var eB, eC, eD, cd, nk, eE, nl, eF, nm, nn, r, eG, bh, no, np, h int32
	var eH, ce, eI, eJ, eK, nq, nr, ns, nt, eL, eM, nu, nv, nw, cf, cg int32
	var V, eN, eO, nx, ny, eP, bi, eQ, eR, eS, eT, eU, eV, nz, eW, nA int32
	var eX, nB, nC, s, eY, bj, nD, nE, i, eZ, ch, e0, e1, e2, nF, nG int32
	var nH, nI, e3, e4, e5, e6, nJ, nK, e7, bk, e8, e9, fa, fb, fc, fd int32
	var nL, fe, nM, ff, nN, nO, t, fg, bl, nP, nQ, j, fh, ci, fi, fj int32
	var fk, nR, nS, nT, nU, fl, fm, fn, fo, nV, nW, fp, bm, fq, fr, fs int32
	var ft, fu, nX, cj, nY, az, fv, fw, nZ, n0, n1, fx, F, n2, fy, n3 int32
	var fz, n4, n5, ak, n6, n7, ck, cl, fA, fB, fC, fD, aA, fE, fF, al int32
	var fG, G, fH, fI, fJ, fK, fL, fM, fN, H, n8, fO, n9, oa, ob, fP int32
	var oc, fQ, od, fR, oe, of, W, fS, fT, aB, T, bn, fU, fV, e, d int32
	var aC, fW, og, oh, oi, fX, oj, ok, ol, fY, om, on, oo, fZ, op, oq int32
	var or, f0, os, ot, ou, f1, ov, ow, ox, f2, oy, oz, oA, f3, oB, oC int32
	var oD, cm, oE, oF, oG, oH, oI, oJ, oK, f4, f5, f6, f7, oL, f8, oM int32
	var f9, oN, oO, I, aD, J, ga, oP, oQ, oR, gb, gc, gd, oS, oT, oU int32
	var ge, oV, oW, oX, gf, oY, oZ, o0, gg, o1, o2, o3, gh, o4, o5, o6 int32
	var gi, o7, o8, o9, gj, pa, pb, pc, cn, pd, pe, pf, pg, ph, pi, pj int32
	var gk, gl, gm, gn, pk, gp, pl, gq, pm, pn, K, aE, L, gr, po, pp int32
	var pq, gs, gt, gu, pr, ps, pt, co, pu, pv, pw, px, gv, py, gw, pz int32
	var pA, X, gx, pB, pC, pD, gy, gz, gA, pE, pF, pG, gB, pH, pI, pJ int32
	var bo, pK, pL, pM, pN, pO, Q, pP, gC, pQ, gD, pR, pS, am, pT, pU int32
	var cp, cq, gE, gF, gG, gH, cr, aF, gI, gJ, an, gK, gL, gM, gN, gO int32
	var pV, pW, pX, gP, gQ, gR, pY, pZ, R, p0, gS, p1, gT, p2, p3, ao int32
	var p4, p5, cs, ct, gU, gV, gW, gX, aG, gY, gZ, cu, ap, g0, g1, g2 int32
	var g3, g4, p6, p7, p8, g5, g6, g7, p9, cv, qa, qb, aH, aI, g8, g9 int32
	var cw, cx, ha, hb, Y, bp, bq, aJ, aq, hc, hd, he, hf, hg, hh, qc int32
	var hi, qd, hj, qe, qf, Z, qg, hk, hl, hm, hn, qh, qi, br, ho, hp int32
	var hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, bs, hC, hD, hE int32
	var hF, hG, hH, hI, bt, bu, bv, bw, f, g, cy, cz, aK, aL, aM, cA int32
	var cB, cC, cD, aN, aO, aP, aQ, aR, aS, aT, bx, aU, aV, hJ, hK, aW int32
	var hL, aX, aY, hM, hN, aZ, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX int32
	var hY, hZ, h0, h1, h2, h3, h4, h5, h6, cE, cF, h7, h8, h9, ia, ib int32
	var ic, id, ie, ig, ih, cG, ii, ij, by, bz, ik, il, im, in, io, ip int32
	var iq, ir, cH, cI, ar, u, v, w, x, y, z, A, B, is, it, iu int32
	var iv, aa, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG, bA, bB, bC int32
	var bD, bE, bF, bG, bH, bI, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW int32
	var iX, iY, ba, ab, iZ, i0, cJ, bJ, i1, i2, i3, cK, bK, qj, qk, ql int32
	var cL, bL, i4, i5, i6, i7, i8 int32
	_, _, _ = me, m8, ql
	cM = 0
	i9 = m.G0
	b = i9 - 336
	m.G0 = b
	base.MemoryFill(m, b+208, cM, int32(120))
	ja = m.G1
	base.MemoryCopy(m, b+80, ja+819776, int32(124))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == cM {
		goto S
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bM < 0 {
		goto p
	}
	if bM == 0 {
		goto S
	}
	switch l2 {
	case 0:
		goto T
	case 1:
		goto U
	case 2:
		goto V
	case 3:
		goto a0
	default:
	}
a1:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3
	bd = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bd + 62355
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bd + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bd + 29060
	mc = m.G16
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	me = m.Env.PyErr_Format(m, md, bd+106803, b+16)
	a = m.M
p:
	cL = 0
a2:
	bL = *(*int32)(unsafe.Add(a, uint32(b+208+cL)))
	if bL == 0 {
		goto q
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < i4 {
		goto q
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = i5
	if i5 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
q:
	i6 = cL + 4
	if i6 != 120 {
		cL = i6
		goto a2
	}
	i7 = m.G1
	Fn6255(m, i7+62286, 3401, i7+2714)
	a = m.M
	i8 = 0
a3:
	m.G0 = b + 336
	return i8
r:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	bK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bK + 62355
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bK + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bK + 29060
	qj = m.G16
	qk = *(*int32)(unsafe.Add(a, uint32(qj)))
	ql = m.Env.PyErr_Format(m, qk, bK+106803, b+48)
	a = m.M
	goto p
c:
	mf = *(*int32)(unsafe.Add(a, uint32(b)+312))
	mg = *(*int32)(unsafe.Add(a, uint32(b)+308))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+304))
	N = *(*int32)(unsafe.Add(a, uint32(b)+300))
	mh = *(*int32)(unsafe.Add(a, uint32(b)+296))
	mi = *(*int32)(unsafe.Add(a, uint32(b)+292))
	O = *(*int32)(unsafe.Add(a, uint32(b)+288))
	mj = *(*int32)(unsafe.Add(a, uint32(b)+284))
	mk = *(*int32)(unsafe.Add(a, uint32(b)+280))
	ml = *(*int32)(unsafe.Add(a, uint32(b)+276))
	mm = *(*int32)(unsafe.Add(a, uint32(b)+272))
	mn = *(*int32)(unsafe.Add(a, uint32(b)+268))
	mo = *(*int32)(unsafe.Add(a, uint32(b)+264))
	mp = *(*int32)(unsafe.Add(a, uint32(b)+260))
	mq = *(*int32)(unsafe.Add(a, uint32(b)+256))
	P = *(*int32)(unsafe.Add(a, uint32(b)+252))
	mr = *(*int32)(unsafe.Add(a, uint32(b)+244))
	ms = *(*int32)(unsafe.Add(a, uint32(b)+240))
	mt = *(*int32)(unsafe.Add(a, uint32(b)+236))
	af = *(*int32)(unsafe.Add(a, uint32(b)+232))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+228))
	mu = *(*int32)(unsafe.Add(a, uint32(b)+224))
	mv = *(*int32)(unsafe.Add(a, uint32(b)+220))
	mw = *(*int32)(unsafe.Add(a, uint32(b)+216))
	mx = *(*int32)(unsafe.Add(a, uint32(b)+212))
	c = *(*int32)(unsafe.Add(a, uint32(b)+208))
	l = *(*int32)(unsafe.Add(a, uint32(b)+248))
	dV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dV {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = dV + 1
a4:
	my = m.G26
	if N == my {
		goto W
	}
	mz = m.G14
	if N == mz {
		goto W
	}
	mA = m.G5
	if N != mA {
		goto a5
	}
W:
	mB = m.G26
	dX = base.B2i32(N == mB)
a6:
	if dX == 0 {
		goto a7
	}
	dY = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dY {
		k = N
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = dY + 1
	k = N
e:
	mG = m.G26
	if l == mG {
		goto X
	}
	mH = m.G14
	if l == mH {
		goto X
	}
	mI = m.G5
	if l != mI {
		goto a8
	}
X:
	mJ = m.G26
	d4 = base.B2i32(l == mJ)
a9:
	if d4 == 0 {
		goto ba
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d5 {
		D = l
		goto bb
	}
	d6 = d5 + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = d6
	d7 = l
	b6 = d6
bc:
	if 1073741823 < b6 {
		goto Y
	}
	d8 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = d8
	if d8 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Y:
	D = d7
bb:
	mL = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[53])))
	mM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(mM)+72))
	if ea == 0 {
		goto bd
	}
	mN = m.T0[ea].(func(*base.Module, int32, int32) int32)(m, c, d9)
	a = m.M
	o = mN
be:
	b7 = 0
	if o != 0 {
		goto bf
	}
	it = D
	iu = b7
	iv = 3459
bg:
	aa = 0
	iw = it
	ix = iu
	iy = aa
	iz = aa
	iA = aa
	iB = aa
	iC = iv
	iD = aa
	iE = aa
	iF = aa
bh:
	iG = m.G1
	Fn6255(m, iG+62286, iC, iG+2714)
	a = m.M
	bA = iw
	bB = ix
	bC = iy
	bD = iz
	bE = iA
	bF = iB
	bG = iD
	bH = iE
	bI = iF
s:
	a0 = 0
	a1 = bA
	a2 = bB
	a3 = bC
	a4 = bD
	a5 = bE
	a6 = bF
	a7 = bG
	a8 = bH
	a9 = bI
bi:
	iH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < iH {
		goto Z
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = iI
	if iI != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Z:
	if a7 == 0 {
		goto t
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < iJ {
		goto t
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = iK
	if iK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
t:
	if a4 == 0 {
		goto u
	}
	iL = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < iL {
		goto u
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = iM
	if iM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
u:
	if a3 == 0 {
		goto v
	}
	iN = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < iN {
		goto v
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = iO
	if iO != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
v:
	if a6 == 0 {
		goto w
	}
	iP = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < iP {
		goto w
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = iQ
	if iQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
w:
	if a8 == 0 {
		goto x
	}
	iR = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < iR {
		goto x
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = iS
	if iS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
x:
	if a5 == 0 {
		goto y
	}
	iT = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < iT {
		goto y
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = iU
	if iU != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
y:
	if a9 == 0 {
		goto z
	}
	iV = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < iV {
		goto z
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = iW
	if iW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
z:
	if a2 == 0 {
		ba = a0
		ab = a1
		goto j
	}
	iX = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < iX {
		ba = a0
		ab = a1
		goto j
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = iY
	if iY != 0 {
		ba = a0
		ab = a1
		goto j
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	ba = a0
	ab = a1
j:
	iZ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < iZ {
		goto aa
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = i0
	if i0 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aa:
	cJ = 0
bj:
	bJ = *(*int32)(unsafe.Add(a, uint32(b+208+cJ)))
	if bJ == 0 {
		goto A
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < i1 {
		goto A
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = i2
	if i2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
A:
	i3 = cJ + 4
	if i3 != 120 {
		cJ = i3
		goto bj
	}
	i8 = ba
	goto a3
S:
	if l2 != 3 {
		goto a1
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l1)))
	dm = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < dm {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = dm + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < dn {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = dn + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	do = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < do {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = do + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bZ
	kH = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if kH != 0 {
		goto bn
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < dp {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = dp + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = b0
bn:
	kI = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if kI != 0 {
		goto bp
	}
	kJ = m.G5
	dq = *(*int32)(unsafe.Add(a, uint32(kJ)))
	if 1073741823 < dq {
		goto bq
	}
	kK = m.G5
	*(*int32)(unsafe.Add(a, uint32(kK))) = dq + 1
bq:
	kL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = kL
bp:
	kM = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if kM != 0 {
		goto br
	}
	kN = m.G5
	dr = *(*int32)(unsafe.Add(a, uint32(kN)))
	if 1073741823 < dr {
		goto bs
	}
	kO = m.G5
	*(*int32)(unsafe.Add(a, uint32(kO))) = dr + 1
bs:
	kP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = kP
br:
	kQ = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if kQ != 0 {
		goto bt
	}
	kR = m.G5
	ds = *(*int32)(unsafe.Add(a, uint32(kR)))
	if 1073741823 < ds {
		goto bu
	}
	kS = m.G5
	*(*int32)(unsafe.Add(a, uint32(kS))) = ds + 1
bu:
	kT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = kT
bt:
	kU = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if kU != 0 {
		goto bv
	}
	kV = m.G5
	dt = *(*int32)(unsafe.Add(a, uint32(kV)))
	if 1073741823 < dt {
		goto bw
	}
	kW = m.G5
	*(*int32)(unsafe.Add(a, uint32(kW))) = dt + 1
bw:
	kX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = kX
bv:
	kY = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if kY != 0 {
		goto bx
	}
	kZ = m.G5
	du = *(*int32)(unsafe.Add(a, uint32(kZ)))
	if 1073741823 < du {
		goto by
	}
	k0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(k0))) = du + 1
by:
	k1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = k1
bx:
	k2 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if k2 != 0 {
		goto bz
	}
	k3 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[51])))
	dv = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < dv {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = dv + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = b1
bz:
	k4 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if k4 != 0 {
		goto bB
	}
	k5 = m.G5
	dw = *(*int32)(unsafe.Add(a, uint32(k5)))
	if 1073741823 < dw {
		goto bC
	}
	k6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(k6))) = dw + 1
bC:
	k7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = k7
bB:
	k8 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if k8 != 0 {
		goto bD
	}
	k9 = m.G5
	dx = *(*int32)(unsafe.Add(a, uint32(k9)))
	if 1073741823 < dx {
		goto bE
	}
	la = m.G5
	*(*int32)(unsafe.Add(a, uint32(la))) = dx + 1
bE:
	lb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = lb
bD:
	lc = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if lc != 0 {
		goto bF
	}
	ld = m.G5
	dy = *(*int32)(unsafe.Add(a, uint32(ld)))
	if 1073741823 < dy {
		goto bG
	}
	le = m.G5
	*(*int32)(unsafe.Add(a, uint32(le))) = dy + 1
bG:
	lf = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = lf
bF:
	lg = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if lg != 0 {
		goto bH
	}
	lh = m.G5
	dz = *(*int32)(unsafe.Add(a, uint32(lh)))
	if 1073741823 < dz {
		goto bI
	}
	li = m.G5
	*(*int32)(unsafe.Add(a, uint32(li))) = dz + 1
bI:
	lj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = lj
bH:
	lk = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if lk != 0 {
		goto bJ
	}
	ll = m.G5
	dA = *(*int32)(unsafe.Add(a, uint32(ll)))
	if 1073741823 < dA {
		goto bK
	}
	lm = m.G5
	*(*int32)(unsafe.Add(a, uint32(lm))) = dA + 1
bK:
	ln = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ln
bJ:
	lo = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if lo != 0 {
		goto bL
	}
	lp = m.G5
	dB = *(*int32)(unsafe.Add(a, uint32(lp)))
	if 1073741823 < dB {
		goto bM
	}
	lq = m.G5
	*(*int32)(unsafe.Add(a, uint32(lq))) = dB + 1
bM:
	lr = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = lr
bL:
	ls = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if ls != 0 {
		goto bN
	}
	lt = m.G26
	dC = *(*int32)(unsafe.Add(a, uint32(lt)))
	if 1073741823 < dC {
		goto bO
	}
	lu = m.G26
	*(*int32)(unsafe.Add(a, uint32(lu))) = dC + 1
bO:
	lv = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = lv
bN:
	lw = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if lw != 0 {
		goto bP
	}
	lx = m.G14
	dD = *(*int32)(unsafe.Add(a, uint32(lx)))
	if 1073741823 < dD {
		goto bQ
	}
	ly = m.G14
	*(*int32)(unsafe.Add(a, uint32(ly))) = dD + 1
bQ:
	lz = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = lz
bP:
	lA = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if lA != 0 {
		goto bR
	}
	lB = m.G14
	dE = *(*int32)(unsafe.Add(a, uint32(lB)))
	if 1073741823 < dE {
		goto bS
	}
	lC = m.G14
	*(*int32)(unsafe.Add(a, uint32(lC))) = dE + 1
bS:
	lD = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = lD
bR:
	lE = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if lE != 0 {
		goto bT
	}
	lF = m.G14
	dF = *(*int32)(unsafe.Add(a, uint32(lF)))
	if 1073741823 < dF {
		goto bU
	}
	lG = m.G14
	*(*int32)(unsafe.Add(a, uint32(lG))) = dF + 1
bU:
	lH = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = lH
bT:
	lI = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if lI != 0 {
		goto bV
	}
	lJ = m.G26
	dG = *(*int32)(unsafe.Add(a, uint32(lJ)))
	if 1073741823 < dG {
		goto bW
	}
	lK = m.G26
	*(*int32)(unsafe.Add(a, uint32(lK))) = dG + 1
bW:
	lL = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = lL
bV:
	lM = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if lM != 0 {
		goto bX
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	dH = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < dH {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = dH + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = b2
bX:
	lN = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if lN != 0 {
		goto bZ
	}
	lO = m.G5
	dI = *(*int32)(unsafe.Add(a, uint32(lO)))
	if 1073741823 < dI {
		goto b0
	}
	lP = m.G5
	*(*int32)(unsafe.Add(a, uint32(lP))) = dI + 1
b0:
	lQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = lQ
bZ:
	lR = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if lR != 0 {
		goto b1
	}
	lS = m.G5
	dJ = *(*int32)(unsafe.Add(a, uint32(lS)))
	if 1073741823 < dJ {
		goto b2
	}
	lT = m.G5
	*(*int32)(unsafe.Add(a, uint32(lT))) = dJ + 1
b2:
	lU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = lU
b1:
	lV = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if lV != 0 {
		goto b3
	}
	lW = m.G5
	dK = *(*int32)(unsafe.Add(a, uint32(lW)))
	if 1073741823 < dK {
		goto b4
	}
	lX = m.G5
	*(*int32)(unsafe.Add(a, uint32(lX))) = dK + 1
b4:
	lY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = lY
b3:
	lZ = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if lZ != 0 {
		goto b5
	}
	l4 = m.G5
	dL = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < dL {
		goto b6
	}
	l5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(l5))) = dL + 1
b6:
	l6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = l6
b5:
	l7 = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if l7 != 0 {
		goto b7
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(S)+16))
	dM = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < dM {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = dM + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = b3
b7:
	dN = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if dN != 0 {
		b4 = dN
		goto b9
	}
	bc = *(*int32)(unsafe.Add(a, uint32(S)+20))
	dO = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < dO {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = dO + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = bc
	b4 = bc
b9:
	dP = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if dP != 0 {
		b5 = dP
		goto cb
	}
	l8 = m.G5
	dQ = *(*int32)(unsafe.Add(a, uint32(l8)))
	if 1073741823 < dQ {
		goto cc
	}
	l9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(l9))) = dQ + 1
cc:
	dR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = dR
	b5 = dR
cb:
	dS = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if dS != 0 {
		ac = b4
		ad = b5
		U = dS
		goto c
	}
	ma = m.G5
	dT = *(*int32)(unsafe.Add(a, uint32(ma)))
	if 1073741823 < dT {
		goto cd
	}
	mb = m.G5
	*(*int32)(unsafe.Add(a, uint32(mb))) = dT + 1
cd:
	dU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = dU
	ac = b4
	ad = b5
	U = dU
	goto c
T:
	bQ = 0
	jb = m.G1
	jc = Fn6687(m, l3, l1+l2<<2, b+80, bQ, b+208, l2, bM, jb+62355, bQ)
	a = m.M
	if jc < bQ {
		goto p
	}
	jd = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if jd != 0 {
		goto ce
	}
	bR = *(*int32)(unsafe.Add(a, uint32(S)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < cQ {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = cQ + 1
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bR
ce:
	je = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if je != 0 {
		goto cg
	}
	jf = m.G5
	cR = *(*int32)(unsafe.Add(a, uint32(jf)))
	if 1073741823 < cR {
		goto ch
	}
	jg = m.G5
	*(*int32)(unsafe.Add(a, uint32(jg))) = cR + 1
ch:
	jh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = jh
cg:
	ji = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if ji != 0 {
		goto ci
	}
	jj = m.G5
	cS = *(*int32)(unsafe.Add(a, uint32(jj)))
	if 1073741823 < cS {
		goto cj
	}
	jk = m.G5
	*(*int32)(unsafe.Add(a, uint32(jk))) = cS + 1
cj:
	jl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = jl
ci:
	jm = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if jm != 0 {
		goto ck
	}
	jn = m.G5
	cT = *(*int32)(unsafe.Add(a, uint32(jn)))
	if 1073741823 < cT {
		goto cl
	}
	jo = m.G5
	*(*int32)(unsafe.Add(a, uint32(jo))) = cT + 1
cl:
	jp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = jp
ck:
	jq = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if jq != 0 {
		goto cm
	}
	jr = m.G5
	cU = *(*int32)(unsafe.Add(a, uint32(jr)))
	if 1073741823 < cU {
		goto cn
	}
	js = m.G5
	*(*int32)(unsafe.Add(a, uint32(js))) = cU + 1
cn:
	jt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = jt
cm:
	ju = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if ju != 0 {
		goto co
	}
	jv = m.G5
	cV = *(*int32)(unsafe.Add(a, uint32(jv)))
	if 1073741823 < cV {
		goto cp
	}
	jw = m.G5
	*(*int32)(unsafe.Add(a, uint32(jw))) = cV + 1
cp:
	jx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = jx
co:
	jy = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if jy != 0 {
		goto cq
	}
	jz = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[51])))
	cW = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < cW {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = cW + 1
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bS
cq:
	jA = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if jA != 0 {
		goto cs
	}
	jB = m.G5
	cX = *(*int32)(unsafe.Add(a, uint32(jB)))
	if 1073741823 < cX {
		goto ct
	}
	jC = m.G5
	*(*int32)(unsafe.Add(a, uint32(jC))) = cX + 1
ct:
	jD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = jD
cs:
	jE = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if jE != 0 {
		goto cu
	}
	jF = m.G5
	cY = *(*int32)(unsafe.Add(a, uint32(jF)))
	if 1073741823 < cY {
		goto cv
	}
	jG = m.G5
	*(*int32)(unsafe.Add(a, uint32(jG))) = cY + 1
cv:
	jH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = jH
cu:
	jI = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if jI != 0 {
		goto cw
	}
	jJ = m.G5
	cZ = *(*int32)(unsafe.Add(a, uint32(jJ)))
	if 1073741823 < cZ {
		goto cx
	}
	jK = m.G5
	*(*int32)(unsafe.Add(a, uint32(jK))) = cZ + 1
cx:
	jL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = jL
cw:
	jM = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if jM != 0 {
		goto cy
	}
	jN = m.G5
	c0 = *(*int32)(unsafe.Add(a, uint32(jN)))
	if 1073741823 < c0 {
		goto cz
	}
	jO = m.G5
	*(*int32)(unsafe.Add(a, uint32(jO))) = c0 + 1
cz:
	jP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = jP
cy:
	jQ = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if jQ != 0 {
		goto cA
	}
	jR = m.G5
	c1 = *(*int32)(unsafe.Add(a, uint32(jR)))
	if 1073741823 < c1 {
		goto cB
	}
	jS = m.G5
	*(*int32)(unsafe.Add(a, uint32(jS))) = c1 + 1
cB:
	jT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = jT
cA:
	jU = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if jU != 0 {
		goto cC
	}
	jV = m.G5
	c2 = *(*int32)(unsafe.Add(a, uint32(jV)))
	if 1073741823 < c2 {
		goto cD
	}
	jW = m.G5
	*(*int32)(unsafe.Add(a, uint32(jW))) = c2 + 1
cD:
	jX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = jX
cC:
	jY = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if jY != 0 {
		goto cE
	}
	jZ = m.G26
	c3 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	if 1073741823 < c3 {
		goto cF
	}
	j0 = m.G26
	*(*int32)(unsafe.Add(a, uint32(j0))) = c3 + 1
cF:
	j1 = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = j1
cE:
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if j2 != 0 {
		goto cG
	}
	j3 = m.G14
	c4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	if 1073741823 < c4 {
		goto cH
	}
	j4 = m.G14
	*(*int32)(unsafe.Add(a, uint32(j4))) = c4 + 1
cH:
	j5 = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = j5
cG:
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if j6 != 0 {
		goto cI
	}
	j7 = m.G14
	c5 = *(*int32)(unsafe.Add(a, uint32(j7)))
	if 1073741823 < c5 {
		goto cJ
	}
	j8 = m.G14
	*(*int32)(unsafe.Add(a, uint32(j8))) = c5 + 1
cJ:
	j9 = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = j9
cI:
	ka = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if ka != 0 {
		goto cK
	}
	kb = m.G14
	c6 = *(*int32)(unsafe.Add(a, uint32(kb)))
	if 1073741823 < c6 {
		goto cL
	}
	kc = m.G14
	*(*int32)(unsafe.Add(a, uint32(kc))) = c6 + 1
cL:
	kd = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = kd
cK:
	ke = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if ke != 0 {
		goto cM
	}
	kf = m.G26
	c7 = *(*int32)(unsafe.Add(a, uint32(kf)))
	if 1073741823 < c7 {
		goto cN
	}
	kg = m.G26
	*(*int32)(unsafe.Add(a, uint32(kg))) = c7 + 1
cN:
	kh = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = kh
cM:
	ki = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if ki != 0 {
		goto cO
	}
	bT = *(*int32)(unsafe.Add(a, uint32(S)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < c8 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = c8 + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bT
cO:
	kj = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if kj != 0 {
		goto cQ
	}
	kk = m.G5
	c9 = *(*int32)(unsafe.Add(a, uint32(kk)))
	if 1073741823 < c9 {
		goto cR
	}
	kl = m.G5
	*(*int32)(unsafe.Add(a, uint32(kl))) = c9 + 1
cR:
	km = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = km
cQ:
	kn = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if kn != 0 {
		goto cS
	}
	ko = m.G5
	da = *(*int32)(unsafe.Add(a, uint32(ko)))
	if 1073741823 < da {
		goto cT
	}
	kp = m.G5
	*(*int32)(unsafe.Add(a, uint32(kp))) = da + 1
cT:
	kq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = kq
cS:
	kr = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if kr != 0 {
		goto cU
	}
	ks = m.G5
	db = *(*int32)(unsafe.Add(a, uint32(ks)))
	if 1073741823 < db {
		goto cV
	}
	kt = m.G5
	*(*int32)(unsafe.Add(a, uint32(kt))) = db + 1
cV:
	ku = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ku
cU:
	kv = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if kv != 0 {
		goto cW
	}
	kw = m.G5
	dc = *(*int32)(unsafe.Add(a, uint32(kw)))
	if 1073741823 < dc {
		goto cX
	}
	kx = m.G5
	*(*int32)(unsafe.Add(a, uint32(kx))) = dc + 1
cX:
	ky = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = ky
cW:
	kz = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if kz != 0 {
		goto cY
	}
	bU = *(*int32)(unsafe.Add(a, uint32(S)+16))
	dd = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < dd {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = dd + 1
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = bU
cY:
	de = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if de != 0 {
		as = de
		goto c0
	}
	bb = *(*int32)(unsafe.Add(a, uint32(S)+20))
	df = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < df {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = df + 1
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = bb
	as = bb
c0:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if dg != 0 {
		at = dg
		goto c2
	}
	kA = m.G5
	dh = *(*int32)(unsafe.Add(a, uint32(kA)))
	if 1073741823 < dh {
		goto c3
	}
	kB = m.G5
	*(*int32)(unsafe.Add(a, uint32(kB))) = dh + 1
c3:
	di = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = di
	at = di
c2:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if dj != 0 {
		au = dj
		goto c4
	}
	kC = m.G5
	dk = *(*int32)(unsafe.Add(a, uint32(kC)))
	if 1073741823 < dk {
		goto c5
	}
	kD = m.G5
	*(*int32)(unsafe.Add(a, uint32(kD))) = dk + 1
c5:
	dl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = dl
	au = dl
c4:
	if 2 < uint32(l2) {
		ac = as
		ad = at
		U = au
		goto c
	}
	kE = *(*int32)(unsafe.Add(a, uint32(b+208+l2<<2)))
	if kE != 0 {
		goto c6
	}
	cK = l2
	goto r
U:
	bP = *(*int32)(unsafe.Add(a, uint32(l1)))
	cP = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < cP {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = cP + 1
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bP
	goto T
V:
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < cO {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = cO + 1
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bO
	goto U
a0:
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < cN {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = cN + 1
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bN
	goto V
c6:
	bV = l2 + 1
	if bV == 3 {
		ac = as
		ad = at
		U = au
		goto c
	}
	kF = *(*int32)(unsafe.Add(a, uint32(b+208+bV<<2)))
	if kF == 0 {
		cK = bV
		goto r
	}
	bW = l2 + 2
	if bW == 3 {
		ac = as
		ad = at
		U = au
		goto c
	}
	kG = *(*int32)(unsafe.Add(a, uint32(b+208+bW<<2)))
	if kG == 0 {
		cK = bW
		goto r
	}
	ac = as
	ad = at
	U = au
	goto c
ab:
	it = l
	iu = is
	iv = 3458
	goto bg
ac:
	d3 = m.G1
	Fn6255(m, d3+62286, 3457, d3+2714)
	a = m.M
	ba = 0
	ab = l
	goto j
a5:
	dW = m.Env.PyObject_IsTrue(m, N)
	a = m.M
	if dW < 0 {
		goto ac
	}
	dX = dW
	goto a6
a7:
	mC = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[52])))
	mD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(mD)+72))
	if d0 == 0 {
		goto da
	}
	mE = m.T0[d0].(func(*base.Module, int32, int32) int32)(m, c, dZ)
	a = m.M
	C = mE
db:
	if C == 0 {
		goto ac
	}
	av = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < av {
		k = C
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = av + 1
	if av == 1073741823 {
		k = C
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = av
	if av != 0 {
		k = C
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	k = C
	goto e
da:
	mF = m.Env.PyObject_GetAttr(m, c, dZ)
	a = m.M
	C = mF
	goto db
a8:
	d1 = 0
	d2 = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if d1 <= d2 {
		d4 = d2
		goto a9
	}
	is = d1
	goto ab
ba:
	ah = m.Env.PyDict_New(m)
	a = m.M
	if ah == 0 {
		is = 0
		goto ab
	}
	aw = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aw {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aw + 1
	if aw == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aw
	if aw != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
B:
	mK = *(*int32)(unsafe.Add(a, uint32(l)))
	d7 = ah
	b6 = mK
	goto bc
bd:
	mO = m.Env.PyObject_GetAttr(m, c, d9)
	a = m.M
	o = mO
	goto be
bf:
	mP = m.G5
	if o != mP {
		goto dc
	}
	mQ = m.G1
	mR = m.G16
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	m.Env.PyErr_SetString(m, mS, mQ+67586)
	a = m.M
	mT = m.G5
	eb = mT
dd:
	ee = eb
	ef = 3459
	eg = 0
de:
	q = 0
	bx = ee
	aU = q
	aV = q
	hJ = q
	hK = q
	aW = q
	hL = ef
	aX = q
	aY = q
	hM = q
	hN = q
	aZ = q
	hO = eg
	hP = q
	hQ = q
df:
	hR = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hR {
		goto ad
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = hS
	if hS != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
ad:
	if aZ == 0 {
		goto C
	}
	hT = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < hT {
		goto C
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = hU
	if hU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
C:
	if aX == 0 {
		goto D
	}
	hV = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < hV {
		goto D
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = hW
	if hW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
D:
	if aU == 0 {
		goto E
	}
	hX = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < hX {
		goto E
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = hY
	if hY != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
E:
	if aY == 0 {
		goto F
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < hZ {
		goto F
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = h0
	if h0 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
F:
	if aW == 0 {
		goto G
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < h1 {
		goto G
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = h2
	if h2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
G:
	if aV == 0 {
		goto H
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < h3 {
		goto H
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = h4
	if h4 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
H:
	h5 = m.G1
	Fn6255(m, h5+62286, hL, h5+2714)
	a = m.M
	bA = D
	bB = 0
	bC = hJ
	bD = hK
	bE = hM
	bF = hN
	bG = hO
	bH = hP
	bI = hQ
	goto s
b:
	iw = D
	ix = u
	iy = v
	iz = w
	iA = x
	iB = y
	iC = z
	iD = p
	iE = A
	iF = B
	goto bh
I:
	ar = 0
	u = cI
	v = ar
	w = ar
	x = ar
	y = ar
	z = 3460
	A = ar
	B = ar
	goto b
ae:
	ip = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ip {
		goto af
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = iq
	if iq != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
af:
	ir = m.G1
	Fn6255(m, ir+62286, ik, ir+2714)
	a = m.M
	cH = 0
	bA = D
	bB = cH
	bC = il
	bD = im
	bE = cH
	bF = in
	bG = p
	bH = io
	bI = cH
	goto s
ag:
	by = 0
	u = ii
	v = by
	w = n
	x = by
	y = by
	z = 3463
	A = by
	B = ij
	goto b
ah:
	cG = 0
	u = ie
	v = h
	w = n
	x = cG
	y = cG
	z = ig
	A = cG
	B = ih
	goto b
ai:
	ie = 0
	ig = 3466
	ih = id
	goto ah
aj:
	ic = 0
	u = h9
	v = h
	w = n
	x = ic
	y = i
	z = ia
	A = ic
	B = ib
	goto b
ak:
	h9 = 0
	ia = 3469
	ib = h8
	goto aj
J:
	h7 = 0
	u = cE
	v = h
	w = n
	x = h7
	y = i
	z = cF
	A = j
	B = h7
	goto b
al:
	h6 = 0
	u = h6
	v = h
	w = n
	x = h6
	y = i
	z = 3472
	A = j
	B = bl
	goto b
d:
	mY = m.G5
	if D == mY {
		goto dg
	}
	mZ = m.Env.PyDict_Update(m, p, D)
	a = m.M
	if -1 < mZ {
		goto dh
	}
	ek = 3459
	b9 = 0
	m0 = m.G4
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	m2 = m.Env.PyErr_ExceptionMatches(m, m1)
	a = m.M
	if m2 == b9 {
		cf = ek
		cg = b9
		goto am
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = m4
	m5 = m.G1
	m6 = m.G16
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	m8 = m.Env.PyErr_Format(m, m7, m5+59182, b)
	a = m.M
	cf = ek
	cg = b9
am:
	V = 0
	hw = cf
	hx = V
	hy = V
	hz = V
	hA = V
	hB = V
	bs = p
	hC = cg
	hD = V
	hE = V
di:
	hF = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < hF {
		goto an
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = hG
	if hG != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
an:
	hH = m.G1
	Fn6255(m, hH+62286, hw, hH+2714)
	a = m.M
	bA = D
	bB = hx
	bC = hy
	bD = hz
	bE = hA
	bF = hB
	bG = hC
	bH = hD
	bI = hE
	goto s
ao:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	p = ej
	goto d
dj:
	eh = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eh {
		p = bf
		goto d
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ei
	if ei != 0 {
		p = bf
		goto d
	}
	ej = bf
	goto ao
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b8
	mX = m.G9
	bf = Fn6235(m, mX, b+84, -2147483647, b8)
	a = m.M
	if bf != 0 {
		goto dj
	}
	ee = o
	ef = 3459
	eg = b8
	goto de
dl:
	ec = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ec {
		p = be
		goto d
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ed
	if ed == 0 {
		ej = be
		goto ao
	}
	p = be
	goto d
dc:
	mU = *(*int32)(unsafe.Add(a, uint32(o)+4))
	mV = m.G9
	if mU != mV {
		goto dk
	}
	mW = *(*int32)(unsafe.Add(a, uint32(o)))
	if mW == 1 {
		p = o
		goto d
	}
	be = m.Env.PyDict_Copy(m, o)
	a = m.M
	if be != 0 {
		goto dl
	}
	eb = o
	goto dd
f:
	bx = k
	aU = aN
	aV = aO
	hJ = h
	hK = n
	aW = aP
	hL = aQ
	aX = aR
	aY = aS
	hM = G
	hN = i
	aZ = aT
	hO = p
	hP = j
	hQ = H
	goto df
K:
	aN = d
	aO = cA
	aP = cB
	aQ = cC
	aR = T
	aS = cD
	aT = 0
	goto f
g:
	cA = aK
	cB = aL
	cC = aM
	cD = 0
	goto K
L:
	aK = cy
	aL = 0
	aM = cz
	goto g
a:
	cy = f
	cz = g
	goto L
k:
	aK = 0
	aL = bv
	aM = bw
	goto g
l:
	cA = bt
	cB = 0
	cC = e
	cD = bu
	goto K
ap:
	cy = hI
	cz = 3506
	goto L
m:
	nz = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[56])))
	nA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(nA)+72))
	if eX == 0 {
		goto dm
	}
	nB = m.T0[eX].(func(*base.Module, int32, int32) int32)(m, c, eW)
	a = m.M
	s = nB
dn:
	if s == 0 {
		id = bh
		goto ai
	}
	eY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eY {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = eY + 1
do:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bj
	nD = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	i = m.Env.PyObject_VectorcallMethod(m, nE, b+80, int32(-2147483647), bj)
	a = m.M
	eZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eZ {
		goto M
	}
	ch = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ch
	if ch != 0 {
		e1 = ch
		goto dp
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	e0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < e0 {
		goto M
	}
	e1 = e0
dp:
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = e2
	if e2 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
M:
	if i == 0 {
		id = bj
		goto ai
	}
	nF = m.G26
	if af == nF {
		goto aq
	}
	nG = m.G14
	if af == nG {
		goto aq
	}
	nH = m.G5
	if af != nH {
		goto dq
	}
aq:
	nI = m.G26
	e5 = base.B2i32(af == nI)
dr:
	if e5 == 0 {
		goto n
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < e6 {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = e6 + 1
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = af
	nJ = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	e7 = 0
	bk = m.Env.PyObject_VectorcallMethod(m, nK, b+80, int32(-2147483646), e7)
	a = m.M
	e8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < e8 {
		goto ar
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = e9
	if e9 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ar:
	if bk != 0 {
		goto dt
	}
	fa = e7
	fb = 3468
du:
	h9 = fa
	ia = fb
	ib = 0
	goto aj
dv:
	eU = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < eU {
		goto m
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = eV
	if eV != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	goto m
as:
	ie = eS
	ig = eT
	ih = 0
	goto ah
at:
	if eN == 0 {
		goto m
	}
	eO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eO {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = eO + 1
dw:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ag
	nx = m.G1
	ny = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	eP = 0
	bi = m.Env.PyObject_VectorcallMethod(m, ny, b+80, int32(-2147483646), eP)
	a = m.M
	eQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eQ {
		goto au
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eR
	if eR != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
au:
	if bi != 0 {
		goto dv
	}
	eS = eP
	eT = 3465
	goto as
dg:
	nu = m.G1
	nv = m.G16
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	m.Env.PyErr_SetString(m, nw, nu+67586)
	a = m.M
	cf = 3459
	cg = 0
	goto am
dh:
	el = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[54])))
	ca = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[55])))
	na = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, m9, ca, na)
	a = m.M
	if ax == 0 {
		goto dx
	}
	em = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < em {
		E = ax
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = em + 1
	E = ax
av:
	ne = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[59])))
	nf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(nf)+72))
	if eq == 0 {
		goto dy
	}
	ng = m.T0[eq].(func(*base.Module, int32, int32) int32)(m, c, ep)
	a = m.M
	ai = ng
dz:
	if ai != 0 {
		goto dA
	}
	bg = 0
	bz = E
	ik = 3461
	il = bg
	im = bg
	in = bg
	io = bg
	goto ae
dx:
	en = m.Env.PyErr_Occurred(m)
	a = m.M
	if en == 0 {
		goto dB
	}
	nb = m.G20
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	nd = m.Env.PyErr_GivenExceptionMatches(m, en, nc)
	a = m.M
	if nd == 0 {
		cI = b7
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dB:
	eo = Fn6258(m, ca)
	a = m.M
	if eo == 0 {
		cI = b7
		goto I
	}
	E = eo
	goto av
dy:
	nh = m.Env.PyObject_GetAttr(m, c, ep)
	a = m.M
	ai = nh
	goto dz
dA:
	ni = *(*int32)(unsafe.Add(a, uint32(E)+4))
	nj = m.G32
	if ni == nj {
		goto dC
	}
	ay = E
	aj = 0
	ev = -2147483646
	ew = b + 84
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = mi
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aj
	ex = 0
	n = Fn6235(m, ay, ew, ev, ex)
	a = m.M
	if aj == ex {
		goto N
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ey {
		goto N
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ez
	if ez != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
N:
	eA = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eA {
		goto aw
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eB
	if eB != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aw:
	eC = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eC {
		goto ax
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eD
	if eD != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ax:
	cd = 0
	if n == cd {
		cI = cd
		goto I
	}
	nk = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[60])))
	nl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(nl)+72))
	if eF == 0 {
		goto dE
	}
	nm = m.T0[eF].(func(*base.Module, int32, int32) int32)(m, c, eE)
	a = m.M
	r = nm
dF:
	if r != 0 {
		goto dG
	}
	ii = cd
	ij = 0
	goto ag
dC:
	cb = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(E)+12))
	er = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < er {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = er + 1
dH:
	es = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < es {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = es + 1
dI:
	et = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < et {
		goto ay
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eu
	if eu != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ay:
	ay = cb
	aj = cc
	ev = 3
	ew = b + 80
	goto dD
dE:
	nn = m.Env.PyObject_GetAttr(m, c, eE)
	a = m.M
	r = nn
	goto dF
dG:
	eG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eG {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = eG + 1
dJ:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bh
	no = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	h = m.Env.PyObject_VectorcallMethod(m, np, b+80, int32(-2147483647), bh)
	a = m.M
	eH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eH {
		goto O
	}
	ce = eH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ce
	if ce != 0 {
		eJ = ce
		goto dK
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	eI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eI {
		goto O
	}
	eJ = eI
dK:
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eK
	if eK != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
O:
	if h == 0 {
		ii = 0
		ij = bh
		goto ag
	}
	nq = m.G26
	if ag == nq {
		goto az
	}
	nr = m.G14
	if ag == nr {
		goto az
	}
	ns = m.G5
	if ag != ns {
		goto dL
	}
az:
	nt = m.G26
	eN = base.B2i32(ag == nt)
	goto at
dL:
	eL = 0
	eM = m.Env.PyObject_IsTrue(m, ag)
	a = m.M
	if eL <= eM {
		eN = eM
		goto at
	}
	eS = eL
	eT = 3464
	goto as
dm:
	nC = m.Env.PyObject_GetAttr(m, c, eW)
	a = m.M
	s = nC
	goto dn
n:
	nL = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[61])))
	nM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(nM)+72))
	if ff == 0 {
		goto dM
	}
	nN = m.T0[ff].(func(*base.Module, int32, int32) int32)(m, c, fe)
	a = m.M
	t = nN
dN:
	if t == 0 {
		h8 = bj
		goto ak
	}
	fg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fg {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = fg + 1
dO:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bl
	nP = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	j = m.Env.PyObject_VectorcallMethod(m, nQ, b+80, int32(-2147483647), bl)
	a = m.M
	fh = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fh {
		goto P
	}
	ci = fh + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ci
	if ci != 0 {
		fj = ci
		goto dP
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	fi = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fi {
		goto P
	}
	fj = fi
dP:
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fk
	if fk != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
P:
	if j == 0 {
		h8 = bl
		goto ak
	}
	nR = m.G26
	if ae == nR {
		goto aA
	}
	nS = m.G14
	if ae == nS {
		goto aA
	}
	nT = m.G5
	if ae != nT {
		goto dQ
	}
aA:
	nU = m.G26
	fn = base.B2i32(ae == nU)
dR:
	if fn == 0 {
		goto o
	}
	fo = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fo {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = fo + 1
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ae
	nV = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	fp = 0
	bm = m.Env.PyObject_VectorcallMethod(m, nW, b+80, int32(-2147483646), fp)
	a = m.M
	fq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fq {
		goto aB
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fr
	if fr != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aB:
	if bm != 0 {
		goto dT
	}
	cE = fp
	cF = 3471
	goto J
dt:
	fc = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fc {
		goto n
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fd
	if fd != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	goto n
dq:
	e3 = 0
	e4 = m.Env.PyObject_IsTrue(m, af)
	a = m.M
	if e3 <= e4 {
		e5 = e4
		goto dr
	}
	fa = e3
	fb = 3467
	goto du
dM:
	nO = m.Env.PyObject_GetAttr(m, c, fe)
	a = m.M
	t = nO
	goto dN
dQ:
	fl = 0
	fm = m.Env.PyObject_IsTrue(m, ae)
	a = m.M
	if fl <= fm {
		fn = fm
		goto dR
	}
	cE = fl
	cF = 3470
	goto J
o:
	fu = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[54])))
	cj = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[55])))
	nY = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, nX, cj, nY)
	a = m.M
	if az == 0 {
		goto dU
	}
	fv = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fv {
		F = az
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = fv + 1
	F = az
aC:
	n2 = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[62])))
	n3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(n3)+72))
	if fz == 0 {
		goto dV
	}
	n4 = m.T0[fz].(func(*base.Module, int32, int32) int32)(m, c, fy)
	a = m.M
	ak = n4
dW:
	if ak != 0 {
		goto dX
	}
	bz = F
	ik = 3473
	il = h
	im = n
	in = i
	io = j
	goto ae
dT:
	fs = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fs {
		goto o
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = ft
	if ft != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	goto o
dU:
	fw = m.Env.PyErr_Occurred(m)
	a = m.M
	if fw == 0 {
		goto dY
	}
	nZ = m.G20
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)))
	n1 = m.Env.PyErr_GivenExceptionMatches(m, fw, n0)
	a = m.M
	if n1 == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dY:
	fx = Fn6258(m, cj)
	a = m.M
	if fx == 0 {
		goto al
	}
	F = fx
	goto aC
dV:
	n5 = m.Env.PyObject_GetAttr(m, c, fy)
	a = m.M
	ak = n5
	goto dW
dX:
	n6 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	n7 = m.G32
	if n6 == n7 {
		goto dZ
	}
	aA = F
	fE = b + 84
	fF = -2147483646
	al = 0
d0:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = mf
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = al
	fG = 0
	G = Fn6235(m, aA, fE, fF, fG)
	a = m.M
	if al == fG {
		goto Q
	}
	fH = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fH {
		goto Q
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fI
	if fI != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
Q:
	fJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fJ {
		goto aD
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fK
	if fK != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aD:
	fL = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fL {
		goto aE
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fM
	if fM != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aE:
	fN = 0
	if G != 0 {
		goto d1
	}
	cE = fN
	cF = 3472
	goto J
dZ:
	ck = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(F)+12))
	fA = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < fA {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = fA + 1
d2:
	fB = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < fB {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = fB + 1
d3:
	fC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fC {
		goto aF
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fD
	if fD != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aF:
	aA = ck
	fE = b + 80
	fF = 3
	al = cl
	goto d0
d1:
	H = m.Env.PyDict_New(m)
	a = m.M
	if H == 0 {
		u = fN
		v = h
		w = n
		x = G
		y = i
		z = 3476
		A = j
		B = 0
		goto b
	}
	n8 = m.G5
	if U == n8 {
		goto d4
	}
	fO = 0
	n9 = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[63])))
	ob = m.Env.PyDict_SetItem(m, H, oa, U)
	a = m.M
	if !(fO <= ob) {
		u = fO
		v = h
		w = n
		x = G
		y = i
		z = 3478
		A = j
		B = H
		goto b
	}
d4:
	fP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fP {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = fP + 1
d5:
	oc = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[64])))
	od = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(od)+72))
	if fR == 0 {
		goto d6
	}
	oe = m.T0[fR].(func(*base.Module, int32, int32) int32)(m, c, fQ)
	a = m.M
	W = oe
d7:
	fS = 3480
	fT = 0
	if W != 0 {
		goto d8
	}
	aB = 0
	aN = aB
	aO = fT
	aP = aB
	aQ = fS
	aR = aB
	aS = aB
	aT = aB
	goto f
d6:
	of = m.Env.PyObject_GetAttr(m, c, fQ)
	a = m.M
	W = of
	goto d7
d8:
	T = Fn6818(m, W, mx, 0)
	a = m.M
	if T == 0 {
		bn = 0
		aN = bn
		aO = fT
		aP = bn
		aQ = fS
		aR = bn
		aS = bn
		aT = W
		goto f
	}
	fU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fU {
		goto aG
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fV
	if fV != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aG:
	e = 3481
	d = m.Env.X_PyDict_NewPresized(m, int32(27))
	a = m.M
	if d == 0 {
		aC = 0
		aN = aC
		aO = aC
		aP = aC
		aQ = e
		aR = T
		aS = aC
		aT = aC
		goto f
	}
	fW = 0
	og = m.G1
	oh = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[65])))
	oi = m.Env.PyDict_SetItem(m, d, oh, mw)
	a = m.M
	if oi < fW {
		f = fW
		g = e
		goto a
	}
	fX = 0
	oj = m.G1
	ok = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[66])))
	ol = m.Env.PyDict_SetItem(m, d, ok, mv)
	a = m.M
	if ol < fX {
		f = fX
		g = e
		goto a
	}
	fY = 0
	om = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[67])))
	oo = m.Env.PyDict_SetItem(m, d, on, mu)
	a = m.M
	if oo < fY {
		f = fY
		g = e
		goto a
	}
	fZ = 0
	op = m.G1
	oq = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[60])))
	or = m.Env.PyDict_SetItem(m, d, oq, h)
	a = m.M
	if or < fZ {
		f = fZ
		g = e
		goto a
	}
	f0 = 0
	os = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[56])))
	ou = m.Env.PyDict_SetItem(m, d, ot, i)
	a = m.M
	if ou < f0 {
		f = f0
		g = e
		goto a
	}
	f1 = 0
	ov = m.G1
	ow = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[68])))
	ox = m.Env.PyDict_SetItem(m, d, ow, mt)
	a = m.M
	if ox < f1 {
		f = f1
		g = e
		goto a
	}
	f2 = 0
	oy = m.G1
	oz = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[69])))
	oA = m.Env.PyDict_SetItem(m, d, oz, ms)
	a = m.M
	if oA < f2 {
		f = f2
		g = e
		goto a
	}
	f3 = 0
	oB = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[70])))
	oD = m.Env.PyDict_SetItem(m, d, oC, mr)
	a = m.M
	if oD < f3 {
		f = f3
		g = e
		goto a
	}
	cm = 0
	oE = m.G1
	oF = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[53])))
	oG = m.Env.PyDict_SetItem(m, d, oF, p)
	a = m.M
	if oG < cm {
		bv = cm
		bw = e
		goto k
	}
	oH = m.G26
	if P == oH {
		goto aH
	}
	oI = m.G14
	if P == oI {
		goto aH
	}
	oJ = m.G5
	if P != oJ {
		goto d9
	}
aH:
	oK = m.G26
	f6 = base.B2i32(P == oK)
ea:
	if f6 == 0 {
		goto eb
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < f7 {
		J = P
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = f7 + 1
	J = P
h:
	ga = 0
	oP = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[71])))
	oR = m.Env.PyDict_SetItem(m, d, oQ, J)
	a = m.M
	if oR < ga {
		bt = ga
		bu = J
		goto l
	}
	gb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gb {
		goto aI
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gc
	if gc != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aI:
	gd = 0
	oS = m.G1
	oT = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[72])))
	oU = m.Env.PyDict_SetItem(m, d, oT, mq)
	a = m.M
	if oU < gd {
		f = gd
		g = e
		goto a
	}
	ge = 0
	oV = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[73])))
	oX = m.Env.PyDict_SetItem(m, d, oW, mp)
	a = m.M
	if oX < ge {
		f = ge
		g = e
		goto a
	}
	gf = 0
	oY = m.G1
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[74])))
	o0 = m.Env.PyDict_SetItem(m, d, oZ, mo)
	a = m.M
	if o0 < gf {
		f = gf
		g = e
		goto a
	}
	gg = 0
	o1 = m.G1
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[75])))
	o3 = m.Env.PyDict_SetItem(m, d, o2, mn)
	a = m.M
	if o3 < gg {
		f = gg
		g = e
		goto a
	}
	gh = 0
	o4 = m.G1
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[76])))
	o6 = m.Env.PyDict_SetItem(m, d, o5, mm)
	a = m.M
	if o6 < gh {
		f = gh
		g = e
		goto a
	}
	gi = 0
	o7 = m.G1
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[77])))
	o9 = m.Env.PyDict_SetItem(m, d, o8, ml)
	a = m.M
	if o9 < gi {
		f = gi
		g = e
		goto a
	}
	gj = 0
	pa = m.G1
	pb = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[78])))
	pc = m.Env.PyDict_SetItem(m, d, pb, mk)
	a = m.M
	if pc < gj {
		f = gj
		g = e
		goto a
	}
	cn = 0
	pd = m.G1
	pe = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[79])))
	pf = m.Env.PyDict_SetItem(m, d, pe, mj)
	a = m.M
	if pf < cn {
		bv = cn
		bw = e
		goto k
	}
	pg = m.G26
	if O == pg {
		goto aJ
	}
	ph = m.G14
	if O == ph {
		goto aJ
	}
	pi = m.G5
	if O != pi {
		goto ec
	}
aJ:
	pj = m.G26
	gm = base.B2i32(O == pj)
ed:
	if gm != 0 {
		goto ee
	}
	gn = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gn {
		L = O
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = gn + 1
	L = O
i:
	gr = 0
	po = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[80])))
	pq = m.Env.PyDict_SetItem(m, d, pp, L)
	a = m.M
	if gr <= pq {
		goto ef
	}
	cA = gr
	cB = 0
	cC = e
	cD = L
	goto K
d9:
	f4 = 0
	f5 = m.Env.PyObject_IsTrue(m, P)
	a = m.M
	if f4 <= f5 {
		f6 = f5
		goto ea
	}
	f = f4
	g = 3490
	goto a
eb:
	oL = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[71])))
	oM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f9 = *(*int32)(unsafe.Add(a, uint32(oM)+72))
	if f9 == 0 {
		goto eg
	}
	oN = m.T0[f9].(func(*base.Module, int32, int32) int32)(m, c, f8)
	a = m.M
	I = oN
eh:
	if I != 0 {
		goto ei
	}
	bv = cm
	bw = 3490
	goto k
eg:
	oO = m.Env.PyObject_GetAttr(m, c, f8)
	a = m.M
	I = oO
	goto eh
ei:
	aD = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aD {
		J = I
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aD + 1
	if aD == 1073741823 {
		J = I
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aD
	if aD != 0 {
		J = I
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	J = I
	goto h
ec:
	gk = 0
	gl = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	if gk <= gl {
		gm = gl
		goto ed
	}
	f = gk
	g = 3499
	goto a
ee:
	pk = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[80])))
	pl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(pl)+72))
	if gq == 0 {
		goto ej
	}
	pm = m.T0[gq].(func(*base.Module, int32, int32) int32)(m, c, gp)
	a = m.M
	K = pm
ek:
	if K != 0 {
		goto el
	}
	bv = cn
	bw = 3499
	goto k
ej:
	pn = m.Env.PyObject_GetAttr(m, c, gp)
	a = m.M
	K = pn
	goto ek
el:
	aE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aE {
		L = K
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aE + 1
	if aE == 1073741823 {
		L = K
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aE
	if aE != 0 {
		L = K
		goto i
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	L = K
	goto i
ef:
	gs = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gs {
		goto aK
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gt
	if gt != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aK:
	gu = 0
	pr = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[81])))
	pt = m.Env.PyDict_SetItem(m, d, ps, n)
	a = m.M
	if pt < gu {
		f = gu
		g = e
		goto a
	}
	co = 0
	pu = m.G1
	pv = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[82])))
	pw = m.Env.PyDict_SetItem(m, d, pv, mh)
	a = m.M
	if pw < co {
		f = co
		g = e
		goto a
	}
	px = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[83])))
	py = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(py)+72))
	if gw == 0 {
		goto em
	}
	pz = m.T0[gw].(func(*base.Module, int32, int32) int32)(m, c, gv)
	a = m.M
	X = pz
en:
	if X != 0 {
		goto eo
	}
	f = co
	g = 3502
	goto a
em:
	pA = m.Env.PyObject_GetAttr(m, c, gv)
	a = m.M
	X = pA
	goto en
eo:
	gx = 0
	pB = m.G1
	pC = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[83])))
	pD = m.Env.PyDict_SetItem(m, d, pC, X)
	a = m.M
	if pD < gx {
		bt = gx
		bu = X
		goto l
	}
	gy = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gy {
		goto aL
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gz
	if gz != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aL:
	gA = 0
	pE = m.G1
	pF = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[61])))
	pG = m.Env.PyDict_SetItem(m, d, pF, j)
	a = m.M
	if pG < gA {
		f = gA
		g = e
		goto a
	}
	gB = 0
	pH = m.G1
	pI = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[84])))
	pJ = m.Env.PyDict_SetItem(m, d, pI, mg)
	a = m.M
	if pJ < gB {
		f = gB
		g = e
		goto a
	}
	bo = 0
	pK = m.G1
	pL = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[62])))
	pM = m.Env.PyDict_SetItem(m, d, pL, G)
	a = m.M
	if pM < bo {
		f = bo
		g = e
		goto a
	}
	pN = m.G1
	pO = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[55])))
	Q = Fn6228(m, pO)
	a = m.M
	if Q == 0 {
		hI = bo
		goto ap
	}
	pP = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[85])))
	pQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gD = *(*int32)(unsafe.Add(a, uint32(pQ)+72))
	if gD == 0 {
		goto ep
	}
	pR = m.T0[gD].(func(*base.Module, int32, int32) int32)(m, c, gC)
	a = m.M
	am = pR
eq:
	if am != 0 {
		goto er
	}
	aK = bo
	aL = Q
	aM = 3507
	goto g
ep:
	pS = m.Env.PyObject_GetAttr(m, c, gC)
	a = m.M
	am = pS
	goto eq
er:
	pT = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	pU = m.G32
	if pT == pU {
		goto es
	}
	cr = 0
	aF = Q
	gI = -2147483646
	gJ = b + 84
et:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = am
	an = Fn6235(m, aF, gJ, gI, 0)
	a = m.M
	Fn6160(m, cr)
	a = m.M
	gK = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gK {
		goto aM
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gL
	if gL != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aM:
	gM = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < gM {
		goto aN
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = gN
	if gN != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aN:
	if an != 0 {
		goto eu
	}
	hI = 0
	goto ap
es:
	cp = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	gE = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < gE {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = gE + 1
ev:
	gF = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < gF {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = gF + 1
ew:
	gG = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gG {
		goto aO
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gH
	if gH != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aO:
	cr = cq
	aF = cp
	gI = 3
	gJ = b + 80
	goto et
eu:
	gO = 0
	pV = m.G1
	pW = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[85])))
	pX = m.Env.PyDict_SetItem(m, d, pW, an)
	a = m.M
	if pX < gO {
		bt = gO
		bu = an
		goto l
	}
	gP = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gP {
		goto aP
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gQ
	if gQ != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aP:
	gR = 0
	pY = m.G1
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[86])))
	R = Fn6228(m, pZ)
	a = m.M
	if R == 0 {
		aK = 0
		aL = gR
		aM = 3509
		goto g
	}
	p0 = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[87])))
	p1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(p1)+72))
	if gT == 0 {
		goto ex
	}
	p2 = m.T0[gT].(func(*base.Module, int32, int32) int32)(m, c, gS)
	a = m.M
	ao = p2
ey:
	if ao != 0 {
		goto ez
	}
	aK = R
	aL = gR
	aM = 3509
	goto g
ex:
	p3 = m.Env.PyObject_GetAttr(m, c, gS)
	a = m.M
	ao = p3
	goto ey
ez:
	p4 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	p5 = m.G32
	if p4 == p5 {
		goto eA
	}
	aG = R
	gY = b + 84
	gZ = -2147483646
	cu = 0
eB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ao
	ap = Fn6235(m, aG, gY, gZ, 0)
	a = m.M
	Fn6160(m, cu)
	a = m.M
	g0 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < g0 {
		goto aQ
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = g1
	if g1 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aQ:
	g2 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < g2 {
		goto aR
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = g3
	if g3 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aR:
	if ap != 0 {
		goto eC
	}
	cy = 0
	cz = 3509
	goto L
eA:
	cs = *(*int32)(unsafe.Add(a, uint32(R)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(R)+12))
	gU = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < gU {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = gU + 1
eD:
	gV = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < gV {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = gV + 1
eE:
	gW = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gW {
		goto aS
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gX
	if gX != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aS:
	aG = cs
	gY = b + 80
	gZ = 3
	cu = ct
	goto eB
eC:
	g4 = 0
	p6 = m.G1
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[87])))
	p8 = m.Env.PyDict_SetItem(m, d, p7, ap)
	a = m.M
	if p8 < g4 {
		bt = g4
		bu = ap
		goto l
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < g5 {
		goto aT
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = g6
	if g6 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aT:
	g7 = 0
	p9 = Fn6755(m, d, H)
	a = m.M
	if !(g7 <= p9) {
		cv = 0
		aN = cv
		aO = g7
		aP = cv
		aQ = 3510
		aR = T
		aS = cv
		aT = d
		goto f
	}
	qa = *(*int32)(unsafe.Add(a, uint32(k)+4))
	qb = m.G32
	if qa == qb {
		goto eF
	}
	Y = k
	bp = b + 84
	bq = -2147483647
	aJ = 0
R:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = T
	aq = Fn6235(m, Y, bp, bq, d)
	a = m.M
	Fn6160(m, aJ)
	a = m.M
	hc = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < hc {
		goto aU
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = hd
	if hd != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aU:
	he = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < he {
		goto aV
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hf
	if hf != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aV:
	hg = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hg {
		goto aW
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hh
	if hh != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aW:
	if aq != 0 {
		goto eG
	}
	u = 0
	v = h
	w = n
	x = G
	y = i
	z = 3479
	A = j
	B = H
	goto b
eF:
	aH = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(k)+12))
	g8 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < g8 {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = g8 + 1
eH:
	g9 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < g9 {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = g9 + 1
eI:
	cw = 2
	cx = b + 80
	ha = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ha {
		Y = aH
		bp = cx
		bq = cw
		aJ = aI
		goto R
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hb
	if hb != 0 {
		Y = aH
		bp = cx
		bq = cw
		aJ = aI
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	Y = aH
	bp = cx
	bq = cw
	aJ = aI
	goto R
eG:
	qc = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[88])))
	qd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hj = *(*int32)(unsafe.Add(a, uint32(qd)+72))
	if hj == 0 {
		goto eJ
	}
	qe = m.T0[hj].(func(*base.Module, int32, int32) int32)(m, c, hi)
	a = m.M
	Z = qe
eK:
	if Z != 0 {
		goto eL
	}
	u = aq
	v = h
	w = n
	x = G
	y = i
	z = 3512
	A = j
	B = H
	goto b
eJ:
	qf = m.Env.PyObject_GetAttr(m, c, hi)
	a = m.M
	Z = qf
	goto eK
eL:
	qg = Fn6921(m, Z, aq)
	a = m.M
	if qg == -1 {
		hw = 3512
		hx = aq
		hy = h
		hz = n
		hA = G
		hB = i
		bs = Z
		hC = p
		hD = j
		hE = H
		goto di
	}
	hk = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hk {
		goto aX
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hl
	if hl != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aX:
	hm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hm {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hm + 1
eM:
	hn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hn
	qh = m.G1
	qi = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	br = m.Env.PyObject_VectorcallMethod(m, qi, b+80, int32(-2147483647), hn)
	a = m.M
	ho = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ho {
		goto aY
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hp
	if hp != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aY:
	if br == 0 {
		u = aq
		v = h
		w = n
		x = G
		y = i
		z = 3513
		A = j
		B = H
		goto b
	}
	hq = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hq {
		goto aZ
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = hr
	if hr != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aZ:
	hs = m.G5
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	if 1073741823 < ht {
		hv = hs
		goto eN
	}
	hu = m.G5
	*(*int32)(unsafe.Add(a, uint32(hu))) = ht + 1
	hv = hu
eN:
	a0 = hv
	a1 = D
	a2 = aq
	a3 = h
	a4 = n
	a5 = G
	a6 = i
	a7 = p
	a8 = j
	a9 = H
	goto bi
}
func Fn10186(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var U, kB, b, kC, dD, kD, dE, kE, kF, an, dF, dG, kG, dH, dI, dJ int32
	var kH, dK, kI, dL, kJ, kK, dM, cw, dN, kL, cx, kM, bj, dO, dP, kN int32
	var kO, kP, dQ, cy, dR, bk, bl, kQ, aH, dS, dT, dU, bY, bm, kR, cz int32
	var dV, dW, cA, bZ, aI, aJ, I, bn, b0, f, cB, aK, cC, aL, cD, aM int32
	var cE, bo, cF, dX, dY, dZ, d0, kS, kT, g, d1, d2, bp, d3, kU, kV int32
	var d4, d5, cG, d6, kW, cH, cI, d7, kX, d8, cJ, d9, ea, bq, kY, kZ int32
	var k0, k1, cK, eb, ec, k2, k3, k4, b1, ed, cL, ee, cM, ef, cN, eg int32
	var eh, s, ei, ej, ek, k5, k6, b2, aN, el, k7, em, k8, en, k9, la int32
	var eo, ep, c, eq, er, d, es, et, eu, e, ev, ew, ex, ey, lb, cO int32
	var lc, br, ez, eA, ld, le, lf, cP, cQ, bs, b3, eB, eC, eD, eE, eF int32
	var lg, cR, lh, bt, eG, eH, eI, li, lj, lk, cS, cT, cU, eJ, eK, eL int32
	var ll, eM, lm, eN, ln, lo, eO, eP, eQ, lp, eR, lq, eS, lr, ls, eT int32
	var eU, eV, bu, lt, lu, ao, eW, lv, eX, lw, eY, lx, ly, eZ, e0, e1 int32
	var e2, b4, e3, e4, lz, lA, e5, ap, e6, lB, lC, e7, e8, e9, fa, lD int32
	var cV, fb, lE, b5, lF, J, fc, lG, lH, lI, lJ, fd, fe, ff, fg, fh int32
	var lK, fi, lL, lM, fj, fk, fl, fm, fn, fo, fp, cW, fq, fr, fs, lN int32
	var ft, lO, lP, fu, fv, fw, bv, lQ, lR, V, lS, lT, bw, bx, fx, fy int32
	var cX, cY, fz, fA, aq, by, b6, b7, fB, aO, fC, fD, aP, fE, fF, lU int32
	var lV, O, bz, lW, fG, lX, fH, lY, lZ, ar, l2, l3, b8, cZ, fI, fJ int32
	var fK, fL, b9, bA, fM, fN, l4, W, fO, P, fP, fQ, fR, fS, fT, fU int32
	var fV, bB, bC, l5, fW, l6, fX, l7, l8, fY, fZ, l9, f0, ma, f1, mb int32
	var mc, f2, c0, f3, f4, md, f5, me, f6, mf, mg, as, f7, f8, mh, mi int32
	var f9, ga, gb, ca, gc, mj, gd, mk, ge, ml, mm, X, cb, c1, mn, gf int32
	var mo, mp, mq, mr, ms, Y, gg, gh, K, gi, gj, gk, mt, aQ, bD, aR int32
	var mu, mv, bE, cc, gl, mw, mx, gm, bF, gn, gp, gq, gr, c2, c3, c4 int32
	var gs, c5, gt, c6, c7, bG, c8, bH, gu, c9, cd, at, bI, bJ, my, au int32
	var av, da, mz, mA, bK, ce, gv, mB, mC, bL, gw, gx, gy, gz, gA, gB int32
	var gC, gD, Z, aa, mD, gE, mE, gF, mF, mG, L, gG, gH, gI, mH, db int32
	var mI, i, gJ, gK, gL, mJ, mK, mL, mM, gM, gN, gO, gP, bM, mN, mO int32
	var aS, gQ, gR, mP, mQ, gS, gT, gU, gV, mR, gW, mS, gX, mT, mU, mV int32
	var mW, gY, gZ, mX, g0, mY, g1, mZ, m0, m1, m2, g2, g3, m3, g4, m4 int32
	var g5, m5, m6, m7, m8, g6, g7, g8, bN, m9, na, aw, g9, nb, ha, nc int32
	var hb, nd, ne, hc, hd, he, hf, hg, nf, hh, ng, hi, nh, ni, nj, nk int32
	var hj, dc, nl, hk, nm, hl, nn, no, N, hm, hn, ho, np, dd, nq, h int32
	var hp, hq, hr, nr, ns, nt, nu, hs, ht, hu, nv, hv, nw, hw, nx, ny int32
	var B, hx, nz, nA, nB, nC, hy, hz, hA, hB, hC, bO, nD, nE, hD, de int32
	var nF, hE, nG, hF, nH, nI, nJ, nK, hG, hH, ax, nL, hI, nM, hJ, nN int32
	var nO, hK, hL, hM, nP, hN, nQ, hO, nR, nS, ay, hP, nT, nU, hQ, hR int32
	var hS, hT, nV, hU, nW, hV, nX, nY, nZ, n0, hW, n1, df, n2, n3, hX int32
	var az, n4, n5, n6, n7, hY, dg, hZ, n8, h0, n9, oa, ob, oc, h1, bP int32
	var od, oe, of, og, h2, oh, oi, oj, ok, ol, om, on, aT, cf, h3, h4 int32
	var h5, h6, h7, oo, op, aU, h8, h9, ia, ib, dh, ic, oq, or, id, ie int32
	var os, ot, ig, ih, ou, ii, ov, ij, ow, ox, aA, ik, il, oy, oz, im int32
	var in, io, ip, iq, ir, is, oA, it, oB, oC, iu, iv, oD, iw, oE, ix int32
	var oF, oG, C, iy, oH, oI, oJ, oK, iz, iA, iB, iC, iD, di, oL, iE int32
	var oM, iF, oN, oO, D, iG, oP, oQ, oR, oS, iH, iI, iJ, iK, iL, oT int32
	var iM, oU, iN, oV, oW, aB, iO, iP, oX, oY, iQ, oZ, iR, o0, o1, o2 int32
	var o3, iS, iT, iU, iV, iW, cg, j, k, iX, E, F, dj, ch, ci, dk int32
	var dl, dm, dn, do, dp, dq, cj, ab, o4, iY, o5, iZ, o6, o7, aV, o8 int32
	var o9, ck, cl, i0, i1, i2, i3, bQ, aW, i4, i5, i6, aC, i7, i8, i9 int32
	var ja, jb, jc, cm, pa, jd, pb, je, pc, pd, aD, jf, pe, pf, jg, jh int32
	var ji, dr, pg, cn, ds, ph, pi, pj, jj, jk, pk, pl, aX, jl, jm, jn int32
	var jo, jp, jq, dt, jr, js, jt, bR, du, dv, dw, ju, jv, pm, pn, po int32
	var pp, pq, bS, jw, jx, jy, jz, jA, jB, jC, co, cp, Q, R, S, T int32
	var jD, pr, ps, pt, jE, jF, jG, jH, jI, jJ, jK, jL, aY, pu, pv, ac int32
	var bT, pw, px, t, dx, py, dy, jM, jN, pz, pA, pB, pC, pD, pE, pF int32
	var pG, pH, pI, pJ, bU, pK, aE, dz, jO, jP, pL, pM, pN, jQ, jR, jS int32
	var bV, jT, jU, pO, pP, pQ, pR, aZ, a0, jV, jW, dA, dB, jX, jY, aF int32
	var bW, cq, cr, jZ, a1, j0, j1, j2, j3, dC, a2, j4, j5, aG, a3, a4 int32
	var a5, a6, a7, l, n, o, p, q, r, u, v, w, x, y, z, A int32
	var bX, ad, G, H, ae, af, ag, ah, ai, aj, ak, al, am, cs, j6, j7 int32
	var j8, j9, ct, ka, kb, cu, kc, kd, cv, ke, kf, kg, kh, ki, a8, a9 int32
	var ba, bb, bc, bd, be, bf, bg, bh, kj, kk, kl, km, kn, ko, kp, kq int32
	var kr, ks, kt, ku, kv, kw, kx, ky, kz, kA, bi int32
	_, _, _, _ = k1, k4, mq, pq
	U = 0
	kB = m.G0
	b = kB - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = U
	kC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[90])))
	kD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(kD)+72))
	if dE == U {
		goto bm
	}
	kE = m.T0[dE].(func(*base.Module, int32, int32) int32)(m, l0, dD)
	a = m.M
	an = kE
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = an
	if an != 0 {
		goto bo
	}
	aI = 0
	aJ = 339
g:
	I = 0
	ad = I
	G = I
	H = aI
	ae = aJ
	af = I
	ag = I
	ah = I
	ai = I
	aj = I
	ak = I
	al = I
	am = I
e:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if cs == 0 {
		goto q
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < j6 {
		goto q
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = j7
	if j7 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
q:
	if G == 0 {
		goto r
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < j8 {
		goto r
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = j9
	if j9 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
r:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ct == 0 {
		goto s
	}
	ka = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < ka {
		goto s
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = kb
	if kb != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
s:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cu == 0 {
		goto t
	}
	kc = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < kc {
		goto t
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = kd
	if kd != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
t:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cv == 0 {
		goto u
	}
	ke = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < ke {
		goto u
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = kf
	if kf != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
u:
	if H == 0 {
		goto v
	}
	kg = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < kg {
		goto v
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = kh
	if kh != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
v:
	ki = m.G1
	Fn10050(m, ki+50082, ae, ki+1036)
	a = m.M
	a8 = 0
	a9 = ad
	ba = af
	bb = ag
	bc = ah
	bd = ai
	be = aj
	bf = ak
	bg = al
	bh = am
S:
	if bf == 0 {
		goto w
	}
	kj = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < kj {
		goto w
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = kk
	if kk != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
w:
	if be == 0 {
		goto x
	}
	kl = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < kl {
		goto x
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = km
	if km != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
x:
	if bd == 0 {
		goto y
	}
	kn = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < kn {
		goto y
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = ko
	if ko != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
y:
	if bc == 0 {
		goto z
	}
	kp = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < kp {
		goto z
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = kq
	if kq != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
z:
	if ba == 0 {
		goto A
	}
	kr = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < kr {
		goto A
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = ks
	if ks != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
A:
	if bh == 0 {
		goto B
	}
	kt = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < kt {
		goto B
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = ku
	if ku != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
B:
	if bb == 0 {
		goto C
	}
	kv = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < kv {
		goto C
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = kw
	if kw != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
C:
	if a9 == 0 {
		goto D
	}
	kx = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < kx {
		goto D
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ky
	if ky != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
D:
	if bg == 0 {
		bi = a8
		goto h
	}
	kz = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < kz {
		bi = a8
		goto h
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = kA
	if kA != 0 {
		bi = a8
		goto h
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	bi = a8
h:
	m.G0 = b + 128
	return bi
bm:
	kF = m.Env.PyObject_GetAttr(m, l0, dD)
	a = m.M
	an = kF
	goto bn
c:
	bX = 0
	ad = bX
	G = u
	H = v
	ae = w
	af = bX
	ag = bX
	ah = x
	ai = y
	aj = z
	ak = A
	al = bX
	am = bX
	goto e
T:
	u = 0
	v = aY
	w = 360
	x = Q
	y = R
	z = S
	A = T
	goto c
a:
	u = 0
	v = l
	w = n
	x = o
	y = p
	z = q
	A = r
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aG
	u = 0
	v = aG
	w = a3
	x = a4
	y = a5
	z = a6
	A = a7
	goto c
U:
	jK = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < jK {
		goto V
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = jL
	if jL != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
V:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aY
	pu = m.G1
	pv = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[91])))
	ac = Fn10031(m, pv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ac
	bT = 359
	if ac == aY {
		l = aY
		n = bT
		o = Q
		p = R
		q = S
		r = T
		goto a
	}
	pw = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[92])))
	t = Fn10031(m, px)
	a = m.M
	if t == 0 {
		goto T
	}
	dx = *(*int32)(unsafe.Add(a, uint32(t)+4))
	py = m.G33
	if dx != py {
		goto bp
	}
	dy = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dy {
		jN = dy
		goto bq
	}
	jM = dy + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = jM
	jN = jM
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = t
	aE = t
	dz = jN
br:
	if 1073741823 < dz {
		goto W
	}
	jO = dz + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = jO
	if jO != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
W:
	jP = m.G1
	pL = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pL
	pM = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = pM
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aE
	pN = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	jQ = pN + 32
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = jQ
	jR = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	jS = jR<<25>>31 + int32(uint32(jR)>>2)&7
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = jS
	bV = Fn10154(m, b+64, 3, jQ, jS)
	a = m.M
	if bV == 0 {
		goto T
	}
	jT = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < jT {
		goto X
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = jU
	if jU != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	pO = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	pP = m.G32
	if pO == pP {
		goto bs
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	pR = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aF = pQ
	bW = pR
	cq = b + 88
	cr = -2147483647
E:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bV
	jZ = 0
	a1 = Fn10034(m, aF, cq, cr, jZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a1
	Fn10017(m, bW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = jZ
	j0 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < j0 {
		goto Y
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = j1
	if j1 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
Y:
	j2 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < j2 {
		goto Z
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = j3
	if j3 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
Z:
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dC
	if a1 == dC {
		l = dC
		n = bT
		o = Q
		p = R
		q = S
		r = T
		goto a
	}
	a2 = 0
	Fn10087(m, a1, a2, a2, a2)
	a = m.M
	j4 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < j4 {
		aG = a2
		a3 = bT
		a4 = Q
		a5 = R
		a6 = S
		a7 = T
		goto f
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = j5
	if j5 != 0 {
		aG = a2
		a3 = bT
		a4 = Q
		a5 = R
		a6 = S
		a7 = T
		goto f
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	aG = a2
	a3 = bT
	a4 = Q
	a5 = R
	a6 = S
	a7 = T
	goto f
bt:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
aa:
	jJ = 0
	u = jJ
	v = jJ
	w = jE
	x = jF
	y = jG
	z = jH
	A = jI
	goto c
ab:
	jD = m.Env.PyErr_Occurred(m)
	a = m.M
	if jD == 0 {
		goto U
	}
	pr = m.G15
	ps = *(*int32)(unsafe.Add(a, uint32(pr)))
	pt = Fn10078(m, jD, ps)
	a = m.M
	if pt != 0 {
		goto bt
	}
	jE = bY
	jF = Q
	jG = R
	jH = S
	jI = T
	goto aa
bu:
	bn = b + 68
	b0 = 0
	cB = cA
	cC = b0
	cD = b0
	cE = b0
	cF = b0
	f = cB
	aK = cC
	aL = cD
	aM = cE
	bo = cF
bv:
	if bo == 0 {
		goto F
	}
	dX = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < dX {
		goto F
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = dY
	if dY != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
F:
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dZ {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dZ + 1
bw:
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d0
	kS = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l0
	g = m.Env.PyObject_VectorcallMethod(m, kT, b+64, int32(-2147483647), d0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < d1 {
		goto ac
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d2
	if d2 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
ac:
	bp = 0
	if g == bp {
		bS = bp
		goto i
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	kU = m.G13
	if d3 == kU {
		goto bx
	}
	kV = m.G11
	if d3 != kV {
		goto by
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if d4 != 3 {
		bq = d4
		goto ad
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(d5)))
	d6 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < d6 {
		cH = d5
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = d6 + 1
	kW = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cH = kW
bz:
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < d7 {
		d8 = cH
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = d7 + 1
	kX = *(*int32)(unsafe.Add(a, uint32(g)+12))
	d8 = kX
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(d8)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < d9 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = d9 + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cJ
	cN = cG
ae:
	eg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eg {
		goto af
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eh
	if eh != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	c = cN
G:
	if aM == 0 {
		goto H
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eq {
		goto H
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = er
	if er != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
H:
	d = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aL == 0 {
		goto I
	}
	es = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < es {
		goto I
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = et
	if et != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
I:
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eu
	e = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aK == eu {
		goto J
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ev {
		goto J
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ew
	if ew != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
J:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ex
	ey = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[96])))
	cO = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[97])))
	lc = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	br = m.Env.X_PyDict_GetItem_KnownHash(m, lb, cO, lc)
	a = m.M
	if br == ex {
		goto bC
	}
	ez = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ez {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = ez + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = br
	bs = br
bE:
	b3 = 0
	eB = Fn10187(m, d, bs)
	a = m.M
	if eB < b3 {
		eH = b3
		goto ag
	}
	eC = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < eC {
		goto ah
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = eD
	if eD != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if eB != 0 {
		goto bF
	}
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eE
	eF = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[96])))
	cR = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[98])))
	lh = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	bt = m.Env.X_PyDict_GetItem_KnownHash(m, lg, cR, lh)
	a = m.M
	if bt == eE {
		goto bG
	}
	eG = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < eG {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = eG + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bt
	ab = bt
bI:
	o4 = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[99])))
	o5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iZ = *(*int32)(unsafe.Add(a, uint32(o5)+72))
	if iZ == 0 {
		goto bJ
	}
	o6 = m.T0[iZ].(func(*base.Module, int32, int32) int32)(m, l0, iY)
	a = m.M
	aV = o6
bK:
	if aV == 0 {
		du = b3
		goto K
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	o9 = m.G32
	if o8 == o9 {
		goto bL
	}
	bQ = ab
	aW = 0
	i4 = -2147483646
	i5 = bn
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW
	i6 = 0
	aC = Fn10034(m, bQ, i5, i4, i6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aC
	if aW == i6 {
		goto L
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < i7 {
		goto L
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = i8
	if i8 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	i9 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < i9 {
		goto ai
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ja
	if ja != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
ai:
	jb = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < jb {
		goto aj
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = jc
	if jc != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
aj:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cm
	if aC == cm {
		du = cm
		goto K
	}
	pa = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[100])))
	pb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	je = *(*int32)(unsafe.Add(a, uint32(pb)+72))
	if je == 0 {
		goto bN
	}
	pc = m.T0[je].(func(*base.Module, int32, int32) int32)(m, l0, jd)
	a = m.M
	aD = pc
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aD
	if aD == 0 {
		jr = cm
		goto ak
	}
	jf = 0
	pe = m.G1
	pf = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[101])))
	jg = Fn10180(m, aD, pf)
	a = m.M
	if jg < jf {
		jr = jf
		goto ak
	}
	jh = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < jh {
		goto al
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ji
	if ji != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
al:
	if jg == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	dr = m.G1
	pg = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pg
	cn = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[103])))
	ds = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	ph = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[104])))
	if ds != ph {
		goto bP
	}
	jj = 24
bQ:
	jk = *(*int32)(unsafe.Add(a, uint32(cn+jj)))
	if jk == 0 {
		goto am
	}
	pk = m.T0[jk].(func(*base.Module, int32, int32, int32, int32) int32)(m, cn, bn, -2147483646, 0)
	a = m.M
	aX = pk
bR:
	jl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = jl
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aX
	if aX != 0 {
		goto bS
	}
	js = jl
	jt = 356
bT:
	bR = 0
	ad = bR
	G = bR
	H = js
	ae = jt
	af = aC
	ag = bR
	ah = e
	ai = d
	aj = c
	ak = f
	al = bR
	am = bR
	goto e
bo:
	dF = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dF {
		goto an
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dG
	if dG != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	kG = m.G5
	if an == kG {
		goto bU
	}
	dH = m.G5
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < dI {
		bi = dH
		goto h
	}
	dJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dI + 1
	bi = dJ
	goto h
bU:
	kH = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[105])))
	kI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(kI)+76))
	if dL == 0 {
		goto bV
	}
	kJ = m.T0[dL].(func(*base.Module, int32, int32, int32) int32)(m, l0, dK, l1)
	a = m.M
	dM = kJ
bW:
	cw = 0
	if cw <= dM {
		goto bX
	}
	aI = cw
	aJ = 346
	goto g
bV:
	kK = m.Env.PyObject_SetAttr(m, l0, dK, l1)
	a = m.M
	dM = kK
	goto bW
bX:
	dN = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[96])))
	cx = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[92])))
	kM = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	bj = m.Env.X_PyDict_GetItem_KnownHash(m, kL, cx, kM)
	a = m.M
	if bj == 0 {
		goto bY
	}
	dO = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < dO {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = dO + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bj
	bk = bj
b0:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bk
	kQ = m.G41
	aH = Fn10034(m, kQ, b+68, -2147483647, bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aH
	dS = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dS {
		goto ao
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = dT
	if dT != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
ao:
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dU
	bY = 349
	if aH == dU {
		aI = bl
		aJ = bY
		goto g
	}
	bm = m.Env.PyObject_GetIter(m, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bm
	if bm == 0 {
		aI = bl
		aJ = bY
		goto g
	}
	kR = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(kR)+112))
	if cz == 0 {
		aI = bl
		aJ = bY
		goto g
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dV {
		goto ap
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dW
	if dW != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ap:
	cA = m.T0[cz].(func(*base.Module, int32) int32)(m, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cA
	if cA != 0 {
		goto bu
	}
	bZ = 0
	cp = bm
	Q = bZ
	R = bZ
	S = bZ
	T = bZ
	goto ab
bY:
	dP = m.Env.PyErr_Occurred(m)
	a = m.M
	if dP == 0 {
		goto aq
	}
	kN = m.G20
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	kP = m.Env.PyErr_GivenExceptionMatches(m, dP, kO)
	a = m.M
	if kP != 0 {
		goto b1
	}
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dQ
	dR = dQ
b2:
	aI = dR
	aJ = 349
	goto g
aq:
	cy = Fn10053(m, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cy
	if cy != 0 {
		bk = cy
		goto b0
	}
	dR = cw
	goto b2
b1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aq
ar:
	co = 0
	ad = co
	G = jz
	H = jA
	ae = jB
	af = co
	ag = co
	ah = aK
	ai = aL
	aj = aM
	ak = f
	al = jC
	am = co
	goto e
as:
	jz = jw
	jA = jx
	jB = jy
	jC = 0
	goto ar
i:
	jw = 0
	jx = bS
	jy = 350
	goto as
M:
	ju = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ju {
		goto at
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = jv
	if jv != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
at:
	pm = Fn10054(m)
	a = m.M
	if pm != 0 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dw
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dv
	pn = m.G1
	po = m.G34
	pp = *(*int32)(unsafe.Add(a, uint32(po)))
	pq = m.Env.PyErr_Format(m, pp, pn+55889, b+48)
	a = m.M
b3:
	jw = aN
	jx = 0
	jy = 350
	goto as
K:
	u = 0
	v = du
	w = 354
	x = e
	y = d
	z = c
	A = f
	goto c
b4:
	js = jr
	jt = 355
	goto bT
by:
	s = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if s == 0 {
		bS = bp
		goto i
	}
	ei = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ei {
		goto au
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ej
	if ej != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
au:
	ek = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ek
	k5 = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(k6)+112))
	aN = m.T0[b2].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if aN != 0 {
		goto b5
	}
	dv = k5 + 29060
	dw = ek
	goto M
b6:
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ed = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ed {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = ed + 1
b7:
	cL = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cL
	ee = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < ee {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = ee + 1
b8:
	cM = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cM
	ef = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < ef {
		cN = b1
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = ef + 1
	cN = b1
	goto ae
ad:
	if bq < 4 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3
	kY = m.G1
	kZ = m.G34
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	k1 = m.Env.PyErr_Format(m, k0, kY+106887, b+16)
	a = m.M
	bS = bp
	goto i
bx:
	ea = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ea == 3 {
		goto b6
	}
	bq = ea
	goto ad
b9:
	cK = 0
	if bq < cK {
		bS = cK
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bq
	eb = m.G1
	if bq == 1 {
		goto ca
	}
	ec = 29060
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eb + ec
	k2 = m.G34
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	k4 = m.Env.PyErr_Format(m, k3, eb+55889, b+32)
	a = m.M
	bS = cK
	goto i
ca:
	ec = 107423
	goto cb
b5:
	el = m.T0[b2].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = el
	k7 = m.G1
	if el == 0 {
		dv = k7 + 107423
		dw = 1
		goto M
	}
	em = m.T0[b2].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = em
	k8 = m.G1
	if em == 0 {
		dv = k8 + 29060
		dw = 2
		goto M
	}
	en = 0
	k9 = m.T0[b2].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	la = Fn10149(m, k9, 3)
	a = m.M
	if !(en <= la) {
		jz = aN
		jA = s
		jB = 350
		jC = en
		goto ar
	}
	eo = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eo {
		c = aN
		goto G
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ep
	if ep != 0 {
		c = aN
		goto G
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	c = aN
	goto G
bF:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+120))
	eJ = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < eJ {
		goto av
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = eK
	if eK != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
av:
	eL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eL
	ll = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[106])))
	lm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(lm)+76))
	if eN == eL {
		goto cc
	}
	ln = m.T0[eN].(func(*base.Module, int32, int32, int32) int32)(m, l0, eM, d)
	a = m.M
	eO = ln
cd:
	eP = 0
	eQ = 362
	if eO < eP {
		l = eP
		n = eQ
		o = e
		p = d
		q = c
		r = f
		goto a
	}
	lp = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[107])))
	lq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(lq)+76))
	if eS == 0 {
		goto ce
	}
	lr = m.T0[eS].(func(*base.Module, int32, int32, int32) int32)(m, l0, eR, d)
	a = m.M
	eT = lr
cf:
	eU = 0
	if eT < eU {
		l = eU
		n = eQ
		o = e
		p = d
		q = c
		r = f
		goto a
	}
	eV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eV {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eV + 1
cg:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	lt = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[108])))
	ao = m.Env.PyObject_VectorcallMethod(m, lu, b+64, int32(-2147483647), bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ao
	Fn10017(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bu
	eW = 363
	if ao == bu {
		l = bu
		n = eW
		o = e
		p = d
		q = c
		r = f
		goto a
	}
	lv = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[109])))
	lw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(lw)+76))
	if eY == 0 {
		goto ch
	}
	lx = m.T0[eY].(func(*base.Module, int32, int32, int32) int32)(m, l0, eX, ao)
	a = m.M
	eZ = lx
ci:
	e0 = 0
	if eZ < e0 {
		l = e0
		n = eW
		o = e
		p = d
		q = c
		r = f
		goto a
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < e1 {
		goto aw
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = e2
	if e2 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aw:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b4
	e3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e3 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e3 + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	e4 = 364
	lz = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[110])))
	e5 = Fn10188(m, c, lA)
	a = m.M
	if e5 < 0 {
		bB = b4
		bC = e4
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if e5 != 0 {
		goto ck
	}
	e6 = 0
	lB = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[111])))
	e7 = Fn10188(m, ap, lC)
	a = m.M
	if e7 < e6 {
		l = e6
		n = e4
		o = e
		p = d
		q = c
		r = f
		goto a
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < e8 {
		goto ax
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = e9
	if e9 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if e7 != 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	fa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fa {
		cV = c
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fa + 1
	lD = *(*int32)(unsafe.Add(a, uint32(b)+116))
	cV = lD
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cV
	fb = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lE
	b5 = 0
	lF = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[113])))
	J = m.Env.PyObject_VectorcallMethod(m, lF, b+64, int32(-2147483646), b5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = J
	Fn10017(m, cV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b5
	fc = 367
	if J == b5 {
		l = b5
		n = fc
		o = e
		p = d
		q = c
		r = f
		goto a
	}
	lG = m.G26
	if J == lG {
		goto az
	}
	lH = m.G14
	if J == lH {
		goto az
	}
	lI = m.G5
	if J != lI {
		goto cm
	}
az:
	lJ = m.G26
	fn = base.B2i32(J == lJ)
cn:
	fo = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fo {
		goto aA
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fp
	if fp != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aA:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cW
	if fn == cW {
		goto co
	}
	fq = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[114])))
	fs = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[115])))
	lN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(lN)+76))
	if ft == 0 {
		goto cp
	}
	lO = m.T0[ft].(func(*base.Module, int32, int32, int32) int32)(m, l0, fs, fr)
	a = m.M
	fu = lO
cq:
	fv = 0
	if fv <= fu {
		goto aB
	}
	u = 0
	v = fv
	w = 368
	x = e
	y = d
	z = c
	A = f
	goto c
bG:
	eI = m.Env.PyErr_Occurred(m)
	a = m.M
	if eI == 0 {
		goto aC
	}
	li = m.G20
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	lk = m.Env.PyErr_GivenExceptionMatches(m, eI, lj)
	a = m.M
	if lk != 0 {
		goto cr
	}
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cS
	u = cS
	v = cS
	w = 354
	x = e
	y = d
	z = c
	A = f
	goto c
ag:
	u = 0
	v = eH
	w = 351
	x = e
	y = d
	z = c
	A = f
	goto c
bC:
	eA = m.Env.PyErr_Occurred(m)
	a = m.M
	if eA == 0 {
		goto aD
	}
	ld = m.G20
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	lf = m.Env.PyErr_GivenExceptionMatches(m, eA, le)
	a = m.M
	if lf != 0 {
		goto cs
	}
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cP
	u = cP
	v = cP
	w = 351
	x = e
	y = d
	z = c
	A = f
	goto c
aD:
	cQ = Fn10053(m, cO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cQ
	if cQ == 0 {
		eH = bp
		goto ag
	}
	bs = cQ
	goto bE
cs:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aD
aC:
	cT = Fn10053(m, cR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cT
	if cT != 0 {
		ab = cT
		goto bI
	}
	du = b3
	goto K
cr:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aC
cc:
	lo = m.Env.PyObject_SetAttr(m, l0, eM, d)
	a = m.M
	eO = lo
	goto cd
ce:
	ls = m.Env.PyObject_SetAttr(m, l0, eR, d)
	a = m.M
	eT = ls
	goto cf
ch:
	ly = m.Env.PyObject_SetAttr(m, l0, eX, ao)
	a = m.M
	eZ = ly
	goto ci
ct:
	l5 = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[90])))
	l6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fX = *(*int32)(unsafe.Add(a, uint32(l6)+76))
	if fX == 0 {
		goto cu
	}
	l7 = m.T0[fX].(func(*base.Module, int32, int32, int32) int32)(m, l0, fW, P)
	a = m.M
	fY = l7
cv:
	fZ = 0
	if fY < fZ {
		l = fZ
		n = bz
		o = e
		p = d
		q = c
		r = f
		goto a
	}
	l9 = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[116])))
	ma = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f1 = *(*int32)(unsafe.Add(a, uint32(ma)+76))
	if f1 == 0 {
		goto cw
	}
	mb = m.T0[f1].(func(*base.Module, int32, int32, int32) int32)(m, l0, f0, P)
	a = m.M
	f2 = mb
cx:
	c0 = 0
	if f2 < c0 {
		l = c0
		n = bz
		o = e
		p = d
		q = c
		r = f
		goto a
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < f3 {
		goto aE
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = f4
	if f4 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aE:
	md = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[100])))
	me = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f6 = *(*int32)(unsafe.Add(a, uint32(me)+72))
	if f6 == 0 {
		goto cy
	}
	mf = m.T0[f6].(func(*base.Module, int32, int32) int32)(m, l0, f5)
	a = m.M
	as = mf
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = as
	f7 = 376
	if as == 0 {
		l = c0
		n = f7
		o = e
		p = d
		q = c
		r = f
		goto a
	}
	f8 = 0
	mh = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[101])))
	f9 = Fn10180(m, as, mi)
	a = m.M
	if f9 < f8 {
		l = f8
		n = f7
		o = e
		p = d
		q = c
		r = f
		goto a
	}
	ga = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ga {
		goto aF
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gb
	if gb != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aF:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ca
	if f9 == ca {
		Z = ca
		aa = ca
		goto aG
	}
	gc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gc
	mj = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[90])))
	mk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(mk)+72))
	if ge == gc {
		goto cA
	}
	ml = m.T0[ge].(func(*base.Module, int32, int32) int32)(m, l0, gd)
	a = m.M
	X = ml
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = X
	cb = 0
	c1 = 377
	if X == cb {
		l = cb
		n = c1
		o = e
		p = d
		q = c
		r = f
		goto a
	}
	mn = m.G5
	if X != mn {
		goto cC
	}
	gf = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = gf + 21168
	mo = m.G4
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	mq = m.Env.PyErr_Format(m, mp, gf+107063, b)
	a = m.M
	u = 0
	v = cb
	w = c1
	x = e
	y = d
	z = c
	A = f
	goto c
j:
	u = bB
	v = 0
	w = bC
	x = e
	y = d
	z = c
	A = f
	goto c
aB:
	lU = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[117])))
	O = Fn10031(m, lV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = O
	bz = 372
	if O == 0 {
		bB = b4
		bC = bz
		goto j
	}
	lW = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[99])))
	lX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fH = *(*int32)(unsafe.Add(a, uint32(lX)+72))
	if fH == 0 {
		goto cD
	}
	lY = m.T0[fH].(func(*base.Module, int32, int32) int32)(m, l0, fG)
	a = m.M
	ar = lY
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ar
	if ar != 0 {
		goto cF
	}
	bB = b4
	bC = 373
	goto j
cm:
	fl = 0
	fm = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	if fm < fl {
		l = fl
		n = fc
		o = e
		p = d
		q = c
		r = f
		goto a
	}
	fn = fm
	goto cn
ay:
	ff = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[118])))
	fh = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[115])))
	lK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(lK)+76))
	if fi == 0 {
		goto cG
	}
	lL = m.T0[fi].(func(*base.Module, int32, int32, int32) int32)(m, l0, fh, fg)
	a = m.M
	fj = lL
cH:
	fk = 0
	if fk <= fj {
		goto aB
	}
	u = 0
	v = fk
	w = 366
	x = e
	y = d
	z = c
	A = f
	goto c
ck:
	fd = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fd {
		goto aH
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fe
	if fe != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	goto ay
cG:
	lM = m.Env.PyObject_SetAttr(m, l0, fh, fg)
	a = m.M
	fj = lM
	goto cH
co:
	fw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fw
	bv = 370
	lQ = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[119])))
	V = Fn10031(m, lR)
	a = m.M
	if V == fw {
		l = cW
		n = bv
		o = e
		p = d
		q = c
		r = f
		goto a
	}
	lS = *(*int32)(unsafe.Add(a, uint32(V)+4))
	lT = m.G32
	if lS == lT {
		goto cI
	}
	aq = V
	by = 0
	b6 = -2147483647
	b7 = bn
N:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = by
	fB = 0
	aO = Fn10034(m, aq, b7, b6, fB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aO
	Fn10017(m, by)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fC {
		goto aI
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fD
	if fD != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aI:
	if aO == 0 {
		jE = bv
		jF = e
		jG = d
		jH = c
		jI = f
		goto aa
	}
	aP = 0
	Fn10087(m, aO, aP, aP, aP)
	a = m.M
	fE = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fE {
		aG = aP
		a3 = bv
		a4 = e
		a5 = d
		a6 = c
		a7 = f
		goto f
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fF
	if fF != 0 {
		aG = aP
		a3 = bv
		a4 = e
		a5 = d
		a6 = c
		a7 = f
		goto f
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	aG = aP
	a3 = bv
	a4 = e
	a5 = d
	a6 = c
	a7 = f
	goto f
cp:
	lP = m.Env.PyObject_SetAttr(m, l0, fs, fr)
	a = m.M
	fu = lP
	goto cq
cI:
	bw = *(*int32)(unsafe.Add(a, uint32(V)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(V)+12))
	fx = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fx {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = fx + 1
cJ:
	fy = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fy {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = fy + 1
cK:
	cX = 2
	cY = b + 64
	fz = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fz {
		aq = bw
		by = bx
		b6 = cX
		b7 = cY
		goto N
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fA
	if fA != 0 {
		aq = bw
		by = bx
		b6 = cX
		b7 = cY
		goto N
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	aq = bw
	by = bx
	b6 = cX
	b7 = cY
	goto N
cD:
	lZ = m.Env.PyObject_GetAttr(m, l0, fG)
	a = m.M
	ar = lZ
	goto cE
cF:
	l2 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	l3 = m.G32
	if l2 == l3 {
		goto cL
	}
	b9 = 0
	bA = O
	fM = bn
	fN = -2147483647
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b9
	l4 = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = W
	if W == 0 {
		bB = b9
		bC = bz
		goto j
	}
	fO = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fO {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = fO + 1
cN:
	P = m.Env.PyObject_Vectorcall(m, bA, fM, fN, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = P
	Fn10017(m, b9)
	a = m.M
	fP = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fP {
		goto aJ
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fQ
	if fQ != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	fR = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fR {
		goto aK
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fS
	if fS != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	fT = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < fT {
		goto aL
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = fU
	if fU != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
aL:
	fV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fV
	if P != 0 {
		goto ct
	}
	bB = fV
	bC = bz
	goto j
cL:
	b8 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(O)+12))
	fI = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < fI {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = fI + 1
cO:
	fJ = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < fJ {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = fJ + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b8
	fK = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fK {
		goto aM
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fL
	if fL != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aM:
	b9 = cZ
	bA = b8
	fM = b + 64
	fN = 2
	goto cM
cu:
	l8 = m.Env.PyObject_SetAttr(m, l0, fW, P)
	a = m.M
	fY = l8
	goto cv
cw:
	mc = m.Env.PyObject_SetAttr(m, l0, f0, P)
	a = m.M
	f2 = mc
	goto cx
cy:
	mg = m.Env.PyObject_GetAttr(m, l0, f5)
	a = m.M
	as = mg
	goto cz
O:
	cj = 0
	ad = cj
	G = cj
	H = dn
	ae = do
	af = cj
	ag = dp
	ah = e
	ai = d
	aj = c
	ak = f
	al = cj
	am = dq
	goto e
P:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	dn = K
	do = dk
	dp = dl
	dq = dm
	goto O
l:
	dk = 378
	dl = ci
	dm = ch
	goto P
aG:
	mD = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[90])))
	mE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gF = *(*int32)(unsafe.Add(a, uint32(mE)+72))
	if gF == 0 {
		goto cQ
	}
	mF = m.T0[gF].(func(*base.Module, int32, int32) int32)(m, l0, gE)
	a = m.M
	L = mF
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = L
	gG = 381
	if L != 0 {
		goto cS
	}
	dn = 0
	do = gG
	dp = Z
	dq = aa
	goto O
cA:
	mm = m.Env.PyObject_GetAttr(m, l0, gd)
	a = m.M
	X = mm
	goto cB
cC:
	mr = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[121])))
	Y = Fn10032(m, X, ms, b+84, b+104)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Y
	if Y == 0 {
		l = cb
		n = c1
		o = e
		p = d
		q = c
		r = f
		goto a
	}
	gg = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gg {
		goto aN
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gh
	if gh != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aN:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = K
	Fn10017(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Y
	gi = 377
	gj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	gk = *(*int32)(unsafe.Add(a, uint32(b)+104))
	mt = Fn10033(m, Y, gj, b+108, b+112, b+116, gk)
	a = m.M
	switch mt + 1 {
	case 0:
		dk = gi
		dl = K
		dm = K
		goto P
	case 1:
		gA = K
		gB = K
		goto aO
	default:
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bD = 0
	Fn10017(m, bD)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn10017(m, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bD
	mu = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[122])))
	bE = m.Env.PyNumber_Add(m, aQ, mv)
	a = m.M
	if bE == bD {
		ch = aQ
		ci = aR
		goto l
	}
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aR
	gl = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mw
	mx = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bE
	gm = b + 64 | 4
	bF = Fn10034(m, mx, gm, -2147483645, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bF
	Fn10017(m, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cc
	gn = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gn {
		goto aP
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = gp
	if gp != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
aP:
	if bF == 0 {
		ch = aQ
		ci = aR
		goto l
	}
	gq = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gq {
		goto cT
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = gr
	if gr != 0 {
		goto cU
	}
	c2 = aR
	c3 = aQ
	c4 = 0
aQ:
	c5 = bF
	c6 = aQ
	bG = c2
	bH = c3
	c9 = aR
	at = c4
	gs = c5
	gt = c6
	c7 = bG
	c8 = bH
	gu = c9
	cd = at
Q:
	switch cd {
	case 0:
		goto cV
	case 1:
		goto cW
	default:
	}
	bI = c7
	bJ = c8
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	my = Fn10033(m, Y, gj, b+108, b+112, b+116, gk)
	a = m.M
	switch my + 1 {
	case 0:
		dk = gi
		dl = bI
		dm = bJ
		goto P
	case 1:
		goto cX
	default:
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn10017(m, bJ)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn10017(m, bI)
	a = m.M
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = da
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = da
	mz = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[122])))
	bK = m.Env.PyNumber_Add(m, au, mA)
	a = m.M
	if bK == da {
		ch = au
		ci = av
		goto l
	}
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = av
	gv = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mB
	mC = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bK
	bL = Fn10034(m, mC, gm, -2147483645, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bL
	Fn10017(m, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ce
	gw = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < gw {
		goto aS
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = gx
	if gx != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
aS:
	if bL == 0 {
		ch = au
		ci = av
		goto l
	}
	gy = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < gy {
		bI = av
		bJ = au
		goto aR
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = gz
	if gz == 0 {
		goto cY
	}
	bI = av
	bJ = au
	goto aR
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	gC = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gC {
		goto aT
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gD
	if gD != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	Z = gA
	aa = gB
	goto aG
cT:
	c2 = K
	c3 = K
	c4 = 1
	goto aQ
cU:
	c2 = aR
	c3 = aQ
	c4 = 2
	goto aQ
cW:
	bG = gu
	bH = gt
	at = 2
	c7 = bG
	c8 = bH
	cd = at
	goto Q
cV:
	m.Env.X_Py_Dealloc(m, gs)
	a = m.M
	at = 1
	cd = at
	goto Q
cY:
	c5 = bL
	c6 = au
	bG = av
	bH = au
	c9 = av
	at = 0
	gs = c5
	gt = c6
	c7 = bG
	c8 = bH
	gu = c9
	cd = at
	goto Q
cX:
	gA = bI
	gB = bJ
	goto aO
cQ:
	mG = m.Env.PyObject_GetAttr(m, l0, gE)
	a = m.M
	L = mG
	goto cR
cS:
	gH = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gH {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = gH + 1
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	gI = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mH
	db = 0
	mI = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[125])))
	i = m.Env.PyObject_VectorcallMethod(m, mI, b+64, int32(-2147483646), db)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = i
	Fn10017(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = db
	gJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gJ {
		goto aU
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gK
	if gK != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aU:
	gL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gL
	if i == gL {
		dn = db
		do = gG
		dp = Z
		dq = aa
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	mJ = m.G26
	if i == mJ {
		goto aV
	}
	mK = m.G14
	if i == mK {
		goto aV
	}
	mL = m.G5
	if i != mL {
		goto c0
	}
aV:
	mM = m.G26
	gO = base.B2i32(i == mM)
c1:
	if gO == 0 {
		goto aW
	}
	gP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gP {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = gP + 1
c2:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	mN = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[126])))
	aS = m.Env.PyObject_VectorcallMethod(m, mO, b+64, int32(-2147483647), bM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aS
	Fn10017(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bM
	gQ = 382
	if aS == bM {
		E = bM
		F = gQ
		goto d
	}
	gR = 0
	mP = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[127])))
	gS = Fn10188(m, aS, mQ)
	a = m.M
	if gS < gR {
		E = gR
		F = gQ
		goto d
	}
	gT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gT {
		goto aX
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = gU
	if gU != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aX:
	gV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gV
	if gS == gV {
		goto aW
	}
	mR = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[127])))
	mS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gX = *(*int32)(unsafe.Add(a, uint32(mS)+76))
	if gX == 0 {
		goto c3
	}
	mT = m.G26
	mU = m.T0[gX].(func(*base.Module, int32, int32, int32) int32)(m, l0, gW, mT)
	a = m.M
	gY = mU
c4:
	gZ = 0
	if gZ <= gY {
		goto c5
	}
	E = gZ
	F = 383
d:
	dj = 0
	ad = i
	G = dj
	H = E
	ae = F
	af = dj
	ag = Z
	ah = e
	ai = d
	aj = c
	ak = f
	al = dj
	am = aa
	goto e
c0:
	gM = 0
	gN = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if gM <= gN {
		gO = gN
		goto c1
	}
	E = gM
	F = 382
	goto d
aY:
	g8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < g8 {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g8 + 1
c6:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l0
	m9 = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[128])))
	aw = m.Env.PyObject_VectorcallMethod(m, na, b+64, int32(-2147483647), bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aw
	Fn10017(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bN
	g9 = 389
	if aw == bN {
		E = bN
		F = g9
		goto d
	}
	nb = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[129])))
	nc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hb = *(*int32)(unsafe.Add(a, uint32(nc)+76))
	if hb == 0 {
		goto c7
	}
	nd = m.T0[hb].(func(*base.Module, int32, int32, int32) int32)(m, l0, ha, aw)
	a = m.M
	hc = nd
c8:
	hd = 0
	if hc < hd {
		E = hd
		F = g9
		goto d
	}
	he = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < he {
		goto aZ
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hf
	if hf != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aZ:
	hg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hg
	nf = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[130])))
	ng = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hi = *(*int32)(unsafe.Add(a, uint32(ng)+76))
	if hi == hg {
		goto c9
	}
	nh = m.G5
	ni = m.T0[hi].(func(*base.Module, int32, int32, int32) int32)(m, l0, hh, nh)
	a = m.M
	hj = ni
da:
	dc = 0
	if dc <= hj {
		goto db
	}
	E = dc
	F = 393
	goto d
aW:
	m3 = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[127])))
	m4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g5 = *(*int32)(unsafe.Add(a, uint32(m4)+76))
	if g5 == 0 {
		goto dc
	}
	m5 = m.G14
	m6 = m.T0[g5].(func(*base.Module, int32, int32, int32) int32)(m, l0, g4, m5)
	a = m.M
	g6 = m6
dd:
	g7 = 0
	if g7 <= g6 {
		goto aY
	}
	E = g7
	F = 386
	goto d
c3:
	mV = m.G26
	mW = m.Env.PyObject_SetAttr(m, l0, gW, mV)
	a = m.M
	gY = mW
	goto c4
c5:
	mX = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[131])))
	mY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(mY)+76))
	if g1 == 0 {
		goto de
	}
	mZ = m.G5
	m0 = m.T0[g1].(func(*base.Module, int32, int32, int32) int32)(m, l0, g0, mZ)
	a = m.M
	g2 = m0
df:
	g3 = 0
	if g3 <= g2 {
		goto aY
	}
	E = g3
	F = 384
	goto d
de:
	m1 = m.G5
	m2 = m.Env.PyObject_SetAttr(m, l0, g0, m1)
	a = m.M
	g2 = m2
	goto df
dc:
	m7 = m.G14
	m8 = m.Env.PyObject_SetAttr(m, l0, g4, m7)
	a = m.M
	g6 = m8
	goto dd
c7:
	ne = m.Env.PyObject_SetAttr(m, l0, ha, aw)
	a = m.M
	hc = ne
	goto c8
c9:
	nj = m.G5
	nk = m.Env.PyObject_SetAttr(m, l0, hh, nj)
	a = m.M
	hj = nk
	goto da
db:
	nl = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[90])))
	nm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hl = *(*int32)(unsafe.Add(a, uint32(nm)+72))
	if hl == 0 {
		goto dg
	}
	nn = m.T0[hl].(func(*base.Module, int32, int32) int32)(m, l0, hk)
	a = m.M
	N = nn
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = N
	hm = 394
	if N == 0 {
		E = dc
		F = hm
		goto d
	}
	hn = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hn {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = hn + 1
di:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	ho = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = np
	dd = 0
	nq = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[125])))
	h = m.Env.PyObject_VectorcallMethod(m, nq, b+64, int32(-2147483646), dd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h
	Fn10017(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dd
	hp = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hp {
		goto a0
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hq
	if hq != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
a0:
	hr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hr
	if h == hr {
		E = dd
		F = hm
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	nr = m.G26
	if h == nr {
		goto a1
	}
	ns = m.G14
	if h == ns {
		goto a1
	}
	nt = m.G5
	if h != nt {
		goto dj
	}
a1:
	nu = m.G26
	hu = base.B2i32(h == nu)
dk:
	if hu == 0 {
		goto a2
	}
	nv = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[127])))
	nw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(nw)+72))
	if hw == 0 {
		goto dl
	}
	nx = m.T0[hw].(func(*base.Module, int32, int32) int32)(m, l0, hv)
	a = m.M
	B = nx
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = B
	hx = 395
	if B == 0 {
		cg = hx
		goto m
	}
	nz = m.G26
	if B == nz {
		goto a3
	}
	nA = m.G14
	if B == nA {
		goto a3
	}
	nB = m.G5
	if B != nB {
		goto dn
	}
a3:
	nC = m.G26
	hA = base.B2i32(B == nC)
do:
	hB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hB {
		goto a4
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hC
	if hC != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if hA != 0 {
		goto a2
	}
	bO = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn10045(m, bO, b+100, b+96, b+92)
	a = m.M
	nD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	nE = m.G27
	if nD != nE {
		goto dp
	}
	hD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hD {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = hD + 1
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h
	ax = h
dr:
	nL = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[130])))
	nM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hJ = *(*int32)(unsafe.Add(a, uint32(nM)+76))
	if hJ == 0 {
		goto ds
	}
	nN = m.T0[hJ].(func(*base.Module, int32, int32, int32) int32)(m, l0, hI, ax)
	a = m.M
	hK = nN
dt:
	if hK < 0 {
		hX = ax
		goto a5
	}
	hL = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hL {
		goto a6
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hM
	if hM != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
a6:
	nP = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[130])))
	nQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hO = *(*int32)(unsafe.Add(a, uint32(nQ)+72))
	if hO == 0 {
		goto du
	}
	nR = m.T0[hO].(func(*base.Module, int32, int32) int32)(m, l0, hN)
	a = m.M
	ay = nR
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ay
	hP = 401
	if ay == 0 {
		bP = hP
		goto n
	}
	nT = m.G1
	nU = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[101])))
	hQ = Fn10182(m, ay, nU)
	a = m.M
	if hQ < 0 {
		bP = hP
		goto n
	}
	hR = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < hR {
		goto a7
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = hS
	if hS != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
a7:
	hT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hT
	if hQ == hT {
		goto a8
	}
	nV = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[130])))
	nW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hV = *(*int32)(unsafe.Add(a, uint32(nW)+76))
	if hV == 0 {
		goto dw
	}
	nX = m.G5
	nY = m.T0[hV].(func(*base.Module, int32, int32, int32) int32)(m, l0, hU, nX)
	a = m.M
	hW = nY
dx:
	if 0 <= hW {
		goto a8
	}
	bP = 402
n:
	od = *(*int32)(unsafe.Add(a, uint32(b)+100))
	oe = *(*int32)(unsafe.Add(a, uint32(b)+96))
	of = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn10049(m, bO, od, oe, of)
	a = m.M
	j = 0
	k = bP
b:
	iX = 0
	ad = i
	G = iX
	H = j
	ae = k
	af = iX
	ag = Z
	ah = e
	ai = d
	aj = c
	ak = f
	al = h
	am = aa
	goto e
dg:
	no = m.Env.PyObject_GetAttr(m, l0, hk)
	a = m.M
	N = no
	goto dh
dj:
	hs = 0
	ht = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if hs <= ht {
		hu = ht
		goto dk
	}
	j = hs
	k = 395
	goto b
m:
	j = 0
	k = cg
	goto b
R:
	om = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[133])))
	aT = Fn10031(m, on)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aT
	cf = 407
	if aT == 0 {
		cg = cf
		goto m
	}
	h3 = 0
	h4 = Fn10164(m, d, aT)
	a = m.M
	if h4 < h3 {
		j = h3
		k = cf
		goto b
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < h5 {
		goto a9
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = h6
	if h6 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
a9:
	h7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = h7
	if h4 != 0 {
		goto o
	}
	oo = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[134])))
	aU = Fn10031(m, op)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aU
	if aU == 0 {
		j = h7
		k = cf
		goto b
	}
	h8 = 0
	h9 = Fn10164(m, d, aU)
	a = m.M
	if h9 < h8 {
		j = h8
		k = cf
		goto b
	}
	ia = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ia {
		goto ba
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ib
	if ib != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
ba:
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dh
	if h9 != 0 {
		goto o
	}
	ic = 408
	oq = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[135])))
	id = Fn10189(m, or, d)
	a = m.M
	if id < 0 {
		j = dh
		k = ic
		goto b
	}
	if id == 0 {
		goto bb
	}
	ie = 0
	os = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[136])))
	ig = Fn10182(m, d, ot)
	a = m.M
	if ie <= ig {
		goto dy
	}
	ih = 0
	ad = i
	G = ie
	H = ih
	ae = ic
	af = ih
	ag = Z
	ah = e
	ai = d
	aj = c
	ak = f
	al = h
	am = aa
	goto e
dz:
	og = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn10017(m, og)
	a = m.M
	h2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h2
	oh = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn10017(m, oh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h2
	oi = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn10017(m, oi)
	a = m.M
	oj = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ok = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ol = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn10049(m, bO, oj, ok, ol)
	a = m.M
	goto R
a5:
	az = 0
	Fn10017(m, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = az
	Fn10017(m, az)
	a = m.M
	Fn10017(m, hX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = az
	n4 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn10017(m, n4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = az
	n5 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn10017(m, n5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = az
	Fn10017(m, az)
	a = m.M
	n6 = m.G34
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	hY = Fn10048(m, bO, n7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hY
	if hY != 0 {
		goto dA
	}
	bP = 397
	goto n
a2:
	nF = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[130])))
	nG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hF = *(*int32)(unsafe.Add(a, uint32(nG)+76))
	if hF == 0 {
		goto dB
	}
	nH = m.G5
	nI = m.T0[hF].(func(*base.Module, int32, int32, int32) int32)(m, l0, hE, nH)
	a = m.M
	hG = nI
dC:
	hH = 0
	if hH <= hG {
		goto R
	}
	j = hH
	k = 404
	goto b
dl:
	ny = m.Env.PyObject_GetAttr(m, l0, hv)
	a = m.M
	B = ny
	goto dm
dn:
	hy = 0
	hz = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if hz < hy {
		j = hy
		k = hx
		goto b
	}
	hA = hz
	goto do
dp:
	de = m.Env.PyNumber_Long(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = de
	if de != 0 {
		ax = de
		goto dr
	}
	hX = 0
	goto a5
dB:
	nJ = m.G5
	nK = m.Env.PyObject_SetAttr(m, l0, hE, nJ)
	a = m.M
	hG = nK
	goto dC
ds:
	nO = m.Env.PyObject_SetAttr(m, l0, hI, ax)
	a = m.M
	hK = nO
	goto dt
du:
	nS = m.Env.PyObject_GetAttr(m, l0, hN)
	a = m.M
	ay = nS
	goto dv
a8:
	n1 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn10017(m, n1)
	a = m.M
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = df
	n2 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn10017(m, n2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = df
	n3 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn10017(m, n3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = df
	goto R
dw:
	nZ = m.G5
	n0 = m.Env.PyObject_SetAttr(m, l0, hU, nZ)
	a = m.M
	hW = n0
	goto dx
dA:
	dg = m.G1
	Fn10050(m, dg+50082, 397, dg+1036)
	a = m.M
	Fn10152(m, bO, b+120, b+116, b+124)
	a = m.M
	hZ = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[130])))
	n8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h0 = *(*int32)(unsafe.Add(a, uint32(n8)+76))
	if h0 == 0 {
		goto dD
	}
	n9 = m.G5
	oa = m.T0[h0].(func(*base.Module, int32, int32, int32) int32)(m, l0, hZ, n9)
	a = m.M
	h1 = oa
dE:
	if 0 <= h1 {
		goto dz
	}
	bP = 399
	goto n
dD:
	ob = m.G5
	oc = m.Env.PyObject_SetAttr(m, l0, hZ, ob)
	a = m.M
	h1 = oc
	goto dE
bc:
	oD = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[129])))
	oE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ix = *(*int32)(unsafe.Add(a, uint32(oE)+72))
	if ix == 0 {
		goto dF
	}
	oF = m.T0[ix].(func(*base.Module, int32, int32) int32)(m, l0, iw)
	a = m.M
	C = oF
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = C
	iy = 415
	if C == 0 {
		cg = iy
		goto m
	}
	oH = m.G26
	if C == oH {
		goto bd
	}
	oI = m.G14
	if C == oI {
		goto bd
	}
	oJ = m.G5
	if C != oJ {
		goto dH
	}
bd:
	oK = m.G26
	iB = base.B2i32(C == oK)
dI:
	iC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < iC {
		goto be
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = iD
	if iD != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
be:
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = di
	if iB != 0 {
		goto p
	}
	oL = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[127])))
	oM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iF = *(*int32)(unsafe.Add(a, uint32(oM)+72))
	if iF == 0 {
		goto dJ
	}
	oN = m.T0[iF].(func(*base.Module, int32, int32) int32)(m, l0, iE)
	a = m.M
	D = oN
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = D
	iG = 416
	if D == 0 {
		cg = iG
		goto m
	}
	oP = m.G26
	if D == oP {
		goto bf
	}
	oQ = m.G14
	if D == oQ {
		goto bf
	}
	oR = m.G5
	if D != oR {
		goto dL
	}
bf:
	oS = m.G26
	iJ = base.B2i32(D == oS)
dM:
	iK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < iK {
		goto bg
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = iL
	if iL != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if iJ != 0 {
		goto p
	}
	oT = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[130])))
	oU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iN = *(*int32)(unsafe.Add(a, uint32(oU)+72))
	if iN == 0 {
		goto dN
	}
	oV = m.T0[iN].(func(*base.Module, int32, int32) int32)(m, l0, iM)
	a = m.M
	aB = oV
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aB
	if aB != 0 {
		goto dP
	}
	j = 0
	k = 417
	goto b
o:
	iq = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[101])))
	is = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[130])))
	oA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	it = *(*int32)(unsafe.Add(a, uint32(oA)+76))
	if it == 0 {
		goto dQ
	}
	oB = m.T0[it].(func(*base.Module, int32, int32, int32) int32)(m, l0, is, ir)
	a = m.M
	iu = oB
dR:
	iv = 0
	if iv <= iu {
		goto bc
	}
	j = iv
	k = 410
	goto b
bb:
	ou = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[137])))
	ov = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ij = *(*int32)(unsafe.Add(a, uint32(ov)+72))
	if ij == 0 {
		goto dS
	}
	ow = m.T0[ij].(func(*base.Module, int32, int32) int32)(m, l0, ii)
	a = m.M
	aA = ow
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aA
	ik = 409
	if aA == 0 {
		j = dh
		k = ik
		goto b
	}
	il = 0
	oy = m.G1
	oz = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[138])))
	im = Fn10188(m, aA, oz)
	a = m.M
	if im < il {
		j = il
		k = ik
		goto b
	}
	in = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < in {
		goto bh
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = io
	if io != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bh:
	ip = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ip
	if im == ip {
		goto bc
	}
	goto o
dy:
	if ig != 0 {
		goto o
	}
	goto bb
dS:
	ox = m.Env.PyObject_GetAttr(m, l0, ii)
	a = m.M
	aA = ox
	goto dT
dQ:
	oC = m.Env.PyObject_SetAttr(m, l0, is, ir)
	a = m.M
	iu = oC
	goto dR
dF:
	oG = m.Env.PyObject_GetAttr(m, l0, iw)
	a = m.M
	C = oG
	goto dG
dH:
	iz = 0
	iA = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	if iA < iz {
		j = iz
		k = iy
		goto b
	}
	iB = iA
	goto dI
p:
	iU = m.G5
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	if 1073741823 < iV {
		a8 = iU
		a9 = i
		ba = di
		bb = Z
		bc = e
		bd = d
		be = c
		bf = f
		bg = h
		bh = aa
		goto S
	}
	iW = m.G5
	*(*int32)(unsafe.Add(a, uint32(iW))) = iV + 1
	a8 = iW
	a9 = i
	ba = di
	bb = Z
	bc = e
	bd = d
	be = c
	bf = f
	bg = h
	bh = aa
	goto S
dJ:
	oO = m.Env.PyObject_GetAttr(m, l0, iE)
	a = m.M
	D = oO
	goto dK
dL:
	iH = 0
	iI = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if iI < iH {
		j = iH
		k = iG
		goto b
	}
	iJ = iI
	goto dM
dN:
	oW = m.Env.PyObject_GetAttr(m, l0, iM)
	a = m.M
	aB = oW
	goto dO
dP:
	iO = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < iO {
		goto bi
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = iP
	if iP != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	oX = m.G5
	if aB != oX {
		goto p
	}
	oY = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[129])))
	oZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iR = *(*int32)(unsafe.Add(a, uint32(oZ)+76))
	if iR == 0 {
		goto dU
	}
	o0 = m.G26
	o1 = m.T0[iR].(func(*base.Module, int32, int32, int32) int32)(m, l0, iQ, o0)
	a = m.M
	iS = o1
dV:
	iT = 0
	if iT <= iS {
		goto p
	}
	j = iT
	k = 418
	goto b
dU:
	o2 = m.G26
	o3 = m.Env.PyObject_SetAttr(m, l0, iQ, o2)
	a = m.M
	iS = o3
	goto dV
bJ:
	o7 = m.Env.PyObject_GetAttr(m, l0, iY)
	a = m.M
	aV = o7
	goto bK
bL:
	ck = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	i0 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < i0 {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = i0 + 1
dW:
	i1 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < i1 {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = i1 + 1
dX:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cl
	i2 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < i2 {
		goto bj
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = i3
	if i3 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bj:
	bQ = cl
	aW = ck
	i4 = 3
	i5 = b + 64
	goto bM
bN:
	pd = m.Env.PyObject_GetAttr(m, l0, jd)
	a = m.M
	aD = pd
	goto bO
ak:
	goto b4
k:
	jo = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < jo {
		goto bk
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = jp
	if jp != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bk:
	jq = *(*int32)(unsafe.Add(a, uint32(b)+120))
	dt = m.T0[cz].(func(*base.Module, int32) int32)(m, jq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dt
	if dt == 0 {
		cp = jq
		Q = e
		R = d
		S = c
		T = f
		goto ab
	}
	cB = dt
	cC = e
	cD = d
	cE = c
	cF = f
	f = cB
	aK = cC
	aL = cD
	aM = cE
	bo = cF
	goto bv
am:
	pl = m.Env.PyObject_VectorcallDict(m, cn, bn, int32(-2147483646), int32(0))
	a = m.M
	aX = pl
	goto bR
bP:
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(ds)+85)))
	if pi&8 == 0 {
		goto am
	}
	pj = *(*int32)(unsafe.Add(a, uint32(ds)+28))
	jj = pj
	goto bQ
bS:
	jm = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < jm {
		goto k
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = jn
	if jn != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	goto k
bp:
	pz = m.G27
	if dx != pz {
		goto dY
	}
	pA = m.G27
	pB = *(*int32)(unsafe.Add(a, uint32(pA)+44))
	pC = m.T0[pB].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	bU = pC
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bU
	if bU != 0 {
		goto dZ
	}
	u = t
	v = aY
	w = 360
	x = Q
	y = R
	z = S
	A = T
	goto c
dY:
	pD = m.G25
	if dx == pD {
		pE = m.G25
		pF = *(*int32)(unsafe.Add(a, uint32(pE)+44))
		pG = m.T0[pF].(func(*base.Module, int32) int32)(m, t)
		a = m.M
		bU = pG
		goto bl
	}
	pH = m.G1
	pI = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[139])))
	pJ = m.Env.PyObject_Format(m, t, pI)
	a = m.M
	bU = pJ
	goto bl
dZ:
	pK = *(*int32)(unsafe.Add(a, uint32(t)))
	aE = bU
	dz = pK
	goto br
bs:
	aZ = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	jV = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < jV {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = jV + 1
d0:
	jW = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < jW {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = jW + 1
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a0
	dA = 2
	dB = b + 84
	jX = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < jX {
		aF = a0
		bW = aZ
		cq = dB
		cr = dA
		goto E
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = jY
	if jY != 0 {
		aF = a0
		bW = aZ
		cq = dB
		cr = dA
		goto E
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	aF = a0
	bW = aZ
	cq = dB
	cr = dA
	goto E
}
func Fn10482(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eI, mF, b, gf, gg, eJ, eK, gh, eL, gi, eM, gj, mG, mH, gk, cb int32
	var gl, cc, mI, eN, mJ, cd, gm, eO, eP, gn, eQ, gp, ce, gq, a2, mK int32
	var gr, gs, mL, mM, mN, F, mO, gt, q, eR, gu, mP, mQ, eS, o, gv int32
	var gw, c, gx, gy, X, eT, gz, gA, gB, gC, gD, f, k, l, r, E int32
	var mR, Y, mS, gE, mT, a3, eU, gF, eV, gG, gH, gI, gJ, a4, gK, gL int32
	var eW, eX, eY, mU, mV, eZ, gM, mW, mX, mY, mZ, e0, gN, m0, m1, a5 int32
	var gO, cf, gP, cg, t, m2, e1, gQ, m3, e2, gR, m4, gS, e3, H, m5 int32
	var m6, m7, m8, m9, ch, gT, gU, na, a6, e4, gV, e5, gW, gX, gY, gZ int32
	var a7, g0, g1, e6, e7, e8, nb, nc, e9, g2, nd, ne, a8, g3, nf, ng int32
	var a9, g4, g5, g6, ci, w, g7, g8, g9, nh, ni, e, ha, hb, hc, hd int32
	var nj, nk, nl, nm, he, hf, hg, hh, hi, nn, no, d, hj, hk, hl, hm int32
	var hn, ho, hp, hq, np, nq, g, hr, hs, cj, ht, hu, hv, hw, hx, hy int32
	var nr, ns, h, hz, hA, ck, hB, hC, ba, p, hD, nt, hE, nu, nv, nw int32
	var nx, bb, fa, hF, hG, ny, hH, nz, nA, nB, nC, nD, hI, nE, hJ, nF int32
	var bc, hK, nG, hL, cl, cm, hM, hN, hO, cn, hP, hQ, hR, nH, nI, nJ int32
	var nK, nL, nM, nN, fb, x, co, hS, hT, cp, hU, nO, nP, cq, hV, hW int32
	var nQ, nR, Q, hX, hY, hZ, nS, fc, nT, bd, h0, h1, nU, nV, nW, h2 int32
	var I, nX, h3, nY, h4, nZ, n0, Z, be, h5, h6, h7, h8, h9, ia, ib int32
	var ic, id, ie, ig, n1, ih, ii, n2, n3, J, ij, ik, n4, cr, il, n5 int32
	var fd, n6, bf, im, in, n7, n8, n9, oa, R, ob, io, S, cs, ip, oc int32
	var fe, od, bg, iq, ir, oe, of, og, is, K, oh, oi, ff, fg, it, iu int32
	var iv, iw, bh, aF, ix, iy, fh, iz, iA, iB, iC, y, ct, iD, iE, cu int32
	var iF, oj, ok, iG, ol, cv, iH, om, on, fi, iI, iJ, iK, iL, iM, iN int32
	var iO, cw, z, aa, iP, iQ, cx, iR, oo, op, cy, iS, iT, iU, iV, iW int32
	var iX, iY, iZ, L, oq, i0, or, i1, os, ot, ab, ou, ac, i2, i3, i4 int32
	var i5, ov, fj, i6, i7, i8, i9, ow, fk, cz, ox, A, cA, ja, oy, jb int32
	var oz, oA, jc, cB, jd, oB, oC, oD, T, je, jf, fl, fm, jg, jh, ji int32
	var jj, jk, fn, jl, jm, jn, cC, jo, jp, jq, jr, js, jt, fo, ju, jv int32
	var jw, cD, jx, jy, cE, fp, fq, fr, fs, ft, fu, cF, bi, bj, bk, bl int32
	var bm, bn, bo, bp, bq, br, bs, bt, bu, fv, jz, jA, jB, jC, jD, jE int32
	var jF, jG, jH, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, jI, jJ, jK int32
	var fw, N, oE, jL, oF, fx, jM, jN, oG, oH, fy, oI, bv, ad, ae, af int32
	var fz, B, C, i, jO, oJ, n, jP, jQ, oK, oL, jR, jS, cQ, jT, oM int32
	var fA, cR, jU, oN, jV, fB, jW, jX, bw, oO, oP, oQ, oR, fC, jY, jZ int32
	var j0, oS, oT, oU, cS, j1, cT, j2, fD, j3, j4, fE, j5, j6, bx, by int32
	var bz, j7, j8, u, j9, ka, oV, oW, cU, bA, kb, oX, aG, oY, bB, oZ int32
	var o0, kc, kd, ke, kf, kg, kh, v, j, s, ki, kj, kk, kl, km, kn int32
	var aH, ko, kp, kq, kr, o1, ks, o2, fF, o3, o4, o5, kt, o6, aI, ku int32
	var kv, kw, kx, fG, o7, o8, ky, o9, pa, kz, kA, cV, kB, pb, kC, cW int32
	var kD, kE, bC, pc, pd, pe, pf, fH, kF, kG, kH, pg, ph, pi, cX, kI int32
	var cY, kJ, D, pj, fI, ag, bD, kK, pk, pl, kL, kM, O, P, kN, kO int32
	var kP, kQ, kR, pm, pn, cZ, kS, kT, kU, kV, kW, kX, kY, kZ, po, pp int32
	var pq, pr, c0, k0, k1, fJ, fK, fL, k2, ps, pt, fM, k3, k4, k5, k6 int32
	var k7, k8, k9, la, lb, lc, ld, le, lf, lg, lh, li, lj, lk, ll, lm int32
	var ln, lo, lp, lq, lr, ls, lt, pu, lu, lv, pv, pw, px, U, V, W int32
	var fN, lw, lx, ly, fO, fP, fQ, lz, lA, py, pz, pA, pB, pC, lB, lC int32
	var lD, lE, fR, fS, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc int32
	var lF, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, ah, dd, de, aJ, df int32
	var dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, lG, lH, dt int32
	var du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, f3 int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, lI, lJ, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int32
	var bR, bS, bT, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV int32
	var dW, dX, dY, lK, lL, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5, b6, b7, b8, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea int32
	var eb, ec, ed, lM, lN, ee, ef, eg, eh, ei, ai, ej, ek, el, em, en int32
	var eo, ep, aj, lO, lP, lQ, lR, lS, lT, lU, lV, lW, lX, lY, lZ, l4 int32
	var l5, l6, l7, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, l8 int32
	var f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, eq, er, es, et, eu int32
	var ev, ew, ex, ey, ez, eA, l9, ma, aw, ax, ay, G, az, aA, aB, aC int32
	var aD, aE, mb, mc, md, me, mf, mg, mh, mi, mj, mk, ml, mm, mn, mo int32
	var mp, mq, eB, mr, ms, eC, mt, mu, eD, mv, mw, mx, eE, pD, pE, pF int32
	var eF, my, mz, eG, mA, mB, eH, mC, mD, mE, b9, ca int32
	var pG, pH int64
	var a1 float64
	_, _, _, _, _, _, _, _, _, _ = mK, mN, nL, oR, oU, pf, pi, px, pC, pF
	eI = 0
	mF = m.G0
	b = mF - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 0
	gf = m.G1
	pG = *(*int64)(unsafe.Add(a, uint32(gf)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = pG
	pH = *(*int64)(unsafe.Add(a, uint32(gf)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = pH
	gg = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == eI {
		goto ag
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if eJ < 0 {
		goto v
	}
	if eJ == 0 {
		goto ag
	}
	switch l2 {
	case 0:
		goto ah
	case 1:
		goto ai
	case 2:
		goto aj
	case 3:
		goto bC
	default:
	}
bD:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	a2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a2 + 58936
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a2 + 29060
	mK = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto bE
	}
	gr = a2 + 7696
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gr
	if l2 < 2 {
		goto bG
	}
	gs = 3
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gs
	mL = m.G16
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	mN = m.Env.PyErr_Format(m, mM, a2+106803, b)
	a = m.M
i:
	eG = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if eG == 0 {
		goto w
	}
	mA = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < mA {
		goto w
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(eG))) = mB
	if mB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, eG)
	a = m.M
w:
	eH = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if eH == 0 {
		goto x
	}
	mC = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < mC {
		goto x
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = mD
	if mD != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
x:
	mE = m.G1
	Fn10331(m, mE+58912, 579, mE+2132)
	a = m.M
	b9 = b
	ca = 0
j:
	m.G0 = b9 + 208
	return ca
v:
	eF = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if eF == 0 {
		goto i
	}
	my = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < my {
		goto i
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = mz
	if mz != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
	goto i
ak:
	*(*int32)(unsafe.Add(a, uint32(b+160))) = mx
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 2
	eE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eE + 58936
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eE + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eE + 29060
	pD = m.G16
	pE = *(*int32)(unsafe.Add(a, uint32(pD)))
	pF = m.Env.PyErr_Format(m, pE, eE+106803, b+144)
	a = m.M
	goto v
f:
	mO = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(b)+180))
	q = *(*int32)(unsafe.Add(a, uint32(b)+176))
	eR = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[142])))
	gu = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < gu {
		eS = eR
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(eR))) = gu + 1
	mP = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[142])))
	eS = mQ
bI:
	o = 0
	gv = m.Env.PyObject_Size(m, gt)
	a = m.M
	if gv != -1 {
		goto bJ
	}
	gx = 581
	gy = 0
bK:
	X = 0
	ak = X
	al = X
	am = X
	an = b
	ao = X
	ap = gx
	aq = eS
	ar = o
	as = gy
	at = X
	au = X
	av = X
d:
	l8 = m.G1
	Fn10331(m, l8+58912, ap, l8+2132)
	a = m.M
	f4 = ak
	f5 = al
	f6 = am
	f7 = an
	f8 = ao
	f9 = aq
	ga = ar
	gb = as
	gc = at
	gd = au
	ge = av
bL:
	if f9 == 0 {
		aw = f4
		ax = f5
		ay = f6
		G = f7
		az = f8
		aA = ga
		aB = gb
		aC = gc
		aD = gd
		aE = ge
		goto y
	}
	eq = f4
	er = f5
	es = f6
	et = f7
	eu = f8
	ev = f9
	ew = ga
	ex = gb
	ey = gc
	ez = gd
	eA = ge
bM:
	l9 = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < l9 {
		aw = eq
		ax = er
		ay = es
		G = et
		az = eu
		aA = ew
		aB = ex
		aC = ey
		aD = ez
		aE = eA
		goto y
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = ma
	if ma != 0 {
		aw = eq
		ax = er
		ay = es
		G = et
		az = eu
		aA = ew
		aB = ex
		aC = ey
		aD = ez
		aE = eA
		goto y
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
	aw = eq
	ax = er
	ay = es
	G = et
	az = eu
	aA = ew
	aB = ex
	aC = ey
	aD = ez
	aE = eA
y:
	if aC == 0 {
		goto z
	}
	mb = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < mb {
		goto z
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = mc
	if mc != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
z:
	if aw == 0 {
		goto A
	}
	md = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < md {
		goto A
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = me
	if me != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
A:
	if ax == 0 {
		goto B
	}
	mf = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < mf {
		goto B
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = mg
	if mg != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
B:
	if ay == 0 {
		goto C
	}
	mh = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < mh {
		goto C
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = mi
	if mi != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
C:
	if aE == 0 {
		goto D
	}
	mj = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < mj {
		goto D
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = mk
	if mk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
D:
	if az == 0 {
		goto E
	}
	ml = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ml {
		goto E
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = mm
	if mm != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
E:
	if aD == 0 {
		goto F
	}
	mn = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < mn {
		goto F
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = mo
	if mo != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
F:
	if aB == 0 {
		goto G
	}
	mp = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < mp {
		goto G
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = mq
	if mq != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
G:
	eB = *(*int32)(unsafe.Add(a, uint32(G)+176))
	if eB == 0 {
		goto H
	}
	mr = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < mr {
		goto H
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = ms
	if ms != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
H:
	eC = *(*int32)(unsafe.Add(a, uint32(G)+180))
	if eC == 0 {
		goto I
	}
	mt = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < mt {
		goto I
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = mu
	if mu != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
I:
	eD = *(*int32)(unsafe.Add(a, uint32(G)+184))
	if eD == 0 {
		b9 = G
		ca = aA
		goto j
	}
	mv = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < mv {
		b9 = G
		ca = aA
		goto j
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = mw
	if mw != 0 {
		b9 = G
		ca = aA
		goto j
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
	b9 = G
	ca = aA
	goto j
ag:
	switch l2 + -2 {
	case 0:
		eO = eI
		goto al
	case 1:
		goto bN
	default:
		goto bD
	}
ah:
	mG = m.G1
	mH = Fn10423(m, l3, l1+l2<<2, b+192, b+176, l2, eJ, mG+58936)
	a = m.M
	if mH < 0 {
		goto v
	}
	gk = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if gk != 0 {
		cc = gk
		goto bO
	}
	cb = *(*int32)(unsafe.Add(a, uint32(gg)+8))
	gl = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < gl {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = gl + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cb
	cc = cb
bO:
	if 1 < uint32(l2) {
		F = cc
		goto f
	}
	mI = *(*int32)(unsafe.Add(a, uint32(b+176+l2<<2)))
	if mI == 0 {
		mx = l2
		goto ak
	}
	eN = l2 + 1
	if eN == 2 {
		F = cc
		goto f
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(b+176+eN<<2)))
	if mJ == 0 {
		mx = eN
		goto ak
	}
	F = cc
	goto f
ai:
	eM = *(*int32)(unsafe.Add(a, uint32(l1)))
	gj = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < gj {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(eM))) = gj + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eM
	goto ah
aj:
	eL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < gi {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(eL))) = gi + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eL
	goto ai
bC:
	eK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gh = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < gh {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(eK))) = gh + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eK
	goto aj
al:
	eP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gn = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < gn {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(eP))) = gn + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	gp = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < gp {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(eQ))) = gp + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eQ
	if eO != 0 {
		F = eO
		goto f
	}
	ce = *(*int32)(unsafe.Add(a, uint32(gg)+8))
	gq = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < gq {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = gq + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ce
	F = ce
	goto f
bN:
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gm = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < gm {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = gm + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cd
	eO = cd
	goto al
bE:
	gr = a2 + 8377
	goto bF
bG:
	gs = 2
	goto bH
bX:
	eT = 0
	gz = eT
	gA = eT
	gB = eS
	gC = eT
	gD = 1
bY:
	f = gB
	k = gz
	l = gA
	r = gC
	E = gD
b:
	mR = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[142])))
	mS = m.G5
	if Y == mS {
		goto am
	}
	if Y == f {
		goto J
	}
	gE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	mT = m.G27
	if gE != mT {
		goto bZ
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	eU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if a3 != eU {
		goto b0
	}
	a4 = int32(uint32(a3) >> 3)
b1:
	if a4 == 0 {
		goto J
	}
	if a4 == 1 {
		goto b2
	}
	gK = a4 << 2
	gL = 8
	eW = Y + gK + gL
	eX = a4
	eY = f + gK + gL
b3:
	mU = *(*int32)(unsafe.Add(a, uint32(eW)))
	mV = *(*int32)(unsafe.Add(a, uint32(eY)))
	eZ = mU - mV
	if uint32(eX) < 2 {
		a5 = eZ
		goto an
	}
	gM = -4
	if eZ == 0 {
		eW = eW + gM
		eX = eX + -1
		eY = eY + gM
		goto b3
	}
	a5 = eZ
an:
	if a5 == 0 {
		goto J
	}
	if a3&2 != 0 {
		goto b4
	}
	gO = a5
b5:
	cf = gO
K:
	gP = base.B2i32(cf < 1)
b6:
	if gP == 0 {
		goto ao
	}
J:
	cg = 0
	t = m.Env.PyLong_FromSsize_t(m, gv)
	a = m.M
	if t == cg {
		jI = cg
		goto ap
	}
	m2 = m.G5
	if t == m2 {
		goto aq
	}
	e1 = 0
	if f == t {
		w = e1
		goto a
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m3 = m.G25
	if gQ != m3 {
		goto b7
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(f)+8))
	e2 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if 15 < uint32(e2) {
		goto b8
	}
	gR = 1
	m4 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if base.F64_lt(a1, base.F64_convert_i32_s(m4*(gR-e2&3))) != 0 {
		w = gR
		goto a
	}
L:
	w = 0
a:
	g7 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < g7 {
		goto ar
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = g8
	if g8 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ar:
	if w == 0 {
		goto ao
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < g9 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = g9 + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = gt
	nh = m.G1
	ni = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = F
	e = m.Env.PyObject_VectorcallMethod(m, ni, b+192, int32(-2147483645), int32(0))
	a = m.M
	ha = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ha {
		goto as
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hb
	if hb != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
as:
	if e != 0 {
		goto ca
	}
	jJ = 593
	jK = cg
cb:
	fw = 0
	ak = r
	al = l
	am = k
	an = b
	ao = fw
	ap = jJ
	aq = f
	ar = o
	as = jK
	at = c
	au = fw
	av = fw
	goto d
bJ:
	gw = 0
	c = m.Env.PyList_New(m, gw)
	a = m.M
	if c != 0 {
		goto bX
	}
	gx = 582
	gy = gw
	goto bK
at:
	ak = lT
	al = lX
	am = lU
	an = lV
	ao = lW
	ap = lY
	aq = lS
	ar = lZ
	as = l4
	at = l5
	au = l6
	av = l7
	goto d
k:
	if aj == 0 {
		goto M
	}
	lO = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < lO {
		goto M
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = lP
	if lP != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
M:
	if ai == 0 {
		goto N
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < lQ {
		goto N
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = lR
	if lR != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
N:
	lS = ee
	lT = ef
	lU = eg
	lV = eh
	lW = ep
	lX = ei
	lY = ej
	lZ = ek
	l4 = el
	l5 = em
	l6 = en
	l7 = eo
	goto at
au:
	lM = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < lM {
		ee = dZ
		ef = d0
		eg = d1
		eh = d2
		ei = d3
		ai = d4
		ej = d5
		ek = d6
		el = d7
		em = d8
		en = d9
		eo = ea
		ep = eb
		aj = ec
		goto k
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = lN
	if lN != 0 {
		ee = dZ
		ef = d0
		eg = d1
		eh = d2
		ei = d3
		ai = d4
		ej = d5
		ek = d6
		el = d7
		em = d8
		en = d9
		eo = ea
		ep = eb
		aj = ec
		goto k
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
	ee = dZ
	ef = d0
	eg = d1
	eh = d2
	ei = d3
	ai = d4
	ej = d5
	ek = d6
	el = d7
	em = d8
	en = d9
	eo = ea
	ep = eb
	aj = ec
	goto k
l:
	if b8 == 0 {
		ee = bU
		ef = bV
		eg = bW
		eh = bX
		ei = bY
		ai = bZ
		ej = b0
		ek = b1
		el = b2
		em = b3
		en = b4
		eo = b5
		ep = b6
		aj = b7
		goto k
	}
	dZ = bU
	d0 = bV
	d1 = bW
	d2 = bX
	d3 = bY
	d4 = bZ
	d5 = b0
	d6 = b1
	d7 = b2
	d8 = b3
	d9 = b4
	ea = b5
	eb = b6
	ec = b7
	ed = b8
	goto au
av:
	lK = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < lK {
		bU = dJ
		bV = dK
		bW = dL
		bX = dM
		bY = dN
		bZ = dO
		b0 = dP
		b1 = dQ
		b2 = dR
		b3 = dS
		b4 = dT
		b5 = dU
		b6 = dW
		b7 = dX
		b8 = dY
		goto l
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = lL
	if lL != 0 {
		bU = dJ
		bV = dK
		bW = dL
		bX = dM
		bY = dN
		bZ = dO
		b0 = dP
		b1 = dQ
		b2 = dR
		b3 = dS
		b4 = dT
		b5 = dU
		b6 = dW
		b7 = dX
		b8 = dY
		goto l
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
	bU = dJ
	bV = dK
	bW = dL
	bX = dM
	bY = dN
	bZ = dO
	b0 = dP
	b1 = dQ
	b2 = dR
	b3 = dS
	b4 = dT
	b5 = dU
	b6 = dW
	b7 = dX
	b8 = dY
	goto l
m:
	if bQ == 0 {
		bU = bE
		bV = bF
		bW = bG
		bX = bH
		bY = bI
		bZ = bJ
		b0 = bK
		b1 = bL
		b2 = bM
		b3 = bN
		b4 = bO
		b5 = bP
		b6 = bR
		b7 = bS
		b8 = bT
		goto l
	}
	dJ = bE
	dK = bF
	dL = bG
	dM = bH
	dN = bI
	dO = bJ
	dP = bK
	dQ = bL
	dR = bM
	dS = bN
	dT = bO
	dU = bP
	dV = bQ
	dW = bR
	dX = bS
	dY = bT
	goto av
n:
	lI = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < lI {
		bE = aK
		bF = aL
		bG = aM
		bH = aN
		bI = aO
		bJ = aQ
		bK = aR
		bL = aS
		bM = aT
		bN = aU
		bO = aV
		bP = aW
		bQ = aX
		bR = aY
		bS = aZ
		bT = a0
		goto m
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = lJ
	if lJ != 0 {
		bE = aK
		bF = aL
		bG = aM
		bH = aN
		bI = aO
		bJ = aQ
		bK = aR
		bL = aS
		bM = aT
		bN = aU
		bO = aV
		bP = aW
		bQ = aX
		bR = aY
		bS = aZ
		bT = a0
		goto m
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	bE = aK
	bF = aL
	bG = aM
	bH = aN
	bI = aO
	bJ = aQ
	bK = aR
	bL = aS
	bM = aT
	bN = aU
	bO = aV
	bP = aW
	bQ = aX
	bR = aY
	bS = aZ
	bT = a0
	goto m
O:
	f3 = 0
	if dy == f3 {
		bE = dt
		bF = du
		bG = dv
		bH = dw
		bI = dx
		bJ = f3
		bK = dz
		bL = dA
		bM = dB
		bN = dC
		bO = dD
		bP = dE
		bQ = dF
		bR = dG
		bS = dH
		bT = dI
		goto m
	}
	aK = dt
	aL = du
	aM = dv
	aN = dw
	aO = dx
	aP = dy
	aQ = f3
	aR = dz
	aS = dA
	aT = dB
	aU = dC
	aV = dD
	aW = dE
	aX = dF
	aY = dG
	aZ = dH
	a0 = dI
	goto n
o:
	lG = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < lG {
		goto aw
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = lH
	if lH != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aw:
	dt = dd
	du = de
	dv = df
	dw = dg
	dx = dh
	dy = di
	dz = dk
	dA = dm
	dB = dn
	dC = do
	dD = dp
	dE = dq
	dF = dr
	dG = ds
	dH = dl
	dI = dj
	goto O
ax:
	ah = 0
	if fU == ah {
		dt = f
		du = fT
		dv = fV
		dw = b
		dx = fW
		dy = fX
		dz = fY
		dA = o
		dB = fZ
		dC = c
		dD = f0
		dE = f1
		dF = ah
		dG = f2
		dH = ah
		dI = ah
		goto O
	}
	dd = f
	de = fT
	aJ = fU
	df = fV
	dg = b
	dh = fW
	di = fX
	dj = ah
	dk = fY
	dl = ah
	dm = o
	dn = fZ
	do = c
	dp = f0
	dq = f1
	dr = ah
	ds = f2
	goto o
p:
	lF = 0
	dd = c1
	de = c2
	aJ = c3
	df = c4
	dg = b
	dh = c5
	di = c6
	dj = lF
	dk = c7
	dl = lF
	dm = o
	dn = c8
	do = c
	dp = c9
	dq = da
	dr = db
	ds = dc
	goto o
P:
	c1 = f
	c2 = N
	c3 = n
	c4 = ae
	c5 = af
	c6 = c
	c7 = fR
	c8 = B
	c9 = C
	da = i
	db = fS
	dc = ad
	goto p
ay:
	aK = f
	aL = N
	aM = ae
	aN = b
	aO = af
	aP = c
	aQ = lC
	aR = lD
	aS = o
	aT = B
	aU = c
	aV = C
	aW = i
	aX = lB
	aY = ad
	aZ = lE
	a0 = bA
	goto n
Q:
	lz = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < lz {
		goto az
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = lA
	if lA != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
az:
	py = Fn10443(m)
	a = m.M
	if py != 0 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fQ
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fO
	pz = m.G1
	pA = m.G34
	pB = *(*int32)(unsafe.Add(a, uint32(pA)))
	pC = m.Env.PyErr_Format(m, pB, pz+55889, b+112)
	a = m.M
cc:
	lB = fP
	lC = 0
	lD = 629
	lE = 0
	goto ay
aA:
	c1 = f
	c2 = N
	c3 = lw
	c4 = j
	c5 = s
	c6 = c
	c7 = lx
	c8 = B
	c9 = C
	da = i
	db = ly
	dc = v
	goto p
c:
	fN = 0
	aK = f
	aL = N
	aM = j
	aN = b
	aO = s
	aP = c
	aQ = fN
	aR = U
	aS = o
	aT = B
	aU = c
	aV = C
	aW = V
	aX = fN
	aY = v
	aZ = W
	a0 = fN
	goto n
aB:
	ls = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ls {
		goto aC
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = lt
	if lt != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aC:
	pu = Fn10443(m)
	a = m.M
	if pu != 0 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = lr
	lu = m.G1
	if ag != 0 {
		goto ce
	}
	lv = 29060
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lu + lv
	pv = m.G34
	pw = *(*int32)(unsafe.Add(a, uint32(pv)))
	px = m.Env.PyErr_Format(m, pw, lu+55889, b+64)
	a = m.M
cd:
	fT = N
	fU = ag
	fV = j
	fW = s
	fX = c
	fY = 635
	fZ = B
	f0 = C
	f1 = i
	f2 = v
	goto ax
aD:
	lq = 0
	dt = lf
	du = lg
	dv = lh
	dw = b
	dx = li
	dy = lj
	dz = lk
	dA = o
	dB = ll
	dC = c
	dD = lm
	dE = ln
	dF = lo
	dG = lp
	dH = lq
	dI = lq
	goto O
aE:
	oE = m.G5
	jL = *(*int32)(unsafe.Add(a, uint32(oE)))
	if 1073741823 < jL {
		goto cg
	}
	oF = m.G5
	*(*int32)(unsafe.Add(a, uint32(oF))) = jL + 1
cg:
	fx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fx {
		jN = fx
		goto ch
	}
	jM = fx + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = jM
	jN = jM
ch:
	oG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	oH = m.G5
	if 1 <= oG {
		goto ci
	}
	fy = 0
	fM = jN
	k3 = fy
	k4 = k
	k5 = l
	k6 = fy
	k7 = fy
	k8 = oH
cj:
	if 1073741823 < fM {
		goto aF
	}
	k9 = fM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k9
	if k9 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aF:
	la = m.G5
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	if 1073741823 < lb {
		ld = la
		goto ck
	}
	lc = m.G5
	*(*int32)(unsafe.Add(a, uint32(lc))) = lb + 1
	ld = lc
ck:
	f4 = N
	f5 = k5
	f6 = k4
	f7 = b
	f8 = k3
	f9 = f
	ga = ld
	gb = k6
	gc = c
	gd = k7
	ge = k8
	goto bL
ao:
	N = r
	goto aE
ap:
	jJ = 591
	jK = jI
	goto cb
q:
	c1 = cG
	c2 = e
	c3 = cH
	c4 = cI
	c5 = cJ
	c6 = cK
	c7 = cL
	c8 = cM
	c9 = cN
	da = cO
	db = 0
	dc = cP
	goto p
aG:
	cG = jz
	cH = jA
	cI = jB
	cJ = jC
	cK = 0
	cL = jD
	cM = jE
	cN = jF
	cO = jG
	cP = jH
	goto q
g:
	fv = 0
	ak = e
	al = d
	am = g
	an = b
	ao = fv
	ap = bt
	aq = h
	ar = o
	as = bu
	at = c
	au = fv
	av = fv
	goto d
h:
	aK = h
	aL = e
	aM = bi
	aN = b
	aO = d
	aP = bj
	aQ = bk
	aR = bl
	aS = o
	aT = bm
	aU = c
	aV = bn
	aW = bo
	aX = bp
	aY = bq
	aZ = br
	a0 = bs
	goto n
R:
	cF = 0
	bi = g
	bj = fp
	bk = fq
	bl = fr
	bm = cF
	bn = cF
	bo = cF
	bp = fs
	bq = cF
	br = ft
	bs = fu
	goto h
cl:
	cE = 0
	fp = jx
	fq = cE
	fr = jy
	fs = cE
	ft = cE
	fu = cE
	goto R
aH:
	goto cl
cm:
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
	gz = g
	gA = d
	gB = h
	gC = e
	gD = 0
	goto bY
b2:
	m0 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	m1 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a5 = m0 - m1
	goto an
aI:
	gN = 0
	if gN <= e0 {
		gP = e0
		goto b6
	}
	jI = gN
	goto ap
am:
	mY = m.Env.PyObject_RichCompare(m, Y, f, int32(1))
	a = m.M
	mZ = Fn10436(m, mY)
	a = m.M
	e0 = mZ
	goto aI
bZ:
	mW = m.G25
	if gE != mW {
		goto am
	}
	mX = Fn10483(m, Y, f)
	a = m.M
	e0 = mX
	goto aI
b0:
	gF = 3
	eV = a3 & gF
	gG = eU & gF
	if !(uint32(eV) <= uint32(gG)) {
		cf = -1
		goto K
	}
	if !(uint32(gG) <= uint32(eV)) {
		cf = 1
		goto K
	}
	gH = 3
	gI = int32(uint32(a3) >> (uint(gH) % 32))
	gJ = (gI - int32(uint32(eU)>>(uint(gH)%32))) * (1 - eV)
	if gJ != 0 {
		cf = gJ
		goto K
	}
	a4 = gI
	goto b1
b4:
	gO = 0 - a5
	goto b5
aJ:
	ci = 0
	fT = r
	fU = t
	fV = k
	fW = l
	fX = g6
	fY = 591
	fZ = ci
	f0 = ci
	f1 = ci
	f2 = ci
	goto ax
aK:
	w = int32(uint32(g5) >> 31)
	goto a
S:
	if a9 == 0 {
		w = e1
		goto a
	}
	if a6&2 != 0 {
		goto cn
	}
	g4 = a9
co:
	g5 = g4
	goto aK
cp:
	nf = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ng = *(*int32)(unsafe.Add(a, uint32(t)+12))
	a9 = nf - ng
	goto S
r:
	g3 = 0
	if a8 < g3 {
		g6 = g3
		goto aJ
	}
	w = a8
	goto a
aq:
	nd = m.Env.PyObject_RichCompare(m, f, t, int32(0))
	a = m.M
	ne = Fn10436(m, nd)
	a = m.M
	a8 = ne
	goto r
b7:
	na = m.G27
	if gQ != na {
		goto aq
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	e4 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if a6 != e4 {
		goto cq
	}
	a7 = int32(uint32(a6) >> 3)
cr:
	if a7 == 0 {
		w = e1
		goto a
	}
	if a7 == 1 {
		goto cp
	}
	g0 = a7 << 2
	g1 = 8
	e6 = a7
	e7 = f + g0 + g1
	e8 = t + g0 + g1
cs:
	nb = *(*int32)(unsafe.Add(a, uint32(e7)))
	nc = *(*int32)(unsafe.Add(a, uint32(e8)))
	e9 = nb - nc
	if uint32(e6) < 2 {
		a9 = e9
		goto S
	}
	g2 = -4
	if e9 == 0 {
		e6 = e6 + -1
		e7 = e7 + g2
		e8 = e8 + g2
		goto cs
	}
	a9 = e9
	goto S
b8:
	if uint64(base.I64_reinterpret_f64(a1)<<1) < 18437736874454810624 {
		goto ct
	}
	if base.F64_lt(a1, float64(0)) == 0 {
		goto L
	}
	w = 1
	goto a
ct:
	gS = e2 & 3
	if base.F64_ge(a1, float64(0)) == 0 {
		goto cu
	}
	if 1 < uint32(gS) {
		goto L
	}
	if base.F64_lt(a1, float64(1.073741824e+09)) != 0 {
		w = 1
		goto a
	}
cv:
	e3 = 0
	H = m.Env.PyObject_RichCompare(m, f, t, e3)
	a = m.M
	if H == e3 {
		g6 = e3
		goto aJ
	}
	m5 = m.G26
	if H == m5 {
		goto aL
	}
	m6 = m.G14
	if H == m6 {
		goto aL
	}
	m7 = m.G5
	if H != m7 {
		goto cw
	}
aL:
	m8 = m.G26
	ch = base.B2i32(H == m8)
cx:
	gT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gT {
		a8 = ch
		goto r
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gU
	if gU != 0 {
		a8 = ch
		goto r
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	a8 = ch
	goto r
cu:
	if gS == 0 {
		w = 1
		goto a
	}
	if base.F64_gt(a1, float64(-1.073741824e+09)) != 0 {
		goto L
	}
	goto cv
cw:
	m9 = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	ch = m9
	goto cx
cq:
	gV = 3
	e5 = a6 & gV
	gW = e4 & gV
	if !(uint32(e5) <= uint32(gW)) {
		w = 1
		goto a
	}
	if !(uint32(gW) <= uint32(e5)) {
		w = 0
		goto a
	}
	gX = 3
	gY = int32(uint32(a6) >> (uint(gX) % 32))
	gZ = (gY - int32(uint32(e4)>>(uint(gX)%32))) * (1 - e5)
	if gZ != 0 {
		g5 = gZ
		goto aK
	}
	a7 = gY
	goto cr
cn:
	g4 = 0 - a9
	goto co
ca:
	if r == 0 {
		goto T
	}
	hc = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hc {
		goto T
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = hd
	if hd != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
T:
	nj = m.G26
	if e == nj {
		goto aM
	}
	nk = m.G14
	if e == nk {
		goto aM
	}
	nl = m.G5
	if e != nl {
		goto cy
	}
aM:
	nm = m.G26
	hg = base.B2i32(e == nm)
cz:
	if hg == 0 {
		N = e
		goto aE
	}
	hh = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hh {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = hh + 1
cA:
	hi = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = nn
	no = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = e
	d = m.Env.PyObject_VectorcallMethod(m, no, b+192, int32(-2147483646), int32(0))
	a = m.M
	hj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hj {
		goto aN
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hk
	if hk != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aN:
	if d != 0 {
		goto cB
	}
	hl = 598
	hm = cg
	hn = 0
cC:
	ho = 0
	lS = f
	lT = e
	lU = k
	lV = b
	lW = ho
	lX = l
	lY = hl
	lZ = o
	l4 = hm
	l5 = c
	l6 = hn
	l7 = ho
	goto at
cB:
	hp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hp {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = hp + 1
cD:
	hq = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = np
	nq = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = e
	g = m.Env.PyObject_VectorcallMethod(m, nq, b+192, int32(-2147483646), int32(0))
	a = m.M
	hr = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hr {
		goto aO
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hs
	if hs != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aO:
	if g != 0 {
		goto cE
	}
	cj = 0
	jz = f
	jA = d
	jB = k
	jC = l
	jD = 598
	jE = cj
	jF = cj
	jG = cj
	jH = cj
	goto aG
cy:
	he = 0
	hf = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if he <= hf {
		hg = hf
		goto cz
	}
	hl = 594
	hm = 0
	hn = he
	goto cC
cE:
	if l == 0 {
		goto U
	}
	ht = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ht {
		goto U
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hu
	if hu != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
U:
	if k == 0 {
		goto V
	}
	hv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hv {
		goto V
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hw
	if hw != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
V:
	hx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hx {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = hx + 1
cF:
	hy = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = nr
	ns = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = e
	h = m.Env.PyObject_VectorcallMethod(m, ns, b+192, int32(-2147483646), int32(0))
	a = m.M
	hz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hz {
		goto aP
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hA
	if hA != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aP:
	if h == 0 {
		ck = 0
		ak = e
		al = d
		am = g
		an = b
		ao = ck
		ap = 599
		aq = f
		ar = o
		as = ck
		at = c
		au = ck
		av = ck
		goto d
	}
	hB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hB {
		goto aQ
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hC
	if hC != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aQ:
	ba = 0
	p = Fn10429(m, d, ba, ba)
	a = m.M
	if p == 0 {
		bt = 601
		bu = ba
		goto g
	}
	hD = 1
	nt = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[148])))
	if p == hE {
		cm = hD
		goto W
	}
	nu = m.G5
	if p == nu {
		goto aR
	}
	nv = *(*int32)(unsafe.Add(a, uint32(p)+4))
	nw = m.G33
	if nv != nw {
		goto cG
	}
	nx = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if nx != 1 {
		goto aR
	}
	bb = *(*int32)(unsafe.Add(a, uint32(p)+16))
	fa = bb & 32
	hF = int32(uint32(bb)>>2) & 7
	if hF == 1 {
		goto cH
	}
	if hF != 2 {
		goto cI
	}
	if fa == 0 {
		goto cJ
	}
	if bb&64 != 0 {
		goto cK
	}
	hG = 28
cL:
	ny = int32(*(*uint16)(unsafe.Add(a, uint32(p+hG))))
	bc = ny
s:
	if bc == 36 {
		cm = hD
		goto W
	}
aR:
	cm = 0
W:
	hM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hM {
		goto aS
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hN
	if hN != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aS:
	if cm == 0 {
		goto cM
	}
	hO = 1
	if E&hO != 0 {
		f = h
		k = g
		l = d
		r = e
		E = hO
		goto b
	}
	cn = m.Env.PyLong_FromLong(m, int32(1))
	a = m.M
	if cn != 0 {
		goto cN
	}
	bt = 607
	bu = ba
	goto g
cG:
	hK = 0
	nG = m.Env.PyObject_RichCompare(m, p, hE, int32(2))
	a = m.M
	hL = Fn10436(m, nG)
	a = m.M
	if hK <= hL {
		cm = hL
		goto W
	}
	cl = 0
	lf = h
	lg = e
	lh = g
	li = d
	lj = p
	lk = 601
	ll = cl
	lm = cl
	ln = hK
	lo = cl
	lp = cl
	goto aD
cI:
	if fa == 0 {
		goto cO
	}
	if bb&64 != 0 {
		goto cP
	}
	hI = 28
cQ:
	hJ = p + hI
cR:
	nF = *(*int32)(unsafe.Add(a, uint32(hJ)))
	bc = nF
	goto s
cJ:
	nC = *(*int32)(unsafe.Add(a, uint32(p)+28))
	nD = int32(*(*uint16)(unsafe.Add(a, uint32(nC))))
	bc = nD
	goto s
cH:
	if fa == 0 {
		goto cS
	}
	if bb&64 != 0 {
		goto cT
	}
	hH = 28
cU:
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(p+hH))))
	bc = nz
	goto s
cK:
	hG = 20
	goto cL
cS:
	nA = *(*int32)(unsafe.Add(a, uint32(p)+28))
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(nA))))
	bc = nB
	goto s
cT:
	hH = 20
	goto cU
cO:
	nE = *(*int32)(unsafe.Add(a, uint32(p)+28))
	hJ = nE
	goto cR
cP:
	hI = 20
	goto cQ
t:
	goto cm
aT:
	ju = 0
	jv = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jv {
		f = h
		k = g
		l = d
		r = e
		E = ju
		goto b
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = jw
	if jw != 0 {
		f = h
		k = g
		l = d
		r = e
		E = ju
		goto b
	}
	cD = x
	goto t
aU:
	fo = 0
	dJ = h
	dK = e
	dL = g
	dM = b
	dN = d
	dO = fo
	dP = jo
	dQ = o
	dR = jp
	dS = c
	dT = jq
	dU = jr
	dV = js
	dW = jt
	dX = fo
	dY = fo
	goto av
cM:
	hV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hV {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = hV + 1
cV:
	hW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = hW
	nQ = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d
	Q = m.Env.PyObject_VectorcallMethod(m, nR, b+192, int32(-2147483647), hW)
	a = m.M
	hX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hX {
		goto aV
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hY
	if hY != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aV:
	if Q != 0 {
		goto cW
	}
	bt = 608
	bu = ba
	goto g
cN:
	hP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+56))
	if hQ == 0 {
		goto cX
	}
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+4))
	if hR != 0 {
		goto cY
	}
cX:
	nH = *(*int32)(unsafe.Add(a, uint32(hP)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = nH
	nI = m.G1
	nJ = m.G16
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	nL = m.Env.PyErr_Format(m, nK, nI+71830, b+128)
	a = m.M
cZ:
	jx = cn
	jy = 607
	goto aH
c0:
	x = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if x != 0 {
		goto c1
	}
	co = 0
	cG = h
	cH = fb
	cI = g
	cJ = d
	cK = cn
	cL = 607
	cM = co
	cN = co
	cO = co
	cP = co
	goto q
cY:
	nM = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[150])))
	fb = m.T0[hR].(func(*base.Module, int32, int32) int32)(m, d, nN)
	a = m.M
	if fb != 0 {
		goto c0
	}
	goto cZ
c1:
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = fb
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = cn
	hS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hS {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = hS + 1
c2:
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = g
	hT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if hT <= cp {
		goto aW
	}
	if cp <= hT>>1 {
		goto aW
	}
	hU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hU {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = hU + 1
c3:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cp + 1
	nO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(nO+cp<<2))) = x
	goto aT
aW:
	nP = m.Env.PyList_Append(m, c, x)
	a = m.M
	if nP != -1 {
		goto aT
	}
	cq = 0
	jo = 607
	jp = cq
	jq = cq
	jr = cq
	js = x
	jt = cq
	goto aU
cW:
	hZ = m.G1
	nS = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[151])))
	fc = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[152])))
	nT = *(*int32)(unsafe.Add(a, uint32(fc)+12))
	bd = m.Env.X_PyDict_GetItem_KnownHash(m, nS, fc, nT)
	a = m.M
	if bd == 0 {
		goto c4
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < h0 {
		I = bd
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = h0 + 1
	I = bd
aX:
	nX = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[153])))
	nY = *(*int32)(unsafe.Add(a, uint32(I)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(nY)+72))
	if h4 == 0 {
		goto c5
	}
	nZ = m.T0[h4].(func(*base.Module, int32, int32) int32)(m, I, h3)
	a = m.M
	Z = nZ
c6:
	if Z != 0 {
		goto c7
	}
	be = 0
	c1 = h
	c2 = e
	c3 = I
	c4 = g
	c5 = d
	c6 = be
	c7 = 608
	c8 = be
	c9 = be
	da = be
	db = Q
	dc = be
	goto p
aY:
	cC = 0
	jo = 608
	jp = cC
	jq = cC
	jr = cC
	js = Q
	jt = cC
	goto aU
c4:
	h1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h1 == 0 {
		goto c8
	}
	nU = m.G20
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	nW = m.Env.PyErr_GivenExceptionMatches(m, h1, nV)
	a = m.M
	if nW == 0 {
		goto aY
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c8:
	h2 = Fn10324(m, fc)
	a = m.M
	if h2 == 0 {
		goto aY
	}
	I = h2
	goto aX
c5:
	n0 = m.Env.PyObject_GetAttr(m, I, h3)
	a = m.M
	Z = n0
	goto c6
c7:
	h5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < h5 {
		goto aZ
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = h6
	if h6 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aZ:
	h7 = 0
	h8 = m.Env.PySequence_Contains(m, Z, Q)
	a = m.M
	if !(h7 <= h8) {
		h9 = 0
		fp = Z
		fq = h9
		fr = 608
		fs = Q
		ft = h7
		fu = h9
		goto R
	}
	ia = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ia {
		goto a0
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ib
	if ib != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
a0:
	ic = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ic {
		goto a1
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = id
	if id != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
a1:
	if h8 != 1 {
		goto c9
	}
	if E&1 == 0 {
		goto da
	}
	ie = m.G5
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	if ig < 1073741824 {
		fm = ig
		goto X
	}
	jh = ie
db:
	ji = g
	jj = jh
	jk = 0
dc:
	fn = 0
	eq = e
	er = d
	es = ji
	et = b
	eu = fn
	ev = h
	ew = jj
	ex = fn
	ey = c
	ez = fn
	eA = jk
	goto bM
a2:
	jl = 0
	jm = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jm {
		f = h
		k = g
		l = d
		r = e
		E = jl
		goto b
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = jn
	if jn != 0 {
		f = h
		k = g
		l = d
		r = e
		E = jl
		goto b
	}
	cD = A
	goto t
X:
	jg = m.G5
	*(*int32)(unsafe.Add(a, uint32(jg))) = fm + 1
	jh = jg
	goto db
a3:
	ji = fl
	jj = fl
	jk = 0
	goto dc
Y:
	oq = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[154])))
	or = *(*int32)(unsafe.Add(a, uint32(L)+4))
	i1 = *(*int32)(unsafe.Add(a, uint32(or)+72))
	if i1 == 0 {
		goto dd
	}
	os = m.T0[i1].(func(*base.Module, int32, int32) int32)(m, L, i0)
	a = m.M
	ab = os
de:
	ou = m.G5
	if ab != 0 {
		goto df
	}
	ac = 0
	bi = ou
	bj = J
	bk = ac
	bl = 613
	bm = ac
	bn = ac
	bo = ac
	bp = L
	bq = ac
	br = ac
	bs = ac
	goto h
Z:
	jx = cs
	jy = 619
	goto aH
a4:
	iX = 0
	iY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < iY {
		f = h
		k = g
		l = d
		r = e
		E = iX
		goto b
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = iZ
	if iZ != 0 {
		f = h
		k = g
		l = d
		r = e
		E = iX
		goto b
	}
	cD = y
	goto t
a5:
	iU = 0
	iV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < iV {
		f = h
		k = g
		l = d
		r = e
		E = iU
		goto b
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = iW
	if iW != 0 {
		f = h
		k = g
		l = d
		r = e
		E = iU
		goto b
	}
	cD = z
	goto t
dg:
	iS = m.G5
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	if 1073741824 <= iT {
		fl = iS
		goto a3
	}
	fm = iT
	goto X
dh:
	z = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if z != 0 {
		goto di
	}
	aa = 0
	dd = h
	de = e
	aJ = fi
	df = g
	dg = b
	dh = d
	di = aa
	dj = cv
	dk = 621
	dl = aa
	dm = o
	dn = aa
	do = c
	dp = aa
	dq = aa
	dr = aa
	ds = aa
	goto o
a6:
	cw = 0
	dZ = h
	d0 = e
	d1 = g
	d2 = b
	d3 = d
	d4 = iL
	d5 = iM
	d6 = o
	d7 = cw
	d8 = c
	d9 = cw
	ea = cw
	eb = cw
	ec = iN
	ed = iO
	goto au
c9:
	ol = m.G5
	if g == ol {
		goto dg
	}
	cv = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	if cv != 0 {
		goto dj
	}
	bt = 621
	bu = 0
	goto g
da:
	n1 = m.G5
	if g != n1 {
		goto dk
	}
	ih = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ih {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ih + 1
dl:
	ii = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ii
	n2 = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d
	J = m.Env.PyObject_VectorcallMethod(m, n3, b+192, int32(-2147483647), ii)
	a = m.M
	ij = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ij {
		goto a7
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ik
	if ik != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a7:
	n4 = m.G5
	if J != 0 {
		goto dm
	}
	cr = 0
	ak = e
	al = d
	am = n4
	an = b
	ao = cr
	ap = 613
	aq = h
	ar = o
	as = cr
	at = c
	au = cr
	av = cr
	goto d
dk:
	cs = m.Env.PyLong_FromLong(m, int32(1))
	a = m.M
	if cs != 0 {
		goto dn
	}
	bt = 619
	bu = 0
	goto g
dm:
	il = m.G1
	n5 = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[151])))
	fd = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[152])))
	n6 = *(*int32)(unsafe.Add(a, uint32(fd)+12))
	bf = m.Env.X_PyDict_GetItem_KnownHash(m, n5, fd, n6)
	a = m.M
	if bf == 0 {
		goto do
	}
	im = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < im {
		L = bf
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = im + 1
	L = bf
	goto Y
do:
	in = m.Env.PyErr_Occurred(m)
	a = m.M
	if in == 0 {
		goto a8
	}
	n7 = m.G20
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	n9 = m.G5
	oa = m.Env.PyErr_GivenExceptionMatches(m, in, n8)
	a = m.M
	if oa != 0 {
		goto dp
	}
	R = 0
	bi = n9
	bj = J
	bk = R
	bl = 613
	bm = R
	bn = R
	bo = R
	bp = R
	bq = R
	br = R
	bs = R
	goto h
a8:
	ob = m.G5
	io = Fn10324(m, fd)
	a = m.M
	if io != 0 {
		L = io
		goto Y
	}
	S = 0
	bi = ob
	bj = J
	bk = S
	bl = 613
	bm = S
	bn = S
	bo = S
	bp = S
	bq = S
	br = S
	bs = S
	goto h
dp:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a8
dn:
	ip = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[151])))
	fe = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[155])))
	od = *(*int32)(unsafe.Add(a, uint32(fe)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, oc, fe, od)
	a = m.M
	if bg == 0 {
		goto dq
	}
	iq = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < iq {
		K = bg
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = iq + 1
	K = bg
a9:
	oh = *(*int32)(unsafe.Add(a, uint32(K)+4))
	oi = m.G32
	if oh == oi {
		goto dr
	}
	bh = K
	aF = 0
	ix = -2147483647
	iy = b + 196
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aF
	fh = Fn10323(m, bh, iy, ix)
	a = m.M
	if aF == 0 {
		goto aa
	}
	iz = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < iz {
		goto aa
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = iA
	if iA != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aa:
	iB = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < iB {
		goto ba
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = iC
	if iC != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
ba:
	if fh == 0 {
		goto Z
	}
	y = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if y != 0 {
		goto dt
	}
	ct = 0
	cG = h
	cH = fh
	cI = g
	cJ = d
	cK = cs
	cL = 619
	cM = ct
	cN = ct
	cO = ct
	cP = ct
	goto q
dq:
	ir = m.Env.PyErr_Occurred(m)
	a = m.M
	if ir == 0 {
		goto du
	}
	oe = m.G20
	of = *(*int32)(unsafe.Add(a, uint32(oe)))
	og = m.Env.PyErr_GivenExceptionMatches(m, ir, of)
	a = m.M
	if og == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
du:
	is = Fn10324(m, fe)
	a = m.M
	if is == 0 {
		goto Z
	}
	K = is
	goto a9
dr:
	ff = *(*int32)(unsafe.Add(a, uint32(K)+8))
	fg = *(*int32)(unsafe.Add(a, uint32(K)+12))
	it = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < it {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(fg))) = it + 1
dv:
	iu = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < iu {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(ff))) = iu + 1
dw:
	iv = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < iv {
		goto bb
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = iw
	if iw != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bb:
	bh = ff
	aF = fg
	ix = 2
	iy = b + 192
	goto ds
dt:
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = cs
	iD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iD {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = iD + 1
dx:
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = fh
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = d
	iE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if iE <= cu {
		goto bc
	}
	if cu <= iE>>1 {
		goto bc
	}
	iF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < iF {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = iF + 1
dy:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cu + 1
	oj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(oj+cu<<2))) = y
	goto a4
bc:
	ok = m.Env.PyList_Append(m, c, y)
	a = m.M
	if ok != -1 {
		goto a4
	}
	iG = 0
	iL = iG
	iM = 619
	iN = iG
	iO = y
	goto a6
dj:
	iH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < iH {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = iH + 1
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = g
	om = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = q
	fi = m.Env.PyObject_VectorcallMethod(m, on, b+192, int32(-2147483646), int32(0))
	a = m.M
	iI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < iI {
		goto bd
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = iJ
	if iJ != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bd:
	if fi != 0 {
		goto dh
	}
	iK = 0
	iL = iK
	iM = 621
	iN = iK
	iO = cv
	goto a6
di:
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = cv
	iP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iP {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = iP + 1
dA:
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = fi
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = d
	iQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if iQ <= cx {
		goto be
	}
	if cx <= iQ>>1 {
		goto be
	}
	iR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < iR {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = iR + 1
dB:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cx + 1
	oo = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(oo+cx<<2))) = z
	goto a5
be:
	op = m.Env.PyList_Append(m, c, z)
	a = m.M
	if op != -1 {
		goto a5
	}
	cy = 0
	fp = z
	fq = cy
	fr = 621
	fs = cy
	ft = cy
	fu = cy
	goto R
dd:
	ot = m.Env.PyObject_GetAttr(m, L, i0)
	a = m.M
	ab = ot
	goto de
df:
	i2 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < i2 {
		goto bf
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = i3
	if i3 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bf:
	i4 = 0
	i5 = m.Env.PySequence_Contains(m, ab, J)
	a = m.M
	ov = m.G5
	if !(i4 <= i5) {
		fj = 0
		cG = h
		cH = ab
		cI = ov
		cJ = d
		cK = J
		cL = 613
		cM = fj
		cN = fj
		cO = i4
		cP = fj
		goto q
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < i6 {
		goto bg
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = i7
	if i7 != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bg:
	i8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < i8 {
		goto bh
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = i9
	if i9 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bh:
	if i5 != 1 {
		goto dC
	}
	ow = m.G5
	fk = m.Env.PyLong_FromLong(m, int32(1))
	a = m.M
	if fk != 0 {
		goto dD
	}
	cz = 0
	ak = e
	al = d
	am = ow
	an = b
	ao = cz
	ap = 614
	aq = h
	ar = o
	as = cz
	at = c
	au = cz
	av = cz
	goto d
dC:
	je = m.G5
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	if jf < 1073741824 {
		fm = jf
		goto X
	}
	fl = je
	goto a3
dD:
	ox = m.G5
	A = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if A == 0 {
		cA = 0
		jz = h
		jA = fk
		jB = ox
		jC = d
		jD = 614
		jE = cA
		jF = cA
		jG = cA
		jH = cA
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = fk
	ja = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ja {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ja + 1
dE:
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = d
	oy = m.G26
	jb = *(*int32)(unsafe.Add(a, uint32(oy)))
	if 1073741823 < jb {
		goto dF
	}
	oz = m.G26
	*(*int32)(unsafe.Add(a, uint32(oz))) = jb + 1
dF:
	oA = m.G26
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = oA
	jc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if jc <= cB {
		goto bi
	}
	if cB <= jc>>1 {
		goto bi
	}
	jd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jd {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = jd + 1
dG:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cB + 1
	oB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(oB+cB<<2))) = A
	goto a2
bi:
	oC = m.Env.PyList_Append(m, c, A)
	a = m.M
	oD = m.G5
	if oC != -1 {
		goto a2
	}
	T = 0
	bi = oD
	bj = A
	bk = T
	bl = 614
	bm = T
	bn = T
	bo = T
	bp = T
	bq = T
	br = T
	bs = T
	goto h
bj:
	lf = f
	lg = N
	lh = j
	li = s
	lj = c
	lk = le
	ll = P
	lm = O
	ln = i
	lo = 0
	lp = v
	goto aD
ci:
	oI = m.G5
	bv = 0
	ad = bv
	ae = k
	af = l
	fz = bv
	B = bv
	C = bv
	i = oI
	jO = bv
dH:
	oJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = *(*int32)(unsafe.Add(a, uint32(oJ+fz)))
	jP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < jP {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = jP + 1
dI:
	jQ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	oK = m.G13
	if jQ == oK {
		goto dJ
	}
	oL = m.G11
	if jQ != oL {
		goto dK
	}
	jR = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if jR != 3 {
		bw = jR
		goto bk
	}
	jS = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(jS)))
	jT = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < jT {
		fA = jS
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = jT + 1
	oM = *(*int32)(unsafe.Add(a, uint32(n)+12))
	fA = oM
dL:
	cR = *(*int32)(unsafe.Add(a, uint32(fA)+4))
	jU = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < jU {
		jV = fA
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = jU + 1
	oN = *(*int32)(unsafe.Add(a, uint32(n)+12))
	jV = oN
dM:
	fB = *(*int32)(unsafe.Add(a, uint32(jV)+8))
	jW = *(*int32)(unsafe.Add(a, uint32(fB)))
	if jW <= 1073741823 {
		j4 = cQ
		fE = fB
		j5 = cR
		j6 = jW
		goto bl
	}
	bx = cQ
	by = fB
	bz = cR
bm:
	j7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < j7 {
		v = bx
		j = by
		s = bz
		goto u
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = j8
	if j8 == 0 {
		ke = n
		kf = bx
		kg = by
		kh = bz
		goto bn
	}
	v = bx
	j = by
	s = bz
u:
	if ad == 0 {
		goto ab
	}
	ki = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ki {
		goto ab
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = kj
	if kj != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ab:
	if af == 0 {
		goto ac
	}
	kk = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < kk {
		goto ac
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = kl
	if kl != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ac:
	if ae == 0 {
		goto ad
	}
	km = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < km {
		goto ad
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = kn
	if kn != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ad:
	aH = m.Env.PyLong_FromLong(m, int32(1))
	a = m.M
	if aH != 0 {
		goto dN
	}
	U = 630
	V = i
	W = 0
	goto c
dO:
	pt = *(*int32)(unsafe.Add(a, uint32(c)))
	fM = pt
	k3 = v
	k4 = j
	k5 = s
	k6 = fJ
	k7 = fK
	k8 = fL
	goto cj
bn:
	m.Env.X_Py_Dealloc(m, ke)
	a = m.M
	v = kf
	j = kg
	s = kh
	goto u
dP:
	j9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < j9 {
		goto bo
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ka
	if ka != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bo:
	oV = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(oW)+112))
	bA = m.T0[cU].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if bA != 0 {
		goto dQ
	}
	kb = 0
	fO = oV + 29060
	fP = kb
	fQ = kb
	goto Q
bp:
	fR = 629
	fS = 0
	goto P
dK:
	u = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if u != 0 {
		goto dP
	}
	goto bp
bl:
	*(*int32)(unsafe.Add(a, uint32(fE))) = j6 + 1
	bx = j4
	by = fE
	bz = j5
	goto bm
dR:
	cS = *(*int32)(unsafe.Add(a, uint32(n)+16))
	j1 = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < j1 {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = j1 + 1
dS:
	cT = *(*int32)(unsafe.Add(a, uint32(n)+20))
	j2 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < j2 {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = j2 + 1
dT:
	fD = *(*int32)(unsafe.Add(a, uint32(n)+24))
	j3 = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741824 <= j3 {
		bx = cS
		by = fD
		bz = cT
		goto bm
	}
	j4 = cS
	fE = fD
	j5 = cT
	j6 = j3
	goto bl
bk:
	if bw < 4 {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 3
	oO = m.G1
	oP = m.G34
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	oR = m.Env.PyErr_Format(m, oQ, oO+106887, b+80)
	a = m.M
	goto bp
dJ:
	jX = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if jX == 3 {
		goto dR
	}
	bw = jX
	goto bk
dU:
	fC = 0
	jY = 629
	if bw < fC {
		fR = jY
		fS = fC
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bw
	jZ = m.G1
	if bw == 1 {
		goto dV
	}
	j0 = 29060
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = jZ + j0
	oS = m.G34
	oT = *(*int32)(unsafe.Add(a, uint32(oS)))
	oU = m.Env.PyErr_Format(m, oT, jZ+55889, b+96)
	a = m.M
	fR = jY
	fS = fC
	goto P
dV:
	j0 = 107423
	goto dW
dQ:
	oX = m.G1
	aG = m.T0[cU].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if aG == 0 {
		fO = oX + 107423
		fP = 0
		fQ = 1
		goto Q
	}
	oY = m.G1
	bB = m.T0[cU].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if bB == 0 {
		fO = oY + 29060
		fP = aG
		fQ = 2
		goto Q
	}
	oZ = m.T0[cU].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	o0 = Fn10438(m, oZ, 3)
	a = m.M
	if !(0 <= o0) {
		lB = aG
		lC = u
		lD = 629
		lE = bB
		goto ay
	}
	kc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < kc {
		v = bA
		j = bB
		s = aG
		goto u
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = kd
	if kd != 0 {
		v = bA
		j = bB
		s = aG
		goto u
	}
	ke = u
	kf = bA
	kg = bB
	kh = aG
	goto bn
dN:
	ko = 0
	kp = Fn10484(m, v, aH)
	a = m.M
	if !(ko <= kp) {
		lw = aH
		lx = 630
		ly = ko
		goto aA
	}
	kq = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < kq {
		goto bq
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = kr
	if kr != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bq:
	o1 = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[157])))
	if kp == 0 {
		goto dX
	}
	if ks == 0 {
		goto br
	}
	o2 = m.G5
	if i != o2 {
		goto br
	}
	fF = 0
	o3 = m.G12
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)))
	Fn10362(m, o4, fF, fF)
	a = m.M
	o5 = m.G5
	U = 631
	V = o5
	W = fF
	goto c
bs:
	k2 = jO + 1
	ps = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k2 < ps {
		ad = v
		ae = j
		af = s
		fz = fz + 4
		B = fJ
		C = fK
		i = fL
		jO = k2
		goto dH
	}
	goto dO
dX:
	if ks == 0 {
		goto bt
	}
	aI = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	if aI != 0 {
		goto dY
	}
	U = 634
	V = i
	W = 0
	goto c
br:
	kt = 0
	o6 = m.Env.PyObject_SetItem(m, i, s, j)
	a = m.M
	if kt <= o6 {
		fJ = B
		fK = C
		fL = i
		goto bs
	}
	U = 632
	V = i
	W = kt
	goto c
bt:
	ky = *(*int32)(unsafe.Add(a, uint32(j)+4))
	o9 = m.G13
	if ky == o9 {
		goto dZ
	}
	pa = m.G11
	if ky != pa {
		goto d0
	}
	kz = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if kz != 2 {
		bC = kz
		goto bu
	}
	kA = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(kA)))
	kB = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < kB {
		kC = kA
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = kB + 1
	pb = *(*int32)(unsafe.Add(a, uint32(j)+12))
	kC = pb
d1:
	cW = *(*int32)(unsafe.Add(a, uint32(kC)+4))
	kD = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < kD {
		O = cV
		P = cW
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = kD + 1
	O = cV
	P = cW
e:
	if C == 0 {
		goto ae
	}
	kN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < kN {
		goto ae
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = kO
	if kO != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ae:
	if B == 0 {
		goto af
	}
	kP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < kP {
		goto af
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = kQ
	if kQ != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
af:
	kR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < kR {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = kR + 1
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = s
	pm = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = q
	cZ = m.Env.PyObject_VectorcallMethod(m, pn, b+192, int32(-2147483644), int32(0))
	a = m.M
	kS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < kS {
		goto bv
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = kT
	if kT != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bv:
	if cZ != 0 {
		goto d3
	}
	le = 636
	goto bj
dY:
	ku = 0
	kv = Fn10484(m, v, aI)
	a = m.M
	if !(ku <= kv) {
		lw = aI
		lx = 634
		ly = ku
		goto aA
	}
	kw = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < kw {
		goto bw
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = kx
	if kx != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bw:
	if kv != 0 {
		goto bt
	}
	fG = 0
	o7 = m.G12
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)))
	Fn10362(m, o8, fG, fG)
	a = m.M
	U = 634
	V = i
	W = fG
	goto c
d4:
	pj = *(*int32)(unsafe.Add(a, uint32(D)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(pj)+112))
	ag = m.T0[fI].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	if ag != 0 {
		goto d5
	}
	lr = 0
	goto aB
bx:
	U = 635
	V = i
	W = 0
	goto c
d0:
	D = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if D != 0 {
		goto d4
	}
	goto bx
d6:
	cX = *(*int32)(unsafe.Add(a, uint32(j)+16))
	kI = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < kI {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = kI + 1
d7:
	cY = *(*int32)(unsafe.Add(a, uint32(j)+20))
	kJ = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < kJ {
		O = cX
		P = cY
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = kJ + 1
	O = cX
	P = cY
	goto e
bu:
	if bC < 3 {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	pc = m.G1
	pd = m.G34
	pe = *(*int32)(unsafe.Add(a, uint32(pd)))
	pf = m.Env.PyErr_Format(m, pe, pc+106887, b+32)
	a = m.M
	goto bx
dZ:
	kE = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if kE == 2 {
		goto d6
	}
	bC = kE
	goto bu
d8:
	fH = 0
	kF = 635
	if bC < fH {
		U = kF
		V = i
		W = fH
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bC
	kG = m.G1
	if bC == 1 {
		goto d9
	}
	kH = 29060
ea:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kG + kH
	pg = m.G34
	ph = *(*int32)(unsafe.Add(a, uint32(pg)))
	pi = m.Env.PyErr_Format(m, ph, kG+55889, b+48)
	a = m.M
	U = kF
	V = i
	W = fH
	goto c
d9:
	kH = 107423
	goto ea
d5:
	bD = m.T0[fI].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	if bD == 0 {
		lr = 1
		goto aB
	}
	kK = 0
	pk = m.T0[fI].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	pl = Fn10438(m, pk, 2)
	a = m.M
	if !(kK <= pl) {
		dd = f
		de = N
		aJ = ag
		df = j
		dg = b
		dh = s
		di = c
		dj = kK
		dk = 635
		dl = bD
		dm = o
		dn = B
		do = c
		dp = C
		dq = i
		dr = D
		ds = v
		goto o
	}
	kL = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < kL {
		O = ag
		P = bD
		goto e
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = kM
	if kM != 0 {
		O = ag
		P = bD
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	O = ag
	P = bD
	goto e
d3:
	kU = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < kU {
		goto by
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = kV
	if kV != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
by:
	kW = *(*int32)(unsafe.Add(a, uint32(q)+4))
	kX = *(*int32)(unsafe.Add(a, uint32(kW)+52))
	kY = *(*int32)(unsafe.Add(a, uint32(kW)+56))
	if kY == 0 {
		goto bz
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)+4))
	if kZ == 0 {
		goto bz
	}
	po = m.T0[kZ].(func(*base.Module, int32, int32) int32)(m, q, s)
	a = m.M
	c0 = po
bA:
	if c0 != 0 {
		goto eb
	}
	le = 637
	goto bj
bz:
	if kX == 0 {
		goto ec
	}
	pp = *(*int32)(unsafe.Add(a, uint32(kX)+12))
	if pp != 0 {
		pq = Fn10439(m, q, s)
		a = m.M
		c0 = pq
		goto bA
	}
ec:
	pr = Fn10440(m, q, s)
	a = m.M
	c0 = pr
	goto bA
eb:
	k0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < k0 {
		goto bB
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = k1
	if k1 != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bB:
	fJ = P
	fK = O
	fL = c0
	goto bs
ce:
	lv = 107423
	goto cf
}
