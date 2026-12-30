//go:build !arm64 && !amd64

package p43

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p42"
	"unsafe"
)

func Fn398(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	e = m.G5
	if c != 0 {
		a = c
	} else {
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn421(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	Fn277(m, kK+22437, H, kK+2009)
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
	fd = 29034
da:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fc + fd
	mk = m.G34
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	mm = m.Env.PyErr_Format(m, ml, fc+55203, b+32)
	a = m.M
	aT = cI
	aU = bB
	aV = 0
	goto e
db:
	eZ = 0
	md = m.T0[cH].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	me = Fn408(m, md, 2)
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
	l7 = m.Env.PyErr_Format(m, lZ, lX+106052, b)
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
	eL = 29034
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eK + eL
	l8 = m.G34
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	ma = m.Env.PyErr_Format(m, l9, eK+55203, b+16)
	a = m.M
	aT = cD
	aU = eJ
	aV = 0
	goto e
dg:
	eL = 106588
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
	fd = 106588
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
	mJ = Fn411(m, ao, W)
	a = m.M
	cW = mJ
aX:
	if cW == 0 {
		X = bE
		goto k
	}
Q:
	gd = m.G1
	Fn277(m, gd+22437, 119, gd+2009)
	a = m.M
	Fn422(m, a7, b+108, b+100, b+104)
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
	Fn422(m, a9, b+96, b+92, b+88)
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
func Fn1284(m *base.Module, l0 int32) int32 {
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
	Fn1190(m, lX+18174, j, lX+2429)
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
	A = Fn1187(m, pW)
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
	eT = Fn1247(m, ar, bb)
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
		mU = Fn1272(m, O, X)
		a = m.M
		Y = mU
		goto aB
	}
cx:
	mV = Fn1273(m, O, X)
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
	Fn1176(m, l0)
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
	Fn1176(m, l0)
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
	as = Fn1187(m, m7)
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
	dp = Fn1197(m, bM, fE, fF)
	a = m.M
	Fn1176(m, do)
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
		ns = Fn1272(m, P, Z)
		a = m.M
		v = ns
		goto aN
	}
c5:
	nt = Fn1273(m, P, Z)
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
	ga = Fn1249(m, nH)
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
	aD = Fn1256(m, aC, nR, gm, gm)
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
	gE = Fn1260(m, U, bd)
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
	gT = Fn1260(m, at, be)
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
	cY = Fn1248(m, y, bf, hB)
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
		ok = Fn1272(m, Q, aa)
		a = m.M
		w = ok
		goto a5
	}
dX:
	ol = Fn1273(m, Q, aa)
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
	hj = Fn1249(m, oz)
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
	aG = Fn1256(m, aF, oH, hs, hs)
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
	z = Fn1261(m, au, aH)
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
	h0 = Fn1249(m, o7)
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
	av = Fn1187(m, pn)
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
	c4 = Fn1197(m, bX, im, in)
	a = m.M
	Fn1176(m, dA)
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
	dC = Fn1232(m, c, dB, dB)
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
	aJ = Fn1261(m, aw, aI)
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
	aM = Fn1256(m, aL, pQ, iQ, iQ)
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
	bi = Fn1197(m, b1, jd, je)
	a = m.M
	Fn1176(m, dL)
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
	dR = Fn1197(m, b4, jN, jO)
	a = m.M
	Fn1176(m, dQ)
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
	kd = Fn1196(m, d8)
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
	c6 = Fn1197(m, b8, kp, kq)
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
	eb = Fn1232(m, c, c7, c7)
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
	kQ = Fn1260(m, ae, bp)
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
		qV = Fn1272(m, S, af)
		a = m.M
		x = qV
		goto bG
	}
fF:
	qW = Fn1273(m, S, af)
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
	lo = Fn1249(m, ra)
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
func Fn2773(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var jF, b, a1, jG, cy, cz, dR, cA, dS, cB, dT, cC, dU, cD, dV, cE int32
	var dW, cF, dX, cG, dY, cH, jH, jI, jJ, jK, cI, dZ, jL, jM, d0, jN int32
	var jO, jP, jQ, d1, jR, jS, d2, jT, bG, d3, a2, d4, jU, d5, jV, d6 int32
	var a3, jW, cJ, jX, cK, jY, cL, d7, cM, d8, cN, d9, cO, ea, cP, eb int32
	var cQ, ec, cR, ed, cS, ee, jZ, j0, cT, ef, j1, j2, eg, j3, j4, j5 int32
	var j6, eh, j7, j8, ei, j9, bH, ej, cU, ek, ka, el, kb, em, a4, kc int32
	var en, eo, kd, ke, kf, P, B, Q, a5, q, C, c, s, ep, kg, kh int32
	var ki, kj, kk, kl, eq, er, es, R, et, eu, ev, ew, ex, e, ey, ez int32
	var eA, cV, km, kn, w, eB, eC, ko, a6, kp, kq, cW, kr, ks, kt, eD int32
	var G, eE, ku, kv, kw, kx, ky, cX, eF, eG, eH, kz, a7, eI, eJ, kA int32
	var cY, eK, kB, kC, eL, kD, kE, eM, eN, eO, eP, f, eQ, kF, S, eR int32
	var kG, kH, D, eS, eT, eU, eV, eW, bI, kI, kJ, kK, kL, eX, eY, eZ int32
	var e0, e1, kM, kN, kO, kP, e2, e3, kQ, cZ, e4, kR, kS, a8, e5, e6 int32
	var e7, kT, T, e8, kU, kV, x, e9, fa, fb, fc, fd, bJ, fe, kW, kX int32
	var ff, fg, fh, fi, fj, bK, bL, bM, bN, bO, bP, kY, fk, fl, kZ, c0 int32
	var bQ, bR, bS, fm, g, bT, a9, fn, c1, j, k, l, d, z, k0, k1 int32
	var fo, k2, c2, fp, c3, fq, c4, fr, c5, fs, ft, k3, k4, k5, fu, fv int32
	var n, av, fw, k6, k7, fx, fy, bU, fz, k8, fA, c6, fB, fC, ba, k9 int32
	var la, lb, lc, fD, fE, fF, ld, le, lf, bV, fG, c7, fH, fI, fJ, c8 int32
	var bb, bc, fK, fL, y, fM, fN, lg, c9, U, bd, lh, li, fO, fP, fQ int32
	var fR, fS, h, o, fT, fU, fV, fW, lj, da, fX, lk, ll, H, fY, fZ int32
	var f0, f1, lm, ln, V, f2, f3, f4, f5, lo, lp, aw, f6, f7, f8, f9 int32
	var ga, gb, gc, gd, ge, lq, bW, lr, E, gf, gg, ls, lt, lu, gh, I int32
	var lv, lw, db, dc, gi, gj, gk, gl, be, gm, ax, gn, bX, gp, gq, gr int32
	var gs, gt, gu, gv, gw, lx, ly, lz, gx, J, lA, lB, dd, de, gy, gz int32
	var gA, gB, bf, gC, ay, gD, bY, gE, gF, gG, gH, gI, gJ, gK, i, lC int32
	var lD, lE, lF, gL, gM, gN, gO, gP, gQ, lG, df, lH, bg, gR, gS, lI int32
	var lJ, lK, gT, K, lL, gU, lM, gV, lN, lO, F, gW, gX, W, gY, gZ int32
	var g0, lP, g1, lQ, lR, dg, dh, g2, g3, g4, g5, az, g6, g7, bh, bZ int32
	var g8, g9, ha, hb, hc, hd, he, hf, hg, hh, di, hi, hj, hk, hl, hm int32
	var lS, hn, ho, lT, lU, lV, hp, hq, hr, hs, ht, hu, hv, X, bi, bj int32
	var bk, bl, bm, bn, bo, hw, hx, hy, lW, hz, lX, dj, lY, bp, hA, hB int32
	var lZ, l4, l5, hC, L, l6, l7, dk, dl, hD, hE, hF, hG, bq, aA, hH int32
	var hI, b0, hJ, hK, hL, hM, hN, hO, Y, l8, dm, l9, br, hP, hQ, ma int32
	var mb, mc, hR, N, md, hS, me, hT, mf, mg, A, bs, hU, hV, hW, mh int32
	var dn, mi, bt, hX, hY, mj, mk, ml, hZ, O, mm, mn, do, dp, h0, h1 int32
	var h2, h3, aB, h4, bu, h5, dq, h6, h7, h8, h9, aC, b1, ia, ib, mo int32
	var mp, dr, ds, ic, id, ie, ig, bv, aD, ih, ii, b2, ij, ik, il, im int32
	var in, io, ip, iq, aE, dt, du, dv, dw, dx, b3, ir, dy, t, p, u int32
	var v, is, mq, mr, aF, it, iu, iv, iw, ix, ms, mt, mu, mv, iy, iz int32
	var iA, mw, mx, b4, iB, iC, iD, iE, my, mz, iF, iG, iH, dz, dA, dB int32
	var dC, dD, dE, dF, dG, dH, iI, dI, dJ, dK, dL, dM, dN, dO, dP, b5 int32
	var iJ, iK, aG, aH, aI, aJ, aK, aL, aM, aN, iL, iM, Z, aa, ab, ac int32
	var ad, ae, af, bw, bx, by, bz, bA, bB, bC, iN, iO, ag, ah, ai, aj int32
	var ak, al, am, an, aO, aP, aQ, aR, aS, aT, aU, aV, iP, iQ, b6, b7 int32
	var b8, b9, ca, cb, cc, iR, cd, ce, cf, iS, iT, iU, iV, iW, ao, ap int32
	var aq, ar, as, at, au, iX, bD, aW, aX, r, aY, aZ, a0, iY, iZ, i0 int32
	var i1, i2, i3, i4, i5, i6, i7, cg, i8, i9, ch, ja, jb, ci, jc, jd int32
	var cj, je, jf, ck, jg, jh, cl, ji, jj, cm, jk, jl, cn, jm, jn, dQ int32
	var co, mA, mB, mC, cp, jo, jp, cq, jq, jr, cr, js, jt, cs, ju, jv int32
	var ct, jw, jx, cu, jy, jz, cv, jA, jB, cw, jC, jD, jE, bE, bF int32
	var cx, mD, mE, mF, mG int64
	_, _, _, _, _, _ = kc, kf, lc, lf, lV, mC
	jF = m.G0
	b = jF - 192
	m.G0 = b
	cx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cx
	a1 = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = jG
	mD = *(*int64)(unsafe.Add(a, uint32(a1)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(a1)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(a1)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(a1)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = mG
	if l3 == 0 {
		goto ah
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cy < 0 {
		goto u
	}
	if cy == 0 {
		goto ah
	}
	switch l2 {
	case 0:
		goto ai
	case 1:
		goto aj
	case 2:
		goto ak
	case 3:
		goto al
	case 4:
		goto am
	case 5:
		goto an
	case 6:
		goto ao
	case 7:
		goto ap
	case 8:
		goto bF
	default:
	}
bG:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	a4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a4 + 51682
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a4 + 29034
	kc = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto bH
	}
	en = a4 + 7696
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = en
	if l2 < 3 {
		goto bJ
	}
	eo = 8
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eo
	kd = m.G16
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	kf = m.Env.PyErr_Format(m, ke, a4+105968, b)
	a = m.M
i:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if cq == 0 {
		goto v
	}
	jq = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < jq {
		goto v
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = jr
	if jr != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
v:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cr == 0 {
		goto w
	}
	js = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < js {
		goto w
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = jt
	if jt != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
w:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if cs == 0 {
		goto x
	}
	ju = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < ju {
		goto x
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = jv
	if jv != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
x:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if ct == 0 {
		goto y
	}
	jw = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < jw {
		goto y
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = jx
	if jx != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
y:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if cu == 0 {
		goto z
	}
	jy = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < jy {
		goto z
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = jz
	if jz != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
z:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if cv == 0 {
		goto A
	}
	jA = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < jA {
		goto A
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = jB
	if jB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
A:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if cw == 0 {
		goto B
	}
	jC = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < jC {
		goto B
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = jD
	if jD != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
B:
	jE = m.G1
	Fn2583(m, jE+51660, 745, jE+2886)
	a = m.M
	bE = 0
	bF = b
j:
	m.G0 = bF + 192
	return bE
u:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if cp == 0 {
		goto i
	}
	jo = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < jo {
		goto i
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = jp
	if jp != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
	goto i
C:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = dQ
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	co = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = co + 51682
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = co + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = co + 29034
	mA = m.G16
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	mC = m.Env.PyErr_Format(m, mB, co+105968, b+80)
	a = m.M
	goto u
a:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+180))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	q = *(*int32)(unsafe.Add(a, uint32(b)+172))
	C = *(*int32)(unsafe.Add(a, uint32(b)+164))
	c = *(*int32)(unsafe.Add(a, uint32(b)+160))
	s = *(*int32)(unsafe.Add(a, uint32(b)+168))
	ep = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ep {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ep + 1
bL:
	kg = *(*int32)(unsafe.Add(a, uint32(s)+4))
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(kg)+87)))
	if kh&4 == 0 {
		goto bM
	}
	e = s
k:
	ey = 0
	ez = m.Env.PySequence_Contains(m, c, q)
	a = m.M
	if ez < ey {
		iR = ey
		goto aq
	}
	if ez != 0 {
		goto ar
	}
	eA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eA {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = eA + 1
bN:
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cV
	km = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = q
	w = m.Env.PyObject_VectorcallMethod(m, kn, b+112, int32(-2147483647), cV)
	a = m.M
	eB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eB {
		goto as
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eC
	if eC != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
as:
	if w == 0 {
		iR = cV
		goto aq
	}
	ko = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[57])))
	kp = m.G5
	if a6 != kp {
		goto bO
	}
	kq = m.G5
	if w != kq {
		goto l
	}
	a7 = 1
m:
	eI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eI {
		goto at
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eJ
	if eJ != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
at:
	if a7 == 0 {
		goto ar
	}
	kA = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[58])))
	eK = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < eK {
		f = cY
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = eK + 1
	kB = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[58])))
	f = kC
au:
	eQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eQ {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eQ + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	kF = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[59])))
	if S == 0 {
		eW = c
		goto bQ
	}
	eR = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eR {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = eR + 1
bR:
	kG = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[60])))
	D = m.Env.PyObject_VectorcallMethod(m, kH, b+112, int32(-2147483646), S)
	a = m.M
	eS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eS {
		goto av
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eT
	if eT != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
av:
	eU = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eU {
		goto aw
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eV
	if eV != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aw:
	if D != 0 {
		goto bS
	}
	eW = 0
bQ:
	bI = 0
	dB = bI
	dC = bI
	dD = bI
	dE = eW
	dF = 770
	dG = f
	dH = bI
bT:
	if dE != 0 {
		goto bU
	}
	ag = dB
	ah = b
	ai = dC
	aj = dD
	ak = e
	al = dF
	am = dH
	an = dG
e:
	if ai == 0 {
		b6 = ag
		b7 = ah
		b8 = aj
		b9 = ak
		ca = al
		cb = am
		cc = an
		goto D
	}
	aO = ag
	aP = ah
	aQ = ai
	aR = aj
	aS = ak
	aT = al
	aU = am
	aV = an
E:
	iP = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < iP {
		b6 = aO
		b7 = aP
		b8 = aR
		b9 = aS
		ca = aT
		cb = aU
		cc = aV
		goto D
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = iQ
	if iQ != 0 {
		b6 = aO
		b7 = aP
		b8 = aR
		b9 = aS
		ca = aT
		cb = aU
		cc = aV
		goto D
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	b6 = aO
	b7 = aP
	b8 = aR
	b9 = aS
	ca = aT
	cb = aU
	cc = aV
D:
	ao = b9
	ap = b6
	aq = b7
	ar = cc
	as = b8
	at = ca
	au = cb
b:
	iX = m.G1
	Fn2583(m, iX+51660, at, iX+2886)
	a = m.M
	bD = ao
	aW = 0
	aX = ap
	r = aq
	aY = ar
	aZ = as
	a0 = au
ax:
	if aY == 0 {
		goto F
	}
	iY = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < iY {
		goto F
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = iZ
	if iZ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
F:
	if aZ == 0 {
		goto G
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < i0 {
		goto G
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = i1
	if i1 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
G:
	if a0 == 0 {
		goto H
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < i2 {
		goto H
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = i3
	if i3 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
H:
	if aX == 0 {
		goto I
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < i4 {
		goto I
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = i5
	if i5 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
I:
	i6 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < i6 {
		goto ay
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = i7
	if i7 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
ay:
	cg = *(*int32)(unsafe.Add(a, uint32(r)+160))
	if cg == 0 {
		goto J
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < i8 {
		goto J
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = i9
	if i9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
J:
	ch = *(*int32)(unsafe.Add(a, uint32(r)+164))
	if ch == 0 {
		goto K
	}
	ja = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < ja {
		goto K
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = jb
	if jb != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
K:
	ci = *(*int32)(unsafe.Add(a, uint32(r)+168))
	if ci == 0 {
		goto L
	}
	jc = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < jc {
		goto L
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = jd
	if jd != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
L:
	cj = *(*int32)(unsafe.Add(a, uint32(r)+172))
	if cj == 0 {
		goto M
	}
	je = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < je {
		goto M
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = jf
	if jf != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
M:
	ck = *(*int32)(unsafe.Add(a, uint32(r)+176))
	if ck == 0 {
		goto N
	}
	jg = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < jg {
		goto N
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = jh
	if jh != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
N:
	cl = *(*int32)(unsafe.Add(a, uint32(r)+180))
	if cl == 0 {
		goto O
	}
	ji = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < ji {
		goto O
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = jj
	if jj != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
O:
	cm = *(*int32)(unsafe.Add(a, uint32(r)+184))
	if cm == 0 {
		goto P
	}
	jk = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < jk {
		goto P
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = jl
	if jl != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
P:
	cn = *(*int32)(unsafe.Add(a, uint32(r)+188))
	if cn == 0 {
		bE = aW
		bF = r
		goto j
	}
	jm = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < jm {
		bE = aW
		bF = r
		goto j
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = jn
	if jn != 0 {
		bE = aW
		bF = r
		goto j
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
	bE = aW
	bF = r
	goto j
ah:
	switch l2 + -3 {
	case 0:
		goto az
	case 1:
		goto aA
	case 2:
		goto aB
	case 3:
		goto aC
	case 4:
		goto aD
	case 5:
		goto bV
	default:
		goto bG
	}
ai:
	cH = 0
	jH = m.G1
	jI = Fn2685(m, l3, l1+l2<<2, b+112, cH, b+160, l2, cy, jH+51682, cH)
	a = m.M
	if jI < cH {
		goto u
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if jJ != 0 {
		goto bW
	}
	jK = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[61])))
	dZ = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < dZ {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = dZ + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cI
bW:
	jL = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if jL != 0 {
		goto bY
	}
	jM = m.G26
	d0 = *(*int32)(unsafe.Add(a, uint32(jM)))
	if 1073741823 < d0 {
		goto bZ
	}
	jN = m.G26
	*(*int32)(unsafe.Add(a, uint32(jN))) = d0 + 1
bZ:
	jO = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = jO
bY:
	jP = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if jP != 0 {
		goto b0
	}
	jQ = m.G5
	d1 = *(*int32)(unsafe.Add(a, uint32(jQ)))
	if 1073741823 < d1 {
		goto b1
	}
	jR = m.G5
	*(*int32)(unsafe.Add(a, uint32(jR))) = d1 + 1
b1:
	jS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = jS
b0:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if d2 != 0 {
		a2 = d2
		goto b2
	}
	jT = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[62])))
	d3 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < d3 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = d3 + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bG
	a2 = bG
b2:
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if d4 != 0 {
		a3 = d4
		goto b4
	}
	jU = m.G14
	d5 = *(*int32)(unsafe.Add(a, uint32(jU)))
	if 1073741823 < d5 {
		goto b5
	}
	jV = m.G14
	*(*int32)(unsafe.Add(a, uint32(jV))) = d5 + 1
b5:
	d6 = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d6
	a3 = d6
b4:
	if 2 < uint32(l2) {
		P = a2
		B = a3
		goto a
	}
	jW = *(*int32)(unsafe.Add(a, uint32(b+160+l2<<2)))
	if jW != 0 {
		goto b6
	}
	dQ = l2
	goto C
aj:
	cG = *(*int32)(unsafe.Add(a, uint32(l1)))
	dY = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < dY {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = dY + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cG
	goto ai
ak:
	cF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < dX {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = dX + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cF
	goto aj
al:
	cE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dW = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < dW {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = dW + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cE
	goto ak
am:
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dV = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < dV {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = dV + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cD
	goto al
an:
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dU = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < dU {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = dU + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cC
	goto am
ao:
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	dT = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < dT {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = dT + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cB
	goto an
ap:
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	dS = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < dS {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = dS + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cA
	goto ao
bF:
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	dR = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < dR {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = dR + 1
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cz
	goto ap
b6:
	cJ = l2 + 1
	if cJ == 3 {
		P = a2
		B = a3
		goto a
	}
	jX = *(*int32)(unsafe.Add(a, uint32(b+160+cJ<<2)))
	if jX == 0 {
		dQ = cJ
		goto C
	}
	cK = l2 + 2
	if cK == 3 {
		P = a2
		B = a3
		goto a
	}
	jY = *(*int32)(unsafe.Add(a, uint32(b+160+cK<<2)))
	if jY == 0 {
		dQ = cK
		goto C
	}
	P = a2
	B = a3
	goto a
az:
	cQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ec = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < ec {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = ec + 1
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < ed {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = ed + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(l1)))
	ee = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < ee {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = ee + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cS
	jZ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if jZ != 0 {
		goto ci
	}
	j0 = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[61])))
	ef = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < ef {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = ef + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cT
ci:
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if j1 != 0 {
		goto ck
	}
	j2 = m.G26
	eg = *(*int32)(unsafe.Add(a, uint32(j2)))
	if 1073741823 < eg {
		goto cl
	}
	j3 = m.G26
	*(*int32)(unsafe.Add(a, uint32(j3))) = eg + 1
cl:
	j4 = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = j4
ck:
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if j5 != 0 {
		goto cm
	}
	j6 = m.G5
	eh = *(*int32)(unsafe.Add(a, uint32(j6)))
	if 1073741823 < eh {
		goto cn
	}
	j7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(j7))) = eh + 1
cn:
	j8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = j8
cm:
	ei = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if ei != 0 {
		cU = ei
		goto co
	}
	j9 = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[62])))
	ej = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < ej {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = ej + 1
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bH
	cU = bH
co:
	ek = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if ek != 0 {
		P = cU
		B = ek
		goto a
	}
	ka = m.G14
	el = *(*int32)(unsafe.Add(a, uint32(ka)))
	if 1073741823 < el {
		goto cq
	}
	kb = m.G14
	*(*int32)(unsafe.Add(a, uint32(kb))) = el + 1
cq:
	em = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = em
	P = cU
	B = em
	goto a
aA:
	cP = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < eb {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = eb + 1
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cP
	goto az
aB:
	cO = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ea = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < ea {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = ea + 1
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cO
	goto aA
aC:
	cN = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	d9 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < d9 {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = d9 + 1
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cN
	goto aB
aD:
	cM = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	d8 = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < d8 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = d8 + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cM
	goto aC
bV:
	cL = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	d7 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < d7 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = d7 + 1
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cL
	goto aD
bH:
	en = a4 + 8377
	goto bI
bJ:
	eo = 3
	goto bK
aE:
	iW = 0
	ao = iS
	ap = iW
	aq = b
	ar = iT
	as = iU
	at = iV
	au = iW
	goto b
n:
	iS = cd
	iT = ce
	iU = 0
	iV = cf
	goto aE
bM:
	ki = m.G26
	if Q == ki {
		goto aF
	}
	kj = m.G14
	if Q == kj {
		goto aF
	}
	kk = m.G5
	if Q != kk {
		goto cw
	}
aF:
	kl = m.G26
	es = base.B2i32(Q == kl)
cx:
	if es != 0 {
		goto cy
	}
	e = s
	goto k
cw:
	eq = 0
	er = m.Env.PyObject_IsTrue(m, Q)
	a = m.M
	if eq <= er {
		es = er
		goto cx
	}
	cd = s
	ce = eq
	cf = 763
	goto n
cy:
	R = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if R == 0 {
		cd = s
		ce = 0
		cf = 764
		goto n
	}
	et = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < et {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = et + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = Q
	eu = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eu {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = eu + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = P
	ev = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ev {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ev + 1
cB:
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = s
	ew = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ew {
		e = R
		goto k
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ex
	if ex != 0 {
		e = R
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	e = R
	goto k
aq:
	cd = e
	ce = iR
	cf = 766
	goto n
Q:
	iN = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < iN {
		ag = bx
		ah = b
		ai = by
		aj = bz
		ak = e
		al = bA
		am = bB
		an = bC
		goto e
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = iO
	if iO != 0 {
		ag = bx
		ah = b
		ai = by
		aj = bz
		ak = e
		al = bA
		am = bB
		an = bC
		goto e
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	ag = bx
	ah = b
	ai = by
	aj = bz
	ak = e
	al = bA
	am = bB
	an = bC
	goto e
c:
	if Z == 0 {
		ag = aa
		ah = b
		ai = ab
		aj = ac
		ak = e
		al = ad
		am = ae
		an = af
		goto e
	}
	bw = Z
	bx = aa
	by = ab
	bz = ac
	bA = ad
	bB = ae
	bC = af
	goto Q
o:
	iL = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < iL {
		Z = aG
		aa = aH
		ab = aI
		ac = aJ
		ad = aK
		ae = aL
		af = aM
		goto c
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = iM
	if iM != 0 {
		Z = aG
		aa = aH
		ab = aI
		ac = aJ
		ad = aK
		ae = aL
		af = aM
		goto c
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	Z = aG
	aa = aH
	ab = aI
	ac = aJ
	ad = aK
	ae = aL
	af = aM
	goto c
aG:
	iJ = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < iJ {
		goto aH
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = iK
	if iK != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
aH:
	if dP == 0 {
		Z = dI
		aa = dJ
		ab = dK
		ac = dL
		ad = dM
		ae = dN
		af = dO
		goto c
	}
	aG = dI
	aH = dJ
	aI = dK
	aJ = dL
	aK = dM
	aL = dN
	aM = dO
	aN = dP
	goto o
R:
	iS = e
	iT = f
	iU = dz
	iV = dA
	goto aE
S:
	dz = 0
	dA = 772
	goto R
d:
	is = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < is {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = is + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
	mq = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	aF = m.Env.PyObject_VectorcallMethod(m, mr, b+112, int32(-2147483646), int32(0))
	a = m.M
	it = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < it {
		goto aI
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = iu
	if iu != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aI:
	if aF != 0 {
		goto cD
	}
	ao = e
	ap = t
	aq = b
	ar = p
	as = u
	at = 789
	au = v
	goto b
aJ:
	dy = 0
	t = dy
	p = ir
	u = dy
	v = dy
	goto d
T:
	dz = 0
	dA = 774
	goto R
U:
	b3 = 0
	bw = A
	bx = b3
	by = b3
	bz = b3
	bA = 775
	bB = b3
	bC = f
	goto Q
V:
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
	t = dt
	p = du
	u = dv
	v = dx
	goto d
aK:
	lW = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[64])))
	if hy != 0 {
		goto cE
	}
	lX = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[65])))
	lY = *(*int32)(unsafe.Add(a, uint32(dj)+12))
	bp = m.Env.X_PyDict_GetItem_KnownHash(m, hz, dj, lY)
	a = m.M
	if bp == 0 {
		goto cF
	}
	hA = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < hA {
		L = bp
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = hA + 1
	L = bp
aL:
	l6 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	l7 = m.G32
	if l6 == l7 {
		goto cG
	}
	bq = L
	aA = 0
	hH = -2147483645
	hI = b + 112 | 4
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aA
	b0 = Fn2575(m, bq, hI, hH)
	a = m.M
	if aA == 0 {
		goto W
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < hJ {
		goto W
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = hK
	if hK != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
W:
	hL = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < hL {
		goto aM
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = hM
	if hM != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
aM:
	if b0 == 0 {
		goto S
	}
	hN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hN {
		ir = b0
		goto aJ
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hO
	Y = 0
	if hO == Y {
		dt = Y
		du = b0
		dv = Y
		dw = f
		dx = Y
		goto V
	}
	t = Y
	p = b0
	u = Y
	v = Y
	goto d
f:
	hw = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hw {
		goto aN
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hx
	if hx != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aN:
	dB = bi
	dC = bk
	dD = bl
	dE = bm
	dF = bn
	dG = bj
	dH = bo
	goto bT
aO:
	X = hp
	bi = hq
	bj = hr
	bk = hu
	bl = hs
	bm = 0
	bn = ht
	bo = hv
	goto f
p:
	fn = b + 112 | 4
	c1 = 0
	j = c1
	k = c1
	l = c1
	d = a8
	z = bT
g:
	if a9 != 0 {
		goto cI
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	k1 = m.G11
	fo = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if k0 != k1 {
		goto cJ
	}
	if fo <= z {
		goto q
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(k2+z<<2)))
	fp = *(*int32)(unsafe.Add(a, uint32(c2)))
	if fp < 1073741824 {
		c4 = c2
		fr = fp
		goto aP
	}
	c5 = c2
aQ:
	n = c5
	av = z + 1
cK:
	fw = *(*int32)(unsafe.Add(a, uint32(n)+4))
	k6 = m.G13
	if fw == k6 {
		goto cL
	}
	k7 = m.G11
	if fw != k7 {
		goto cM
	}
	fx = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if fx != 2 {
		ba = fx
		goto aR
	}
	fy = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(fy)))
	fz = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < fz {
		fA = fy
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = fz + 1
	k8 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	fA = k8
cN:
	c6 = *(*int32)(unsafe.Add(a, uint32(fA)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(c6)))
	if fB <= 1073741823 {
		fI = bU
		fJ = fB
		c8 = c6
		goto aS
	}
	bb = bU
	bc = c6
aT:
	fK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fK {
		h = bb
		o = bc
		goto r
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fL
	if fL == 0 {
		fQ = n
		fR = bb
		fS = bc
		goto aU
	}
	h = bb
	o = bc
r:
	if k == 0 {
		goto X
	}
	fT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fT {
		goto X
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fU
	if fU != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
X:
	if l == 0 {
		goto Y
	}
	fV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fV {
		goto Y
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fW
	if fW != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Y:
	lj = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[62])))
	fX = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < fX {
		H = da
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = fX + 1
	lk = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[62])))
	H = ll
cO:
	if j == 0 {
		goto Z
	}
	fY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fY {
		goto Z
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fZ
	if fZ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Z:
	f0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < f0 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = f0 + 1
cP:
	f1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f1
	lm = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	V = m.Env.PyObject_VectorcallMethod(m, ln, b+112, int32(-2147483647), f1)
	a = m.M
	f2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < f2 {
		goto aV
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = f3
	if f3 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aV:
	if V != 0 {
		goto cQ
	}
	di = 781
aW:
	hi = H
	hj = di
cR:
	ag = hi
	ah = b
	ai = g
	aj = h
	ak = e
	al = hj
	am = o
	an = d
	goto e
aX:
	if 1073741823 < c0 {
		g = bQ
		bT = bR
		a9 = bS
		goto p
	}
	fm = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fm
	if fm != 0 {
		g = bQ
		bT = bR
		a9 = bS
		goto p
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	g = bQ
	bT = bR
	a9 = bS
	goto p
cS:
	kY = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(kY)+112))
	if fk != 0 {
		goto cT
	}
	fl = 0
	hp = x
	hq = fl
	hr = a8
	hs = fj
	ht = fi
	hu = bK
	hv = fl
	goto aO
s:
	bP = 0
	X = bL
	bi = bP
	bj = bM
	bk = bP
	bl = bN
	bm = bP
	bn = bO
	bo = bP
	goto f
ar:
	eL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eL {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eL + 1
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
	kD = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	eM = 0
	eN = m.Env.PyObject_VectorcallMethod(m, kE, b+112, int32(-2147483646), eM)
	a = m.M
	eO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eO {
		goto aY
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eP
	if eP != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aY:
	if eN != 0 {
		f = eN
		goto au
	}
	cd = e
	ce = eM
	cf = 769
	goto n
cV:
	kz = m.Env.PyUnicode_Equal(m, w, a6)
	a = m.M
	a7 = base.B2i32(kz != 0)
	goto m
l:
	eD = 766
	G = m.Env.PyObject_RichCompare(m, w, a6, int32(2))
	a = m.M
	if G != 0 {
		goto cW
	}
	eE = 0
	bL = w
	bM = eE
	bN = eE
	bO = eD
	goto s
bO:
	cW = *(*int32)(unsafe.Add(a, uint32(w)+4))
	kr = m.G25
	if cW == kr {
		goto l
	}
	ks = m.G27
	if cW != ks {
		goto cX
	}
	if w != a6 {
		goto l
	}
	a7 = 1
	goto m
cX:
	kt = m.G33
	if cW != kt {
		goto l
	}
	if w != a6 {
		goto cV
	}
	a7 = 1
	goto m
cW:
	ku = m.G26
	if G == ku {
		goto aZ
	}
	kv = m.G14
	if G == kv {
		goto aZ
	}
	kw = m.G5
	if G != kw {
		goto cY
	}
aZ:
	kx = m.G26
	cX = base.B2i32(G == kx)
cZ:
	eF = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eF {
		goto a0
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eG
	if eG != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
a0:
	eH = 0
	if eH <= cX {
		a7 = cX
		goto m
	}
	bL = w
	bM = eH
	bN = 0
	bO = eD
	goto s
cY:
	ky = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	cX = ky
	goto cZ
bS:
	kI = m.G26
	if D == kI {
		goto a1
	}
	kJ = m.G14
	if D == kJ {
		goto a1
	}
	kK = m.G5
	if D != kK {
		goto c0
	}
a1:
	kL = m.G26
	eZ = base.B2i32(D == kL)
c1:
	e0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < e0 {
		goto a2
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = e1
	if e1 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a2:
	if eZ != 0 {
		goto c2
	}
	kM = m.G26
	if f == kM {
		goto a3
	}
	kN = m.G14
	if f == kN {
		goto a3
	}
	kO = m.G5
	if f != kO {
		goto c3
	}
a3:
	kP = m.G26
	hy = base.B2i32(f == kP)
	goto aK
c0:
	eX = 0
	eY = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if eX <= eY {
		eZ = eY
		goto c1
	}
	bL = D
	bM = f
	bN = eX
	bO = 770
	goto s
c2:
	kQ = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[62])))
	e4 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < e4 {
		a8 = cZ
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = e4 + 1
	kR = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[62])))
	a8 = kS
c4:
	e5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < e5 {
		goto a4
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = e6
	if e6 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a4:
	e7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e7 {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e7 + 1
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	kT = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[66])))
	if T != 0 {
		goto c6
	}
	fd = c
c7:
	bJ = 0
	Z = fd
	aa = bJ
	ab = bJ
	ac = bJ
	ad = 778
	ae = bJ
	af = a8
	goto c
c3:
	e2 = 0
	e3 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if e2 <= e3 {
		hy = e3
		goto aK
	}
	dz = e2
	dA = 771
	goto R
c8:
	fe = *(*int32)(unsafe.Add(a, uint32(x)+4))
	kW = m.G11
	if fe == kW {
		goto c9
	}
	kX = m.G13
	if fe != kX {
		goto da
	}
c9:
	ff = *(*int32)(unsafe.Add(a, uint32(x)))
	if ff <= 1073741823 {
		goto db
	}
	g = x
	bT = 0
	a9 = 0
	goto p
c6:
	e8 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < e8 {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = e8 + 1
dc:
	kU = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[67])))
	x = m.Env.PyObject_VectorcallMethod(m, kV, b+112, int32(-2147483647), T)
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e9 {
		goto a5
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fa
	if fa != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a5:
	fb = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fb {
		goto a6
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fc
	if fc != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
a6:
	if x != 0 {
		goto c8
	}
	fd = 0
	goto c7
da:
	fi = 778
	fj = 0
	bK = m.Env.PyObject_GetIter(m, x)
	a = m.M
	if bK != 0 {
		goto cS
	}
	bL = x
	bM = a8
	bN = fj
	bO = fi
	goto s
db:
	fg = ff + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = fg
	fh = 0
	c0 = fg
	bQ = x
	bR = fh
	bS = fh
	goto aX
cT:
	kZ = *(*int32)(unsafe.Add(a, uint32(x)))
	c0 = kZ
	bQ = bK
	bR = -1
	bS = fk
	goto aX
a7:
	hl = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hl {
		goto a8
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hm
	if hm != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a8:
	lS = Fn2720(m)
	a = m.M
	if lS != 0 {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hk
	hn = m.G1
	if U != 0 {
		goto de
	}
	ho = 29034
df:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hn + ho
	lT = m.G34
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	lV = m.Env.PyErr_Format(m, lU, hn+55203, b+64)
	a = m.M
dd:
	Z = U
	aa = j
	ab = g
	ac = k
	ad = 778
	ae = l
	af = d
	goto c
aa:
	di = 782
	goto aW
ab:
	di = 784
	goto aW
a9:
	hi = i
	hj = hh
	goto cR
dg:
	hh = 788
	goto a9
q:
	fu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fu {
		t = j
		p = d
		u = k
		v = l
		goto d
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fv
	if fv != 0 {
		t = j
		p = d
		u = k
		v = l
		goto d
	}
	dt = j
	du = d
	dv = k
	dw = g
	dx = l
	goto V
cI:
	fs = m.T0[a9].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if fs != 0 {
		n = fs
		av = z
		goto cK
	}
	ft = m.Env.PyErr_Occurred(m)
	a = m.M
	if ft == 0 {
		goto q
	}
	k3 = m.G15
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	k5 = Fn2607(m, ft, k4)
	a = m.M
	if k5 != 0 {
		goto dh
	}
	aO = j
	aP = b
	aQ = g
	aR = k
	aS = e
	aT = 778
	aU = l
	aV = d
	goto E
aP:
	*(*int32)(unsafe.Add(a, uint32(c4))) = fr + 1
	c5 = c4
	goto aQ
cJ:
	if fo <= z {
		goto q
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(g+16+z<<2)))
	fq = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < fq {
		c5 = c3
		goto aQ
	}
	c4 = c3
	fr = fq
	goto aP
dh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
aU:
	m.Env.X_Py_Dealloc(m, fQ)
	a = m.M
	h = fR
	o = fS
	goto r
di:
	fM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fM {
		goto ba
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fN
	if fN != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ba:
	lg = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(lg)+112))
	U = m.T0[c9].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if U != 0 {
		goto dj
	}
	hk = 0
	goto a7
bb:
	hp = n
	hq = j
	hr = d
	hs = k
	ht = 778
	hu = g
	hv = l
	goto aO
cM:
	y = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if y != 0 {
		goto di
	}
	goto bb
aS:
	*(*int32)(unsafe.Add(a, uint32(c8))) = fJ + 1
	bb = fI
	bc = c8
	goto aT
dk:
	bV = *(*int32)(unsafe.Add(a, uint32(n)+16))
	fG = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < fG {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = fG + 1
dl:
	c7 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	fH = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741824 <= fH {
		bb = bV
		bc = c7
		goto aT
	}
	fI = bV
	fJ = fH
	c8 = c7
	goto aS
aR:
	if ba < 3 {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	k9 = m.G1
	la = m.G34
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	lc = m.Env.PyErr_Format(m, lb, k9+106052, b+32)
	a = m.M
	goto bb
cL:
	fC = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if fC == 2 {
		goto dk
	}
	ba = fC
	goto aR
dm:
	fD = 0
	if ba < fD {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ba
	fE = m.G1
	if ba == 1 {
		goto do
	}
	fF = 29034
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fE + fF
	ld = m.G34
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	lf = m.Env.PyErr_Format(m, le, fE+55203, b+48)
	a = m.M
dn:
	X = n
	bi = j
	bj = d
	bk = g
	bl = k
	bm = fD
	bn = 778
	bo = l
	goto f
do:
	fF = 106588
	goto dp
dj:
	bd = m.T0[c9].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if bd == 0 {
		hk = 1
		goto a7
	}
	lh = m.T0[c9].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	li = Fn2719(m, lh, 2)
	a = m.M
	if !(0 <= li) {
		dI = U
		dJ = j
		dK = g
		dL = k
		dM = 778
		dN = l
		dO = d
		dP = y
		b5 = bd
		goto aG
	}
	fO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fO {
		h = U
		o = bd
		goto r
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fP
	if fP != 0 {
		h = U
		o = bd
		goto r
	}
	fQ = y
	fR = U
	fS = bd
	goto aU
cQ:
	f4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < f4 {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = f4 + 1
dq:
	f5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f5
	lo = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	aw = m.Env.PyObject_VectorcallMethod(m, lp, b+112, int32(-2147483647), f5)
	a = m.M
	f6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < f6 {
		goto bc
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = f7
	if f7 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bc:
	f8 = 781
	if aw == 0 {
		X = V
		bi = H
		bj = d
		bk = g
		bl = h
		bm = 0
		bn = f8
		bo = o
		goto f
	}
	f9 = Fn2707(m, V, aw)
	a = m.M
	if !(0 <= f9) {
		X = V
		bi = H
		bj = d
		bk = g
		bl = h
		bm = aw
		bn = f8
		bo = o
		goto f
	}
	ga = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ga {
		goto bd
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gb
	if gb != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bd:
	gc = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < gc {
		goto be
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = gd
	if gd != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
be:
	ge = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[64])))
	bW = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[65])))
	lr = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, lq, bW, lr)
	a = m.M
	if f9 == 0 {
		goto dr
	}
	if E == 0 {
		goto ds
	}
	gf = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gf {
		I = E
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = gf + 1
	I = E
bf:
	lv = *(*int32)(unsafe.Add(a, uint32(I)+4))
	lw = m.G32
	if lv == lw {
		goto dt
	}
	be = I
	gm = -2147483645
	ax = 0
	gn = fn
du:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ax
	bX = Fn2575(m, be, gn, gm)
	a = m.M
	if ax == 0 {
		goto ac
	}
	gp = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gp {
		goto ac
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gq
	if gq != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ac:
	gr = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gr {
		goto bg
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gs
	if gs != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bg:
	if bX == 0 {
		goto aa
	}
	gt = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gt {
		i = bX
		goto t
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gu
	if gu == 0 {
		gK = bX
		goto bh
	}
	i = bX
t:
	lC = m.G26
	if d == lC {
		goto bi
	}
	lD = m.G14
	if d == lD {
		goto bi
	}
	lE = m.G5
	if d != lE {
		goto dv
	}
bi:
	lF = m.G26
	gM = base.B2i32(d == lF)
dw:
	if gM != 0 {
		goto dx
	}
	gN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gN {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = gN + 1
dy:
	gO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gO {
		j = i
		k = h
		l = o
		d = i
		z = av
		goto g
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gP
	if gP != 0 {
		j = i
		k = h
		l = o
		d = i
		z = av
		goto g
	}
	hg = i
dz:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = i
	k = h
	l = o
	d = hg
	z = av
	goto g
bh:
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	i = gK
	goto t
dr:
	if E == 0 {
		goto dA
	}
	gv = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gv {
		J = E
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = gv + 1
	J = E
bj:
	lA = *(*int32)(unsafe.Add(a, uint32(J)+4))
	lB = m.G32
	if lA == lB {
		goto dB
	}
	bf = J
	gC = -2147483645
	ay = 0
	gD = fn
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ay
	bY = Fn2575(m, bf, gD, gC)
	a = m.M
	if ay == 0 {
		goto ad
	}
	gE = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gE {
		goto ad
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gF
	if gF != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ad:
	gG = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gG {
		goto bk
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gH
	if gH != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bk:
	if bY == 0 {
		goto ab
	}
	gI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gI {
		i = bY
		goto t
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gJ
	if gJ != 0 {
		i = bY
		goto t
	}
	gK = bY
	goto bh
ds:
	gg = m.Env.PyErr_Occurred(m)
	a = m.M
	if gg == 0 {
		goto dD
	}
	ls = m.G20
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	lu = m.Env.PyErr_GivenExceptionMatches(m, gg, lt)
	a = m.M
	if lu == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dD:
	gh = Fn2586(m, bW)
	a = m.M
	if gh == 0 {
		goto aa
	}
	I = gh
	goto bf
dt:
	db = *(*int32)(unsafe.Add(a, uint32(I)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(I)+12))
	gi = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < gi {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = gi + 1
dE:
	gj = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < gj {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = gj + 1
dF:
	gk = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gk {
		goto bl
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gl
	if gl != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bl:
	be = db
	gm = 4
	ax = dc
	gn = b + 112
	goto du
dA:
	gw = m.Env.PyErr_Occurred(m)
	a = m.M
	if gw == 0 {
		goto dG
	}
	lx = m.G20
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	lz = m.Env.PyErr_GivenExceptionMatches(m, gw, ly)
	a = m.M
	if lz == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dG:
	gx = Fn2586(m, bW)
	a = m.M
	if gx == 0 {
		goto ab
	}
	J = gx
	goto bj
dB:
	dd = *(*int32)(unsafe.Add(a, uint32(J)+8))
	de = *(*int32)(unsafe.Add(a, uint32(J)+12))
	gy = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < gy {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = gy + 1
dH:
	gz = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < gz {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = gz + 1
dI:
	gA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gA {
		goto bm
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gB
	if gB != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bm:
	bf = dd
	gC = 4
	ay = de
	gD = b + 112
	goto dC
dv:
	gL = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= gL {
		gM = gL
		goto dw
	}
	hh = 785
	goto a9
bn:
	goto dg
dx:
	gQ = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[64])))
	df = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[68])))
	lH = *(*int32)(unsafe.Add(a, uint32(df)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, lG, df, lH)
	a = m.M
	if bg == 0 {
		goto dJ
	}
	gR = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gR {
		K = bg
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = gR + 1
	K = bg
bo:
	lL = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[69])))
	lM = *(*int32)(unsafe.Add(a, uint32(K)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(lM)+72))
	if gV == 0 {
		goto dK
	}
	lN = m.T0[gV].(func(*base.Module, int32, int32) int32)(m, K, gU)
	a = m.M
	F = lN
dL:
	if F != 0 {
		goto dM
	}
	bw = K
	bx = i
	by = g
	bz = h
	bA = 788
	bB = o
	bC = d
	goto Q
dJ:
	gS = m.Env.PyErr_Occurred(m)
	a = m.M
	if gS == 0 {
		goto dN
	}
	lI = m.G20
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	lK = m.Env.PyErr_GivenExceptionMatches(m, gS, lJ)
	a = m.M
	if lK == 0 {
		goto bn
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dN:
	gT = Fn2586(m, df)
	a = m.M
	if gT == 0 {
		goto bn
	}
	K = gT
	goto bo
dK:
	lO = m.Env.PyObject_GetAttr(m, K, gU)
	a = m.M
	F = lO
	goto dL
dM:
	gW = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gW {
		goto bp
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gX
	if gX != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bp:
	W = m.Env.PyList_New(m, int32(2))
	a = m.M
	if W == 0 {
		aG = 0
		aH = i
		aI = g
		aJ = h
		aK = 788
		aL = o
		aM = d
		aN = F
		goto o
	}
	gY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gY {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gY + 1
dO:
	gZ = *(*int32)(unsafe.Add(a, uint32(W)+12))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = d
	g0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < g0 {
		g1 = gZ
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = g0 + 1
	lP = *(*int32)(unsafe.Add(a, uint32(W)+12))
	g1 = lP
dP:
	*(*int32)(unsafe.Add(a, uint32(g1)+4)) = i
	lQ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	lR = m.G32
	if lQ == lR {
		goto dQ
	}
	az = 0
	g6 = -2147483647
	g7 = b + 116
	bh = F
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = az
	bZ = Fn2575(m, bh, g7, g6)
	a = m.M
	if az == 0 {
		goto ae
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < g8 {
		goto ae
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = g9
	if g9 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ae:
	ha = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ha {
		goto bq
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hb
	if hb != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bq:
	hc = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < hc {
		goto br
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = hd
	if hd != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
br:
	if bZ != 0 {
		goto dS
	}
	aO = i
	aP = b
	aQ = g
	aR = h
	aS = e
	aT = 788
	aU = o
	aV = d
	goto E
dQ:
	dg = *(*int32)(unsafe.Add(a, uint32(F)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(F)+12))
	g2 = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < g2 {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = g2 + 1
dT:
	g3 = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < g3 {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = g3 + 1
dU:
	g4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < g4 {
		goto bs
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = g5
	if g5 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bs:
	az = dh
	g6 = 2
	g7 = b + 112
	bh = dg
	goto dR
dS:
	he = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < he {
		j = i
		k = h
		l = o
		d = bZ
		z = av
		goto g
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hf
	if hf != 0 {
		j = i
		k = h
		l = o
		d = bZ
		z = av
		goto g
	}
	hg = bZ
	goto dz
de:
	ho = 106588
	goto df
cE:
	l8 = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[68])))
	l9 = *(*int32)(unsafe.Add(a, uint32(dm)+12))
	br = m.Env.X_PyDict_GetItem_KnownHash(m, hz, dm, l9)
	a = m.M
	if br == 0 {
		goto dV
	}
	hP = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hP {
		N = br
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = hP + 1
	N = br
bt:
	md = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[69])))
	me = *(*int32)(unsafe.Add(a, uint32(N)+4))
	hT = *(*int32)(unsafe.Add(a, uint32(me)+72))
	if hT == 0 {
		goto dW
	}
	mf = m.T0[hT].(func(*base.Module, int32, int32) int32)(m, N, hS)
	a = m.M
	A = mf
dX:
	if A != 0 {
		goto dY
	}
	bs = 0
	aG = bs
	aH = bs
	aI = bs
	aJ = bs
	aK = 774
	aL = bs
	aM = f
	aN = N
	goto o
cF:
	hB = m.Env.PyErr_Occurred(m)
	a = m.M
	if hB == 0 {
		goto dZ
	}
	lZ = m.G20
	l4 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	l5 = m.Env.PyErr_GivenExceptionMatches(m, hB, l4)
	a = m.M
	if l5 == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dZ:
	hC = Fn2586(m, dj)
	a = m.M
	if hC == 0 {
		goto S
	}
	L = hC
	goto aL
cG:
	dk = *(*int32)(unsafe.Add(a, uint32(L)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(L)+12))
	hD = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < hD {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = hD + 1
d0:
	hE = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < hE {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = hE + 1
d1:
	hF = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hF {
		goto bu
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hG
	if hG != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bu:
	bq = dk
	aA = dl
	hH = 4
	hI = b + 112
	goto cH
dV:
	hQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if hQ == 0 {
		goto d2
	}
	ma = m.G20
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	mc = m.Env.PyErr_GivenExceptionMatches(m, hQ, mb)
	a = m.M
	if mc == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d2:
	hR = Fn2586(m, dm)
	a = m.M
	if hR == 0 {
		goto T
	}
	N = hR
	goto bt
dW:
	mg = m.Env.PyObject_GetAttr(m, N, hS)
	a = m.M
	A = mg
	goto dX
dY:
	hU = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hU {
		goto bv
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hV
	if hV != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bv:
	hW = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[64])))
	dn = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[65])))
	mi = *(*int32)(unsafe.Add(a, uint32(dn)+12))
	bt = m.Env.X_PyDict_GetItem_KnownHash(m, mh, dn, mi)
	a = m.M
	if bt == 0 {
		goto d3
	}
	hX = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < hX {
		O = bt
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = hX + 1
	O = bt
bw:
	mm = *(*int32)(unsafe.Add(a, uint32(O)+4))
	mn = m.G32
	if mm == mn {
		goto d4
	}
	aB = 0
	h4 = b + 112 | 4
	bu = O
	h5 = -2147483645
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aB
	dq = Fn2575(m, bu, h4, h5)
	a = m.M
	if aB == 0 {
		goto af
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < h6 {
		goto af
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = h7
	if h7 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
af:
	h8 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < h8 {
		goto bx
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = h9
	if h9 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
bx:
	if dq == 0 {
		goto U
	}
	aC = m.Env.PyList_New(m, int32(2))
	a = m.M
	if aC != 0 {
		goto d6
	}
	b1 = 0
	aG = A
	aH = b1
	aI = b1
	aJ = b1
	aK = 775
	aL = b1
	aM = f
	aN = dq
	goto o
d3:
	hY = m.Env.PyErr_Occurred(m)
	a = m.M
	if hY == 0 {
		goto d7
	}
	mj = m.G20
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	ml = m.Env.PyErr_GivenExceptionMatches(m, hY, mk)
	a = m.M
	if ml == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d7:
	hZ = Fn2586(m, dn)
	a = m.M
	if hZ == 0 {
		goto U
	}
	O = hZ
	goto bw
d4:
	do = *(*int32)(unsafe.Add(a, uint32(O)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(O)+12))
	h0 = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < h0 {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = h0 + 1
d8:
	h1 = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < h1 {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = h1 + 1
d9:
	h2 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < h2 {
		goto by
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = h3
	if h3 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
by:
	aB = dp
	h4 = b + 112
	bu = do
	h5 = 4
	goto d5
d6:
	ia = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ia {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ia + 1
ea:
	ib = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	*(*int32)(unsafe.Add(a, uint32(ib)+4)) = dq
	*(*int32)(unsafe.Add(a, uint32(ib))) = f
	mo = *(*int32)(unsafe.Add(a, uint32(A)+4))
	mp = m.G32
	if mo == mp {
		goto eb
	}
	bv = A
	aD = 0
	ih = b + 116
	ii = -2147483647
ec:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aD
	b2 = Fn2575(m, bv, ih, ii)
	a = m.M
	if aD == 0 {
		goto ag
	}
	ij = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ij {
		goto ag
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ik
	if ik != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ag:
	il = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < il {
		goto bz
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = im
	if im != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bz:
	in = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < in {
		goto bA
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = io
	if io != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
bA:
	if b2 == 0 {
		goto T
	}
	ip = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ip {
		ir = b2
		goto aJ
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = iq
	aE = 0
	if iq != 0 {
		t = aE
		p = b2
		u = aE
		v = aE
		goto d
	}
	dt = aE
	du = b2
	dv = aE
	dw = f
	dx = aE
	goto V
eb:
	dr = *(*int32)(unsafe.Add(a, uint32(A)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(A)+12))
	ic = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < ic {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = ic + 1
ed:
	id = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < id {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = id + 1
ee:
	ie = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ie {
		goto bB
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ig
	if ig != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bB:
	bv = dr
	aD = ds
	ih = b + 112
	ii = 2
	goto ec
cD:
	iv = Fn2737(m, p, aF)
	a = m.M
	if !(0 <= iv) {
		aO = t
		aP = b
		aQ = aF
		aR = u
		aS = e
		aT = 789
		aU = v
		aV = p
		goto E
	}
	iw = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < iw {
		goto bC
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ix
	if ix != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bC:
	if iv == 0 {
		goto h
	}
	ms = m.G26
	if B == ms {
		goto bD
	}
	mt = m.G14
	if B == mt {
		goto bD
	}
	mu = m.G5
	if B != mu {
		goto ef
	}
bD:
	mv = m.G26
	iz = base.B2i32(B == mv)
eg:
	if iz == 0 {
		goto eh
	}
	iA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iA {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iA + 1
ei:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
	mw = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	b4 = m.Env.PyObject_VectorcallMethod(m, mx, b+112, int32(-2147483645), int32(0))
	a = m.M
	iB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iB {
		goto bE
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = iC
	if iC != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bE:
	if b4 != 0 {
		goto ej
	}
	ao = e
	ap = t
	aq = b
	ar = p
	as = u
	at = 791
	au = v
	goto b
h:
	iF = m.G5
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	if iG <= 1073741823 {
		goto ek
	}
	bD = e
	aW = iF
	aX = t
	r = b
	aY = p
	aZ = u
	a0 = v
	goto ax
ef:
	iy = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if 0 <= iy {
		iz = iy
		goto eg
	}
	ao = e
	ap = t
	aq = b
	ar = p
	as = u
	at = 790
	au = v
	goto b
eh:
	my = m.Env.PyObject_DelItem(m, c, q)
	a = m.M
	if 0 <= my {
		goto el
	}
	ao = e
	ap = t
	aq = b
	ar = p
	as = u
	at = 793
	au = v
	goto b
ej:
	iD = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < iD {
		goto h
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = iE
	if iE != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
	goto h
el:
	mz = m.Env.PyObject_SetItem(m, c, q, p)
	a = m.M
	if 0 <= mz {
		goto h
	}
	ao = e
	ap = t
	aq = b
	ar = p
	as = u
	at = 794
	au = v
	goto b
ek:
	iH = m.G5
	*(*int32)(unsafe.Add(a, uint32(iH))) = iG + 1
	bD = e
	aW = iH
	aX = t
	r = b
	aY = p
	aZ = u
	a0 = v
	goto ax
bU:
	iI = 0
	dI = iI
	dJ = dB
	dK = dC
	dL = dD
	dM = dF
	dN = dH
	dO = dG
	dP = iI
	b5 = dE
	goto aG
}
func Fn6932(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	base.MemoryCopy(m, b+80, ja+816336, int32(124))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bd + 61669
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bd + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bd + 29034
	mc = m.G16
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	me = m.Env.PyErr_Format(m, md, bd+105968, b+16)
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
	Fn6231(m, i7+61600, 3401, i7+2714)
	a = m.M
	i8 = 0
a3:
	m.G0 = b + 336
	return i8
r:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	bK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bK + 61669
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bK + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bK + 29034
	qj = m.G16
	qk = *(*int32)(unsafe.Add(a, uint32(qj)))
	ql = m.Env.PyErr_Format(m, qk, bK+105968, b+48)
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
	d9 = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[73])))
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
	Fn6231(m, iG+61600, iC, iG+2714)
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
	b1 = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[71])))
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
	jc = Fn6662(m, l3, l1+l2<<2, b+80, bQ, b+208, l2, bM, jb+61669, bQ)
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
	bS = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[71])))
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
	Fn6231(m, d3+61600, 3457, d3+2714)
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
	dZ = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[72])))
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
	m.Env.PyErr_SetString(m, mS, mQ+66830)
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
	Fn6231(m, h5+61600, hL, h5+2714)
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
	Fn6231(m, ir+61600, ik, ir+2714)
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
	m8 = m.Env.PyErr_Format(m, m7, m5+58496, b)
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
	Fn6231(m, hH+61600, hw, hH+2714)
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
	bf = Fn6211(m, mX, b+84, -2147483647, b8)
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
	eW = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[76])))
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
	nE = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[77])))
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
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[78])))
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
	ny = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[78])))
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
	m.Env.PyErr_SetString(m, nw, nu+66830)
	a = m.M
	cf = 3459
	cg = 0
	goto am
dh:
	el = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[74])))
	ca = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[75])))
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
	ep = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[79])))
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
	eo = Fn6234(m, ca)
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
	n = Fn6211(m, ay, ew, ev, ex)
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
	eE = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[80])))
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
	np = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[77])))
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
	fe = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[81])))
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
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[77])))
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
	nW = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[78])))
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
	nX = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[74])))
	cj = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[75])))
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
	fy = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[82])))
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
	fx = Fn6234(m, cj)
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
	G = Fn6211(m, aA, fE, fF, fG)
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
	oa = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[83])))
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
	fQ = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[84])))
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
	T = Fn6793(m, W, mx, 0)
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
	oh = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[85])))
	oi = m.Env.PyDict_SetItem(m, d, oh, mw)
	a = m.M
	if oi < fW {
		f = fW
		g = e
		goto a
	}
	fX = 0
	oj = m.G1
	ok = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[86])))
	ol = m.Env.PyDict_SetItem(m, d, ok, mv)
	a = m.M
	if ol < fX {
		f = fX
		g = e
		goto a
	}
	fY = 0
	om = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[87])))
	oo = m.Env.PyDict_SetItem(m, d, on, mu)
	a = m.M
	if oo < fY {
		f = fY
		g = e
		goto a
	}
	fZ = 0
	op = m.G1
	oq = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[80])))
	or = m.Env.PyDict_SetItem(m, d, oq, h)
	a = m.M
	if or < fZ {
		f = fZ
		g = e
		goto a
	}
	f0 = 0
	os = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[76])))
	ou = m.Env.PyDict_SetItem(m, d, ot, i)
	a = m.M
	if ou < f0 {
		f = f0
		g = e
		goto a
	}
	f1 = 0
	ov = m.G1
	ow = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[88])))
	ox = m.Env.PyDict_SetItem(m, d, ow, mt)
	a = m.M
	if ox < f1 {
		f = f1
		g = e
		goto a
	}
	f2 = 0
	oy = m.G1
	oz = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[89])))
	oA = m.Env.PyDict_SetItem(m, d, oz, ms)
	a = m.M
	if oA < f2 {
		f = f2
		g = e
		goto a
	}
	f3 = 0
	oB = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[90])))
	oD = m.Env.PyDict_SetItem(m, d, oC, mr)
	a = m.M
	if oD < f3 {
		f = f3
		g = e
		goto a
	}
	cm = 0
	oE = m.G1
	oF = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[73])))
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
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[91])))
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
	oT = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[92])))
	oU = m.Env.PyDict_SetItem(m, d, oT, mq)
	a = m.M
	if oU < gd {
		f = gd
		g = e
		goto a
	}
	ge = 0
	oV = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[93])))
	oX = m.Env.PyDict_SetItem(m, d, oW, mp)
	a = m.M
	if oX < ge {
		f = ge
		g = e
		goto a
	}
	gf = 0
	oY = m.G1
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[94])))
	o0 = m.Env.PyDict_SetItem(m, d, oZ, mo)
	a = m.M
	if o0 < gf {
		f = gf
		g = e
		goto a
	}
	gg = 0
	o1 = m.G1
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[95])))
	o3 = m.Env.PyDict_SetItem(m, d, o2, mn)
	a = m.M
	if o3 < gg {
		f = gg
		g = e
		goto a
	}
	gh = 0
	o4 = m.G1
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[96])))
	o6 = m.Env.PyDict_SetItem(m, d, o5, mm)
	a = m.M
	if o6 < gh {
		f = gh
		g = e
		goto a
	}
	gi = 0
	o7 = m.G1
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[97])))
	o9 = m.Env.PyDict_SetItem(m, d, o8, ml)
	a = m.M
	if o9 < gi {
		f = gi
		g = e
		goto a
	}
	gj = 0
	pa = m.G1
	pb = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[98])))
	pc = m.Env.PyDict_SetItem(m, d, pb, mk)
	a = m.M
	if pc < gj {
		f = gj
		g = e
		goto a
	}
	cn = 0
	pd = m.G1
	pe = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[99])))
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
	pp = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[100])))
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
	f8 = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[91])))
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
	gp = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[100])))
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
	ps = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[101])))
	pt = m.Env.PyDict_SetItem(m, d, ps, n)
	a = m.M
	if pt < gu {
		f = gu
		g = e
		goto a
	}
	co = 0
	pu = m.G1
	pv = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[102])))
	pw = m.Env.PyDict_SetItem(m, d, pv, mh)
	a = m.M
	if pw < co {
		f = co
		g = e
		goto a
	}
	px = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[103])))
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
	pC = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[103])))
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
	pF = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[81])))
	pG = m.Env.PyDict_SetItem(m, d, pF, j)
	a = m.M
	if pG < gA {
		f = gA
		g = e
		goto a
	}
	gB = 0
	pH = m.G1
	pI = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[104])))
	pJ = m.Env.PyDict_SetItem(m, d, pI, mg)
	a = m.M
	if pJ < gB {
		f = gB
		g = e
		goto a
	}
	bo = 0
	pK = m.G1
	pL = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[82])))
	pM = m.Env.PyDict_SetItem(m, d, pL, G)
	a = m.M
	if pM < bo {
		f = bo
		g = e
		goto a
	}
	pN = m.G1
	pO = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[75])))
	Q = Fn6204(m, pO)
	a = m.M
	if Q == 0 {
		hI = bo
		goto ap
	}
	pP = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[105])))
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
	an = Fn6211(m, aF, gJ, gI, 0)
	a = m.M
	Fn6136(m, cr)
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
	pW = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[105])))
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
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[106])))
	R = Fn6204(m, pZ)
	a = m.M
	if R == 0 {
		aK = 0
		aL = gR
		aM = 3509
		goto g
	}
	p0 = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[107])))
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
	ap = Fn6211(m, aG, gY, gZ, 0)
	a = m.M
	Fn6136(m, cu)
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
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[107])))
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
	p9 = Fn6730(m, d, H)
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
	aq = Fn6211(m, Y, bp, bq, d)
	a = m.M
	Fn6136(m, aJ)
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
	hi = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[108])))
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
	qg = Fn6896(m, Z, aq)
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
	qi = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[109])))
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
func Fn8641(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	qx = *(*int64)(unsafe.Add(a, uint32(ez)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = qx
	qy = *(*int64)(unsafe.Add(a, uint32(ez)+uint32(_consts[111])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aQ + 81192
	lI = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto bF
	}
	eW = aQ + 7696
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
	eY = aQ + 29034
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eY
	lJ = m.G16
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	lL = m.Env.PyErr_Format(m, lK, aQ+105968, b)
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
	Fn8515(m, e3+80989, 206, e3+1614)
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
	Fn8515(m, kY+80989, c3, kY+1614)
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
	qs = Fn8514(m)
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
	kN = 29034
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kM + kN
	qt = m.G34
	qu = *(*int32)(unsafe.Add(a, uint32(qt)))
	qv = m.Env.PyErr_Format(m, qu, kM+55203, b+64)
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
	Fn8515(m, kI+80989, h, kI+1614)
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
	jV = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[112])))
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
	d2 = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[117])))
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
	dK = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[118])))
	id = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < id {
		C = dK
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = id + 1
	oK = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[118])))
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
	oQ = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = oQ
	oR = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[120])))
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
	Fn8515(m, h8+80989, 237, h8+1614)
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
	bY = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[115])))
	di = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	lP = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[116])))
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
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[121])))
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
	fh = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[122])))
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
	e5 = Fn8511(m, dh)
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
	lG = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[113])))
	dh = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[114])))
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
	lv = Fn8615(m, l3, l1+l2<<2, b+112, b+128, l2, c7, lu+81192)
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
	bQ = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[112])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bR + 81192
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bR + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bR + 106588
	lA = m.G16
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	lC = m.Env.PyErr_Format(m, lB, bR+105968, b+80)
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
	bV = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[112])))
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
	eW = aQ + 8377
	goto bG
bH:
	eX = 1
	goto bI
bJ:
	eY = aQ + 106588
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
	mi = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[123])))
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
	mm = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[123])))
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
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[124])))
	fn = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[125])))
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
	mU = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[113])))
	dq = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[126])))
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
	gh = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[127])))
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
	fW = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[122])))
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
	mu = m.Env.PyErr_Format(m, mt, mr+106052, b+32)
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
	fH = 29034
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fG + fH
	mx = m.G34
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	mz = m.Env.PyErr_Format(m, my, fG+55203, b+48)
	a = m.M
	mA = m.G5
	af = s
	ag = dm
	ah = fF
	ai = mA
	goto c
cN:
	fH = 106588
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
	mE = Fn8509(m, mD, 2)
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
	f3 = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[125])))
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
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[128])))
	nv = m.G5
	ak = Fn8499(m, nu)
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
	gg = Fn8511(m, dq)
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
	c = Fn8501(m, bC, gq, gr)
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
	dt = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[129])))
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
	bD = Fn8501(m, ni, b+116, -2147483647)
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
	Fn8547(m, bD, du, du)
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
	nl = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = nl
	nm = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[120])))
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
	gM = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[131])))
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
	gT = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[132])))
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
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = nZ
	n0 = m.G16
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	bE = Fn8501(m, n1, b+116, -2147483647)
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
	Fn8547(m, bE, dx, dx)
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
	gW = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[122])))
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
	g2 = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[134])))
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
	g5 = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[125])))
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
	n7 = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[113])))
	dy = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[128])))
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
	hm = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[131])))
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
	hl = Fn8511(m, dy)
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
	oG = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = oG
	h3 = 299
	oH = m.G16
	oI = *(*int32)(unsafe.Add(a, uint32(oH)))
	bH = Fn8501(m, oI, b+116, -2147483647)
	a = m.M
	if bH == dD {
		b9 = h3
		ca = g
		cb = dD
		goto s
	}
	dE = 0
	Fn8547(m, bH, dE, dE)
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
	aU = Fn8631(m, an, ay, hL)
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
	og = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[113])))
	dz = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[128])))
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
	hy = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[131])))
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
	hx = Fn8511(m, dz)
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
	hF = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[132])))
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
	hI = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[134])))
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
	hQ = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[132])))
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
	b7 = Fn8631(m, ao, az, hV)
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
	hS = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[134])))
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
	pD = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = pD
	pE = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[120])))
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
	dO = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[124])))
	iw = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < iw {
		D = dO
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = iw + 1
	o2 = m.G1
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[124])))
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
	o7 = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = o7
	o8 = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[120])))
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
	pl = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = pl
	pm = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[120])))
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
	iH = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[139])))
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
	pi = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[140])))
	E = Fn8508(m, aB, pi)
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
	aC = Fn8642(m, q, aX, dR)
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
	ce = Fn8643(m, aC, aD)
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
	iZ = Fn8642(m, D, aY, 1)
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
	pv = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[112])))
	jf = Fn8621(m, B, pv)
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
	px = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[141])))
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
	cg = Fn8631(m, u, aZ, 1)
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
	pA = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[141])))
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
	ch = Fn8631(m, v, a1, 1)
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
	jC = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[142])))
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
	jJ = Fn8622(m, pS)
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
	p6 = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[113])))
	d4 = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[143])))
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
	ka = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[144])))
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
	jY = Fn8622(m, pX)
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
	bL = Fn8501(m, p5, b+116, -2147483647)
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
	Fn8547(m, bL, cl, cl)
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
	j9 = Fn8511(m, d4)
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
	aq = Fn8501(m, bN, kk, kj)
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
	qi = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[112])))
	kp = Fn8645(m, r, qi)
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
	ky = *(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[122])))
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
	kB = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[125])))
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
	kN = 106588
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
