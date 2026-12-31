//go:build !arm64 && !amd64

package p44

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p43"
	"unsafe"
)

func Fn319(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G14
	d = m.G26
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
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
	mm = m.Env.PyErr_Format(m, ml, fc+56032, b+32)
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
	l7 = m.Env.PyErr_Format(m, lZ, lX+107293, b)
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
	ma = m.Env.PyErr_Format(m, l9, eK+56032, b+16)
	a = m.M
	aT = cD
	aU = eJ
	aV = 0
	goto e
dg:
	eL = 107829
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
	fd = 107829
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
func Fn2727(m *base.Module, l0 int32) int32 {
	a := m.M
	var a4, kG, b, z, d7, bF, kH, kI, aK, d8, d9, ea, eb, ec, H, C int32
	var q, ed, ee, ef, eg, kJ, kK, eh, ei, bG, bH, kL, ej, cK, ek, el int32
	var em, en, a5, bI, f, cL, cM, bJ, I, D, J, K, L, kM, kN, eo int32
	var kO, cN, ep, cO, eq, cP, er, bK, cQ, es, kP, kQ, kR, bL, et, eu int32
	var bM, kS, kT, kU, kV, a6, a7, ev, ew, bN, bO, ex, ey, ez, eA, eB int32
	var eC, d, aL, eD, eE, eF, eG, kW, kX, N, eH, eI, cR, eJ, kY, kZ int32
	var k0, k1, eK, eL, eM, eN, eO, eP, eQ, eR, k2, k3, E, eS, eT, cS int32
	var S, eU, eV, k4, k5, g, eW, cT, eX, eY, eZ, T, e0, k6, k7, e1 int32
	var e2, bP, e3, k8, cU, cV, e4, k9, e5, cW, e6, e7, a8, la, lb, lc int32
	var ld, cX, e8, e9, le, lf, lg, a9, fa, cY, fb, cZ, fc, c0, fd, fe int32
	var r, ff, fg, fh, lh, bQ, ba, li, fi, lj, fj, lk, fk, ll, lm, fl int32
	var fm, fn, k, fo, fp, fq, s, fr, fs, ft, t, fu, fv, aM, ln, c1 int32
	var ae, lo, fw, c2, fx, c3, fy, lp, u, v, bR, fz, fA, lq, af, fB int32
	var lr, bS, fC, fD, fE, fF, fG, fH, bT, fI, fJ, fK, fL, fM, fN, fO int32
	var fP, fQ, fR, ls, lt, fS, fT, fU, bU, fV, fW, c4, bV, fX, fY, c5 int32
	var fZ, lu, ag, Y, lv, f0, lw, lx, ly, lz, lA, c6, f1, f2, c7, lB int32
	var f3, c8, f4, lC, lD, c9, f5, da, f6, f7, db, f8, f9, ga, bW, gb int32
	var gc, gd, bX, ge, gf, gg, gh, gi, gj, gk, gl, bY, gm, gn, gp, gq int32
	var bZ, gr, gs, gt, gu, b0, bb, lE, gv, dc, l, b1, gw, U, e, Z int32
	var h, lF, lG, gx, lH, dd, gy, de, gz, df, gA, b2, dg, gB, lI, lJ int32
	var lK, dh, gC, gD, c, di, gE, gF, lL, lM, lN, lO, gG, gH, gI, bc int32
	var lP, lQ, lR, lS, aN, gJ, dj, gK, gL, gM, gN, lT, lU, w, gO, gP int32
	var dk, dl, lV, ah, lW, lX, dm, lY, lZ, l1, dn, l2, l3, l4, do, gQ int32
	var l5, V, l6, l7, l8, l9, ma, dp, gR, gS, gT, b3, b4, gU, ai, gV int32
	var gW, aa, mb, dq, aj, mc, gX, dr, gY, ds, gZ, md, ak, x, A, g0 int32
	var g1, me, dt, mf, bd, g2, g3, mg, mh, mi, du, ab, mj, g4, mk, g5 int32
	var ml, mm, O, g6, g7, g8, mn, mo, aO, aP, g9, ha, dv, dw, hb, hc int32
	var ac, al, b5, b6, aQ, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn int32
	var ho, hp, hq, hr, b7, hs, ht, hu, b8, hv, hw, b9, hx, hy, ca, hz int32
	var hA, ad, dx, hB, aR, hC, aS, hD, W, i, hE, mp, dy, mq, be, hF int32
	var hG, mr, ms, mt, hH, dz, hI, hJ, hK, aT, mu, mv, hL, cb, am, mw int32
	var hM, mx, hN, my, mz, n, hO, hP, mA, mB, mC, mD, hQ, mE, hR, dA int32
	var hS, dB, dC, hT, hU, dD, hV, mF, bf, hW, dE, dF, hX, mG, hY, dG int32
	var aU, mH, mI, mJ, cc, dH, hZ, dI, h0, mK, h1, dJ, h2, mL, h3, bg int32
	var dK, mM, cd, h4, h5, mN, mO, ce, h6, h7, h8, h9, ia, ib, cf, ic int32
	var bh, cg, y, id, mP, mQ, ie, dL, mR, ig, ih, mS, mT, mU, mV, mW int32
	var mX, mY, mZ, ii, ij, m0, j, ik, il, im, m1, m2, in, io, ip, iq int32
	var ir, m3, m4, m5, m6, dM, m7, dN, ch, is, p, it, m8, m9, iu, dO int32
	var iv, iw, ix, na, nb, nc, nd, ne, nf, ng, nh, bi, iy, iz, iA, F int32
	var iB, ni, nj, aV, dP, iC, iD, iE, nk, nl, nm, nn, no, np, nq, nr int32
	var iF, iG, ns, aW, o, iH, iI, nt, nu, nv, iJ, dQ, iK, iL, iM, nw int32
	var nx, ny, nz, nA, nB, iN, dR, iO, nC, aX, iP, G, iQ, iR, iS, iT int32
	var iU, iV, nD, dS, nE, bj, iW, iX, nF, nG, nH, iY, X, nI, iZ, nJ int32
	var i0, nK, nL, B, bk, i1, i2, i3, dT, nM, i4, bl, nN, bm, i5, i6 int32
	var nO, nP, dU, dV, i7, i8, i9, ja, aY, bn, jb, jc, nQ, jd, je, jf int32
	var jg, jh, ji, ci, jj, jk, jl, cj, jm, jn, jo, ck, jp, jq, jr, cl int32
	var js, jt, ju, cm, jv, jw, jx, jy, jz, jA, jB, nR, nS, nT, nU, nV int32
	var bo, bp, bq, jC, jD, jE, jF, jG, jH, jI, an, ao, ap, aq, ar, jJ int32
	var cn, jK, jL, jM, jN, jO, jP, jQ, jR, dW, dX, aZ, P, jS, co, jT int32
	var nW, nX, dY, dZ, d0, jU, br, bs, bt, cp, d1, d2, jV, jW, jX, nY int32
	var nZ, n0, n1, n2, Q, R, d3, jY, jZ, j0, j1, j2, bu, bv, bw, bx int32
	var by, bz, bA, bB, bC, bD, bE, as, at, au, av, aw, ax, ay, az, aA int32
	var aB, aC, cq, d4, cr, a0, a1, a2, a3, cs, ct, cu, cv, cw, cx, j3 int32
	var j4, j5, j6, cy, j7, j8, cz, j9, ka, cA, kb, kc, kd, ke, kf, kg int32
	var kh, ki, kj, d5, cB, cC, cD, cE, cF, cG, cH, cI, kk, kl, aD, aE int32
	var cJ, aF, aG, aH, aI, aJ, km, kn, ko, kp, kq, kr, ks, kt, ku, kv int32
	var kw, kx, ky, kz int32
	var n3, n4, kA, kB, n5, n6, kC, kD, n7, n8, kE, d6, kF int64
	var n9, oa, ob float64
	_, _, _, _, _ = ld, lg, mO, nV, n2
	a4 = 0
	kG = m.G0
	b = kG - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a4
	z = m.Env.PyList_New(m, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
	if z != 0 {
		goto bS
	}
	eb = a4
	ec = 112
bT:
	H = 0
	cq = eb
	d4 = ec
	cr = H
	a0 = H
	a1 = H
	a2 = H
	a3 = H
	cs = H
	ct = H
	cu = H
	cv = H
	cw = H
aK:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cx == 0 {
		goto x
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < j3 {
		goto x
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = j4
	if j4 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
x:
	if a3 == 0 {
		goto y
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < j5 {
		goto y
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = j6
	if j6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
y:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cy == 0 {
		goto z
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < j7 {
		goto z
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = j8
	if j8 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
z:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cz == 0 {
		goto A
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < j9 {
		goto A
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = ka
	if ka != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
A:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cA == 0 {
		goto B
	}
	kb = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < kb {
		goto B
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = kc
	if kc != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
B:
	if a2 == 0 {
		goto C
	}
	kd = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < kd {
		goto C
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ke
	if ke != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
C:
	if a1 == 0 {
		goto D
	}
	kf = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < kf {
		goto D
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = kg
	if kg != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
D:
	if a0 == 0 {
		goto E
	}
	kh = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < kh {
		goto E
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = ki
	if ki != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
E:
	kj = m.G1
	Fn2591(m, kj+5748, d4, kj+2886)
	a = m.M
	d5 = 0
	if z == d5 {
		aD = cq
		aE = cr
		cJ = d5
		aF = cs
		aG = ct
		aH = cu
		aI = cv
		aJ = cw
		goto F
	}
	cB = cq
	cC = cr
	cD = d5
	cE = cs
	cF = ct
	cG = cu
	cH = cv
	cI = cw
bU:
	kk = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < kk {
		aD = cB
		aE = cC
		cJ = cD
		aF = cE
		aG = cF
		aH = cG
		aI = cH
		aJ = cI
		goto F
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = kl
	if kl != 0 {
		aD = cB
		aE = cC
		cJ = cD
		aF = cE
		aG = cF
		aH = cG
		aI = cH
		aJ = cI
		goto F
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	aD = cB
	aE = cC
	cJ = cD
	aF = cE
	aG = cF
	aH = cG
	aI = cH
	aJ = cI
F:
	if aJ == 0 {
		goto G
	}
	km = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < km {
		goto G
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = kn
	if kn != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
G:
	if aE == 0 {
		goto H
	}
	ko = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ko {
		goto H
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = kp
	if kp != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
H:
	if aI == 0 {
		goto I
	}
	kq = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < kq {
		goto I
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = kr
	if kr != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
I:
	if aH == 0 {
		goto J
	}
	ks = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ks {
		goto J
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = kt
	if kt != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
J:
	if aG == 0 {
		goto K
	}
	ku = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ku {
		goto K
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = kv
	if kv != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
K:
	if aF == 0 {
		goto L
	}
	kw = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < kw {
		goto L
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = kx
	if kx != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
L:
	if aD == 0 {
		goto M
	}
	ky = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ky {
		goto M
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = kz
	if kz != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
M:
	m.G0 = b + 96
	return cJ
bV:
	C = 0
	q = m.Env.PyObject_GetIter(m, aK)
	a = m.M
	if q == C {
		cq = bF
		d4 = ea
		cr = C
		a0 = C
		a1 = C
		a2 = C
		a3 = C
		cs = C
		ct = C
		cu = C
		cv = C
		cw = C
		goto aK
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ed {
		goto aL
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ee
	if ee != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aL:
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(q)+4))
	kJ = m.G11
	if eg == kJ {
		goto bW
	}
	kK = m.G13
	if eg != kK {
		goto bX
	}
bW:
	eh = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eh {
		bI = ef
		f = q
		cL = 0
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = eh + 1
	ei = 0
	bI = ei
	f = q
	cL = ei
aM:
	cM = b + 72
	bJ = 0
	I = bJ
	D = cL
	J = bJ
	K = bJ
	L = bJ
f:
	if bI != 0 {
		goto bY
	}
	kM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kN = m.G11
	eo = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if kM != kN {
		goto bZ
	}
	if eo <= D {
		goto q
	}
	kO = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(kO+D<<2)))
	ep = *(*int32)(unsafe.Add(a, uint32(cN)))
	if ep < 1073741824 {
		cP = cN
		er = ep
		goto aN
	}
	bK = cN
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bK
	d = bK
	aL = D + 1
b0:
	if I == 0 {
		goto N
	}
	eD = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eD {
		goto N
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eE
	if eE != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	eF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eF {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eF + 1
b1:
	eG = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = kW
	kX = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	N = m.Env.PyObject_VectorcallMethod(m, kX, b+68, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = N
	eH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eH {
		goto aP
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eI
	if eI != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aP:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cR
	eJ = 115
	if N == cR {
		Q = cR
		R = eJ
		goto a
	}
	kY = m.G26
	if N == kY {
		goto aQ
	}
	kZ = m.G14
	if N == kZ {
		goto aQ
	}
	k0 = m.G5
	if N != k0 {
		goto b2
	}
aQ:
	k1 = m.G26
	eM = base.B2i32(N == k1)
b3:
	eN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eN {
		goto aR
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eO
	if eO != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aR:
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eP
	if eM == eP {
		I = d
		D = aL
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	eQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eQ {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eQ + 1
b4:
	eR = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k2
	k3 = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	E = m.Env.PyObject_VectorcallMethod(m, k3, b+68, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	eS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eS {
		goto aS
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eT
	if eT != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aS:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cS
	S = 116
	if E == cS {
		Q = cS
		R = S
		goto a
	}
	eU = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eU {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = eU + 1
b5:
	eV = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k4
	k5 = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	g = m.Env.PyObject_VectorcallMethod(m, k5, b+68, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	eW = *(*int32)(unsafe.Add(a, uint32(E)))
	if eW < 1073741824 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
O:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = T
	if g == T {
		Q = T
		R = S
		goto a
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	k6 = m.G13
	if e0 == k6 {
		goto b7
	}
	k7 = m.G11
	if e0 != k7 {
		goto b8
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if e1 != 3 {
		a8 = e1
		goto aT
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(e2)))
	e3 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < e3 {
		cU = e2
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = e3 + 1
	k8 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cU = k8
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bP
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < e4 {
		e5 = cU
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = e4 + 1
	k9 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	e5 = k9
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(e5)+8))
	e6 = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < e6 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = e6 + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cW
	c0 = bP
aU:
	fd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fd {
		goto aV
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fe
	if fe != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	k = c0
P:
	if L == 0 {
		goto Q
	}
	fo = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fo {
		goto Q
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fp
	if fp != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
Q:
	fq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fq
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if K == fq {
		goto R
	}
	fr = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fr {
		goto R
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fs
	if fs != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
R:
	ft = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ft
	t = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if J == ft {
		goto S
	}
	fu = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fu {
		goto S
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fv
	if fv != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
S:
	aM = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ln = *(*int32)(unsafe.Add(a, uint32(aM)+92))
	c1 = ln
cc:
	ae = *(*int32)(unsafe.Add(a, uint32(c1)))
	if ae == 0 {
		goto cd
	}
	lo = m.G5
	if ae != lo {
		goto ce
	}
cd:
	fw = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	if fw != 0 {
		c1 = fw
		goto cc
	}
	c2 = 0
	u = c2
	v = c2
	bR = c2
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fz
	fA = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = lq
	af = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[36])))
	if af == fz {
		goto cg
	}
	fB = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fB {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = fB + 1
ch:
	lr = m.G27
	bS = m.Env.PyObject_Vectorcall(m, lr, cM, int32(-2147483647), af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	fC = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fC {
		goto aW
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fD
	if fD != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aW:
	fE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fE
	if bS == fE {
		goto g
	}
	fF = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < fF {
		goto aX
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = fG
	if fG != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
aX:
	fH = *(*int32)(unsafe.Add(a, uint32(aM)+92))
	bT = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = bR
	fI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fI
	if bT == fI {
		goto T
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < fJ {
		goto T
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = fK
	if fK != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
T:
	if u == 0 {
		goto U
	}
	fL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fL {
		goto U
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fM
	if fM != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
U:
	if v == 0 {
		goto V
	}
	fN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fN {
		goto V
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fO
	if fO != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
V:
	fP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fP {
		goto aY
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fQ
	if fQ != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aY:
	fR = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ls = m.G11
	if fR == ls {
		goto ci
	}
	lt = m.G13
	if fR != lt {
		goto cj
	}
ci:
	fS = 0
	fT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fT {
		dc = fS
		l = q
		b1 = fS
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = fT + 1
	fU = 0
	dc = fU
	l = q
	b1 = fU
aZ:
	gw = 0
	U = d
	e = gw
	Z = dc
	h = gw
a0:
	if b1 != 0 {
		goto ck
	}
	lF = *(*int32)(unsafe.Add(a, uint32(l)+4))
	lG = m.G11
	gx = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if lF != lG {
		goto cl
	}
	if gx <= Z {
		goto r
	}
	lH = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(lH+Z<<2)))
	gy = *(*int32)(unsafe.Add(a, uint32(dd)))
	if gy < 1073741824 {
		df = dd
		gA = gy
		goto a1
	}
	b2 = dd
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b2
	c = b2
	di = Z + 1
cm:
	gE = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gE {
		goto a3
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gF
	if gF != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	lL = m.G26
	if c == lL {
		goto a4
	}
	lM = m.G14
	if c == lM {
		goto a4
	}
	lN = m.G5
	if c != lN {
		goto cn
	}
a4:
	lO = m.G26
	gI = base.B2i32(c == lO)
co:
	if gI != 0 {
		goto cp
	}
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bc
	lP = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = lQ
	lR = m.G34
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	aN = Fn2583(m, lS, b+72, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aN
	Fn2567(m, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bc
	gJ = 127
	if aN == bc {
		b3 = gJ
		b4 = bc
		goto W
	}
	dj = 0
	Fn2626(m, aN, dj, dj)
	a = m.M
	gK = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gK {
		goto a5
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gL
	if gL != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	b3 = gJ
	b4 = dj
W:
	gU = 0
	as = e
	at = b3
	au = c
	av = b4
	aw = gU
	ax = gU
	ay = l
	az = h
	aA = t
	aB = s
	aC = k
c:
	cq = as
	d4 = at
	cr = au
	a0 = av
	a1 = aw
	a2 = ax
	a3 = ay
	cs = az
	ct = aA
	cu = aB
	cv = aC
	cw = q
	goto aK
bS:
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < d7 {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d7 + 1
cq:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bF
	kH = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l0
	aK = m.Env.PyObject_VectorcallMethod(m, kI, b+68, int32(-2147483647), bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aK
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < d8 {
		goto a6
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d9
	if d9 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
a6:
	ea = 113
	if aK != 0 {
		goto bV
	}
	eb = bF
	ec = ea
	goto bT
bX:
	bG = m.Env.PyObject_GetIter(m, q)
	a = m.M
	if bG != 0 {
		goto cr
	}
	bH = 0
	ek = bH
	el = bH
	em = bH
	en = bH
cs:
	a5 = 0
	as = 0
	at = 114
	au = a5
	av = ek
	aw = el
	ax = em
	ay = en
	az = a5
	aA = a5
	aB = a5
	aC = a5
	goto c
cr:
	kL = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(kL)+112))
	if ej != 0 {
		bI = ej
		f = bG
		cL = -1
		goto aM
	}
	cK = 0
	ek = cK
	el = cK
	em = cK
	en = bG
	goto cs
h:
	as = bv
	at = bw
	au = bu
	av = bx
	aw = by
	ax = bz
	ay = bA
	az = bB
	aA = bC
	aB = bD
	aC = bE
	goto c
a7:
	bu = d
	bv = jY
	bw = jZ
	bx = j0
	by = j1
	bz = j2
	bA = f
	bB = 0
	bC = J
	bD = K
	bE = L
	goto h
a:
	d3 = 0
	jY = Q
	jZ = R
	j0 = d3
	j1 = d3
	j2 = d3
	goto a7
X:
	jV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < jV {
		goto a8
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = jW
	if jW != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
a8:
	jX = 0
	nY = Fn2729(m)
	a = m.M
	if nY != 0 {
		Q = jX
		R = S
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d2
	nZ = m.G1
	n0 = m.G34
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	n2 = m.Env.PyErr_Format(m, n1, nZ+56032, b+48)
	a = m.M
	Q = jX
	R = S
	goto a
i:
	cp = 0
	bu = d
	bv = br
	bw = bs
	bx = cp
	by = cp
	bz = cp
	bA = bt
	bB = cp
	bC = t
	bD = s
	bE = k
	goto h
cj:
	gt = 125
	gu = 0
	b0 = m.Env.PyObject_GetIter(m, q)
	a = m.M
	if b0 != 0 {
		goto ct
	}
	bb = 0
	bu = d
	bv = gu
	bw = gt
	bx = bb
	by = bb
	bz = bb
	bA = bb
	bB = bb
	bC = t
	bD = s
	bE = k
	goto h
cu:
	gl = *(*int32)(unsafe.Add(a, uint32(aM)+92))
	bY = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = bR
	if bY == 0 {
		goto Y
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < gm {
		goto Y
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = gn
	if gn != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
Y:
	if u == 0 {
		goto Z
	}
	gp = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gp {
		goto Z
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gq
	if gq != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Z:
	bZ = 118
	if v == 0 {
		br = T
		bs = bZ
		bt = f
		goto i
	}
	gr = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gr {
		br = T
		bs = bZ
		bt = f
		goto i
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gs
	if gs != 0 {
		br = T
		bs = bZ
		bt = f
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	br = T
	bs = bZ
	bt = f
	goto i
a9:
	as = ex
	at = ey
	au = I
	av = ez
	aw = eA
	ax = eB
	ay = eC
	az = 0
	aA = J
	aB = K
	aC = L
	goto c
q:
	et = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < et {
		goto ba
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eu
	if eu != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ba:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bM
	kS = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = kT
	kU = m.G34
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	a6 = Fn2583(m, kV, b+72, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bM
	if a6 == bM {
		bN = bM
		goto aa
	}
	a7 = 0
	Fn2626(m, a6, a7, a7)
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ev {
		bN = a7
		goto aa
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = ew
	if ew != 0 {
		bN = a7
		goto aa
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	bN = a7
aa:
	bO = 0
	ex = bN
	ey = 124
	ez = bO
	eA = bO
	eB = bO
	eC = bO
	goto a9
bY:
	cQ = m.T0[bI].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cQ
	if cQ != 0 {
		d = cQ
		aL = D
		goto b0
	}
	es = m.Env.PyErr_Occurred(m)
	a = m.M
	if es == 0 {
		goto q
	}
	kP = m.G15
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	kR = Fn2615(m, es, kQ)
	a = m.M
	if kR != 0 {
		goto cv
	}
	bL = 0
	ex = bL
	ey = 114
	ez = bL
	eA = bL
	eB = bL
	eC = f
	goto a9
aN:
	*(*int32)(unsafe.Add(a, uint32(cP))) = er + 1
	bK = cP
	goto aO
bZ:
	if eo <= D {
		goto q
	}
	cO = *(*int32)(unsafe.Add(a, uint32(f+16+D<<2)))
	eq = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < eq {
		bK = cO
		goto aO
	}
	cP = cO
	er = eq
	goto aN
cv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
b2:
	eK = 0
	eL = m.Env.PyObject_IsTrue(m, N)
	a = m.M
	if eL < eK {
		Q = eK
		R = eJ
		goto a
	}
	eM = eL
	goto b3
b6:
	cT = eW + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cT
	if cT == 0 {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	eY = cT
cx:
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eZ
	if eZ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto O
cw:
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	eX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eX {
		goto O
	}
	eY = eX
	goto cx
b8:
	r = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if r == 0 {
		Q = T
		R = S
		goto a
	}
	ff = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ff {
		goto bb
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fg
	if fg != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bb:
	fh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fh
	lh = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(lh)+112))
	ba = m.T0[bQ].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ba
	li = m.G1
	if ba != 0 {
		goto cy
	}
	d1 = fh
	d2 = li + 29282
	goto X
cz:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a9
	fa = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fa {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = fa + 1
cA:
	cY = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cY
	fb = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < fb {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = fb + 1
cB:
	cZ = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cZ
	fc = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < fc {
		c0 = a9
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = fc + 1
	c0 = a9
	goto aU
aT:
	if a8 < 4 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3
	la = m.G1
	lb = m.G34
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	ld = m.Env.PyErr_Format(m, lc, la+107293, b+16)
	a = m.M
	Q = T
	R = S
	goto a
b7:
	e7 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if e7 == 3 {
		goto cz
	}
	a8 = e7
	goto aT
cC:
	cX = 0
	if a8 < cX {
		Q = cX
		R = S
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a8
	e8 = m.G1
	if a8 == 1 {
		goto cD
	}
	e9 = 29282
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e8 + e9
	le = m.G34
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	lg = m.Env.PyErr_Format(m, lf, e8+56032, b+32)
	a = m.M
	Q = cX
	R = S
	goto a
cD:
	e9 = 107829
	goto cE
cy:
	fi = m.T0[bQ].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fi
	lj = m.G1
	if fi == 0 {
		d1 = 1
		d2 = lj + 107829
		goto X
	}
	fj = m.T0[bQ].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fj
	lk = m.G1
	if fj == 0 {
		d1 = 2
		d2 = lk + 29282
		goto X
	}
	fk = 0
	ll = m.T0[bQ].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	lm = Fn2728(m, ll, 3)
	a = m.M
	if !(fk <= lm) {
		fl = 0
		jY = fl
		jZ = S
		j0 = fk
		j1 = fl
		j2 = r
		goto a7
	}
	fm = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fm {
		k = ba
		goto P
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fn
	if fn != 0 {
		k = ba
		goto P
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = ba
	goto P
ce:
	fx = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fx {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = fx + 1
cF:
	c3 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < fy {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = fy + 1
cG:
	lp = m.Env.PyException_GetTraceback(m, ae)
	a = m.M
	u = c3
	v = lp
	bR = ae
	goto cf
g:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c4
	bV = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bV == c4 {
		goto ab
	}
	fX = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < fX {
		goto ab
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = fY
	if fY != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
ab:
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c5
	fZ = *(*int32)(unsafe.Add(a, uint32(aM)+88))
	lu = m.G34
	if fZ == c5 {
		goto s
	}
	ag = *(*int32)(unsafe.Add(a, uint32(fZ)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(lu)))
	if ag == Y {
		goto ac
	}
	lv = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(lv)+84))
	if f0&67108864 == 0 {
		goto cH
	}
	lw = Fn2704(m, ag, Y)
	a = m.M
	c9 = lw
bc:
	if c9 == 0 {
		goto s
	}
ac:
	f5 = m.G1
	Fn2591(m, f5+5748, 118, f5+2886)
	a = m.M
	Fn2705(m, aM, b+92, b+88, b+80)
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(b)+92))
	f6 = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < f6 {
		goto bd
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = f7
	if f7 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	db = *(*int32)(unsafe.Add(a, uint32(b)+88))
	f8 = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < f8 {
		goto be
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = f9
	if f9 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
be:
	ga = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ga
	bW = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bW == ga {
		goto ad
	}
	gb = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < gb {
		goto ad
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = gc
	if gc != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
ad:
	gd = *(*int32)(unsafe.Add(a, uint32(aM)+92))
	bX = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = bR
	ge = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ge
	if bX == ge {
		goto ae
	}
	gf = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < gf {
		goto ae
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = gg
	if gg != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
ae:
	if u == 0 {
		goto af
	}
	gh = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gh {
		goto af
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gi
	if gi != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
af:
	if v == 0 {
		I = d
		D = aL
		J = t
		K = s
		L = k
		goto f
	}
	gj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gj {
		I = d
		D = aL
		J = t
		K = s
		L = k
		goto f
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gk
	if gk != 0 {
		I = d
		D = aL
		J = t
		K = s
		L = k
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	I = d
	D = aL
	J = t
	K = s
	L = k
	goto f
cg:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bU == 0 {
		goto g
	}
	fV = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < fV {
		goto g
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = fW
	if fW != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
	goto g
s:
	goto cu
cH:
	lx = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	ly = *(*int32)(unsafe.Add(a, uint32(lx)+84))
	if -1 < ly {
		goto t
	}
	if -1 < f0 {
		goto t
	}
	lz = *(*int32)(unsafe.Add(a, uint32(ag)+84))
	if lz&1073741824 == 0 {
		goto t
	}
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+87)))
	if lA&64 == 0 {
		goto t
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ag)+172))
	if c6 == 0 {
		goto cI
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(c6)+8))
	if f1 < 1 {
		goto s
	}
	f2 = f1
	c7 = c6 + 16
cJ:
	lB = *(*int32)(unsafe.Add(a, uint32(c7)))
	if lB == Y {
		goto ac
	}
	f3 = f2 + -1
	if f3 == 0 {
		goto s
	}
	f2 = f3
	c7 = c7 + 4
	goto cJ
t:
	lD = m.Env.PyErr_GivenExceptionMatches(m, ag, Y)
	a = m.M
	c9 = lD
	goto bc
cI:
	c8 = ag
cK:
	if c8 == 0 {
		goto cL
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(c8)+128))
	if f4 != Y {
		c8 = f4
		goto cK
	}
	goto ac
cL:
	lC = m.G23
	c9 = base.B2i32(Y == lC)
	goto bc
ct:
	lE = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	gv = *(*int32)(unsafe.Add(a, uint32(lE)+112))
	if gv == 0 {
		br = gu
		bs = gt
		bt = b0
		goto i
	}
	dc = -1
	l = b0
	b1 = gv
	goto aZ
ag:
	jU = 0
	as = dY
	at = dZ
	au = c
	av = jU
	aw = dk
	ax = jU
	ay = l
	az = d0
	aA = t
	aB = s
	aC = k
	goto c
bf:
	dY = aZ
	dZ = 136
	d0 = P
	goto ag
u:
	jS = *(*int32)(unsafe.Add(a, uint32(z)+16))
	co = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if jS <= co {
		goto bg
	}
	if co <= jS>>1 {
		goto bg
	}
	jT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < jT {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = jT + 1
cM:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = co + 1
	nW = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(nW+co<<2))) = P
	U = c
	e = aZ
	Z = di
	h = P
	goto a0
ah:
	aZ = dW
	P = dX
	goto u
bh:
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	dW = jQ
	dX = jR
	goto ah
d:
	jJ = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	cn = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = ak
	if cn == 0 {
		goto ai
	}
	jK = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < jK {
		goto ai
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = jL
	if jL != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
ai:
	if x == 0 {
		goto aj
	}
	jM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jM {
		goto aj
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = jN
	if jN != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aj:
	if A == 0 {
		goto ak
	}
	jO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jO {
		goto ak
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = jP
	if jP != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	as = ar
	at = an
	au = c
	av = ao
	aw = ap
	ax = aq
	ay = l
	az = h
	aA = t
	aB = s
	aC = k
	goto c
bi:
	jI = 0
	an = jF
	ao = jG
	ap = jI
	aq = jI
	ar = jH
	goto d
bj:
	jF = jD
	jG = jE
	jH = e
	goto bi
bk:
	jD = 132
	jE = jC
	goto bj
bl:
	jC = 0
	goto bk
bm:
	mw = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[40])))
	mx = *(*int32)(unsafe.Add(a, uint32(am)+4))
	hN = *(*int32)(unsafe.Add(a, uint32(mx)+72))
	if hN == 0 {
		goto cN
	}
	my = m.T0[hN].(func(*base.Module, int32, int32) int32)(m, am, hM)
	a = m.M
	n = my
cO:
	if n == 0 {
		goto bl
	}
	hO = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hO {
		goto bn
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hP
	if hP != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	if i == n {
		cd = 1
		goto al
	}
	mA = *(*int32)(unsafe.Add(a, uint32(i)+4))
	mB = *(*int32)(unsafe.Add(a, uint32(mA)+84))
	if -1 < mB {
		goto am
	}
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if mC&64 == 0 {
		goto am
	}
	mD = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(mD)+84))
	if -1 < hQ {
		goto bo
	}
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if mE&64 == 0 {
		goto bo
	}
	hR = 1
	if i == n {
		bf = hR
		goto j
	}
	dA = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if dA == 0 {
		goto cP
	}
	hS = *(*int32)(unsafe.Add(a, uint32(dA)+8))
	if 1 <= hS {
		goto cQ
	}
	hW = 0
cR:
	cd = hW
al:
	h4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < h4 {
		goto bp
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = h5
	if h5 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bp:
	if ad == 0 {
		goto bq
	}
	mN = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	if mN == W {
		goto bq
	}
	mO = m.Env.PyException_SetTraceback(m, ad, W)
	a = m.M
bq:
	ce = *(*int32)(unsafe.Add(a, uint32(aa)+88))
	*(*int32)(unsafe.Add(a, uint32(aa)+88)) = ad
	if ce == 0 {
		goto an
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < h6 {
		goto an
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = h7
	if h7 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
an:
	if i == 0 {
		goto ao
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < h8 {
		goto ao
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = h9
	if h9 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ao:
	if W == 0 {
		goto ap
	}
	ia = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ia {
		goto ap
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ib
	if ib != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ap:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cf
	if cd != 0 {
		goto cS
	}
	jD = 131
	jE = cf
	goto bj
k:
	mu = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[41])))
	hL = m.Env.PyBytes_Join(m, mv, z)
	a = m.M
	if hL == 0 {
		goto cT
	}
	cB = e
	cC = aT
	cD = hL
	cE = h
	cF = t
	cG = s
	cH = k
	cI = q
	goto bU
br:
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	aT = hK
	goto k
r:
	gC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gC {
		aT = U
		goto k
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gD
	if gD == 0 {
		hK = U
		goto br
	}
	aT = U
	goto k
ck:
	dg = m.T0[b1].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dg
	if dg != 0 {
		c = dg
		di = Z
		goto cm
	}
	gB = m.Env.PyErr_Occurred(m)
	a = m.M
	if gB == 0 {
		goto r
	}
	lI = m.G15
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	lK = Fn2615(m, gB, lJ)
	a = m.M
	if lK != 0 {
		goto cU
	}
	dh = 0
	bu = U
	bv = e
	bw = 125
	bx = dh
	by = dh
	bz = dh
	bA = l
	bB = h
	bC = t
	bD = s
	bE = k
	goto h
a1:
	*(*int32)(unsafe.Add(a, uint32(df))) = gA + 1
	b2 = df
	goto a2
cl:
	if gx <= Z {
		goto r
	}
	de = *(*int32)(unsafe.Add(a, uint32(l+16+Z<<2)))
	gz = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < gz {
		b2 = de
		goto a2
	}
	df = de
	gA = gz
	goto a1
cU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
b:
	gV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gV {
		goto bs
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gW
	if gW != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	if ai != 0 {
		goto cV
	}
	aa = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	mb = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	dq = mb
cW:
	aj = *(*int32)(unsafe.Add(a, uint32(dq)))
	if aj == 0 {
		goto cX
	}
	mc = m.G5
	if aj != mc {
		goto cY
	}
cX:
	gX = *(*int32)(unsafe.Add(a, uint32(dq)+4))
	if gX != 0 {
		dq = gX
		goto cW
	}
	dr = 0
	ak = dr
	x = dr
	A = dr
cZ:
	g0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g0
	g1 = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[42])))
	dt = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[43])))
	mf = *(*int32)(unsafe.Add(a, uint32(dt)+12))
	bd = m.Env.X_PyDict_GetItem_KnownHash(m, me, dt, mf)
	a = m.M
	if bd == g0 {
		goto c0
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < g2 {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = g2 + 1
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bd
	ab = bd
c2:
	mj = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[44])))
	mk = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	g5 = *(*int32)(unsafe.Add(a, uint32(mk)+72))
	if g5 == 0 {
		goto c3
	}
	ml = m.T0[g5].(func(*base.Module, int32, int32) int32)(m, ab, g4)
	a = m.M
	O = ml
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O
	if O == 0 {
		b7 = ab
		goto bt
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < g6 {
		goto bu
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = g7
	if g7 != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bu:
	g8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g8
	mn = *(*int32)(unsafe.Add(a, uint32(O)+4))
	mo = m.G32
	if mn == mo {
		goto c5
	}
	ac = g8
	al = O
	b5 = -2147483647
	b6 = cM
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	aQ = Fn2583(m, al, b6, b5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aQ
	if ac == 0 {
		goto ar
	}
	hd = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < hd {
		goto ar
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = he
	if he != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	hf = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hf {
		goto bv
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hg
	if hg != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bv:
	hh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hh
	if aQ == hh {
		goto c6
	}
	if h == 0 {
		goto as
	}
	hi = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hi {
		goto as
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = hj
	if hj != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
as:
	hk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hk
	if x == hk {
		goto at
	}
	hl = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hl {
		goto at
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hm
	if hm != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
at:
	if ak == 0 {
		goto au
	}
	hn = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hn {
		goto au
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ho
	if ho != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
au:
	if A == 0 {
		dW = e
		dX = aQ
		goto ah
	}
	hp = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < hp {
		dW = e
		dX = aQ
		goto ah
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = hq
	if hq != 0 {
		aZ = e
		P = aQ
		goto u
	}
	jQ = e
	jR = aQ
	goto bh
cn:
	gG = 0
	gH = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if gG <= gH {
		gI = gH
		goto co
	}
	b3 = 126
	b4 = gG
	goto W
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	gM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gM {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gM + 1
c7:
	gN = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = lT
	lU = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	w = m.Env.PyObject_VectorcallMethod(m, lU, b+68, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	gO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gO {
		goto bw
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gP
	if gP != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bw:
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dk
	dl = 128
	if w == dk {
		dY = e
		dZ = dl
		d0 = h
		goto ag
	}
	lV = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[47])))
	lW = m.G5
	if ah != lW {
		goto c8
	}
	lX = m.G5
	if w == lX {
		ai = 1
		goto b
	}
av:
	V = m.Env.PyObject_RichCompare(m, w, ah, int32(2))
	a = m.M
	if V == 0 {
		dY = e
		dZ = dl
		d0 = h
		goto ag
	}
	l6 = m.G26
	if V == l6 {
		goto bx
	}
	l7 = m.G14
	if V == l7 {
		goto bx
	}
	l8 = m.G5
	if V != l8 {
		goto c9
	}
bx:
	l9 = m.G26
	dp = base.B2i32(V == l9)
da:
	gR = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gR {
		goto by
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gS
	if gS != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
by:
	gT = 0
	if gT <= dp {
		ai = dp
		goto b
	}
	b3 = dl
	b4 = gT
	goto W
c8:
	dm = *(*int32)(unsafe.Add(a, uint32(w)+4))
	lY = m.G25
	if dm == lY {
		goto av
	}
	lZ = m.G27
	if dm != lZ {
		goto db
	}
	if w != ah {
		goto av
	}
	ai = 1
	goto b
db:
	l1 = m.G42
	if dm != l1 {
		goto av
	}
	if w == ah {
		ai = 1
		goto b
	}
	dn = *(*int32)(unsafe.Add(a, uint32(w)+8))
	l2 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if dn != l2 {
		goto bz
	}
	l3 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	l4 = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+16)))
	if l3 != l4 {
		goto bz
	}
	do = 1
	if dn == do {
		ai = do
		goto b
	}
	gQ = 16
	l5 = m.Env.Memcmp(m, w+gQ, ah+gQ, dn)
	a = m.M
	if l5 == 0 {
		ai = do
		goto b
	}
bz:
	ai = 0
	goto b
c9:
	ma = m.Env.PyObject_IsTrue(m, V)
	a = m.M
	dp = ma
	goto da
cV:
	hI = *(*int32)(unsafe.Add(a, uint32(l)))
	if hI <= 1073741823 {
		goto dc
	}
	aT = c
	goto k
cY:
	gY = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gY {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = gY + 1
dd:
	ds = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	gZ = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < gZ {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = gZ + 1
de:
	md = m.Env.PyException_GetTraceback(m, aj)
	a = m.M
	ak = aj
	x = ds
	A = md
	goto cZ
e:
	hu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = hu
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if b8 == hu {
		goto aw
	}
	hv = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < hv {
		goto aw
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = hw
	if hw != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
aw:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if b9 == 0 {
		goto ax
	}
	hx = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < hx {
		goto ax
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = hy
	if hy != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
ax:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ca == 0 {
		goto ay
	}
	hz = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < hz {
		goto ay
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = hA
	if hA != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
ay:
	ad = *(*int32)(unsafe.Add(a, uint32(aa)+88))
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(aa)+88)) = dx
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dx
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dx
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ad
	if ad != 0 {
		goto df
	}
	hB = 0
	W = hB
	i = hB
az:
	hE = m.G1
	mp = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[42])))
	dy = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[43])))
	mq = *(*int32)(unsafe.Add(a, uint32(dy)+12))
	be = m.Env.X_PyDict_GetItem_KnownHash(m, mp, dy, mq)
	a = m.M
	if be == 0 {
		goto dg
	}
	hF = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < hF {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = hF + 1
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = be
	am = be
	goto bm
c0:
	g3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g3 == 0 {
		goto di
	}
	mg = m.G20
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	mi = m.Env.PyErr_GivenExceptionMatches(m, g3, mh)
	a = m.M
	if mi == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
di:
	du = Fn2594(m, dt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = du
	if du == 0 {
		goto e
	}
	ab = du
	goto c2
c3:
	mm = m.Env.PyObject_GetAttr(m, ab, g4)
	a = m.M
	O = mm
	goto c4
bt:
	hs = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < hs {
		goto e
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = ht
	if ht != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
	goto e
c5:
	aO = *(*int32)(unsafe.Add(a, uint32(O)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(O)+8))
	g9 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < g9 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = g9 + 1
dj:
	ha = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ha {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = ha + 1
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aP
	dv = 2
	dw = b + 68
	hb = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < hb {
		ac = aO
		al = aP
		b5 = dv
		b6 = dw
		goto aq
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hc
	if hc != 0 {
		ac = aO
		al = aP
		b5 = dv
		b6 = dw
		goto aq
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	ac = aO
	al = aP
	b5 = dv
	b6 = dw
	goto aq
c6:
	hr = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if hr == 0 {
		goto e
	}
	b7 = hr
	goto bt
df:
	aR = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aR
	hC = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < hC {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = hC + 1
dl:
	aS = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aS
	if aS == 0 {
		W = 0
		i = aR
		goto az
	}
	hD = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hD {
		W = aS
		i = aR
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = hD + 1
	W = aS
	i = aR
	goto az
dg:
	hG = m.Env.PyErr_Occurred(m)
	a = m.M
	if hG == 0 {
		goto bA
	}
	mr = m.G20
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	mt = m.Env.PyErr_GivenExceptionMatches(m, hG, ms)
	a = m.M
	if mt != 0 {
		goto dm
	}
	hH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = hH
	jC = hH
	goto bk
bA:
	dz = Fn2594(m, dy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dz
	if dz != 0 {
		am = dz
		goto bm
	}
	goto bl
dm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bA
dc:
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hJ
	if hJ != 0 {
		aT = c
		goto k
	}
	hK = c
	goto br
cT:
	cb = 0
	bu = aT
	bv = e
	bw = 138
	bx = cb
	by = cb
	bz = cb
	bA = cb
	bB = h
	bC = t
	bD = s
	bE = k
	goto h
cN:
	mz = m.Env.PyObject_GetAttr(m, am, hM)
	a = m.M
	n = mz
	goto cO
am:
	mM = m.Env.PyErr_GivenExceptionMatches(m, i, n)
	a = m.M
	cd = mM
	goto al
bo:
	if hQ&67108864 == 0 {
		goto am
	}
	dE = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if 1 <= dE {
		goto dn
	}
	dK = 0
bB:
	cd = dK
	goto al
j:
	hW = bf
	goto cR
cP:
	dD = i
do:
	if dD == 0 {
		goto dp
	}
	hV = *(*int32)(unsafe.Add(a, uint32(dD)+128))
	if hV != n {
		dD = hV
		goto do
	}
	bf = hR
	goto j
cQ:
	dB = dA + 16
	dC = hS + -1
dq:
	hT = *(*int32)(unsafe.Add(a, uint32(dB)))
	hU = base.B2i32(hT == n)
	if hT == n {
		bf = hU
		goto j
	}
	if dC != 0 {
		dB = dB + 4
		dC = dC + -1
		goto dq
	}
	bf = hU
	goto j
dp:
	mF = m.G23
	bf = base.B2i32(n == mF)
	goto j
dn:
	dF = n + 16
	hX = dE
dr:
	mG = *(*int32)(unsafe.Add(a, uint32(dF)))
	if i == mG {
		goto ds
	}
	hY = hX + -1
	if hY != 0 {
		dF = dF + 4
		hX = hY
		goto dr
	}
	dG = 0
dt:
	aU = *(*int32)(unsafe.Add(a, uint32(n+16+dG<<2)))
	mH = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	mI = *(*int32)(unsafe.Add(a, uint32(mH)+84))
	if -1 < mI {
		goto l
	}
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+87)))
	if mJ&64 == 0 {
		goto l
	}
	cc = 1
	if i == aU {
		bg = cc
		goto m
	}
	dH = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if dH == 0 {
		goto du
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(dH)+8))
	if hZ < 1 {
		goto l
	}
	dI = dH + 16
	h0 = hZ
dv:
	mK = *(*int32)(unsafe.Add(a, uint32(dI)))
	if mK == aU {
		bg = cc
		goto m
	}
	h1 = h0 + -1
	if h1 == 0 {
		goto l
	}
	dI = dI + 4
	h0 = h1
	goto dv
ds:
	dK = 1
	goto bB
m:
	dK = bg
	goto bB
dw:
	bg = 0
	goto m
l:
	h3 = dG + 1
	if h3 != dE {
		dG = h3
		goto dt
	}
	goto dw
du:
	dJ = i
dx:
	if dJ == 0 {
		goto dy
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(dJ)+128))
	if h2 != aU {
		dJ = h2
		goto dx
	}
	bg = cc
	goto m
dy:
	mL = m.G23
	if aU == mL {
		bg = cc
		goto m
	}
	goto l
cS:
	ic = m.G1
	Fn2591(m, ic+5748, 131, ic+2886)
	a = m.M
	Fn2705(m, aa, b+88, b+84, b+80)
	a = m.M
	bh = 0
	cg = 134
	y = Fn2708(m, c, bh, bh)
	a = m.M
	if y == bh {
		goto aA
	}
	id = *(*int32)(unsafe.Add(a, uint32(y)+4))
	mP = m.G27
	mQ = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[48])))
	if id != mP {
		goto dz
	}
	dL = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if dL&1 == 0 {
		goto dA
	}
	mR = m.Env.PyLong_FromLong(m, int32(-32))
	a = m.M
	j = mR
n:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	if j != 0 {
		goto dB
	}
	ik = 0
	an = cg
	ao = ik
	ap = ik
	aq = y
	ar = e
	goto d
o:
	an = bo
	ao = bp
	ap = 0
	aq = bh
	ar = bq
	goto d
aA:
	bo = cg
	bp = 0
	bq = e
	goto o
dC:
	ii = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if ig != 0 {
		goto dD
	}
	ij = ii
dE:
	m0 = m.Env.PyLong_FromLong(m, ij+-32)
	a = m.M
	j = m0
	goto n
dz:
	mX = m.G25
	if id != mX {
		goto dF
	}
	n9 = *(*float64)(unsafe.Add(a, uint32(y)+8))
	mY = m.Env.PyFloat_FromDouble(m, base.F64_add(n9, float64(-32)))
	a = m.M
	j = mY
	goto n
dA:
	ig = dL & 2
	ih = int32(uint32(dL) >> 3)
	if ih == 1 {
		goto dC
	}
	if ih != 2 {
		goto dG
	}
	n3 = int64(*(*uint32)(unsafe.Add(a, uint32(y)+16)))
	n4 = int64(*(*uint32)(unsafe.Add(a, uint32(y)+12)))
	kA = n3<<30 | n4
	if ig != 0 {
		goto dH
	}
	kB = kA
dI:
	mS = m.Env.PyLong_FromLongLong(m, kB+-32)
	a = m.M
	j = mS
	goto n
dG:
	mT = m.G27
	mU = *(*int32)(unsafe.Add(a, uint32(mT)+48))
	mV = *(*int32)(unsafe.Add(a, uint32(mU)+4))
	mW = m.T0[mV].(func(*base.Module, int32, int32) int32)(m, y, ie)
	a = m.M
	j = mW
	goto n
dH:
	kB = 0 - kA
	goto dI
dF:
	mZ = m.Env.PyNumber_Subtract(m, y, ie)
	a = m.M
	j = mZ
	goto n
dD:
	ij = 0 - ii
	goto dE
dB:
	il = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < il {
		goto bC
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = im
	if im != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bC:
	m1 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m2 = m.G27
	if m1 != m2 {
		goto dJ
	}
	in = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if in&1 == 0 {
		goto dK
	}
	io = *(*int32)(unsafe.Add(a, uint32(j)))
	if io <= 1073741823 {
		goto dL
	}
	p = j
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	it = *(*int32)(unsafe.Add(a, uint32(p)+4))
	m8 = m.G27
	m9 = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[49])))
	if it != m8 {
		goto dM
	}
	dO = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if dO&1 == 0 {
		goto dN
	}
	iv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < iv {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = iv + 1
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
dP:
	iz = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < iz {
		goto bD
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = iA
	if iA != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bD:
	F = *(*int32)(unsafe.Add(a, uint32(b)+92))
	iB = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ni = m.G27
	nj = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[50])))
	if iB != ni {
		goto dQ
	}
	dP = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if dP&1 == 0 {
		goto dR
	}
	iC = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < iC {
		o = aV
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = iC + 1
	o = aV
bE:
	iH = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < iH {
		goto bF
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = iI
	if iI != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	nt = *(*int32)(unsafe.Add(a, uint32(o)+4))
	nu = m.G27
	nv = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[51])))
	if nt != nu {
		goto dS
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if dQ&1 == 0 {
		goto dT
	}
	iK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < iK {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = iK + 1
dU:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = o
	G = o
dV:
	iQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < iQ {
		goto bG
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = iR
	if iR != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bG:
	if e == 0 {
		goto aC
	}
	iS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < iS {
		goto aC
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = iT
	if iT != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aC:
	iU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = iU
	iV = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[42])))
	dS = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[43])))
	nE = *(*int32)(unsafe.Add(a, uint32(dS)+12))
	bj = m.Env.X_PyDict_GetItem_KnownHash(m, nD, dS, nE)
	a = m.M
	if bj == iU {
		goto dW
	}
	iW = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < iW {
		X = bj
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = iW + 1
	X = bj
bH:
	nI = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[44])))
	nJ = *(*int32)(unsafe.Add(a, uint32(X)+4))
	i0 = *(*int32)(unsafe.Add(a, uint32(nJ)+72))
	if i0 == 0 {
		goto dX
	}
	nK = m.T0[i0].(func(*base.Module, int32, int32) int32)(m, X, iZ)
	a = m.M
	B = nK
dY:
	bk = 135
	if B != 0 {
		goto dZ
	}
	an = bk
	ao = 0
	ap = X
	aq = bh
	ar = G
	goto d
bI:
	if 1073741823 < dN {
		p = ch
		goto aB
	}
	is = dN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = is
	if is != 0 {
		p = ch
		goto aB
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	p = ch
	goto aB
bJ:
	if dM == 0 {
		goto aA
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(j)))
	dN = m7
	ch = dM
	goto bI
dJ:
	m4 = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[52])))
	m6 = m.Env.PyNumber_And(m, j, m5)
	a = m.M
	dM = m6
	goto bJ
dK:
	iq = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if in&2 == 0 {
		ir = iq
		goto d0
	}
	ir = 1073741824 - iq
d0:
	m3 = m.Env.PyLong_FromLong(m, ir&63)
	a = m.M
	dM = m3
	goto bJ
dL:
	ip = io + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = ip
	dN = ip
	ch = j
	goto bI
v:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bi
	if bi != 0 {
		goto dP
	}
	iy = 0
	an = cg
	ao = iy
	ap = iy
	aq = p
	ar = e
	goto d
d1:
	ne = m.G27
	nf = *(*int32)(unsafe.Add(a, uint32(ne)+48))
	ng = *(*int32)(unsafe.Add(a, uint32(nf)+8))
	nh = m.T0[ng].(func(*base.Module, int32, int32) int32)(m, p, iu)
	a = m.M
	bi = nh
	goto v
dM:
	nb = m.G25
	if it != nb {
		goto d2
	}
	oa = *(*float64)(unsafe.Add(a, uint32(p)+8))
	nc = m.Env.PyFloat_FromDouble(m, base.F64_mul(oa, float64(4)))
	a = m.M
	bi = nc
	goto v
dN:
	if dO&-8 != 8 {
		goto d1
	}
	iw = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if dO&2 != 0 {
		goto d3
	}
	ix = iw
d4:
	na = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(ix)<<2)
	a = m.M
	bi = na
	goto v
d3:
	ix = 0 - iw
	goto d4
d2:
	nd = m.Env.PyNumber_Multiply(m, p, iu)
	a = m.M
	bi = nd
	goto v
p:
	if aW == 0 {
		goto aA
	}
	o = aW
	goto bE
d5:
	iF = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if iD != 0 {
		goto d6
	}
	iG = iF
d7:
	ns = m.Env.PyLong_FromLong(m, iG+5)
	a = m.M
	aW = ns
	goto p
dQ:
	np = m.G25
	if iB != np {
		goto d8
	}
	ob = *(*float64)(unsafe.Add(a, uint32(F)+8))
	nq = m.Env.PyFloat_FromDouble(m, base.F64_add(ob, float64(5)))
	a = m.M
	aW = nq
	goto p
dR:
	iD = dP & 2
	iE = int32(uint32(dP) >> 3)
	if iE == 1 {
		goto d5
	}
	if iE != 2 {
		goto d9
	}
	n5 = int64(*(*uint32)(unsafe.Add(a, uint32(F)+16)))
	n6 = int64(*(*uint32)(unsafe.Add(a, uint32(F)+12)))
	kC = n5<<30 | n6
	if iD != 0 {
		goto ea
	}
	kD = kC
eb:
	nk = m.Env.PyLong_FromLongLong(m, kD+5)
	a = m.M
	aW = nk
	goto p
d9:
	nl = m.G27
	nm = *(*int32)(unsafe.Add(a, uint32(nl)+48))
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	no = m.T0[nn].(func(*base.Module, int32, int32) int32)(m, F, aV)
	a = m.M
	aW = no
	goto p
ea:
	kD = 0 - kC
	goto eb
d8:
	nr = m.Env.PyNumber_Add(m, F, aV)
	a = m.M
	aW = nr
	goto p
d6:
	iG = 0 - iF
	goto d7
w:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aX
	if aX != 0 {
		G = aX
		goto dV
	}
	iP = 0
	an = cg
	ao = iP
	ap = iP
	aq = o
	ar = e
	goto d
ec:
	iN = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if iL != 0 {
		goto ed
	}
	dR = iN
ee:
	iO = base.I32_div_s(dR, int32(3))
	nC = m.Env.PyLong_FromLong(m, (iO*-3+dR)>>31+iO)
	a = m.M
	aX = nC
	goto w
dS:
	nB = m.Env.PyNumber_FloorDivide(m, o, iJ)
	a = m.M
	aX = nB
	goto w
dT:
	iL = dQ & 2
	iM = int32(uint32(dQ) >> 3)
	if iM == 1 {
		goto ec
	}
	if iM != 2 {
		goto ef
	}
	n7 = int64(*(*uint32)(unsafe.Add(a, uint32(o)+16)))
	n8 = int64(*(*uint32)(unsafe.Add(a, uint32(o)+12)))
	kE = n7<<30 | n8
	if iL != 0 {
		goto eg
	}
	d6 = kE
eh:
	kF = base.I64_div_s(d6, int64(3))
	nw = m.Env.PyLong_FromLongLong(m, (kF*-3+d6)>>63+kF)
	a = m.M
	aX = nw
	goto w
ef:
	nx = m.G27
	ny = *(*int32)(unsafe.Add(a, uint32(nx)+48))
	nz = *(*int32)(unsafe.Add(a, uint32(ny)+116))
	nA = m.T0[nz].(func(*base.Module, int32, int32) int32)(m, o, iJ)
	a = m.M
	aX = nA
	goto w
eg:
	d6 = 0 - kE
	goto eh
ed:
	dR = 0 - iN
	goto ee
bK:
	bo = 135
	bp = 0
	bq = G
	goto o
dW:
	iX = m.Env.PyErr_Occurred(m)
	a = m.M
	if iX == 0 {
		goto ei
	}
	nF = m.G20
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	nH = m.Env.PyErr_GivenExceptionMatches(m, iX, nG)
	a = m.M
	if nH == 0 {
		goto bK
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ei:
	iY = Fn2594(m, dS)
	a = m.M
	if iY == 0 {
		goto bK
	}
	X = iY
	goto bH
dX:
	nL = m.Env.PyObject_GetAttr(m, X, iZ)
	a = m.M
	B = nL
	goto dY
dZ:
	i1 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < i1 {
		goto bL
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = i2
	if i2 != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bL:
	i3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(i3)+56))
	if dT == 0 {
		goto bM
	}
	nM = *(*int32)(unsafe.Add(a, uint32(dT)+4))
	if nM == 0 {
		goto bM
	}
	i4 = m.G5
	bl = m.Env.PySlice_New(m, i4, G, i4)
	a = m.M
	if bl == 0 {
		bo = bk
		bp = B
		bq = G
		goto o
	}
	nN = *(*int32)(unsafe.Add(a, uint32(dT)+4))
	bm = m.T0[nN].(func(*base.Module, int32, int32) int32)(m, c, bl)
	a = m.M
	i5 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < i5 {
		goto bN
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = i6
	if i6 != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bN:
	if bm == 0 {
		bo = bk
		bp = B
		bq = G
		goto o
	}
	nO = *(*int32)(unsafe.Add(a, uint32(B)+4))
	nP = m.G32
	if nO == nP {
		goto ej
	}
	aY = 0
	bn = B
	jb = -2147483647
	jc = cM
ek:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aY
	nQ = Fn2583(m, bn, jc, jb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = nQ
	if aY == 0 {
		goto aD
	}
	jd = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < jd {
		goto aD
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = je
	if je != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aD:
	jf = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < jf {
		goto bO
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = jg
	if jg != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bO:
	jh = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < jh {
		goto bP
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = ji
	if ji != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bP:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ci != 0 {
		goto el
	}
	jF = bk
	jG = 0
	jH = G
	goto bi
bQ:
	aZ = G
	P = ci
	goto u
bM:
	nR = *(*int32)(unsafe.Add(a, uint32(i3)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = nR
	nS = m.G1
	nT = m.G16
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	nV = m.Env.PyErr_Format(m, nU, nS+72129, b)
	a = m.M
	bo = bk
	bp = B
	bq = G
	goto o
ej:
	dU = *(*int32)(unsafe.Add(a, uint32(B)+8))
	dV = *(*int32)(unsafe.Add(a, uint32(B)+12))
	i7 = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < i7 {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(dV))) = i7 + 1
em:
	i8 = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < i8 {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = i8 + 1
en:
	i9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < i9 {
		goto bR
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ja
	if ja != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bR:
	aY = dV
	bn = dU
	jb = 2
	jc = b + 68
	goto ek
el:
	if h == 0 {
		goto aE
	}
	jj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < jj {
		goto aE
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = jk
	if jk != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aE:
	jl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = jl
	cj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cj == jl {
		goto aF
	}
	jm = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < jm {
		goto aF
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = jn
	if jn != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
aF:
	jo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = jo
	ck = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ck == jo {
		goto aG
	}
	jp = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < jp {
		goto aG
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = jq
	if jq != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
aG:
	jr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jr
	cl = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cl == jr {
		goto aH
	}
	js = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < js {
		goto aH
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = jt
	if jt != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
aH:
	ju = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	cm = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = ak
	jv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = jv
	if cm == jv {
		goto aI
	}
	jw = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < jw {
		goto aI
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = jx
	if jx != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
aI:
	if x == 0 {
		goto aJ
	}
	jy = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jy {
		goto aJ
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = jz
	if jz != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aJ:
	if A == 0 {
		goto bQ
	}
	jA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jA {
		goto bQ
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = jB
	if jB == 0 {
		jQ = G
		jR = ci
		goto bh
	}
	aZ = G
	P = ci
	goto u
ak:
	as = ar
	at = an
	au = c
	av = ao
	aw = ap
	ax = aq
	ay = l
	az = h
	aA = t
	aB = s
	aC = k
	goto c
bg:
	nX = m.Env.PyList_Append(m, z, P)
	a = m.M
	if nX != -1 {
		U = c
		e = aZ
		Z = di
		h = P
		goto a0
	}
	goto bf
	goto bf
}
func Fn8400(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	mi = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = mi
	qh = *(*int64)(unsafe.Add(a, uint32(fi)+uint32(_consts[54])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cQ + 69590
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cQ + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cQ + 29282
	ml = m.G16
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	mn = m.Env.PyErr_Format(m, mm, cQ+107209, b+80)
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
	Fn8166(m, mc+69567, 122, mc+1010)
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
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dZ + 69590
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dZ + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dZ + 29282
	qe = m.G16
	qf = *(*int32)(unsafe.Add(a, uint32(qe)))
	qg = m.Env.PyErr_Format(m, qf, dZ+107209, b+112)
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
	ft = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[55])))
	mx = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(mx)+72))
	if fu == 0 {
		goto bJ
	}
	my = m.T0[fu].(func(*base.Module, int32, int32) int32)(m, k, ft)
	a = m.M
	C = my
bK:
	fv = 124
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
	mB = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[56])))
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
	mp = Fn8371(m, l3, fj, b+144, b+136, l2, cP, mo+69590)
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
	mk = Fn8371(m, l3, fj, b+144, b+136, l2, cP, mj+69590)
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
	Fn8166(m, lZ+69567, fh, lZ+1010)
	a = m.M
	O = 0
	goto e
bI:
	fH = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[57])))
	ea = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[58])))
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
	fL = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[59])))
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
	gr = 126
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
	Fn8166(m, lG+69567, dN, lG+1010)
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
	fh = 126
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
	fK = Fn8169(m, ea)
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
	p9 = Fn8404(m)
	a = m.M
	if p9 != 0 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fa
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e9
	qa = m.G1
	qb = m.G34
	qc = *(*int32)(unsafe.Add(a, uint32(qb)))
	qd = m.Env.PyErr_Format(m, qc, qa+56032, b+64)
	a = m.M
b5:
	ab = 0
	a9 = aT
	ba = ab
	bb = ab
	bc = ab
	bd = ab
	be = 126
	bf = fb
	bg = ab
	bh = ab
	bi = ab
	bj = ab
	bk = 0
	goto r
d:
	le = m.G1
	Fn8166(m, le+69567, aw, le+1010)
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
	aw = 127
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
	aI = 127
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
	ls = 128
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
	y = 130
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
	H = 132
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
	y = 136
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
	bo = 138
	bp = kT
	bq = j
	br = g
	bs = f
	bt = d
	bu = j
	goto t
ax:
	y = 142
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
	ai = 144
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
	p6 = m.Env.PyErr_Format(m, p5, p3+72129, b)
	a = m.M
	lh = Y
	li = c
	lj = 128
	lk = g
	ll = f
	lm = d
	goto am
b8:
	c2 = 0
	o9 = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[60])))
	jw = Fn8402(m, g, pa)
	a = m.M
	if c2 <= jw {
		goto b9
	}
	y = 139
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
	m8 = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[57])))
	ei = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[61])))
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
	gH = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[62])))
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
	n = Fn8159(m, bx, fT, fU, fV)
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
	fc = 126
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
	mU = m.Env.PyErr_Format(m, mT, mR+107293, b+32)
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
	f8 = 126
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
	mX = m.Env.PyErr_Format(m, mW, f9+56032, b+48)
	a = m.M
	fc = f8
	fd = ef
	goto L
cw:
	ga = 107829
	goto cx
cr:
	m0 = m.G1
	aU = m.T0[cX].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if aU == 0 {
		e9 = m0 + 107829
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
	m3 = Fn8401(m, m2, 3)
	a = m.M
	if gm <= m3 {
		goto ch
	}
	gn = aT
	gp = bC
	gq = s
	gr = 126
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
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[63])))
	hs = Fn8402(m, g, nQ)
	a = m.M
	if ep <= hs {
		goto cy
	}
	y = 129
	z = ep
	A = 0
	goto a
l:
	if a0 != 0 {
		Y = a0
		goto R
	}
	bJ = 0
	aw = 128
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
	nL = m.Env.PyErr_Format(m, nK, nI+72129, b+16)
	a = m.M
	b5 = K
	b6 = q
	goto i
S:
	hf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nx = m.G27
	ny = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[64])))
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
	g8 = Fn8159(m, bI, g5, g6, g7)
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
	dw = 127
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
	gG = Fn8169(m, ei)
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
	aV = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[64])))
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
	nR = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[57])))
	eq = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[65])))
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
	h = Fn8159(m, bM, hB, hC, et)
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
	y = 130
	z = hH
	A = hH
	goto a
cW:
	eA = 0
	oP = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[66])))
	i1 = Fn8402(m, g, oQ)
	a = m.M
	if eA <= i1 {
		goto c1
	}
	y = 135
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
	hw = Fn8169(m, eq)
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
	hI = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[67])))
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
	eJ = 130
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
	hO = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[68])))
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
	H = 131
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
	hR = 131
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
	n7 = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[69])))
	n8 = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[70])))
	n9 = m.Env.PyDict_SetItem(m, B, n7, n8)
	a = m.M
	if n9 < hT {
		dd = hT
		de = B
		goto u
	}
	eu = 0
	oa = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[71])))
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
	hW = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[72])))
	if hV == od {
		goto de
	}
	of = m.G10
	if hV != of {
		goto df
	}
de:
	og = Fn8403(m, d, hW)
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
	oj = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[73])))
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
	om = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[74])))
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
		H = 131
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
	oo = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[75])))
	Z = Fn8158(m, oo)
	a = m.M
	if Z == 0 {
		la = h6
		goto ar
	}
	op = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[76])))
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
	dl = 132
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
	D = Fn8159(m, bO, ii, ij, ik)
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
	H = 132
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
	ow = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[77])))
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
		k7 = 132
		k8 = ip
		e8 = D
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bP
	ox = m.G1
	oy = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[78])))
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
	iy = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[79])))
	oA = *(*int32)(unsafe.Add(a, uint32(k)+4))
	iz = *(*int32)(unsafe.Add(a, uint32(oA)+72))
	if iz == 0 {
		goto ds
	}
	oB = m.T0[iz].(func(*base.Module, int32, int32) int32)(m, k, iy)
	a = m.M
	E = oB
dt:
	iA = 133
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
	oE = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[80])))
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
	iK = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[79])))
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
	iN = 134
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
	iP = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[81])))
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
	oO = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[82])))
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
		aw = 134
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
	oR = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[57])))
	eB = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[83])))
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
	i6 = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[84])))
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
	aI = 136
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
	i5 = Fn8169(m, eB)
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
	j = Fn8159(m, bT, je, jf, jg)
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
	y = 136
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
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[85])))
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
		y = 137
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
	eJ = 137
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
	pc = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[86])))
	aa = Fn8158(m, pc)
	a = m.M
	if aa != 0 {
		goto dR
	}
	y = 140
	z = c2
	A = 0
	goto a
dQ:
	pm = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[67])))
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
	pr = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[87])))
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
	jx = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[87])))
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
	dG = 140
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
	l = Fn8159(m, bV, jF, jG, 0)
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
	y = 140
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
	c5 = Fn8159(m, aq, c3, c4, jT)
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
	y = 141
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
	pt = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[88])))
	j9 = Fn8402(m, g, pt)
	a = m.M
	if c6 <= j9 {
		goto eb
	}
	H = 143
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
	ka = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[68])))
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
	H = 144
	I = e
	J = c6
	goto c
ec:
	pO = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[89])))
	if c7 == 0 {
		goto eg
	}
	pP = m.T0[c7].(func(*base.Module, int32, int32) int32)(m, e, kr)
	a = m.M
	G = pP
eh:
	ks = 146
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
	pS = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[56])))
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
	kA = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[68])))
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
	H = 147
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
	py = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[69])))
	pz = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[70])))
	pA = m.Env.PyDict_SetItem(m, N, py, pz)
	a = m.M
	if pA < kc {
		e4 = kc
		goto P
	}
	e1 = 0
	pB = m.G1
	pC = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[71])))
	pD = m.Env.PyDict_SetItem(m, N, pC, i)
	a = m.M
	if pD < e1 {
		e4 = e1
		goto P
	}
	ke = *(*int32)(unsafe.Add(a, uint32(d)+4))
	pE = m.G9
	pF = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[72])))
	if ke == pE {
		goto eo
	}
	pG = m.G10
	if ke != pG {
		goto ep
	}
eo:
	pH = Fn8403(m, d, kf)
	a = m.M
	as = pH
eq:
	if as == 0 {
		e4 = e1
		goto P
	}
	kg = 0
	pJ = m.G1
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[73])))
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
	pN = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[74])))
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
	H = 144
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
	kD = 147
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
	pX = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[69])))
	pY = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[90])))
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
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[74])))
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
		H = 147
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
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[91])))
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
		y = 138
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
func Fn8765(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	qx = *(*int64)(unsafe.Add(a, uint32(ez)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = qx
	qy = *(*int64)(unsafe.Add(a, uint32(ez)+uint32(_consts[93])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aQ + 82357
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
	lL = m.Env.PyErr_Format(m, lK, aQ+107209, b)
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
	Fn8638(m, e3+82154, 206, e3+1614)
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
	Fn8638(m, kY+82154, c3, kY+1614)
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
	qs = Fn8637(m)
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
	qv = m.Env.PyErr_Format(m, qu, kM+56032, b+64)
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
	Fn8638(m, kI+82154, h, kI+1614)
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
	jV = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[94])))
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
	d2 = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[99])))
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
	dK = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[100])))
	id = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < id {
		C = dK
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = id + 1
	oK = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[100])))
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
	oQ = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = oQ
	oR = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[102])))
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
	Fn8638(m, h8+82154, 237, h8+1614)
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
	bY = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[97])))
	di = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	lP = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[98])))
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
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[103])))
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
	fh = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[104])))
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
	e5 = Fn8634(m, dh)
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
	lG = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[95])))
	dh = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[96])))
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
	lv = Fn8739(m, l3, l1+l2<<2, b+112, b+128, l2, c7, lu+82357)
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
	bQ = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[94])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bR + 82357
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bR + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bR + 107829
	lA = m.G16
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	lC = m.Env.PyErr_Format(m, lB, bR+107209, b+80)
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
	bV = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[94])))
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
	eY = aQ + 107829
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
	mi = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[105])))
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
	mm = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[105])))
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
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[106])))
	fn = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[107])))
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
	mU = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[95])))
	dq = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[108])))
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
	gh = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[109])))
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
	fW = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[104])))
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
	mu = m.Env.PyErr_Format(m, mt, mr+107293, b+32)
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
	mz = m.Env.PyErr_Format(m, my, fG+56032, b+48)
	a = m.M
	mA = m.G5
	af = s
	ag = dm
	ah = fF
	ai = mA
	goto c
cN:
	fH = 107829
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
	mE = Fn8632(m, mD, 2)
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
	f3 = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[107])))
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
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[110])))
	nv = m.G5
	ak = Fn8622(m, nu)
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
	gg = Fn8634(m, dq)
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
	c = Fn8624(m, bC, gq, gr)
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
	dt = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[111])))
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
	bD = Fn8624(m, ni, b+116, -2147483647)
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
	Fn8670(m, bD, du, du)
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
	nl = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = nl
	nm = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[102])))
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
	gM = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[113])))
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
	gT = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[114])))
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
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = nZ
	n0 = m.G16
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	bE = Fn8624(m, n1, b+116, -2147483647)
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
	Fn8670(m, bE, dx, dx)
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
	gW = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[104])))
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
	g2 = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[116])))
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
	g5 = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[107])))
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
	n7 = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[95])))
	dy = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[110])))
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
	hm = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[113])))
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
	hl = Fn8634(m, dy)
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
	oG = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = oG
	h3 = 299
	oH = m.G16
	oI = *(*int32)(unsafe.Add(a, uint32(oH)))
	bH = Fn8624(m, oI, b+116, -2147483647)
	a = m.M
	if bH == dD {
		b9 = h3
		ca = g
		cb = dD
		goto s
	}
	dE = 0
	Fn8670(m, bH, dE, dE)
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
	aU = Fn8755(m, an, ay, hL)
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
	og = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[95])))
	dz = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[110])))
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
	hy = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[113])))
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
	hx = Fn8634(m, dz)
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
	hF = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[114])))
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
	hI = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[116])))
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
	hQ = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[114])))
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
	b7 = Fn8755(m, ao, az, hV)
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
	hS = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[116])))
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
	pD = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = pD
	pE = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[102])))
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
	dO = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[106])))
	iw = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < iw {
		D = dO
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = iw + 1
	o2 = m.G1
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[106])))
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
	o7 = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = o7
	o8 = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[102])))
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
	pl = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = pl
	pm = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[102])))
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
	iH = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[121])))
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
	pi = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[122])))
	E = Fn8631(m, aB, pi)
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
	aC = Fn8766(m, q, aX, dR)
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
	ce = Fn8767(m, aC, aD)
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
	iZ = Fn8766(m, D, aY, 1)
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
	pv = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[94])))
	jf = Fn8745(m, B, pv)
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
	px = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[123])))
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
	cg = Fn8755(m, u, aZ, 1)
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
	pA = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[123])))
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
	ch = Fn8755(m, v, a1, 1)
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
	jC = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[124])))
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
	jJ = Fn8746(m, pS)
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
	p6 = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[95])))
	d4 = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[125])))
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
	ka = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[126])))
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
	jY = Fn8746(m, pX)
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
	bL = Fn8624(m, p5, b+116, -2147483647)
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
	Fn8670(m, bL, cl, cl)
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
	j9 = Fn8634(m, d4)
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
	aq = Fn8624(m, bN, kk, kj)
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
	qi = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[94])))
	kp = Fn8769(m, r, qi)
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
	ky = *(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[104])))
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
	kB = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[107])))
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
	kN = 107829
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
func Fn10304(m *base.Module, l0 int32) int32 {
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
	k9 = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[127])))
	da = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[128])))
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
	eF = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[129])))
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
	Fn10082(m, kN+53633, T, kN+1036)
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
	eE = Fn10085(m, da)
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
	pm = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[130])))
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
	b2 = Fn10066(m, po, b+100, -2147483647, a9)
	a = m.M
	Fn10049(m, a9)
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
	pi = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[131])))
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
	a4 = Fn10066(m, pk, b+100, -2147483647, cW)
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
	Fn10119(m, a4, a5, a5, a5)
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
	fa = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[132])))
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
	lE = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lE
	lF = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[134])))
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
	eK = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[132])))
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
	Q = Fn10066(m, bm, eQ, eR, eS)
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
	e6 = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[132])))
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
	lx = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[135])))
	ly = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	lz = m.G33
	if ly == lz {
		*(*int32)(unsafe.Add(a, uint32(b)+124)) = bn
		bZ = bn
		goto ad
	}
	dc = Fn10185(m, bn, lx)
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
	lH = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[136])))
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
	fn = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[137])))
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
	fq = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[138])))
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
	lQ = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lQ
	lR = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[134])))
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
	lT = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[140])))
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
	fG = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[141])))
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
	l3 = m.Env.PyErr_Format(m, l2, fI+107469, b)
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
	fK = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[142])))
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
	ma = Fn10065(m, C, fT, b+116, b+120, b+124, fU)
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
	mb = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mb
	mc = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[134])))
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
	oK = Fn10066(m, bN, i6, i5, i7)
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
	iZ = Fn10085(m, d1)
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
	oD = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[127])))
	d1 = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[144])))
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
	mg = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[145])))
	mh = Fn10201(m, d, mg)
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
	mj = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[146])))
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
	ml = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aV
	ds = 0
	cn = m.Env.PyObject_VectorcallMethod(m, ml, b+96, int32(-2147483646), ds)
	a = m.M
	Fn10049(m, l0)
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
	gl = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[148])))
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
	gp = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[149])))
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
	aG = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[150])))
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
	mw = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[151])))
	j = m.Env.PyObject_VectorcallMethod(m, mw, b+96, int32(-2147483646), aG)
	a = m.M
	Fn10049(m, l0)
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
	my = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[152])))
	h = m.Env.PyObject_VectorcallMethod(m, my, b+96, int32(-2147483647), gA)
	a = m.M
	Fn10049(m, j)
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
	Fn10049(m, t)
	a = m.M
	on = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn10049(m, on)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aw
	Fn10049(m, s)
	a = m.M
	oo = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn10049(m, oo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aw
	Fn10049(m, v)
	a = m.M
	Fn10193(m, bJ, b+80, b+76, b+72)
	a = m.M
	Fn10184(m, bJ, b+92, b+88, b+84)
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
	oq = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[153])))
	cP = m.Env.PyObject_VectorcallMethod(m, oq, b+64, int32(-2147483647), bK)
	a = m.M
	Fn10049(m, j)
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
	Fn10081(m, bJ, or, os, ot)
	a = m.M
	ou = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ov = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ow = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn10095(m, bJ, ou, ov, ow)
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
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[154])))
	R = Fn10063(m, mR)
	a = m.M
	if R == bw {
		dR = bw
		dS = bx
		dT = f
		goto P
	}
	mS = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[155])))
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
	oi = Fn10086(m)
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
	om = m.Env.PyErr_Format(m, ol, oj+56032, b+48)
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
	mG = m.Env.PyErr_Format(m, mF, mD+107293, b+16)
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
	mJ = m.Env.PyErr_Format(m, mI, gK+56032, b+32)
	a = m.M
	bH = h
	bI = dv
	goto k
cV:
	gL = 107829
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
		dU = mM + 107829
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
	mP = Fn10181(m, mO, 3)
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
	g2 = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[156])))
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
	aK = Fn10066(m, aJ, cv, cu, g8)
	a = m.M
	Fn10049(m, bz)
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
	hg = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[157])))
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
	hm = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[158])))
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
	nb = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[159])))
	hq = Fn10212(m, aL, nb)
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
	ht = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[157])))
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
	Fn10049(m, aq)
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
	ns = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[160])))
	bC = m.Env.PyObject_VectorcallMethod(m, ns, b+96, int32(-2147483647), bB)
	a = m.M
	Fn10049(m, dH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bB
	if bC == bB {
		goto a5
	}
	hK = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = hK
	hL = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = nt
	nu = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bC
	hM = 0
	cE = Fn10066(m, nu, b+100, -2147483646, hM)
	a = m.M
	Fn10049(m, hK)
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
	nw = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[163])))
	ar = Fn10063(m, nw)
	a = m.M
	if ar == cF {
		at = cG
		au = k
		av = cF
		goto d
	}
	nx = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[164])))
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
	hV = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[165])))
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
	np = Fn10110(m, hG, no)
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
	h0 = Fn10219(m, c, aM)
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
	nG = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[153])))
	cH = m.Env.PyObject_VectorcallMethod(m, nG, b+96, int32(-2147483647), bD)
	a = m.M
	Fn10049(m, l0)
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
	ie = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[166])))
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
	nU = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[153])))
	cJ = m.Env.PyObject_VectorcallMethod(m, nU, b+96, int32(-2147483647), bE)
	a = m.M
	Fn10049(m, j)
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
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[135])))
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
	H = Fn10066(m, aN, b+96|4, -2147483648, cK)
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
	oc = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = oc
	od = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[168])))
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
	it = Fn10186(m, b+96, 4, oe+of+27, io<<(uint(ip)%32)>>(uint(iq)%32)+int32(uint32(io)>>(uint(ir)%32))&is|(in<<(uint(ip)%32)>>(uint(iq)%32)+int32(uint32(in)>>(uint(ir)%32))&is))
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
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[135])))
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
	bG = Fn10066(m, oh, b+68, -2147483647, cM)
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
	Fn10119(m, bG, aX, aX, aX)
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
	Fn10081(m, bJ, ox, oy, oz)
	a = m.M
	oA = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn10049(m, oA)
	a = m.M
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aY
	oB = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn10049(m, oB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aY
	oC = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn10049(m, oC)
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
	oT = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[127])))
	d4 = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[169])))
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
	o0 = Fn10066(m, bQ, jt, js, ju)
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
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[135])))
	oR = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	oS = m.G33
	if oR == oS {
		*(*int32)(unsafe.Add(a, uint32(b)+124)) = bO
		bT = bO
		goto aj
	}
	d3 = Fn10185(m, bO, oQ)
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
	jn = Fn10085(m, d4)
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
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[135])))
	o7 = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	o8 = m.G33
	if o7 == o8 {
		a0 = cT
		goto dT
	}
	jH = Fn10185(m, cT, o6)
	a = m.M
	if jH == 0 {
		a7 = aP
		a8 = bR
		goto f
	}
	a0 = jH
dT:
	o9 = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[170])))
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
	pe = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[171])))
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
	a2 = Fn10066(m, pc, b+100, -2147483647, d8)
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
	Fn10119(m, a2, a3, a3, a3)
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
	Fn10119(m, b2, ba, ba, ba)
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
