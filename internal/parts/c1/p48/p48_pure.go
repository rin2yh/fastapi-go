//go:build !arm64 && !amd64

package p48

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p47"
	"unsafe"
)

func Fn535(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d6, kE, b, kF, c0, c1, d7, c2, kG, kH, al, b1, kI, kJ, kK, b2 int32
	var d8, c, c3, kL, d9, kM, ea, kN, b3, kO, kP, kQ, eb, ec, kR, d int32
	var ed, kS, ee, kT, ef, kU, kV, am, eg, eh, kW, kX, ei, kY, ej, kZ int32
	var k0, b4, k1, c4, ek, k2, k3, g, el, k4, c5, k5, bl, em, en, k6 int32
	var k7, k8, eo, c6, an, k9, ep, la, eq, lb, lc, B, l, er, es, ld int32
	var le, b5, c7, et, eu, ev, ew, bm, aV, ex, ey, c8, N, ez, eA, eB int32
	var eC, Y, lf, eD, eE, ao, lg, eF, eG, lh, li, eH, f, lj, eI, eJ int32
	var ap, eK, eL, eM, b6, lk, eN, aq, ll, b7, c9, eO, eP, eQ, eR, aW int32
	var bn, eS, eT, da, e, eU, eV, eW, eX, eY, eZ, e0, b8, db, bo, lm int32
	var dc, ar, ln, e1, dd, e2, de, e3, lo, b9, C, D, df, e4, lp, dg int32
	var lq, bp, e5, e6, lr, ls, lt, e7, dh, lu, lv, e8, e9, Z, lw, fa int32
	var lx, fb, ly, lz, aX, fc, lA, lB, aY, aZ, fd, fe, di, dj, ff, fg int32
	var aa, as, ca, cb, fh, h, fi, fj, fk, fl, fm, fn, dk, cc, cd, E int32
	var lC, fo, lD, fp, lE, lF, t, a0, lG, lH, lI, lJ, fq, fr, fs, ft int32
	var fu, dl, dm, dn, fv, fw, u, lK, lL, do, fx, fy, dp, lM, dq, bq int32
	var fz, fA, ce, fB, fC, cf, lN, fD, lO, fE, lP, lQ, v, fF, lR, lS int32
	var lT, lU, fG, fH, fI, fJ, fK, fL, fM, fN, lV, dr, lW, br, fO, fP int32
	var lX, lY, lZ, fQ, O, l4, l5, a1, bs, fR, fS, ds, dt, fT, fU, at int32
	var cg, ch, ci, fV, l6, cj, fW, fX, fY, fZ, f0, f1, f2, l7, du, l8 int32
	var bt, f3, f4, l9, ma, mb, f5, dv, ab, mc, f6, md, f7, me, mf, au int32
	var f8, mg, mh, a2, bu, f9, ga, dw, dx, gb, gc, ac, av, ck, cl, gd int32
	var ge, gf, gg, gh, gi, gj, gk, gl, gm, mi, w, dy, gn, mj, dz, mk int32
	var bv, gp, gq, ml, mm, mn, gr, dA, ad, mo, gs, mp, gt, mq, mr, aw int32
	var dB, dC, ms, gu, mt, gv, mu, mv, a3, cm, mw, mx, a4, a5, gw, gx int32
	var dD, dE, gy, gz, ae, cn, ax, co, gA, n, gB, gC, gD, gE, gF, gG int32
	var gH, gI, dF, cp, cq, gJ, x, my, mz, dG, gK, gL, dH, mA, dI, bw int32
	var gM, gN, gO, gP, gQ, dJ, gR, mB, dK, mC, bx, gS, gT, mD, mE, mF int32
	var gU, i, cr, P, dL, dM, mG, gV, mH, gW, mI, mJ, Q, mK, gX, mL int32
	var gY, mM, mN, af, gZ, mO, g0, mP, g1, mQ, mR, ay, mS, mT, cs, dN int32
	var g2, g3, g4, g5, g6, g7, a6, g8, mU, az, g9, mV, ct, ha, hb, hc int32
	var hd, dO, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, R, by int32
	var hq, hr, hs, ht, hu, hv, hw, mW, dP, mX, bz, hx, hy, mY, mZ, m0 int32
	var hz, y, m1, hA, m2, hB, m3, m4, S, hC, dQ, m5, hD, m6, hE, m7 int32
	var m8, ag, hF, hG, hH, m9, hI, na, hJ, nb, nc, aA, nd, ne, bA, bB int32
	var hK, hL, dR, dS, hM, hN, T, ah, cu, cv, nf, bC, hO, ng, hP, hQ int32
	var hR, hS, hT, hU, hV, hW, dT, hX, hY, hZ, h0, h1, bD, ai, h2, h3 int32
	var nh, dU, ni, bE, h4, h5, nj, nk, nl, h6, dV, aj, nm, h7, nn, h8 int32
	var no, np, z, dW, nq, h9, nr, ia, ns, nt, F, ib, nu, ic, nv, id int32
	var nw, nx, U, ie, cw, ny, nz, aB, ig, ih, nA, ii, nB, ij, nC, nD int32
	var aC, nE, nF, cx, dX, ik, il, im, in, cy, io, ip, bF, nG, ak, iq int32
	var bG, ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF int32
	var a7, iG, iH, iI, iJ, iK, iL, iM, iN, iO, dY, nH, nI, bH, iP, iQ int32
	var cz, cA, dZ, cB, cC, cD, cE, cF, iR, iS, iT, iU, iV, iW, iX, nJ int32
	var iY, nK, iZ, nL, nM, nN, i0, nO, nP, nQ, nR, aD, i1, i2, i3, i4 int32
	var bI, bJ, bK, bL, bM, bN, bO, i5, i6, d0, bP, bQ, cG, i7, i8, i9 int32
	var ja, jb, jc, bR, bS, bT, bU, bV, bW, bX, jd, cH, cI, bY, je, jf int32
	var jg, jh, ji, jj, jk, d1, jl, j, k, V, o, G, p, q, r, s int32
	var H, I, J, aE, K, L, cJ, jm, jn, jo, jp, jq, jr, js, jt, ju int32
	var jv, jw, jx, jy, jz, jA, cK, jB, jC, cL, jD, jE, jF, a8, a9, ba int32
	var bb, nS, jG, nT, nU, nV, jH, nW, nX, nY, nZ, A, jI, jJ, jK, jL int32
	var n0, n1, n2, n3, n4, d2, jM, jN, n5, d3, jO, cM, jP, jQ, jR, jS int32
	var jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, cN, j4, j5, j6, j7 int32
	var j8, j9, ka, kb, kc, kd, W, X, bZ, d4, d5, bc, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, cO, ke, kf, cP, kg, kh, cQ, ki, kj, kk, cR, cS int32
	var cT, cU, cV, cW, cX, cY, bd, be, bf, bg, bh, bi, bj, bk, kl, km int32
	var aN, aO, aP, aQ, aR, aS, aT, aU, kn, ko, kp, kq, kr, ks, kt, ku int32
	var kv, kw, kx, ky, kz, kA, cZ, kB, kC, kD, b0 int32
	var n6 int64
	_, _ = kK, kQ
	d6 = 0
	kE = m.G0
	b = kE - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d6
	kF = m.G1
	n6 = *(*int64)(unsafe.Add(a, uint32(kF)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n6
	if l3 == d6 {
		goto aj
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if c0 < 0 {
		goto c
	}
	if c0 == 0 {
		goto aj
	}
	switch l2 {
	case 0:
		goto ak
	case 1:
		goto bt
	default:
	}
bu:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	b3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b3 + 22683
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b3 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b3 + 107899
	kO = m.G16
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	kQ = m.Env.PyErr_Format(m, kP, b3+107279, b)
	a = m.M
c:
	kD = m.G1
	Fn277(m, kD+22661, 1106, kD+2009)
	a = m.M
	b0 = 0
g:
	m.G0 = b + 128
	return b0
al:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
	ed = 0
	if d != 0 {
		goto bv
	}
	d4 = ed
	d5 = 1108
am:
	bc = 0
	aF = bc
	aG = bc
	aH = d4
	aI = d5
	aJ = bc
	aK = bc
	aL = bc
	aM = bc
d:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if cO == 0 {
		goto k
	}
	ke = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < ke {
		goto k
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = kf
	if kf != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
k:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if cP == 0 {
		goto l
	}
	kg = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < kg {
		goto l
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = kh
	if kh != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
l:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cQ == 0 {
		goto m
	}
	ki = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < ki {
		goto m
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = kj
	if kj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
m:
	kk = m.G1
	Fn277(m, kk+22661, aI, kk+2009)
	a = m.M
	cR = 0
	cS = aF
	cT = aG
	cU = aH
	cV = aJ
	cW = aK
	cX = aL
	cY = aM
an:
	if d == 0 {
		aN = cR
		aO = cS
		aP = cT
		aQ = cU
		aR = cV
		aS = cW
		aT = cX
		aU = cY
		goto n
	}
	bd = cR
	be = cS
	bf = cT
	bg = cU
	bh = cV
	bi = cW
	bj = cX
	bk = cY
o:
	kl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < kl {
		aN = bd
		aO = be
		aP = bf
		aQ = bg
		aR = bh
		aS = bi
		aT = bj
		aU = bk
		goto n
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = km
	if km != 0 {
		aN = bd
		aO = be
		aP = bf
		aQ = bg
		aR = bh
		aS = bi
		aT = bj
		aU = bk
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aN = bd
	aO = be
	aP = bf
	aQ = bg
	aR = bh
	aS = bi
	aT = bj
	aU = bk
n:
	if aP == 0 {
		goto p
	}
	kn = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < kn {
		goto p
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ko
	if ko != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
p:
	if aR == 0 {
		goto q
	}
	kp = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < kp {
		goto q
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = kq
	if kq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
q:
	if aO == 0 {
		goto r
	}
	kr = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < kr {
		goto r
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ks
	if ks != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
r:
	if aT == 0 {
		goto s
	}
	kt = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < kt {
		goto s
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ku
	if ku != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
s:
	if aS == 0 {
		goto t
	}
	kv = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < kv {
		goto t
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = kw
	if kw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
t:
	if aU == 0 {
		goto u
	}
	kx = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < kx {
		goto u
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ky
	if ky != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
u:
	if aQ == 0 {
		goto v
	}
	kz = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < kz {
		goto v
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = kA
	if kA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
v:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cZ == 0 {
		b0 = aN
		goto g
	}
	kB = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < kB {
		b0 = aN
		goto g
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = kC
	if kC != 0 {
		b0 = aN
		goto g
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
	b0 = aN
	goto g
bw:
	kR = m.Env.PyObject_GetAttr(m, c, d9)
	a = m.M
	d = kR
	goto al
bx:
	if al == 0 {
		goto c
	}
	eb = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eb {
		goto c
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ec
	if ec != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto c
w:
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c3
	kL = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[1])))
	kM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(kM)+72))
	if ea == c3 {
		goto bw
	}
	kN = m.T0[ea].(func(*base.Module, int32, int32) int32)(m, c, d9)
	a = m.M
	d = kN
	goto al
aj:
	if l2 != 1 {
		goto bu
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	d8 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < d8 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = d8 + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b2
	c = b2
	goto w
ak:
	c2 = 0
	kG = m.G1
	kH = Fn411(m, l3, l1+l2<<2, b+64, c2, b+60, l2, c0, kG+22683, c2)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if kH < c2 {
		goto bx
	}
	if l2 != 0 {
		c = al
		goto w
	}
	if al != 0 {
		c = al
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	b1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b1 + 22683
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b1 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b1 + 107899
	kI = m.G16
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	kK = m.Env.PyErr_Format(m, kJ, b1+107279, b+32)
	a = m.M
	goto c
bt:
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	d7 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < d7 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = d7 + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c1
	goto ak
bv:
	kS = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[2])))
	kT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(kT)+72))
	if ef == 0 {
		goto bA
	}
	kU = m.T0[ef].(func(*base.Module, int32, int32) int32)(m, c, ee)
	a = m.M
	am = kU
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = am
	if am != 0 {
		goto bC
	}
	d4 = ed
	d5 = 1109
	goto am
bA:
	kV = m.Env.PyObject_GetAttr(m, c, ee)
	a = m.M
	am = kV
	goto bB
bC:
	eg = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eg {
		goto ao
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eh
	if eh != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	kW = m.G5
	if am == kW {
		goto bD
	}
	kX = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[2])))
	kY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(kY)+72))
	if ej == 0 {
		goto bE
	}
	kZ = m.T0[ej].(func(*base.Module, int32, int32) int32)(m, c, ei)
	a = m.M
	b4 = kZ
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b4
	if b4 != 0 {
		goto bG
	}
	d4 = 0
	d5 = 1110
	goto am
x:
	el = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[3])))
	c5 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[4])))
	k5 = *(*int32)(unsafe.Add(a, uint32(c5)+12))
	bl = m.Env.X_PyDict_GetItem_KnownHash(m, k4, c5, k5)
	a = m.M
	if bl == 0 {
		goto bH
	}
	em = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < em {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = em + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bl
	an = bl
bJ:
	k9 = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[5])))
	la = *(*int32)(unsafe.Add(a, uint32(an)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(la)+72))
	if eq == 0 {
		goto bK
	}
	lb = m.T0[eq].(func(*base.Module, int32, int32) int32)(m, an, ep)
	a = m.M
	B = lb
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = B
	l = 1113
	if B != 0 {
		goto bM
	}
	W = 0
	X = l
b:
	bZ = 0
	aF = bZ
	aG = g
	aH = W
	aI = X
	aJ = bZ
	aK = bZ
	aL = bZ
	aM = bZ
	goto d
bD:
	k1 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[6])))
	ek = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < ek {
		g = c4
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = ek + 1
	k2 = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[6])))
	g = k3
	goto x
bE:
	k0 = m.Env.PyObject_GetAttr(m, c, ei)
	a = m.M
	b4 = k0
	goto bF
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	g = b4
	goto x
bH:
	en = m.Env.PyErr_Occurred(m)
	a = m.M
	if en == 0 {
		goto ap
	}
	k6 = m.G20
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	k8 = m.Env.PyErr_GivenExceptionMatches(m, en, k7)
	a = m.M
	if k8 != 0 {
		goto bN
	}
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eo
	W = eo
	X = 1113
	goto b
ap:
	c6 = Fn278(m, c5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c6
	if c6 != 0 {
		an = c6
		goto bJ
	}
	W = 0
	X = 1113
	goto b
bN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ap
bK:
	lc = m.Env.PyObject_GetAttr(m, an, ep)
	a = m.M
	B = lc
	goto bL
bM:
	er = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < er {
		goto aq
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = es
	if es != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	ld = *(*int32)(unsafe.Add(a, uint32(B)+4))
	le = m.G32
	if ld == le {
		goto bO
	}
	bm = B
	aV = 0
	ex = b + 68
	ey = -2147483648
bP:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aV
	N = Fn261(m, bm, ex, ey, c8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = N
	if aV == c8 {
		goto y
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ez {
		goto y
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eA
	if eA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
y:
	eB = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < eB {
		goto ar
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = eC
	if eC != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
ar:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Y
	if N == Y {
		W = Y
		X = l
		goto b
	}
	lf = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(N)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[7])))
	ao = m.Env.X_PyType_Lookup(m, eD, eE)
	a = m.M
	if ao == 0 {
		goto bQ
	}
	lg = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(lg)+136))
	if eF != 0 {
		goto bR
	}
	eG = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eG {
		f = ao
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = eG + 1
	f = ao
as:
	lj = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(N)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[8])))
	ap = m.Env.X_PyType_Lookup(m, eI, eJ)
	a = m.M
	if ap == 0 {
		goto bS
	}
	eK = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+136))
	if eL != 0 {
		goto bT
	}
	eM = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eM {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = eM + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ap
	eN = eK
	aq = ap
bV:
	ll = m.G32
	if eN == ll {
		goto bW
	}
	aW = 0
	bn = aq
	eS = b + 68
	eT = -2147483648
bX:
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = da
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW
	e = Fn261(m, bn, eS, eT, da)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	if aW == da {
		goto z
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eU {
		goto z
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eV
	if eV != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
z:
	eW = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < eW {
		goto at
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = eX
	if eX != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
at:
	eY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eY
	if e == eY {
		goto A
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eZ {
		goto au
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = e0
	if e0 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
au:
	b8 = b + 68
	db = b + 64 | 4
	bo = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	lm = *(*int32)(unsafe.Add(a, uint32(bo)+92))
	dc = lm
bY:
	ar = *(*int32)(unsafe.Add(a, uint32(dc)))
	if ar == 0 {
		goto bZ
	}
	ln = m.G5
	if ar != ln {
		goto b0
	}
bZ:
	e1 = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	if e1 != 0 {
		dc = e1
		goto bY
	}
	dd = 0
	b9 = dd
	C = dd
	D = dd
b1:
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = df
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = df
	e4 = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[3])))
	dg = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[9])))
	lq = *(*int32)(unsafe.Add(a, uint32(dg)+12))
	bp = m.Env.X_PyDict_GetItem_KnownHash(m, lp, dg, lq)
	a = m.M
	if bp == df {
		goto b2
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < e5 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = e5 + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bp
	Z = bp
b4:
	lw = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[10])))
	lx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(lx)+72))
	if fb == 0 {
		goto b5
	}
	ly = m.T0[fb].(func(*base.Module, int32, int32) int32)(m, c, fa)
	a = m.M
	aX = ly
b6:
	fc = 1114
	if aX != 0 {
		goto b7
	}
	cc = 0
	cd = fc
B:
	E = 0
	o = E
	G = cc
	p = E
	q = E
	r = E
	s = E
	H = E
	I = E
	J = E
	aE = cd
	K = E
	L = E
e:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if cJ == 0 {
		goto C
	}
	jm = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < jm {
		goto C
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = jn
	if jn != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
C:
	jo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = jo
	if H == jo {
		goto D
	}
	jp = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < jp {
		goto D
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = jq
	if jq != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
D:
	if L == 0 {
		goto E
	}
	jr = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < jr {
		goto E
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = js
	if js != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
E:
	if J == 0 {
		goto F
	}
	jt = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < jt {
		goto F
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ju
	if ju != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
F:
	if K == 0 {
		goto G
	}
	jv = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < jv {
		goto G
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = jw
	if jw != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
G:
	if G == 0 {
		goto H
	}
	jx = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < jx {
		goto H
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = jy
	if jy != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
H:
	if I == 0 {
		goto I
	}
	jz = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < jz {
		goto I
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = jA
	if jA != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
I:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if cK == 0 {
		goto J
	}
	jB = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < jB {
		goto J
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = jC
	if jC != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
J:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cL == 0 {
		goto K
	}
	jD = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < jD {
		goto K
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = jE
	if jE != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
K:
	jF = m.G1
	Fn277(m, jF+22661, aE, jF+2009)
	a = m.M
	Fn423(m, bo, b+124, b+120, b+116)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ba
	bb = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if bb == 0 {
		goto L
	}
	nS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	jG = *(*int32)(unsafe.Add(a, uint32(nS)+64))
	if jG != 0 {
		goto b8
	}
	nT = m.Env.PyObject_Call(m, f, bb, int32(0))
	a = m.M
	A = nT
av:
	jI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < jI {
		goto aw
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = jJ
	if jJ != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aw:
	jK = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < jK {
		goto ax
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = jL
	if jL != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
ax:
	if A == 0 {
		goto L
	}
	n0 = m.G26
	if A == n0 {
		goto ay
	}
	n1 = m.G14
	if A == n1 {
		goto ay
	}
	n2 = m.G5
	if A != n2 {
		goto b9
	}
ay:
	n3 = m.G26
	d2 = base.B2i32(A == n3)
ca:
	jM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jM {
		goto az
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = jN
	if jN != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
az:
	if d2 < 0 {
		goto L
	}
	if d2 != 0 {
		goto cb
	}
	n5 = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn306(m, n5, a8, a9, ba)
	a = m.M
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d3
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d3
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d3
L:
	jO = *(*int32)(unsafe.Add(a, uint32(bo)+92))
	cM = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = b9
	if cM == 0 {
		goto M
	}
	jP = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < jP {
		goto M
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = jQ
	if jQ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
M:
	if C == 0 {
		goto N
	}
	jR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < jR {
		goto N
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = jS
	if jS != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
N:
	if D == 0 {
		aF = o
		aG = g
		aH = p
		aI = l
		aJ = e
		aK = q
		aL = r
		aM = s
		goto d
	}
	jT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < jT {
		aF = o
		aG = g
		aH = p
		aI = l
		aJ = e
		aK = q
		aL = r
		aM = s
		goto d
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = jU
	if jU != 0 {
		aF = o
		aG = g
		aH = p
		aI = l
		aJ = e
		aK = q
		aL = r
		aM = s
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	aF = o
	aG = g
	aH = p
	aI = l
	aJ = e
	aK = q
	aL = r
	aM = s
	goto d
bO:
	b5 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	et = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < et {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = et + 1
cc:
	eu = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < eu {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = eu + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b5
	ev = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ev {
		goto aA
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ew
	if ew != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aA:
	bm = b5
	aV = c7
	ex = b + 64
	ey = 1
	goto bP
bR:
	eH = m.T0[eF].(func(*base.Module, int32, int32, int32) int32)(m, ao, N, eD)
	a = m.M
	if eH == 0 {
		W = Y
		X = l
		goto b
	}
	f = eH
	goto as
bQ:
	lh = m.G4
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	m.Env.PyErr_SetObject(m, li, eE)
	a = m.M
	W = Y
	X = l
	goto b
ce:
	lC = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[11])))
	lD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(lD)+72))
	if fp == 0 {
		goto cf
	}
	lE = m.T0[fp].(func(*base.Module, int32, int32) int32)(m, c, fo)
	a = m.M
	t = lE
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = t
	a0 = 1115
	if t == 0 {
		j = dk
		k = a0
		goto a
	}
	lG = m.G26
	if t == lG {
		goto aB
	}
	lH = m.G14
	if t == lH {
		goto aB
	}
	lI = m.G5
	if t != lI {
		goto ch
	}
aB:
	lJ = m.G26
	fs = base.B2i32(t == lJ)
ci:
	ft = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ft {
		goto aC
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fu
	if fu != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aC:
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dl
	if fs == dl {
		cf = dl
		goto O
	}
	dm = 0
	dn = m.Env.PyObject_Size(m, h)
	a = m.M
	if dn == -1 {
		j = dm
		k = a0
		goto a
	}
	fv = 10001
	if fv < dn {
		goto cj
	}
	fw = fv
ck:
	u = m.Env.PyLong_FromSsize_t(m, fw+-2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = u
	if u == 0 {
		j = dm
		k = a0
		goto a
	}
	lK = *(*int32)(unsafe.Add(a, uint32(u)+4))
	lL = m.G33
	if lK != lL {
		goto cl
	}
	do = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < do {
		fy = do
		goto cm
	}
	fx = do + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = fx
	fy = fx
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = u
	dq = fy
	bq = u
cn:
	if 1073741823 < dq {
		goto aD
	}
	fz = dq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fz
	if fz != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aD:
	fA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fA
	ce = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	if ce == -1 {
		j = fA
		k = a0
		goto a
	}
	fB = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fB {
		cf = ce
		goto O
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = fC
	if fC != 0 {
		cf = ce
		goto O
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	cf = ce
O:
	lN = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[12])))
	lO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(lO)+72))
	if fE == 0 {
		goto co
	}
	lP = m.T0[fE].(func(*base.Module, int32, int32) int32)(m, c, fD)
	a = m.M
	v = lP
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = v
	fF = 1116
	if v == 0 {
		jl = fF
		goto aE
	}
	lR = m.G26
	if v == lR {
		goto aF
	}
	lS = m.G14
	if v == lS {
		goto aF
	}
	lT = m.G5
	if v != lT {
		goto cq
	}
aF:
	lU = m.G26
	fI = base.B2i32(v == lU)
cr:
	fJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fJ {
		goto aG
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fK
	if fK != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aG:
	fL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fL
	if fI == fL {
		goto cs
	}
	fM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fM
	fN = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[3])))
	dr = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[13])))
	lW = *(*int32)(unsafe.Add(a, uint32(dr)+12))
	br = m.Env.X_PyDict_GetItem_KnownHash(m, lV, dr, lW)
	a = m.M
	if br == fM {
		goto ct
	}
	fO = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fO {
		O = br
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = fO + 1
	O = br
aH:
	l4 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	l5 = m.G32
	if l4 == l5 {
		goto cu
	}
	at = O
	cg = 0
	ch = -2147483647
	ci = b8
P:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cg
	fV = 0
	l6 = Fn261(m, at, ci, ch, fV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l6
	cj = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if cj == fV {
		goto Q
	}
	fW = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < fW {
		goto Q
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = fX
	if fX != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
Q:
	fY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fZ {
		goto aI
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = f0
	if f0 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aI:
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if f1 != 0 {
		w = f1
		goto aJ
	}
	j = fY
	k = 1117
a:
	V = 0
	o = h
	G = j
	p = V
	q = V
	r = V
	s = V
	H = V
	I = V
	J = V
	aE = k
	K = V
	L = V
	goto e
A:
	e8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < e8 {
		W = Y
		X = l
		goto b
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = e9
	if e9 != 0 {
		W = Y
		X = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	W = Y
	X = l
	goto b
bS:
	lu = m.G4
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	m.Env.PyErr_SetObject(m, lv, eJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	goto A
bT:
	b6 = m.T0[eL].(func(*base.Module, int32, int32, int32) int32)(m, ap, N, eI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b6
	if b6 == 0 {
		goto A
	}
	lk = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	eN = lk
	aq = b6
	goto bV
bW:
	b7 = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	eO = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < eO {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = eO + 1
cv:
	eP = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < eP {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = eP + 1
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b7
	eQ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eQ {
		goto aK
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eR
	if eR != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aK:
	aW = c9
	bn = b7
	eS = b + 64
	eT = 1
	goto bX
b0:
	e2 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < e2 {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = e2 + 1
cx:
	de = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < e3 {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = e3 + 1
cy:
	lo = m.Env.PyException_GetTraceback(m, ar)
	a = m.M
	b9 = ar
	C = de
	D = lo
	goto b1
b2:
	e6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e6 == 0 {
		goto aL
	}
	lr = m.G20
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	lt = m.Env.PyErr_GivenExceptionMatches(m, e6, ls)
	a = m.M
	if lt != 0 {
		goto cz
	}
	e7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e7
	cc = e7
	cd = 1114
	goto B
aL:
	dh = Fn278(m, dg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dh
	if dh != 0 {
		Z = dh
		goto b4
	}
	cc = 0
	cd = 1114
	goto B
cz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aL
b5:
	lz = m.Env.PyObject_GetAttr(m, c, fa)
	a = m.M
	aX = lz
	goto b6
b7:
	lA = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	lB = m.G32
	if lA == lB {
		goto cA
	}
	aa = 0
	as = Z
	ca = b8
	cb = -2147483646
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	fh = 0
	h = Fn261(m, as, ca, cb, fh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h
	if aa == fh {
		goto S
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fi {
		goto S
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fj
	if fj != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	fk = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fk {
		goto aM
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fl
	if fl != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aM:
	fm = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fm {
		goto aN
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fn
	if fn != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aN:
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dk
	if h != 0 {
		goto ce
	}
	cc = dk
	cd = fc
	goto B
cA:
	aY = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	fd = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fd {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = fd + 1
cB:
	fe = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fe {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fe + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aZ
	di = 3
	dj = b + 64
	ff = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ff {
		aa = aY
		as = aZ
		ca = dj
		cb = di
		goto R
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fg
	if fg != 0 {
		aa = aY
		as = aZ
		ca = dj
		cb = di
		goto R
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	aa = aY
	as = aZ
	ca = dj
	cb = di
	goto R
cf:
	lF = m.Env.PyObject_GetAttr(m, c, fo)
	a = m.M
	t = lF
	goto cg
ch:
	fq = 0
	fr = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if fr < fq {
		j = fq
		k = a0
		goto a
	}
	fs = fr
	goto ci
cj:
	fw = dn
	goto ck
cl:
	dp = m.Env.PyObject_Str(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dp
	if dp == 0 {
		j = dm
		k = a0
		goto a
	}
	lM = *(*int32)(unsafe.Add(a, uint32(u)))
	dq = lM
	bq = dp
	goto cn
co:
	lQ = m.Env.PyObject_GetAttr(m, c, fD)
	a = m.M
	v = lQ
	goto cp
aE:
	j = 0
	k = jl
	goto a
cq:
	fG = 0
	fH = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if fH < fG {
		j = fG
		k = fF
		goto a
	}
	fI = fH
	goto cr
aO:
	j = 0
	k = 1117
	goto a
aJ:
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dy
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dy
	gn = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[3])))
	dz = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[14])))
	mk = *(*int32)(unsafe.Add(a, uint32(dz)+12))
	bv = m.Env.X_PyDict_GetItem_KnownHash(m, mj, dz, mk)
	a = m.M
	if bv == dy {
		goto cD
	}
	gp = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gp {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = gp + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bv
	ad = bv
cF:
	mo = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[15])))
	mp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gt = *(*int32)(unsafe.Add(a, uint32(mp)+72))
	if gt == 0 {
		goto cG
	}
	mq = m.T0[gt].(func(*base.Module, int32, int32) int32)(m, d, gs)
	a = m.M
	aw = mq
cH:
	dB = 1120
	dC = 0
	if aw == dC {
		cH = dC
		cI = dB
		goto h
	}
	ms = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[16])))
	mt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gv = *(*int32)(unsafe.Add(a, uint32(mt)+72))
	if gv == 0 {
		goto cI
	}
	mu = m.T0[gv].(func(*base.Module, int32, int32) int32)(m, c, gu)
	a = m.M
	a3 = mu
cJ:
	if a3 != 0 {
		goto cK
	}
	cm = 0
	je = dC
	jf = cm
	jg = aw
	jh = cm
	ji = dB
	jj = cm
	jk = cm
cL:
	d1 = 0
	o = h
	G = je
	p = d1
	q = d1
	r = w
	s = d1
	H = jf
	I = jg
	J = jh
	aE = ji
	K = jj
	L = jk
	goto e
cs:
	f2 = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[3])))
	du = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[17])))
	l8 = *(*int32)(unsafe.Add(a, uint32(du)+12))
	bt = m.Env.X_PyDict_GetItem_KnownHash(m, l7, du, l8)
	a = m.M
	if bt == 0 {
		goto cM
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < f3 {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = f3 + 1
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bt
	ab = bt
cO:
	mc = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[18])))
	md = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(md)+72))
	if f7 == 0 {
		goto cP
	}
	me = m.T0[f7].(func(*base.Module, int32, int32) int32)(m, c, f6)
	a = m.M
	au = me
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = au
	f8 = 1119
	if au == 0 {
		jl = f8
		goto aE
	}
	mg = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	mh = m.G32
	if mg == mh {
		goto cR
	}
	ac = 0
	av = ab
	ck = -2147483647
	cl = b8
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	gd = 0
	ge = Fn261(m, av, cl, ck, gd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ge
	if ac == gd {
		goto U
	}
	gf = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gf {
		goto U
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gg
	if gg != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
U:
	gh = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gh {
		goto aP
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gi
	if gi != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aP:
	gj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gk {
		goto aQ
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = gl
	if gl != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aQ:
	gm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gm
	if ge == gm {
		j = gj
		k = f8
		goto a
	}
	mi = *(*int32)(unsafe.Add(a, uint32(b)+116))
	w = mi
	goto aJ
ct:
	fP = m.Env.PyErr_Occurred(m)
	a = m.M
	if fP == 0 {
		goto cS
	}
	lX = m.G20
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	lZ = m.Env.PyErr_GivenExceptionMatches(m, fP, lY)
	a = m.M
	if lZ == 0 {
		goto aO
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cS:
	fQ = Fn278(m, dr)
	a = m.M
	if fQ == 0 {
		goto aO
	}
	O = fQ
	goto aH
cu:
	a1 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a1
	bs = *(*int32)(unsafe.Add(a, uint32(O)+8))
	fR = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fR {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = fR + 1
cT:
	fS = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fS {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = fS + 1
cU:
	ds = 2
	dt = b + 64
	fT = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fT {
		at = bs
		cg = a1
		ch = ds
		ci = dt
		goto P
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fU
	if fU != 0 {
		at = bs
		cg = a1
		ch = ds
		ci = dt
		goto P
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	at = bs
	cg = a1
	ch = ds
	ci = dt
	goto P
cM:
	f4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f4 == 0 {
		goto aR
	}
	l9 = m.G20
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	mb = m.Env.PyErr_GivenExceptionMatches(m, f4, ma)
	a = m.M
	if mb != 0 {
		goto cV
	}
	f5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f5
	j = f5
	k = 1119
	goto a
aR:
	dv = Fn278(m, du)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dv
	if dv != 0 {
		ab = dv
		goto cO
	}
	j = 0
	k = 1119
	goto a
cV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aR
cP:
	mf = m.Env.PyObject_GetAttr(m, c, f6)
	a = m.M
	au = mf
	goto cQ
cR:
	a2 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	f9 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < f9 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = f9 + 1
cW:
	ga = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ga {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = ga + 1
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a2
	dw = 2
	dx = b + 64
	gb = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gb {
		ac = bu
		av = a2
		ck = dw
		cl = dx
		goto T
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gc
	if gc != 0 {
		ac = bu
		av = a2
		ck = dw
		cl = dx
		goto T
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	ac = bu
	av = a2
	ck = dw
	cl = dx
	goto T
h:
	bY = 0
	je = cH
	jf = bY
	jg = bY
	jh = bY
	ji = cI
	jj = bY
	jk = bY
	goto cL
cD:
	gq = m.Env.PyErr_Occurred(m)
	a = m.M
	if gq == 0 {
		goto aS
	}
	ml = m.G20
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	mn = m.Env.PyErr_GivenExceptionMatches(m, gq, mm)
	a = m.M
	if mn != 0 {
		goto cY
	}
	gr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gr
	cH = gr
	cI = 1120
	goto h
aS:
	dA = Fn278(m, dz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dA
	if dA != 0 {
		ad = dA
		goto cF
	}
	cH = 0
	cI = 1120
	goto h
cY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aS
cG:
	mr = m.Env.PyObject_GetAttr(m, d, gs)
	a = m.M
	aw = mr
	goto cH
cI:
	mv = m.Env.PyObject_GetAttr(m, c, gu)
	a = m.M
	a3 = mv
	goto cJ
cK:
	mw = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	mx = m.G32
	if mw == mx {
		goto cZ
	}
	ae = 0
	cn = -2147483646
	ax = ad
	co = b8
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	gA = 0
	n = Fn261(m, ax, co, cn, gA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = n
	if ae == gA {
		goto W
	}
	gB = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gB {
		goto W
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gC
	if gC != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	gD = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < gD {
		goto aT
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = gE
	if gE != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aT:
	gF = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gF {
		goto aU
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gG
	if gG != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aU:
	gH = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gH {
		goto aV
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gI
	if gI != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aV:
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dF
	if n == dF {
		cH = dF
		cI = dB
		goto h
	}
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cp
	cq = 1121
	gJ = m.Env.PyObject_Size(m, n)
	a = m.M
	if gJ == -1 {
		bP = cp
		bQ = cq
		goto f
	}
	x = m.Env.PyLong_FromSsize_t(m, gJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = x
	if x == 0 {
		bP = cp
		bQ = cq
		goto f
	}
	my = *(*int32)(unsafe.Add(a, uint32(x)+4))
	mz = m.G33
	if my != mz {
		goto c0
	}
	dG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dG {
		gL = dG
		goto c1
	}
	gK = dG + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = gK
	gL = gK
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = x
	dI = gL
	bw = x
c2:
	if 1073741823 < dI {
		goto aW
	}
	gM = dI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gM
	if gM != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aW:
	gN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	if gO == -1 {
		bP = gN
		bQ = cq
		goto f
	}
	gP = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gP {
		goto aX
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gQ
	if gQ != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
aX:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dJ
	gR = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[3])))
	dK = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[19])))
	mC = *(*int32)(unsafe.Add(a, uint32(dK)+12))
	bx = m.Env.X_PyDict_GetItem_KnownHash(m, mB, dK, mC)
	a = m.M
	if bx == dJ {
		goto c3
	}
	gS = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gS {
		i = bx
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = gS + 1
	i = bx
aY:
	cr = 0
	P = m.Env.PyLong_FromSsize_t(m, cf)
	a = m.M
	if P != 0 {
		goto c4
	}
	dL = 0
	i7 = cr
	i8 = i
	i9 = dL
	ja = 1124
	jb = dL
	jc = dL
c5:
	bR = i7
	bS = i8
	bT = 0
	bU = i9
	bV = ja
	bW = jb
	bX = jc
i:
	jd = 0
	o = h
	G = bR
	p = jd
	q = n
	r = w
	s = jd
	H = bS
	I = bT
	J = bU
	aE = bV
	K = bW
	L = bX
	goto e
cZ:
	a4 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	gw = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gw {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = gw + 1
c6:
	gx = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gx {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = gx + 1
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a5
	dD = 3
	dE = b + 64
	gy = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gy {
		ae = a4
		cn = dD
		ax = a5
		co = dE
		goto V
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gz
	if gz != 0 {
		ae = a4
		cn = dD
		ax = a5
		co = dE
		goto V
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	ae = a4
	cn = dD
	ax = a5
	co = dE
	goto V
f:
	cG = 0
	i7 = bP
	i8 = cG
	i9 = cG
	ja = bQ
	jb = cG
	jc = cG
	goto c5
c0:
	dH = m.Env.PyObject_Str(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dH
	if dH == 0 {
		bP = cp
		bQ = cq
		goto f
	}
	mA = *(*int32)(unsafe.Add(a, uint32(x)))
	dI = mA
	bw = dH
	goto c2
aZ:
	bP = 0
	bQ = 1122
	goto f
c3:
	gT = m.Env.PyErr_Occurred(m)
	a = m.M
	if gT == 0 {
		goto c8
	}
	mD = m.G20
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	mF = m.Env.PyErr_GivenExceptionMatches(m, gT, mE)
	a = m.M
	if mF == 0 {
		goto aZ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c8:
	gU = Fn278(m, dK)
	a = m.M
	if gU == 0 {
		goto aZ
	}
	i = gU
	goto aY
c4:
	dM = m.Env.PyLong_FromSsize_t(m, gO+4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dM
	if dM != 0 {
		goto c9
	}
	i6 = 1125
da:
	d0 = 0
	bR = cr
	bS = i
	bT = P
	bU = d0
	bV = i6
	bW = d0
	bX = d0
	goto i
c9:
	mG = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[20])))
	mH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gW = *(*int32)(unsafe.Add(a, uint32(mH)+72))
	if gW == 0 {
		goto db
	}
	mI = m.T0[gW].(func(*base.Module, int32, int32) int32)(m, c, gV)
	a = m.M
	Q = mI
dc:
	if Q != 0 {
		goto dd
	}
	i6 = 1126
	goto da
db:
	mJ = m.Env.PyObject_GetAttr(m, c, gV)
	a = m.M
	Q = mJ
	goto dc
dd:
	mK = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[21])))
	mL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(mL)+72))
	if gY == 0 {
		goto de
	}
	mM = m.T0[gY].(func(*base.Module, int32, int32) int32)(m, c, gX)
	a = m.M
	af = mM
df:
	if af != 0 {
		goto dg
	}
	gZ = 0
	bR = cr
	bS = i
	bT = P
	bU = gZ
	bV = 1127
	bW = gZ
	bX = Q
	goto i
de:
	mN = m.Env.PyObject_GetAttr(m, c, gX)
	a = m.M
	af = mN
	goto df
dg:
	mO = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[12])))
	mP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(mP)+72))
	if g1 == 0 {
		goto dh
	}
	mQ = m.T0[g1].(func(*base.Module, int32, int32) int32)(m, c, g0)
	a = m.M
	ay = mQ
di:
	if ay != 0 {
		goto dj
	}
	bR = cr
	bS = i
	bT = P
	bU = af
	bV = 1128
	bW = 0
	bX = Q
	goto i
dh:
	mR = m.Env.PyObject_GetAttr(m, c, g0)
	a = m.M
	ay = mR
	goto di
dj:
	mS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	mT = m.G32
	if mS == mT {
		goto dk
	}
	g6 = 0
	g7 = -2147483648
	a6 = i
	g8 = db
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dM
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g6
	mU = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[22])))
	if az == 0 {
		hq = a6
		hr = P
		hs = af
		ht = ay
		hu = Q
		goto dm
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < g9 {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = g9 + 1
dn:
	mV = m.Env.PyObject_Vectorcall(m, a6, g8, g7, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = mV
	ct = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ct == 0 {
		goto X
	}
	ha = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < ha {
		goto X
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = hb
	if hb != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	hc = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hc {
		goto a0
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hd
	if hd != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
a0:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+120))
	he = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < he {
		goto a1
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = hf
	if hf != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	hg = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hg {
		goto a2
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = hh
	if hh != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
a2:
	hi = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hi {
		goto a3
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hj
	if hj != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
a3:
	hk = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < hk {
		goto a4
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = hl
	if hl != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
a4:
	hm = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < hm {
		goto a5
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = hn
	if hn != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
a5:
	ho = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ho {
		goto a6
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = hp
	if hp != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
a6:
	R = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if R != 0 {
		goto do
	}
	by = 0
	hq = by
	hr = by
	hs = by
	ht = by
	hu = by
dm:
	bR = 0
	bS = hq
	bT = hr
	bU = hs
	bV = 1122
	bW = ht
	bX = hu
	goto i
dk:
	cs = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cs
	dN = *(*int32)(unsafe.Add(a, uint32(i)+8))
	g2 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < g2 {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = g2 + 1
dp:
	g3 = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < g3 {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(dN))) = g3 + 1
dq:
	g4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < g4 {
		goto a7
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = g5
	if g5 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a7:
	g6 = cs
	g7 = 1
	a6 = dN
	g8 = b + 64
	goto dl
do:
	hv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = hv
	hw = m.G1
	mW = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[3])))
	dP = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[23])))
	mX = *(*int32)(unsafe.Add(a, uint32(dP)+12))
	bz = m.Env.X_PyDict_GetItem_KnownHash(m, mW, dP, mX)
	a = m.M
	if bz == hv {
		goto dr
	}
	hx = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < hx {
		y = bz
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = hx + 1
	y = bz
a8:
	m1 = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[24])))
	m2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hB = *(*int32)(unsafe.Add(a, uint32(m2)+72))
	if hB == 0 {
		goto ds
	}
	m3 = m.T0[hB].(func(*base.Module, int32, int32) int32)(m, d, hA)
	a = m.M
	S = m3
dt:
	hC = 0
	dQ = 1130
	if S != 0 {
		goto du
	}
	hF = dQ
	hG = 0
dv:
	hH = 0
	bJ = y
	bK = hH
	bL = hH
	bM = hF
	bN = hG
	bO = hC
j:
	i5 = 0
	o = h
	G = bJ
	p = i5
	q = n
	r = w
	s = R
	H = bK
	I = i5
	J = bL
	aE = bM
	K = bN
	L = bO
	goto e
a9:
	bI = 0
	bJ = bI
	bK = bI
	bL = bI
	bM = 1130
	bN = bI
	bO = bI
	goto j
dr:
	hy = m.Env.PyErr_Occurred(m)
	a = m.M
	if hy == 0 {
		goto dw
	}
	mY = m.G20
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	m0 = m.Env.PyErr_GivenExceptionMatches(m, hy, mZ)
	a = m.M
	if m0 == 0 {
		goto a9
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dw:
	hz = Fn278(m, dP)
	a = m.M
	if hz == 0 {
		goto a9
	}
	y = hz
	goto a8
ds:
	m4 = m.Env.PyObject_GetAttr(m, d, hA)
	a = m.M
	S = m4
	goto dt
dx:
	m9 = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[25])))
	na = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hJ = *(*int32)(unsafe.Add(a, uint32(na)+72))
	if hJ == 0 {
		goto dy
	}
	nb = m.T0[hJ].(func(*base.Module, int32, int32) int32)(m, d, hI)
	a = m.M
	aA = nb
dz:
	if aA != 0 {
		goto dA
	}
	bJ = y
	bK = 0
	bL = ag
	bM = 1132
	bN = S
	bO = hC
	goto j
du:
	m5 = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[26])))
	m6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hE = *(*int32)(unsafe.Add(a, uint32(m6)+72))
	if hE == 0 {
		goto dB
	}
	m7 = m.T0[hE].(func(*base.Module, int32, int32) int32)(m, d, hD)
	a = m.M
	ag = m7
dC:
	if ag != 0 {
		goto dx
	}
	hF = 1131
	hG = S
	goto dv
dB:
	m8 = m.Env.PyObject_GetAttr(m, d, hD)
	a = m.M
	ag = m8
	goto dC
dy:
	nc = m.Env.PyObject_GetAttr(m, d, hI)
	a = m.M
	aA = nc
	goto dz
dA:
	nd = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ne = m.G32
	if nd == ne {
		goto dD
	}
	T = 0
	ah = y
	cu = db
	cv = -2147483648
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	nf = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bC
	if bC != 0 {
		goto dE
	}
	bJ = ah
	bK = T
	bL = ag
	bM = dQ
	bN = S
	bO = aA
	goto j
dD:
	bA = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(y)+12))
	hK = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hK {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = hK + 1
dF:
	hL = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hL {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = hL + 1
dG:
	dR = 1
	dS = b + 64
	hM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hM {
		T = bB
		ah = bA
		cu = dS
		cv = dR
		goto Y
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hN
	if hN != 0 {
		T = bB
		ah = bA
		cu = dS
		cv = dR
		goto Y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	T = bB
	ah = bA
	cu = dS
	cv = dR
	goto Y
dE:
	hO = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < hO {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = hO + 1
dH:
	ng = m.Env.PyObject_Vectorcall(m, ah, cu, cv, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ng
	if T == 0 {
		goto Z
	}
	hP = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < hP {
		goto Z
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = hQ
	if hQ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
Z:
	hR = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hR {
		goto ba
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hS
	if hS != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ba:
	hT = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hT {
		goto bb
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hU
	if hU != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bb:
	hV = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < hV {
		goto bc
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = hW
	if hW != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bc:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+120))
	hX = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < hX {
		goto bd
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = hY
	if hY != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
bd:
	hZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < h0 {
		goto be
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = h1
	if h1 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
be:
	bD = 0
	ai = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ai == bD {
		bJ = hZ
		bK = bD
		bL = bD
		bM = dQ
		bN = bD
		bO = bD
		goto j
	}
	h2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = h2
	h3 = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[3])))
	dU = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[28])))
	ni = *(*int32)(unsafe.Add(a, uint32(dU)+12))
	bE = m.Env.X_PyDict_GetItem_KnownHash(m, nh, dU, ni)
	a = m.M
	if bE == h2 {
		goto dI
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < h4 {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = h4 + 1
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bE
	aj = bE
dK:
	nm = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[18])))
	nn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h8 = *(*int32)(unsafe.Add(a, uint32(nn)+72))
	if h8 == 0 {
		goto dL
	}
	no = m.T0[h8].(func(*base.Module, int32, int32) int32)(m, c, h7)
	a = m.M
	z = no
dM:
	dW = 0
	if z != 0 {
		goto dN
	}
	cz = dW
	cA = 1135
aa:
	dZ = 0
	cB = cz
	cC = dZ
	cD = cA
	cE = dZ
	cF = dZ
ab:
	iR = cB
	iS = 0
	iT = cC
	iU = cD
	iV = cE
	iW = cF
dO:
	o = h
	G = iR
	p = ai
	q = n
	r = w
	s = R
	H = iS
	I = 0
	J = iT
	aE = iU
	K = iV
	L = iW
	goto e
dP:
	iX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = iX
	Fn420(m, bo, C, b9, D)
	a = m.M
	nJ = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[29])))
	nK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	iZ = *(*int32)(unsafe.Add(a, uint32(nK)+64))
	if iZ != 0 {
		goto dQ
	}
	nL = m.Env.PyObject_Call(m, f, iY, int32(0))
	a = m.M
	aD = nL
ac:
	i1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < i1 {
		goto bf
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = i2
	if i2 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bf:
	if aD == 0 {
		aF = h
		aG = g
		aH = ai
		aI = l
		aJ = e
		aK = n
		aL = w
		aM = R
		goto d
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < i3 {
		bd = bH
		be = h
		bf = g
		bg = ai
		bh = e
		bi = n
		bj = w
		bk = R
		goto o
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = i4
	if i4 != 0 {
		bd = bH
		be = h
		bf = g
		bg = ai
		bh = e
		bi = n
		bj = w
		bk = R
		goto o
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	bd = bH
	be = h
	bf = g
	bg = ai
	bh = e
	bi = n
	bj = w
	bk = R
	goto o
dI:
	h5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h5 == 0 {
		goto bg
	}
	nj = m.G20
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	nl = m.Env.PyErr_GivenExceptionMatches(m, h5, nk)
	a = m.M
	if nl != 0 {
		goto dR
	}
	h6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h6
	cz = h6
	cA = 1134
	goto aa
bg:
	dV = Fn278(m, dU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dV
	if dV != 0 {
		aj = dV
		goto dK
	}
	cz = 0
	cA = 1134
	goto aa
dR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bg
dL:
	np = m.Env.PyObject_GetAttr(m, c, h7)
	a = m.M
	z = np
	goto dM
dN:
	nq = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[20])))
	nr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ia = *(*int32)(unsafe.Add(a, uint32(nr)+72))
	if ia == 0 {
		goto dS
	}
	ns = m.T0[ia].(func(*base.Module, int32, int32) int32)(m, c, h9)
	a = m.M
	F = ns
dT:
	if F != 0 {
		goto dU
	}
	ib = 0
	cB = dW
	cC = ib
	cD = 1136
	cE = ib
	cF = z
	goto ab
dS:
	nt = m.Env.PyObject_GetAttr(m, c, h9)
	a = m.M
	F = nt
	goto dT
dU:
	nu = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[16])))
	nv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	id = *(*int32)(unsafe.Add(a, uint32(nv)+72))
	if id == 0 {
		goto dV
	}
	nw = m.T0[id].(func(*base.Module, int32, int32) int32)(m, c, ic)
	a = m.M
	U = nw
dW:
	if U != 0 {
		goto dX
	}
	cB = dW
	cC = F
	cD = 1138
	cE = 0
	cF = z
	goto ab
dV:
	nx = m.Env.PyObject_GetAttr(m, c, ic)
	a = m.M
	U = nx
	goto dW
dX:
	ie = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ie {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ie + 1
dY:
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cw
	ny = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	aB = m.Env.PyObject_VectorcallMethod(m, nz, b+64, int32(-2147483647), cw)
	a = m.M
	ig = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ig {
		goto bh
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ih
	if ih != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bh:
	if aB == 0 {
		cB = cw
		cC = F
		cD = 1139
		cE = U
		cF = z
		goto ab
	}
	nA = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[15])))
	nB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ij = *(*int32)(unsafe.Add(a, uint32(nB)+72))
	if ij == 0 {
		goto dZ
	}
	nC = m.T0[ij].(func(*base.Module, int32, int32) int32)(m, d, ii)
	a = m.M
	aC = nC
d0:
	if aC != 0 {
		goto d1
	}
	iR = cw
	iS = aB
	iT = F
	iU = 1140
	iV = U
	iW = z
	goto dO
dZ:
	nD = m.Env.PyObject_GetAttr(m, d, ii)
	a = m.M
	aC = nD
	goto d0
d1:
	nE = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	nF = m.G32
	if nE == nF {
		goto d2
	}
	cy = 0
	io = -2147483647
	ip = db
	bF = aj
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cy
	nG = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ak
	if ak == 0 {
		iG = cy
		iH = aB
		iI = aC
		iJ = F
		iK = U
		iL = z
		goto d4
	}
	iq = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < iq {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = iq + 1
d5:
	bG = m.Env.PyObject_Vectorcall(m, bF, ip, io, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bG
	Fn236(m, cy)
	a = m.M
	ir = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ir {
		goto bi
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = is
	if is != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bi:
	it = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < it {
		goto bj
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = iu
	if iu != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bj:
	iv = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < iv {
		goto bk
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = iw
	if iw != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bk:
	ix = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ix {
		goto bl
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = iy
	if iy != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bl:
	iz = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < iz {
		goto bm
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = iA
	if iA != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bm:
	iB = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < iB {
		goto bn
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = iC
	if iC != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bn:
	iD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = iD
	iE = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < iE {
		goto bo
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = iF
	if iF != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
bo:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a7
	if bG != 0 {
		goto d6
	}
	iG = iD
	iH = a7
	iI = a7
	iJ = a7
	iK = a7
	iL = a7
d4:
	o = h
	G = iG
	p = ai
	q = n
	r = w
	s = R
	H = iH
	I = iI
	J = iJ
	aE = 1134
	K = iK
	L = iL
	goto e
d2:
	cx = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	ik = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < ik {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = ik + 1
d7:
	il = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < il {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = il + 1
d8:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cx
	im = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < im {
		goto bp
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = in
	if in != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bp:
	cy = dX
	io = 2
	ip = b + 64
	bF = cx
	goto d3
d6:
	iM = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < iM {
		goto bq
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = iN
	if iN != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
bq:
	iO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < iO {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = iO + 1
d9:
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dY
	nH = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	bH = m.Env.PyObject_VectorcallMethod(m, nI, b+64, int32(-2147483647), dY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bH
	iP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < iP {
		goto br
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = iQ
	if iQ != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
br:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if bH != 0 {
		goto dP
	}
	cz = dY
	cA = 1143
	goto aa
dQ:
	nM = m.G1
	nN = m.Env.Py_EnterRecursiveCall(m, nM+14230)
	a = m.M
	if nN != 0 {
		aD = iX
		goto ac
	}
	i0 = m.T0[iZ].(func(*base.Module, int32, int32, int32) int32)(m, f, iY, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if i0 != 0 {
		aD = i0
		goto ac
	}
	nO = m.Env.PyErr_Occurred(m)
	a = m.M
	if nO != 0 {
		goto ea
	}
	nP = m.G1
	nQ = m.G24
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	m.Env.PyErr_SetString(m, nR, nP+53532)
	a = m.M
ea:
	aD = 0
	goto ac
cb:
	if a8 == 0 {
		goto ad
	}
	jV = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < jV {
		goto ad
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = jW
	if jW != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
ad:
	jX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = jX
	if a9 == jX {
		goto ae
	}
	jY = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < jY {
		goto ae
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = jZ
	if jZ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
ae:
	j0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = j0
	if ba == j0 {
		goto af
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < j1 {
		goto af
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = j2
	if j2 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
af:
	j3 = *(*int32)(unsafe.Add(a, uint32(bo)+92))
	cN = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = b9
	j4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = j4
	if cN == j4 {
		goto ag
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < j5 {
		goto ag
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = j6
	if j6 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
ag:
	if C == 0 {
		goto ah
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < j7 {
		goto ah
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = j8
	if j8 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ah:
	if D == 0 {
		goto ai
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < j9 {
		goto ai
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ka
	if ka != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ai:
	kb = m.G5
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	if 1073741823 < kc {
		cR = kb
		cS = o
		cT = g
		cU = p
		cV = e
		cW = q
		cX = r
		cY = s
		goto an
	}
	kd = m.G5
	*(*int32)(unsafe.Add(a, uint32(kd))) = kc + 1
	cR = kd
	cS = o
	cT = g
	cU = p
	cV = e
	cW = q
	cX = r
	cY = s
	goto an
b8:
	nU = m.G1
	nV = m.Env.Py_EnterRecursiveCall(m, nU+14230)
	a = m.M
	if nV != 0 {
		goto bs
	}
	jH = m.T0[jG].(func(*base.Module, int32, int32, int32) int32)(m, f, bb, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if jH != 0 {
		A = jH
		goto av
	}
	nW = m.Env.PyErr_Occurred(m)
	a = m.M
	if nW != 0 {
		goto bs
	}
	nX = m.G1
	nY = m.G24
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	m.Env.PyErr_SetString(m, nZ, nX+53532)
	a = m.M
bs:
	A = 0
	goto av
b9:
	n4 = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	d2 = n4
	goto ca
}
func Fn1120(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dD, jQ, b, jR, cr, cs, dE, ct, jS, jT, af, bH, jU, jV, jW, bI int32
	var dF, q, dG, dH, jX, cu, jY, aO, dI, bJ, jZ, j0, j1, dJ, dK, dL int32
	var j2, j3, j4, dM, L, j5, j6, cv, cw, dN, dO, dP, dQ, dR, aP, as int32
	var dS, dT, c, dU, dV, dW, dX, dY, j7, cx, j8, aQ, dZ, d0, j9, ka int32
	var kb, d1, N, kc, kd, cy, cz, d2, d3, d4, d5, d6, aR, at, d7, j int32
	var d8, d9, ea, eb, ec, ke, kf, ed, ee, bK, ef, kg, eg, cA, eh, ei int32
	var aS, kh, ki, kj, kk, cB, ej, ek, el, kl, km, kn, bL, em, cC, en int32
	var eo, cD, ep, aT, aU, eq, er, r, es, et, eu, ko, cE, ag, aV, ev int32
	var kp, kq, ew, ex, ey, ez, eA, f, d, eB, eC, kr, ks, kt, ku, eD int32
	var eE, eF, aW, l, kv, eG, kw, kx, ky, kz, aX, cF, eH, eI, kA, eJ int32
	var kB, kC, kD, kE, kF, eK, kG, eL, kH, aY, eM, kI, eN, bM, eO, eP int32
	var kJ, kK, S, kL, eQ, kM, eR, kN, kO, A, cG, eS, eT, kP, au, eU int32
	var kQ, kR, eV, T, eW, eX, eY, kS, kT, eZ, kU, kV, kW, kX, kY, kZ int32
	var cH, cI, e0, e1, e2, e3, cJ, e4, aZ, e5, a0, e6, e7, e8, e9, bN int32
	var fa, fb, fc, k0, k1, fd, bO, fe, k2, k3, k4, k5, ff, bP, fg, fh int32
	var fi, k6, cK, k7, a1, fj, fk, k8, k9, la, fl, s, lb, fm, lc, fn int32
	var cL, ld, le, cM, fo, lf, lg, lh, li, fp, fq, C, fr, fs, lj, lk int32
	var ft, bQ, fu, ll, fv, lm, ln, lo, cN, bR, fw, fx, fy, fz, fA, fB int32
	var fC, lp, lq, lr, ls, lt, lu, lv, g, fD, fE, lw, lx, ly, lz, fF int32
	var fG, cO, n, lA, fH, cP, lB, lC, lD, lE, a2, cQ, fI, fJ, lF, fK int32
	var lG, lH, lI, lJ, lK, fL, lL, fM, lM, a3, fN, lN, fO, a4, fP, fQ int32
	var fR, lO, cR, lP, a5, fS, fT, lQ, lR, lS, fU, t, lT, fV, lU, fW int32
	var cS, lV, lW, cT, fX, lX, lY, lZ, l4, fY, fZ, D, f0, f1, l5, l6 int32
	var f2, bS, f3, l7, f4, l8, l9, ma, cU, bT, f5, f6, f7, f8, f9, ga int32
	var gb, mb, mc, md, me, mf, mg, mh, cV, bU, gc, gd, mi, cW, mj, a6 int32
	var ge, gf, mk, ml, mm, gg, O, mn, mo, cX, cY, gh, gi, gj, gk, a7 int32
	var gl, av, gm, k, gn, gp, gq, gr, gs, mp, mq, gt, gu, bV, gv, mr int32
	var gw, cZ, gx, gy, a8, ms, mt, mu, mv, c0, gz, gA, gB, mw, mx, my int32
	var bW, gC, c1, gD, c2, gE, gF, a9, ba, gG, gH, u, gI, gJ, mz, c3 int32
	var ah, bb, gK, mA, mB, gL, gM, gN, gO, gP, h, e, gQ, gR, gS, gT int32
	var mC, mD, gU, bX, gV, mE, mF, mG, mH, gW, bY, gX, gY, mI, mJ, mK int32
	var mL, gZ, g0, mM, g1, mN, g2, mO, mP, P, mQ, mR, U, mS, g3, mT int32
	var g4, mU, mV, Q, g5, g6, mW, mX, c4, c5, g7, g8, g9, ha, bc, hb int32
	var c6, hc, mY, mZ, aw, hd, he, m0, hf, hg, hh, hi, hj, c7, o, m1 int32
	var hk, m2, m3, m4, m5, bd, c8, hl, hm, m6, hn, m7, m8, m9, na, nb int32
	var ho, nc, hp, nd, be, hq, hr, ne, hs, bZ, ht, hu, nf, ng, V, nh int32
	var hv, ni, hw, nj, nk, B, hx, hy, nl, ax, hz, nm, nn, c9, W, hA int32
	var hB, hC, hD, no, np, hE, nq, nr, ns, nt, nu, nv, da, db, hF, hG int32
	var hH, hI, hJ, dc, hK, bf, bg, hL, hM, hN, hO, b0, hP, hQ, hR, hS int32
	var nw, dd, nx, bh, hT, hU, ny, nz, nA, hV, R, nB, hW, nC, hX, de int32
	var nD, nE, df, hY, nF, nG, nH, nI, hZ, h0, E, h1, h2, nJ, nK, h3 int32
	var b1, h4, nL, h5, nM, nN, nO, dg, b2, h6, h7, h8, h9, ia, ib, ic int32
	var nP, nQ, nR, nS, nT, nU, nV, i, id, ie, nW, nX, nY, nZ, ig, ih int32
	var dh, ai, ii, n0, di, n1, bi, ij, ik, n2, n3, n4, il, aj, im, in int32
	var io, ip, iq, ir, is, n5, n6, X, n7, n8, dj, dk, it, iu, iv, iw int32
	var ix, bj, dl, iy, p, iz, iA, iB, n9, oa, iC, iD, b3, iE, ob, iF int32
	var dm, iG, iH, bk, oc, od, oe, of, dn, iI, iJ, iK, og, oh, oi, b4 int32
	var iL, do, iM, iN, iO, dp, bl, bm, iP, iQ, v, iR, iS, oj, dq, ak int32
	var bn, iT, ok, ol, iU, iV, iW, iX, iY, al, ay, iZ, i0, i1, i2, om int32
	var am, b5, b6, i3, i4, i5, i6, i7, on, i8, i9, oo, op, oq, dr, ds int32
	var dt, ja, b7, b8, du, dv, dw, dx, jb, dy, dz, dA, dB, w, jc, jd int32
	var je, or, jf, jg, os, ot, ou, jh, F, G, H, I, J, ji, an, bo int32
	var bp, bq, br, bs, bt, jj, jk, ao, ap, aq, jl, K, jm, jn, jo, jp int32
	var jq, jr, ov, js, jt, ow, ox, oy, ju, bu, bv, bw, bx, by, bz, dC int32
	var Y, Z, aa, ab, ac, ad, ae, jv, jw, bA, bB, bC, bD, bE, bF, b9 int32
	var ca, cb, cc, cd, ce, jx, jy, az, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, jz, jA, aJ, aK, aL, aM, cf, cg, ch, ci, jB, jC, cj, ck, cl int32
	var jD, x, y, z, jE, jF, jG, cm, cn, aN, jH, jI, jJ, jK, co, cp int32
	var jL, jM, ar, cq, jN, jO, jP, bG int32
	var oz int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = jW, j1, kk, kn, kX, lt, mf, mv, my, nt, nT, of, oi, oq, ou, oy
	dD = 0
	jQ = m.G0
	b = jQ - 288
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dD
	jR = m.G1
	oz = *(*int64)(unsafe.Add(a, uint32(jR)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = oz
	if l3 == dD {
		goto U
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cr < 0 {
		goto f
	}
	if cr == 0 {
		goto U
	}
	switch l2 {
	case 0:
		goto V
	case 1:
		goto bO
	default:
	}
bP:
	*(*int32)(unsafe.Add(a, uint32(b+240))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 1
	bJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bJ + 45414
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bJ + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bJ + 107899
	jZ = m.G16
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	j1 = m.Env.PyErr_Format(m, j0, bJ+107279, b+224)
	a = m.M
f:
	jP = m.G1
	Fn780(m, jP+45387, 1975, jP+2244)
	a = m.M
	bG = 0
l:
	m.G0 = b + 288
	return bG
m:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if cq == 0 {
		bG = ar
		goto l
	}
	jN = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < jN {
		bG = ar
		goto l
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = jO
	if jO != 0 {
		bG = ar
		goto l
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
	bG = ar
	goto l
W:
	jL = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < jL {
		ar = cp
		goto m
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = jM
	if jM != 0 {
		ar = cp
		goto m
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
	ar = cp
	goto m
E:
	jH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jH {
		goto X
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jI
	if jI != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
X:
	if aN == 0 {
		goto F
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < jJ {
		goto F
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = jK
	if jK != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
F:
	if cm == 0 {
		ar = cn
		goto m
	}
	co = cm
	cp = cn
	goto W
Y:
	cm = jF
	cn = 0
	aN = jG
	goto E
a:
	jE = m.G1
	Fn780(m, jE+45387, y, jE+2244)
	a = m.M
	jF = x
	jG = z
	goto Y
G:
	x = q
	y = 1980
	z = 0
	goto a
n:
	jD = m.G1
	Fn780(m, jD+45387, cl, jD+2244)
	a = m.M
	jF = cj
	jG = ck
	goto Y
Z:
	jB = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < jB {
		cj = cf
		ck = cg
		cl = ch
		goto n
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = jC
	if jC != 0 {
		cj = cf
		ck = cg
		cl = ch
		goto n
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
	cj = cf
	ck = cg
	cl = ch
	goto n
h:
	if aM == 0 {
		cj = aJ
		ck = aK
		cl = aL
		goto n
	}
	cf = aJ
	cg = aK
	ch = aL
	ci = aM
	goto Z
o:
	jz = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < jz {
		aJ = aE
		aK = aG
		aL = aH
		aM = aI
		goto h
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = jA
	if jA != 0 {
		aJ = aE
		aK = aG
		aL = aH
		aM = aI
		goto h
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	aJ = aE
	aK = aG
	aL = aH
	aM = aI
	goto h
i:
	if aA == 0 {
		aJ = az
		aK = aB
		aL = aC
		aM = aD
		goto h
	}
	aE = az
	aF = aA
	aG = aB
	aH = aC
	aI = aD
	goto o
aa:
	jx = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < jx {
		az = b9
		aA = ca
		aB = cb
		aC = cc
		aD = cd
		goto i
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = jy
	if jy != 0 {
		az = b9
		aA = ca
		aB = cb
		aC = cc
		aD = cd
		goto i
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
	az = b9
	aA = ca
	aB = cb
	aC = cc
	aD = cd
	goto i
p:
	if bF == 0 {
		az = bA
		aA = bB
		aB = bC
		aC = bD
		aD = bE
		goto i
	}
	b9 = bA
	ca = bB
	cb = bC
	cc = bD
	cd = bE
	ce = bF
	goto aa
g:
	jv = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < jv {
		bA = Y
		bB = Z
		bC = aa
		bD = ab
		bE = ac
		bF = ad
		goto p
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = jw
	if jw != 0 {
		bA = Y
		bB = Z
		bC = aa
		bD = ab
		bE = ac
		bF = ad
		goto p
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	bA = Y
	bB = Z
	bC = aa
	bD = ab
	bE = ac
	bF = ad
	goto p
q:
	dC = 0
	if bz == dC {
		bA = bu
		bB = bv
		bC = bw
		bD = bx
		bE = dC
		bF = by
		goto p
	}
	Y = bu
	Z = bv
	aa = bw
	ab = bx
	ac = dC
	ad = by
	ae = bz
	goto g
ab:
	jq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < jq {
		goto ac
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = jr
	if jr != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ac:
	ov = Fn1035(m)
	a = m.M
	if ov != 0 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = jp
	js = m.G1
	if ag != 0 {
		goto bR
	}
	jt = 29282
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = js + jt
	ow = m.G34
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	oy = m.Env.PyErr_Format(m, ox, js+56102, b+208)
	a = m.M
bQ:
	ju = 0
	bu = q
	bv = ju
	bw = 0
	bx = 1980
	by = ju
	bz = ag
	goto q
ad:
	aE = f
	aF = jm
	aG = d
	aH = jn
	aI = jo
	goto o
c:
	x = f
	y = K
	z = d
	goto a
ae:
	K = 1984
	goto c
af:
	K = 1985
	goto c
ag:
	jm = C
	jn = 1985
	jo = jl
	goto ad
ah:
	x = g
	y = 1988
	z = d
	goto a
e:
	aE = g
	aF = ao
	aG = d
	aH = ap
	aI = aq
	goto o
j:
	jj = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < jj {
		goto ai
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = jk
	if jk != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ai:
	bu = bo
	bv = bp
	bw = bq
	bx = bs
	by = bt
	bz = br
	goto q
d:
	ji = 0
	an = F
	bo = G
	bp = ji
	bq = H
	br = I
	bs = J
	bt = ji
	goto j
bT:
	k0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k1 = m.G11
	if k0 != k1 {
		goto bU
	}
	fd = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if fd <= bO {
		goto aj
	}
	if bO <= fd>>1 {
		goto aj
	}
	fe = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fe {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fe + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bO + 1
	k2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(k2+bO<<2))) = d
r:
	fi = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[34])))
	cK = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[36])))
	k7 = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	a1 = m.Env.X_PyDict_GetItem_KnownHash(m, k6, cK, k7)
	a = m.M
	if a1 == 0 {
		goto bW
	}
	fj = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fj {
		s = a1
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = fj + 1
	s = a1
ak:
	lb = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[37])))
	lc = *(*int32)(unsafe.Add(a, uint32(s)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(lc)+64))
	if fn == 0 {
		goto bX
	}
	cL = 1985
	ld = m.G1
	le = m.Env.Py_EnterRecursiveCall(m, ld+14230)
	a = m.M
	if le == 0 {
		goto bY
	}
	F = s
	G = f
	H = d
	I = 0
	J = cL
	goto d
al:
	kJ = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[38])))
	S = Fn769(m, kK)
	a = m.M
	if S != 0 {
		goto bZ
	}
	K = 1982
	goto c
s:
	eO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eO {
		goto am
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eP
	if eP != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
am:
	if bM == 0 {
		goto bT
	}
	goto al
b0:
	eM = 0
	kI = m.Env.PyObject_RichCompare(m, l, eG, int32(3))
	a = m.M
	eN = Fn963(m, kI)
	a = m.M
	if eM <= eN {
		bM = eN
		goto s
	}
	F = l
	G = f
	H = d
	I = eM
	J = 1981
	goto d
H:
	bM = 1
	goto s
k:
	if aY == 58 {
		bM = aW
		goto s
	}
	goto H
b1:
	if cF == 0 {
		goto b2
	}
	if aX&64 != 0 {
		goto b3
	}
	eK = 28
b4:
	eL = l + eK
b5:
	kH = *(*int32)(unsafe.Add(a, uint32(eL)))
	aY = kH
	goto k
b6:
	kE = *(*int32)(unsafe.Add(a, uint32(l)+28))
	kF = int32(*(*uint16)(unsafe.Add(a, uint32(kE))))
	aY = kF
	goto k
b7:
	if cF == 0 {
		goto b8
	}
	if aX&64 != 0 {
		goto b9
	}
	eJ = 28
ca:
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(l+eJ))))
	aY = kB
	goto k
an:
	K = 1981
	goto c
ao:
	if eF == 0 {
		goto al
	}
	aW = 0
	l = Fn948(m, f, aW, aW)
	a = m.M
	if l == aW {
		goto an
	}
	kv = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[39])))
	if l == eG {
		bM = aW
		goto s
	}
	kw = m.G5
	if l == kw {
		goto H
	}
	kx = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ky = m.G33
	if kx != ky {
		goto b0
	}
	kz = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if kz != 1 {
		goto H
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cF = aX & 32
	eH = int32(uint32(aX)>>2) & 7
	if eH == 1 {
		goto b7
	}
	if eH != 2 {
		goto b1
	}
	if cF == 0 {
		goto b6
	}
	if aX&64 != 0 {
		goto cb
	}
	eI = 28
cc:
	kA = int32(*(*uint16)(unsafe.Add(a, uint32(l+eI))))
	aY = kA
	goto k
I:
	eE = m.G1
	Fn780(m, eE+45387, 1979, eE+2244)
	a = m.M
	co = q
	cp = 0
	goto W
J:
	j5 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	j6 = m.G32
	if j5 == j6 {
		goto cd
	}
	dR = b + 284
	aP = L
	as = 0
	dS = -2147483648
ce:
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = dT
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = as
	c = Fn772(m, aP, dR, dS)
	a = m.M
	if as == dT {
		goto K
	}
	dU = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dU {
		goto K
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dV
	if dV != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
K:
	dW = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dW {
		goto ap
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dX
	if dX != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ap:
	if c == 0 {
		goto I
	}
	dY = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[34])))
	cx = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[40])))
	j8 = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	aQ = m.Env.X_PyDict_GetItem_KnownHash(m, j7, cx, j8)
	a = m.M
	if aQ == 0 {
		goto cf
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dZ {
		N = aQ
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dZ + 1
	N = aQ
aq:
	kc = *(*int32)(unsafe.Add(a, uint32(N)+4))
	kd = m.G32
	if kc == kd {
		goto cg
	}
	d6 = b + 284
	aR = N
	at = 0
	d7 = -2147483647
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = at
	j = Fn772(m, aR, d6, d7)
	a = m.M
	if at == 0 {
		goto L
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < d8 {
		goto L
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = d9
	if d9 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
L:
	ea = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ea {
		goto ar
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eb
	if eb != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ar:
	if j == 0 {
		goto G
	}
	ec = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ke = m.G13
	if ec == ke {
		goto ci
	}
	kf = m.G11
	if ec != kf {
		goto cj
	}
	ed = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ed != 2 {
		aS = ed
		goto as
	}
	ee = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(ee)))
	ef = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < ef {
		eg = ee
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = ef + 1
	kg = *(*int32)(unsafe.Add(a, uint32(j)+12))
	eg = kg
ck:
	cA = *(*int32)(unsafe.Add(a, uint32(eg)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(cA)))
	if eh <= 1073741823 {
		eo = eh
		cD = cA
		ep = bK
		goto at
	}
	aT = cA
	aU = bK
au:
	eq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eq {
		f = aT
		d = aU
		goto t
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = er
	if er == 0 {
		ey = j
		ez = aT
		eA = aU
		goto av
	}
	f = aT
	d = aU
t:
	eB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eB {
		goto aw
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eC
	if eC != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aw:
	kr = m.G26
	if f == kr {
		goto ax
	}
	ks = m.G14
	if f == ks {
		goto ax
	}
	kt = m.G5
	if f != kt {
		goto cl
	}
ax:
	ku = m.G26
	eF = base.B2i32(f == ku)
	goto ao
cm:
	dL = m.Env.PyErr_Occurred(m)
	a = m.M
	if dL == 0 {
		goto cn
	}
	j2 = m.G20
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	j4 = m.Env.PyErr_GivenExceptionMatches(m, dL, j3)
	a = m.M
	if j4 == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cn:
	dM = Fn783(m, cu)
	a = m.M
	if dM == 0 {
		goto I
	}
	L = dM
	goto J
co:
	if af == 0 {
		goto f
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dJ {
		goto f
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dK
	if dK != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto f
M:
	dG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dG {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = dG + 1
cp:
	dH = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[34])))
	cu = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[35])))
	jY = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, jX, cu, jY)
	a = m.M
	if aO == 0 {
		goto cm
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dI {
		L = aO
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = dI + 1
	L = aO
	goto J
U:
	if l2 != 1 {
		goto bP
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l1)))
	dF = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < dF {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = dF + 1
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bI
	q = bI
	goto M
V:
	ct = 0
	jS = m.G1
	jT = Fn927(m, l3, l1+l2<<2, b+280, ct, b+276, l2, cr, jS+45414, ct)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if jT < ct {
		goto co
	}
	if l2 != 0 {
		q = af
		goto M
	}
	if af != 0 {
		q = af
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b+272))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 1
	bH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bH + 45414
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bH + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bH + 107899
	jU = m.G16
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	jW = m.Env.PyErr_Format(m, jV, bH+107279, b+256)
	a = m.M
	goto f
bO:
	cs = *(*int32)(unsafe.Add(a, uint32(l1)))
	dE = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < dE {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = dE + 1
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cs
	goto V
cd:
	cv = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(L)+12))
	dN = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < dN {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = dN + 1
cs:
	dO = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < dO {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = dO + 1
ct:
	dP = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dP {
		goto ay
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dQ
	if dQ != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ay:
	dR = b + 280
	aP = cv
	as = cw
	dS = 1
	goto ce
cf:
	d0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d0 == 0 {
		goto cu
	}
	j9 = m.G20
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	kb = m.Env.PyErr_GivenExceptionMatches(m, d0, ka)
	a = m.M
	if kb == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cu:
	d1 = Fn783(m, cx)
	a = m.M
	if d1 == 0 {
		goto G
	}
	N = d1
	goto aq
cg:
	cy = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(N)+12))
	d2 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < d2 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = d2 + 1
cv:
	d3 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < d3 {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = d3 + 1
cw:
	d4 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < d4 {
		goto az
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = d5
	if d5 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
az:
	d6 = b + 280
	aR = cy
	at = cz
	d7 = 2
	goto ch
av:
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
	f = ez
	d = eA
	goto t
cx:
	et = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < et {
		goto aA
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eu
	if eu != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aA:
	ko = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(ko)+112))
	ag = m.T0[cE].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if ag != 0 {
		goto cy
	}
	jp = 0
	goto ab
aB:
	es = 0
	F = j
	G = q
	H = es
	I = es
	J = 1980
	goto d
cj:
	r = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if r != 0 {
		goto cx
	}
	goto aB
at:
	*(*int32)(unsafe.Add(a, uint32(cD))) = eo + 1
	aT = cD
	aU = ep
	goto au
cz:
	bL = *(*int32)(unsafe.Add(a, uint32(j)+16))
	em = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < em {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = em + 1
cA:
	cC = *(*int32)(unsafe.Add(a, uint32(j)+20))
	en = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741824 <= en {
		aT = cC
		aU = bL
		goto au
	}
	eo = en
	cD = cC
	ep = bL
	goto at
as:
	if aS < 3 {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 2
	kh = m.G1
	ki = m.G34
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	kk = m.Env.PyErr_Format(m, kj, kh+107363, b+176)
	a = m.M
	goto aB
ci:
	ei = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ei == 2 {
		goto cz
	}
	aS = ei
	goto as
cB:
	cB = 0
	ej = 1980
	if !(cB <= aS) {
		F = j
		G = q
		H = cB
		I = 0
		J = ej
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aS
	ek = m.G1
	if aS == 1 {
		goto cC
	}
	el = 29282
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ek + el
	kl = m.G34
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	kn = m.Env.PyErr_Format(m, km, ek+56102, b+192)
	a = m.M
	F = j
	G = q
	H = cB
	I = 0
	J = ej
	goto d
cC:
	el = 107899
	goto cD
cy:
	aV = m.T0[cE].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if aV == 0 {
		jp = 1
		goto ab
	}
	ev = 0
	kp = m.T0[cE].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	kq = Fn1038(m, kp, 2)
	a = m.M
	if !(ev <= kq) {
		Y = q
		Z = r
		aa = 0
		ab = 1980
		ac = ev
		ad = aV
		ae = ag
		goto g
	}
	ew = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ew {
		f = aV
		d = ag
		goto t
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ex
	if ex != 0 {
		f = aV
		d = ag
		goto t
	}
	ey = r
	ez = aV
	eA = ag
	goto av
cl:
	eD = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= eD {
		eF = eD
		goto ao
	}
	goto an
cb:
	eI = 20
	goto cc
b8:
	kC = *(*int32)(unsafe.Add(a, uint32(l)+28))
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(kC))))
	aY = kD
	goto k
b9:
	eJ = 20
	goto ca
b2:
	kG = *(*int32)(unsafe.Add(a, uint32(l)+28))
	eL = kG
	goto b5
b3:
	eK = 20
	goto b4
bZ:
	kL = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[41])))
	kM = *(*int32)(unsafe.Add(a, uint32(S)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(kM)+72))
	if eR == 0 {
		goto cE
	}
	kN = m.T0[eR].(func(*base.Module, int32, int32) int32)(m, S, eQ)
	a = m.M
	A = kN
cF:
	if A != 0 {
		goto cG
	}
	cG = 0
	Y = f
	Z = cG
	aa = d
	ab = 1982
	ac = cG
	ad = cG
	ae = S
	goto g
cE:
	kO = m.Env.PyObject_GetAttr(m, S, eQ)
	a = m.M
	A = kO
	goto cF
cG:
	eS = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eS {
		goto aC
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eT
	if eT != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aC:
	kP = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[42])))
	eU = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eU {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = eU + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = f
	kQ = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = au
	eV = 0
	T = m.Env.PyObject_VectorcallMethod(m, kR, b+280, int32(-2147483646), eV)
	a = m.M
	eW = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eW {
		goto aD
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eX
	if eX != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aD:
	if T == 0 {
		jm = A
		jn = 1983
		jo = eV
		goto ad
	}
	eY = *(*int32)(unsafe.Add(a, uint32(T)+4))
	kS = m.G33
	if eY == kS {
		goto cI
	}
	kT = m.G5
	if T != kT {
		eZ = m.G1
		kU = *(*int32)(unsafe.Add(a, uint32(eY)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = eZ + 29556
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = kU
		kV = m.G16
		kW = *(*int32)(unsafe.Add(a, uint32(kV)))
		kX = m.Env.PyErr_Format(m, kW, eZ+29047, b)
		a = m.M
		bu = f
		bv = A
		bw = d
		bx = 1983
		by = 0
		bz = T
		goto q
	}
cI:
	kY = *(*int32)(unsafe.Add(a, uint32(A)+4))
	kZ = m.G32
	if kY == kZ {
		goto cJ
	}
	cJ = 0
	e4 = b + 284
	aZ = A
	e5 = -2147483647
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = T
	a0 = Fn772(m, aZ, e4, e5)
	a = m.M
	Fn746(m, cJ)
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < e6 {
		goto aE
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = e7
	if e7 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aE:
	e8 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < e8 {
		goto aF
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = e9
	if e9 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aF:
	bN = 1982
	if a0 == 0 {
		K = bN
		goto c
	}
	fa = 0
	Fn815(m, a0, fa, fa)
	a = m.M
	fb = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fb {
		K = bN
		goto c
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fc
	if fc != 0 {
		K = bN
		goto c
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	K = bN
	goto c
cJ:
	cH = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(A)+12))
	e0 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < e0 {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = e0 + 1
cL:
	e1 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < e1 {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = e1 + 1
cM:
	e2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < e2 {
		goto aG
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = e3
	if e3 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aG:
	cJ = cI
	e4 = b + 280
	aZ = cH
	e5 = 2
	goto cK
bU:
	k4 = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = c
	ff = 0
	bP = m.Env.PyObject_VectorcallMethod(m, k5, b+280, int32(-2147483646), ff)
	a = m.M
	if bP == ff {
		goto ae
	}
	fg = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < fg {
		goto r
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = fh
	if fh != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	goto r
aj:
	k3 = m.Env.PyList_Append(m, c, d)
	a = m.M
	if 0 <= k3 {
		goto r
	}
	goto ae
bW:
	fk = m.Env.PyErr_Occurred(m)
	a = m.M
	if fk == 0 {
		goto cN
	}
	k8 = m.G20
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	la = m.Env.PyErr_GivenExceptionMatches(m, fk, k9)
	a = m.M
	if la == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cN:
	fl = Fn783(m, cK)
	a = m.M
	if fl == 0 {
		goto af
	}
	s = fl
	goto ak
aH:
	fr = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fr {
		goto aI
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fs
	if fs != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aI:
	lj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lk = m.G11
	if lj != lk {
		goto cO
	}
	ft = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ft <= bQ {
		goto aJ
	}
	if bQ <= ft>>1 {
		goto aJ
	}
	fu = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fu {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = fu + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bQ + 1
	ll = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ll+bQ<<2))) = C
u:
	fy = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fy {
		goto aK
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fz
	if fz != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aK:
	fA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+56))
	if fB == 0 {
		goto cQ
	}
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+4))
	if fC != 0 {
		goto cR
	}
cQ:
	lp = *(*int32)(unsafe.Add(a, uint32(fA)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = lp
	lq = m.G1
	lr = m.G16
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	lt = m.Env.PyErr_Format(m, ls, lq+72199, b+16)
	a = m.M
	K = 1986
	goto c
bX:
	fp = 0
	fq = m.Env.PyObject_Call(m, s, fm, fp)
	a = m.M
	if fq != 0 {
		C = fq
		goto aH
	}
	F = s
	G = f
	H = d
	I = fp
	J = 1985
	goto d
bY:
	cM = 0
	fo = m.T0[fn].(func(*base.Module, int32, int32, int32) int32)(m, s, fm, cM)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fo != 0 {
		C = fo
		goto aH
	}
	lf = m.Env.PyErr_Occurred(m)
	a = m.M
	if lf != 0 {
		F = s
		G = f
		H = d
		I = cM
		J = cL
		goto d
	}
	lg = m.G1
	lh = m.G24
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	m.Env.PyErr_SetString(m, li, lg+53532)
	a = m.M
	F = s
	G = f
	H = d
	I = cM
	J = cL
	goto d
cO:
	ln = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = c
	cN = 0
	bR = m.Env.PyObject_VectorcallMethod(m, lo, b+280, int32(-2147483646), cN)
	a = m.M
	if bR == cN {
		jl = cN
		goto ag
	}
	fw = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < fw {
		goto u
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = fx
	if fx != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
	goto u
aJ:
	fv = 0
	lm = m.Env.PyList_Append(m, c, C)
	a = m.M
	if fv <= lm {
		goto u
	}
	jl = fv
	goto ag
cR:
	lu = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[45])))
	g = m.T0[fC].(func(*base.Module, int32, int32) int32)(m, f, lv)
	a = m.M
	if g == 0 {
		K = 1986
		goto c
	}
	fD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fD {
		goto aL
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fE
	if fE != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aL:
	lw = m.G26
	if g == lw {
		goto aM
	}
	lx = m.G14
	if g == lx {
		goto aM
	}
	ly = m.G5
	if g != ly {
		goto cS
	}
aM:
	lz = m.G26
	fG = base.B2i32(g == lz)
cT:
	if fG == 0 {
		goto aN
	}
	cO = 0
	n = Fn948(m, g, cO, cO)
	a = m.M
	if n == cO {
		goto aO
	}
	lA = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[46])))
	if n != fH {
		goto cU
	}
cV:
	a4 = 1
v:
	fP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fP {
		goto aP
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fQ
	if fQ != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aP:
	if a4 == 0 {
		goto aN
	}
	fR = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[34])))
	cR = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[36])))
	lP = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	a5 = m.Env.X_PyDict_GetItem_KnownHash(m, lO, cR, lP)
	a = m.M
	if a5 == 0 {
		goto cW
	}
	fS = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fS {
		t = a5
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = fS + 1
	t = a5
aQ:
	lT = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[47])))
	lU = *(*int32)(unsafe.Add(a, uint32(t)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(lU)+64))
	if fW == 0 {
		goto cX
	}
	cS = 1988
	lV = m.G1
	lW = m.Env.Py_EnterRecursiveCall(m, lV+14230)
	a = m.M
	if lW == 0 {
		goto cY
	}
	ao = t
	ap = cS
	aq = 0
	goto e
aR:
	F = D
	G = g
	H = d
	I = jh
	J = 1988
	goto d
aN:
	gd = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[34])))
	cW = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[48])))
	mj = *(*int32)(unsafe.Add(a, uint32(cW)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, mi, cW, mj)
	a = m.M
	if a6 == 0 {
		goto cZ
	}
	ge = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ge {
		O = a6
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = ge + 1
	O = a6
aS:
	mn = *(*int32)(unsafe.Add(a, uint32(O)+4))
	mo = m.G32
	if mn == mo {
		goto c0
	}
	a7 = O
	gl = b + 284
	av = 0
	gm = -2147483647
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = av
	k = Fn772(m, a7, gl, gm)
	a = m.M
	if av == 0 {
		goto N
	}
	gn = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gn {
		goto N
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = gp
	if gp != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
N:
	gq = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gq {
		goto aT
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gr
	if gr != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aT:
	if k == 0 {
		goto O
	}
	gs = *(*int32)(unsafe.Add(a, uint32(k)+4))
	mp = m.G13
	if gs == mp {
		goto c2
	}
	mq = m.G11
	if gs != mq {
		goto c3
	}
	gt = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if gt != 2 {
		a8 = gt
		goto aU
	}
	gu = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(gu)))
	gv = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < gv {
		gw = gu
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = gv + 1
	mr = *(*int32)(unsafe.Add(a, uint32(k)+12))
	gw = mr
c4:
	cZ = *(*int32)(unsafe.Add(a, uint32(gw)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if gx <= 1073741823 {
		c2 = cZ
		gE = gx
		gF = bV
		goto aV
	}
	a9 = cZ
	ba = bV
aW:
	gG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gG {
		h = a9
		e = ba
		goto w
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gH
	if gH == 0 {
		gN = a9
		gO = k
		gP = ba
		goto aX
	}
	h = a9
	e = ba
w:
	gQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gQ {
		goto aY
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gR
	if gR != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aY:
	gS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gS {
		goto aZ
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gT
	if gT != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aZ:
	mC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mD = m.G11
	if mC != mD {
		goto c5
	}
	gU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gU <= bX {
		goto a0
	}
	if bX <= gU>>1 {
		goto a0
	}
	gV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gV {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = gV + 1
c6:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bX + 1
	mE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(mE+bX<<2))) = e
x:
	mI = m.G26
	if h == mI {
		goto a1
	}
	mJ = m.G14
	if h == mJ {
		goto a1
	}
	mK = m.G5
	if h != mK {
		goto c7
	}
a1:
	mL = m.G26
	g0 = base.B2i32(h == mL)
c8:
	if g0 != 0 {
		goto c9
	}
	mM = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[49])))
	mN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(mN)+72))
	if g2 == 0 {
		goto da
	}
	mO = m.T0[g2].(func(*base.Module, int32, int32) int32)(m, c, g1)
	a = m.M
	P = mO
db:
	if P != 0 {
		goto dc
	}
	w = 1993
b:
	x = h
	y = w
	z = e
	goto a
cU:
	cP = 0
	lB = m.G5
	if n == lB {
		a4 = cP
		goto v
	}
	lC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	lD = m.G33
	if lC != lD {
		goto dd
	}
	lE = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if lE != 1 {
		a4 = cP
		goto v
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cQ = a2 & 32
	fI = int32(uint32(a2)>>2) & 7
	if fI == 1 {
		goto de
	}
	if fI != 2 {
		goto df
	}
	if cQ == 0 {
		goto dg
	}
	if a2&64 != 0 {
		goto dh
	}
	fJ = 28
di:
	lF = int32(*(*uint16)(unsafe.Add(a, uint32(n+fJ))))
	a3 = lF
y:
	if a3 == 59 {
		goto cV
	}
	a4 = cP
	goto v
aO:
	x = g
	y = 1987
	z = d
	goto a
cS:
	fF = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if fF < 0 {
		goto aO
	}
	fG = fF
	goto cT
dd:
	fN = 0
	lN = m.Env.PyObject_RichCompare(m, n, fH, int32(2))
	a = m.M
	fO = Fn963(m, lN)
	a = m.M
	if fN <= fO {
		a4 = fO
		goto v
	}
	az = g
	aA = n
	aB = d
	aC = 1987
	aD = fN
	goto i
df:
	if cQ == 0 {
		goto dj
	}
	if a2&64 != 0 {
		goto dk
	}
	fL = 28
dl:
	fM = n + fL
dm:
	lM = *(*int32)(unsafe.Add(a, uint32(fM)))
	a3 = lM
	goto y
dg:
	lJ = *(*int32)(unsafe.Add(a, uint32(n)+28))
	lK = int32(*(*uint16)(unsafe.Add(a, uint32(lJ))))
	a3 = lK
	goto y
de:
	if cQ == 0 {
		goto dn
	}
	if a2&64 != 0 {
		goto do
	}
	fK = 28
dp:
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(n+fK))))
	a3 = lG
	goto y
dh:
	fJ = 20
	goto di
dn:
	lH = *(*int32)(unsafe.Add(a, uint32(n)+28))
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(lH))))
	a3 = lI
	goto y
do:
	fK = 20
	goto dp
dj:
	lL = *(*int32)(unsafe.Add(a, uint32(n)+28))
	fM = lL
	goto dm
dk:
	fL = 20
	goto dl
cW:
	fT = m.Env.PyErr_Occurred(m)
	a = m.M
	if fT == 0 {
		goto dq
	}
	lQ = m.G20
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	lS = m.Env.PyErr_GivenExceptionMatches(m, fT, lR)
	a = m.M
	if lS == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dq:
	fU = Fn783(m, cR)
	a = m.M
	if fU == 0 {
		goto ah
	}
	t = fU
	goto aQ
a2:
	f0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < f0 {
		goto a3
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = f1
	if f1 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
a3:
	l5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l6 = m.G11
	if l5 != l6 {
		goto dr
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f2 <= bS {
		goto a4
	}
	if bS <= f2>>1 {
		goto a4
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < f3 {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = f3 + 1
ds:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bS + 1
	l7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l7+bS<<2))) = D
z:
	f7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < f7 {
		goto a5
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = f8
	if f8 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a5:
	f9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+56))
	if ga == 0 {
		goto dt
	}
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+4))
	if gb != 0 {
		goto du
	}
dt:
	mb = *(*int32)(unsafe.Add(a, uint32(f9)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = mb
	mc = m.G1
	md = m.G16
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	mf = m.Env.PyErr_Format(m, me, mc+72199, b+160)
	a = m.M
dv:
	x = g
	y = 1989
	z = d
	goto a
cX:
	fY = 0
	fZ = m.Env.PyObject_Call(m, t, fV, fY)
	a = m.M
	if fZ != 0 {
		D = fZ
		goto a2
	}
	ao = t
	ap = 1988
	aq = fY
	goto e
cY:
	cT = 0
	fX = m.T0[fW].(func(*base.Module, int32, int32, int32) int32)(m, t, fV, cT)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fX != 0 {
		D = fX
		goto a2
	}
	lX = m.Env.PyErr_Occurred(m)
	a = m.M
	if lX != 0 {
		ao = t
		ap = cS
		aq = cT
		goto e
	}
	lY = m.G1
	lZ = m.G24
	l4 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	m.Env.PyErr_SetString(m, l4, lY+53532)
	a = m.M
	ao = t
	ap = cS
	aq = cT
	goto e
dr:
	l9 = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = c
	cU = 0
	bT = m.Env.PyObject_VectorcallMethod(m, ma, b+280, int32(-2147483646), cU)
	a = m.M
	if bT == cU {
		jh = cU
		goto aR
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < f5 {
		goto z
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = f6
	if f6 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
	goto z
a4:
	f4 = 0
	l8 = m.Env.PyList_Append(m, c, D)
	a = m.M
	if f4 <= l8 {
		goto z
	}
	jh = f4
	goto aR
dw:
	bU = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bU != 0 {
		goto dx
	}
	F = cV
	G = g
	H = d
	I = 0
	J = 1989
	goto d
du:
	mg = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[45])))
	cV = m.T0[gb].(func(*base.Module, int32, int32) int32)(m, g, mh)
	a = m.M
	if cV != 0 {
		goto dw
	}
	goto dv
dx:
	gc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gc {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gc + 1
dy:
	*(*int32)(unsafe.Add(a, uint32(bU)+20)) = cV
	*(*int32)(unsafe.Add(a, uint32(bU)+16)) = c
	cm = g
	cn = bU
	aN = d
	goto E
O:
	x = g
	y = 1990
	z = d
	goto a
cZ:
	gf = m.Env.PyErr_Occurred(m)
	a = m.M
	if gf == 0 {
		goto dz
	}
	mk = m.G20
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	mm = m.Env.PyErr_GivenExceptionMatches(m, gf, ml)
	a = m.M
	if mm == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dz:
	gg = Fn783(m, cW)
	a = m.M
	if gg == 0 {
		goto O
	}
	O = gg
	goto aS
c0:
	cX = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(O)+12))
	gh = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < gh {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = gh + 1
dA:
	gi = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < gi {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = gi + 1
dB:
	gj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gj {
		goto a6
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gk
	if gk != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
a6:
	a7 = cX
	gl = b + 280
	av = cY
	gm = 2
	goto c1
a7:
	jd = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < jd {
		goto a8
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = je
	if je != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
a8:
	or = Fn1035(m)
	a = m.M
	if or != 0 {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = jc
	jf = m.G1
	if ah != 0 {
		goto dD
	}
	jg = 29282
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = jf + jg
	os = m.G34
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	ou = m.Env.PyErr_Format(m, ot, jf+56102, b+144)
	a = m.M
dC:
	bu = g
	bv = 0
	bw = d
	bx = 1990
	by = 0
	bz = ah
	goto q
aX:
	m.Env.X_Py_Dealloc(m, gO)
	a = m.M
	h = gN
	e = gP
	goto w
dF:
	gI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gI {
		goto a9
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gJ
	if gJ != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a9:
	mz = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(mz)+112))
	ah = m.T0[c3].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if ah != 0 {
		goto dG
	}
	jc = 0
	goto a7
ba:
	ao = k
	ap = 1990
	aq = 0
	goto e
c3:
	u = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if u != 0 {
		goto dF
	}
	goto ba
aV:
	*(*int32)(unsafe.Add(a, uint32(c2))) = gE + 1
	a9 = c2
	ba = gF
	goto aW
dH:
	bW = *(*int32)(unsafe.Add(a, uint32(k)+16))
	gC = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < gC {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = gC + 1
dI:
	c1 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	gD = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741824 <= gD {
		a9 = c1
		ba = bW
		goto aW
	}
	c2 = c1
	gE = gD
	gF = bW
	goto aV
aU:
	if a8 < 3 {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 2
	ms = m.G1
	mt = m.G34
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	mv = m.Env.PyErr_Format(m, mu, ms+107363, b+112)
	a = m.M
	goto ba
c2:
	gy = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if gy == 2 {
		goto dH
	}
	a8 = gy
	goto aU
dJ:
	c0 = 0
	gz = 1990
	if a8 < c0 {
		ao = k
		ap = gz
		aq = c0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a8
	gA = m.G1
	if a8 == 1 {
		goto dK
	}
	gB = 29282
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gA + gB
	mw = m.G34
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	my = m.Env.PyErr_Format(m, mx, gA+56102, b+128)
	a = m.M
	ao = k
	ap = gz
	aq = c0
	goto e
dK:
	gB = 107899
	goto dL
dG:
	bb = m.T0[c3].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if bb == 0 {
		jc = 1
		goto a7
	}
	gK = 0
	mA = m.T0[c3].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	mB = Fn1038(m, mA, 2)
	a = m.M
	if !(gK <= mB) {
		an = bb
		bo = g
		bp = gK
		bq = d
		br = ah
		bs = 1990
		bt = u
		goto j
	}
	gL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gL {
		h = bb
		e = ah
		goto w
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gM
	if gM != 0 {
		h = bb
		e = ah
		goto w
	}
	gN = bb
	gO = u
	gP = ah
	goto aX
bb:
	w = 1991
	goto b
c5:
	mG = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = c
	gW = 0
	bY = m.Env.PyObject_VectorcallMethod(m, mH, b+280, int32(-2147483646), gW)
	a = m.M
	if bY == gW {
		goto bb
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < gX {
		goto x
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = gY
	if gY != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
	goto x
a0:
	mF = m.Env.PyList_Append(m, c, e)
	a = m.M
	if 0 <= mF {
		goto x
	}
	goto bb
c7:
	gZ = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= gZ {
		g0 = gZ
		goto c8
	}
	w = 1992
	goto b
bc:
	aE = h
	aF = P
	aG = e
	aH = 1993
	aI = 0
	goto o
P:
	Y = h
	Z = dy
	aa = e
	ab = dz
	ac = dA
	ad = 0
	ae = dB
	goto g
bd:
	w = 1998
	goto b
Q:
	jb = 0
	an = du
	bo = dv
	bp = jb
	bq = e
	br = jb
	bs = dw
	bt = dx
	goto j
A:
	hS = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[34])))
	dd = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[36])))
	nx = *(*int32)(unsafe.Add(a, uint32(dd)+12))
	bh = m.Env.X_PyDict_GetItem_KnownHash(m, nw, dd, nx)
	a = m.M
	if bh == 0 {
		goto dM
	}
	hT = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < hT {
		R = bh
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = hT + 1
	R = bh
be:
	nB = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[47])))
	nC = *(*int32)(unsafe.Add(a, uint32(R)+4))
	hX = *(*int32)(unsafe.Add(a, uint32(nC)+64))
	if hX == 0 {
		goto dN
	}
	de = 1998
	nD = m.G1
	nE = m.Env.Py_EnterRecursiveCall(m, nD+14230)
	a = m.M
	if nE == 0 {
		goto dO
	}
	b7 = de
	b8 = 0
R:
	du = R
	dv = h
	dw = b7
	dx = b8
	goto Q
c9:
	c7 = 0
	o = Fn948(m, h, c7, c7)
	a = m.M
	if o != 0 {
		goto dP
	}
	w = 1995
	goto b
da:
	mP = m.Env.PyObject_GetAttr(m, c, g1)
	a = m.M
	P = mP
	goto db
dc:
	mQ = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[38])))
	U = Fn769(m, mR)
	a = m.M
	if U == 0 {
		goto bc
	}
	mS = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[50])))
	mT = *(*int32)(unsafe.Add(a, uint32(U)+4))
	g4 = *(*int32)(unsafe.Add(a, uint32(mT)+72))
	if g4 == 0 {
		goto dQ
	}
	mU = m.T0[g4].(func(*base.Module, int32, int32) int32)(m, U, g3)
	a = m.M
	Q = mU
dR:
	if Q != 0 {
		goto dS
	}
	b9 = h
	ca = P
	cb = e
	cc = 1993
	cd = 0
	ce = U
	goto aa
dQ:
	mV = m.Env.PyObject_GetAttr(m, U, g3)
	a = m.M
	Q = mV
	goto dR
dS:
	g5 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < g5 {
		goto bf
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = g6
	if g6 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bf:
	mW = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	mX = m.G32
	if mW == mX {
		goto dT
	}
	bc = Q
	hb = b + 284
	c6 = 0
	hc = -2147483647
dU:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = c6
	mY = m.G1
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = mZ
	aw = Fn772(m, bc, hb, hc)
	a = m.M
	Fn746(m, c6)
	a = m.M
	hd = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < hd {
		goto bg
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = he
	if he != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bg:
	if aw == 0 {
		goto bc
	}
	m0 = Fn1026(m, P, aw)
	a = m.M
	if m0 != -1 {
		goto dV
	}
	hf = 0
	an = aw
	bo = h
	bp = P
	bq = e
	br = hf
	bs = 1993
	bt = hf
	goto j
dT:
	c4 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	g7 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < g7 {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = g7 + 1
dW:
	g8 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < g8 {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = g8 + 1
dX:
	g9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < g9 {
		goto bh
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ha
	if ha != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bh:
	bc = c4
	hb = b + 280
	c6 = c5
	hc = 2
	goto dU
dV:
	hg = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hg {
		goto bi
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hh
	if hh != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bi:
	hi = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hi {
		goto A
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hj
	if hj != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	goto A
dP:
	m1 = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[46])))
	if o == hk {
		bZ = c7
		goto S
	}
	m2 = m.G5
	if o != m2 {
		goto dY
	}
	bZ = 1
S:
	ht = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ht {
		goto bj
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hu
	if hu != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bj:
	if bZ == 0 {
		goto A
	}
	nf = m.G1
	ng = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[38])))
	V = Fn769(m, ng)
	a = m.M
	if V != 0 {
		goto dZ
	}
	w = 1996
	goto b
dY:
	m3 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	m4 = m.G33
	if m3 != m4 {
		goto d0
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if m5 != 1 {
		goto d1
	}
	bd = *(*int32)(unsafe.Add(a, uint32(o)+16))
	c8 = bd & 32
	hl = int32(uint32(bd)>>2) & 7
	if hl == 1 {
		goto d2
	}
	if hl != 2 {
		goto d3
	}
	if c8 == 0 {
		goto d4
	}
	if bd&64 != 0 {
		goto d5
	}
	hm = 28
d6:
	m6 = int32(*(*uint16)(unsafe.Add(a, uint32(o+hm))))
	be = m6
B:
	if be == 59 {
		hq = 2
		goto d7
	}
d1:
	hq = 3
d7:
	bZ = base.B2i32(3 == hq)
	goto S
d0:
	hr = 0
	ne = m.Env.PyObject_RichCompare(m, o, hk, int32(3))
	a = m.M
	hs = Fn963(m, ne)
	a = m.M
	if hr <= hs {
		bZ = hs
		goto S
	}
	du = o
	dv = h
	dw = 1995
	dx = hr
	goto Q
d3:
	if c8 == 0 {
		goto d8
	}
	if bd&64 != 0 {
		goto d9
	}
	ho = 28
ea:
	hp = o + ho
eb:
	nd = *(*int32)(unsafe.Add(a, uint32(hp)))
	be = nd
	goto B
d4:
	na = *(*int32)(unsafe.Add(a, uint32(o)+28))
	nb = int32(*(*uint16)(unsafe.Add(a, uint32(na))))
	be = nb
	goto B
d2:
	if c8 == 0 {
		goto ec
	}
	if bd&64 != 0 {
		goto ed
	}
	hn = 28
ee:
	m7 = int32(*(*uint8)(unsafe.Add(a, uint32(o+hn))))
	be = m7
	goto B
d5:
	hm = 20
	goto d6
ec:
	m8 = *(*int32)(unsafe.Add(a, uint32(o)+28))
	m9 = int32(*(*uint8)(unsafe.Add(a, uint32(m8))))
	be = m9
	goto B
ed:
	hn = 20
	goto ee
d8:
	nc = *(*int32)(unsafe.Add(a, uint32(o)+28))
	hp = nc
	goto eb
d9:
	ho = 20
	goto ea
dZ:
	nh = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[41])))
	ni = *(*int32)(unsafe.Add(a, uint32(V)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(ni)+72))
	if hw == 0 {
		goto ef
	}
	nj = m.T0[hw].(func(*base.Module, int32, int32) int32)(m, V, hv)
	a = m.M
	B = nj
eg:
	if B != 0 {
		goto eh
	}
	cf = h
	cg = e
	ch = 1996
	ci = V
	goto Z
ef:
	nk = m.Env.PyObject_GetAttr(m, V, hv)
	a = m.M
	B = nk
	goto eg
eh:
	hx = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hx {
		goto bk
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hy
	if hy != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bk:
	nl = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[52])))
	hz = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hz {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = hz + 1
ei:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = h
	nm = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ax
	c9 = 0
	W = m.Env.PyObject_VectorcallMethod(m, nn, b+280, int32(-2147483646), c9)
	a = m.M
	hA = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hA {
		goto bl
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hB
	if hB != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bl:
	hC = 1997
	if W == 0 {
		dy = c9
		dz = hC
		dA = 0
		dB = B
		goto P
	}
	hD = *(*int32)(unsafe.Add(a, uint32(W)+4))
	no = m.G33
	if hD == no {
		goto ej
	}
	np = m.G5
	if W != np {
		hE = m.G1
		nq = *(*int32)(unsafe.Add(a, uint32(hD)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = hE + 29556
		*(*int32)(unsafe.Add(a, uint32(b)+100)) = nq
		nr = m.G16
		ns = *(*int32)(unsafe.Add(a, uint32(nr)))
		nt = m.Env.PyErr_Format(m, ns, hE+29047, b+96)
		a = m.M
		dy = c9
		dz = hC
		dA = W
		dB = B
		goto P
	}
ej:
	nu = *(*int32)(unsafe.Add(a, uint32(B)+4))
	nv = m.G32
	if nu == nv {
		goto ek
	}
	hJ = b + 284
	dc = 0
	hK = -2147483647
	bf = B
el:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = W
	bg = Fn772(m, bf, hJ, hK)
	a = m.M
	Fn746(m, dc)
	a = m.M
	hL = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hL {
		goto bm
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hM
	if hM != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bm:
	hN = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < hN {
		goto bn
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = hO
	if hO != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bn:
	b0 = 1996
	if bg == 0 {
		w = b0
		goto b
	}
	hP = 0
	Fn815(m, bg, hP, hP)
	a = m.M
	hQ = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < hQ {
		w = b0
		goto b
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = hR
	if hR != 0 {
		w = b0
		goto b
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	w = b0
	goto b
ek:
	da = *(*int32)(unsafe.Add(a, uint32(B)+8))
	db = *(*int32)(unsafe.Add(a, uint32(B)+12))
	hF = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < hF {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = hF + 1
em:
	hG = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < hG {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = hG + 1
en:
	hH = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hH {
		goto bo
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hI
	if hI != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bo:
	hJ = b + 280
	dc = db
	hK = 2
	bf = da
	goto el
dM:
	hU = m.Env.PyErr_Occurred(m)
	a = m.M
	if hU == 0 {
		goto eo
	}
	ny = m.G20
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	nA = m.Env.PyErr_GivenExceptionMatches(m, hU, nz)
	a = m.M
	if nA == 0 {
		goto bd
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eo:
	hV = Fn783(m, dd)
	a = m.M
	if hV == 0 {
		goto bd
	}
	R = hV
	goto be
bp:
	h1 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < h1 {
		goto bq
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = h2
	if h2 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bq:
	nJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nK = m.G11
	if nJ != nK {
		goto ep
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h3 <= b1 {
		goto br
	}
	if b1 <= h3>>1 {
		goto br
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < h4 {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = h4 + 1
eq:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b1 + 1
	nL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(nL+b1<<2))) = E
C:
	h8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < h8 {
		goto bs
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = h9
	if h9 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bs:
	ia = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+56))
	if ib == 0 {
		goto er
	}
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+4))
	if ic != 0 {
		goto es
	}
er:
	nP = *(*int32)(unsafe.Add(a, uint32(ia)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = nP
	nQ = m.G1
	nR = m.G16
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	nT = m.Env.PyErr_Format(m, nS, nQ+72199, b+32)
	a = m.M
	w = 1999
	goto b
dN:
	hZ = 0
	h0 = m.Env.PyObject_Call(m, R, hW, hZ)
	a = m.M
	if h0 != 0 {
		E = h0
		goto bp
	}
	b7 = 1998
	b8 = hZ
	goto R
dO:
	df = 0
	hY = m.T0[hX].(func(*base.Module, int32, int32, int32) int32)(m, R, hW, df)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if hY != 0 {
		E = hY
		goto bp
	}
	nF = m.Env.PyErr_Occurred(m)
	a = m.M
	if nF != 0 {
		b7 = de
		b8 = df
		goto R
	}
	nG = m.G1
	nH = m.G24
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	m.Env.PyErr_SetString(m, nI, nG+53532)
	a = m.M
	b7 = de
	b8 = df
	goto R
bt:
	dy = 0
	dz = 1998
	dA = ja
	dB = E
	goto P
ep:
	nN = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = c
	dg = 0
	b2 = m.Env.PyObject_VectorcallMethod(m, nO, b+280, int32(-2147483646), dg)
	a = m.M
	if b2 == dg {
		ja = dg
		goto bt
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < h6 {
		goto C
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = h7
	if h7 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	goto C
br:
	h5 = 0
	nM = m.Env.PyList_Append(m, c, E)
	a = m.M
	if h5 <= nM {
		goto C
	}
	ja = h5
	goto bt
es:
	nU = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[45])))
	i = m.T0[ic].(func(*base.Module, int32, int32) int32)(m, h, nV)
	a = m.M
	if i == 0 {
		w = 1999
		goto b
	}
	id = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < id {
		goto bu
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ie
	if ie != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bu:
	nW = m.G26
	if i == nW {
		goto bv
	}
	nX = m.G14
	if i == nX {
		goto bv
	}
	nY = m.G5
	if i != nY {
		goto et
	}
bv:
	nZ = m.G26
	ih = base.B2i32(i == nZ)
eu:
	if ih != 0 {
		goto ev
	}
	am = i
	b5 = e
bw:
	b6 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if b6 != 0 {
		goto ew
	}
	x = am
	y = 2003
	z = b5
	goto a
bx:
	x = i
	y = 2000
	z = e
	goto a
et:
	ig = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if ig < 0 {
		goto bx
	}
	ih = ig
	goto eu
by:
	dt = 0
	Y = i
	Z = dt
	aa = e
	ab = 2000
	ac = dt
	ad = dt
	ae = ai
	goto g
T:
	du = p
	dv = i
	dw = dr
	dx = ds
	goto Q
bz:
	i6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < i6 {
		goto bA
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = i7
	if i7 != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bA:
	on = Fn1035(m)
	a = m.M
	if on != 0 {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i5
	i8 = m.G1
	if ak != 0 {
		goto ey
	}
	i9 = 29282
ez:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i8 + i9
	oo = m.G34
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	oq = m.Env.PyErr_Format(m, op, i8+56102, b+80)
	a = m.M
ex:
	aJ = i
	aK = e
	aL = 2001
	aM = ak
	goto h
eA:
	x = ay
	y = 2002
	z = al
	goto a
ev:
	dh = 0
	ai = Fn948(m, i, dh, dh)
	a = m.M
	if ai == dh {
		goto bx
	}
	ii = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[34])))
	di = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[53])))
	n1 = *(*int32)(unsafe.Add(a, uint32(di)+12))
	bi = m.Env.X_PyDict_GetItem_KnownHash(m, n0, di, n1)
	a = m.M
	if bi == 0 {
		goto eB
	}
	ij = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ij {
		aj = bi
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = ij + 1
	aj = bi
bB:
	im = 0
	in = m.Env.PySequence_Contains(m, aj, ai)
	a = m.M
	if im <= in {
		goto eC
	}
	an = aj
	bo = i
	bp = 0
	bq = e
	br = ai
	bs = 2000
	bt = im
	goto j
eB:
	ik = m.Env.PyErr_Occurred(m)
	a = m.M
	if ik == 0 {
		goto eD
	}
	n2 = m.G20
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	n4 = m.Env.PyErr_GivenExceptionMatches(m, ik, n3)
	a = m.M
	if n4 == 0 {
		goto by
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eD:
	il = Fn783(m, di)
	a = m.M
	if il == 0 {
		goto by
	}
	aj = il
	goto bB
eC:
	io = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < io {
		goto bC
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ip
	if ip != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bC:
	iq = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < iq {
		goto bD
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ir
	if ir != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bD:
	if in != 1 {
		am = i
		b5 = e
		goto bw
	}
	is = 2001
	n5 = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[54])))
	X = Fn769(m, n6)
	a = m.M
	if X == 0 {
		x = i
		y = is
		z = e
		goto a
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	n8 = m.G32
	if n7 == n8 {
		goto eE
	}
	ix = b + 284
	bj = X
	dl = 0
	iy = -2147483647
eF:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dl
	p = Fn772(m, bj, ix, iy)
	a = m.M
	Fn746(m, dl)
	a = m.M
	iz = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < iz {
		goto bE
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = iA
	if iA != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bE:
	if p != 0 {
		goto eG
	}
	x = i
	y = is
	z = e
	goto a
eE:
	dj = *(*int32)(unsafe.Add(a, uint32(X)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(X)+12))
	it = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < it {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = it + 1
eH:
	iu = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < iu {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = iu + 1
eI:
	iv = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < iv {
		goto bF
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = iw
	if iw != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bF:
	ix = b + 280
	bj = dj
	dl = dk
	iy = 2
	goto eF
eG:
	iB = *(*int32)(unsafe.Add(a, uint32(p)+4))
	n9 = m.G13
	if iB == n9 {
		goto eJ
	}
	oa = m.G11
	if iB != oa {
		goto eK
	}
	iC = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if iC != 2 {
		bk = iC
		goto bG
	}
	iD = *(*int32)(unsafe.Add(a, uint32(p)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(iD)))
	iE = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < iE {
		iF = iD
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = iE + 1
	ob = *(*int32)(unsafe.Add(a, uint32(p)+12))
	iF = ob
eL:
	dm = *(*int32)(unsafe.Add(a, uint32(iF)+4))
	iG = *(*int32)(unsafe.Add(a, uint32(dm)))
	if iG <= 1073741823 {
		iN = iG
		iO = b3
		dp = dm
		goto bH
	}
	bl = b3
	bm = dm
bI:
	iP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < iP {
		al = bl
		ay = bm
		goto D
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = iQ
	if iQ == 0 {
		iW = p
		iX = bl
		iY = bm
		goto bJ
	}
	al = bl
	ay = bm
D:
	iZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < iZ {
		goto bK
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = i0
	if i0 != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bK:
	i1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < i1 {
		goto bL
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = i2
	if i2 != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bL:
	om = Fn1026(m, c, al)
	a = m.M
	if om == -1 {
		goto eA
	}
	am = ay
	b5 = al
	goto bw
bJ:
	m.Env.X_Py_Dealloc(m, iW)
	a = m.M
	al = iX
	ay = iY
	goto D
eM:
	iR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < iR {
		goto bM
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = iS
	if iS != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bM:
	oj = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(oj)+112))
	ak = m.T0[dq].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if ak != 0 {
		goto eN
	}
	i5 = 0
	goto bz
bN:
	dr = 2001
	ds = 0
	goto T
eK:
	v = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if v != 0 {
		goto eM
	}
	goto bN
bH:
	*(*int32)(unsafe.Add(a, uint32(dp))) = iN + 1
	bl = iO
	bm = dp
	goto bI
eO:
	b4 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	iL = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < iL {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = iL + 1
eP:
	do = *(*int32)(unsafe.Add(a, uint32(p)+20))
	iM = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741824 <= iM {
		bl = b4
		bm = do
		goto bI
	}
	iN = iM
	iO = b4
	dp = do
	goto bH
bG:
	if bk < 3 {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	oc = m.G1
	od = m.G34
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	of = m.Env.PyErr_Format(m, oe, oc+107363, b+48)
	a = m.M
	goto bN
eJ:
	iH = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if iH == 2 {
		goto eO
	}
	bk = iH
	goto bG
eQ:
	dn = 0
	iI = 2001
	if bk < dn {
		dr = iI
		ds = dn
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bk
	iJ = m.G1
	if bk == 1 {
		goto eR
	}
	iK = 29282
eS:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iJ + iK
	og = m.G34
	oh = *(*int32)(unsafe.Add(a, uint32(og)))
	oi = m.Env.PyErr_Format(m, oh, iJ+56102, b+64)
	a = m.M
	dr = iI
	ds = dn
	goto T
eR:
	iK = 107899
	goto eS
eN:
	bn = m.T0[dq].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if bn == 0 {
		i5 = 1
		goto bz
	}
	iT = 0
	ok = m.T0[dq].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	ol = Fn1038(m, ok, 2)
	a = m.M
	if !(iT <= ol) {
		Y = i
		Z = v
		aa = e
		ab = 2001
		ac = ak
		ad = iT
		ae = bn
		goto g
	}
	iU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < iU {
		al = ak
		ay = bn
		goto D
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = iV
	if iV != 0 {
		al = ak
		ay = bn
		goto D
	}
	iW = v
	iX = ak
	iY = bn
	goto bJ
ew:
	i3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i3 {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i3 + 1
eT:
	*(*int32)(unsafe.Add(a, uint32(b6)+16)) = c
	i4 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < i4 {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = i4 + 1
eU:
	*(*int32)(unsafe.Add(a, uint32(b6)+20)) = am
	cm = am
	cn = b6
	aN = b5
	goto E
ey:
	i9 = 107899
	goto ez
dD:
	jg = 107899
	goto dE
bR:
	jt = 107899
	goto bS
}
func Fn1624(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fF, mf, b, fG, cz, fH, dU, fI, dV, fJ, dW, fK, mg, mh, dX, fL int32
	var dY, fM, dZ, fN, cA, mi, mj, mk, ml, mm, fO, fP, d0, d1, mn, d2 int32
	var d3, aY, aZ, mo, mp, mq, mr, fQ, ms, fR, cB, a0, A, mt, fS, mu int32
	var mv, B, z, mw, mx, my, mz, fT, fU, bd, fV, ae, fW, mA, d4, fX int32
	var mB, mC, g, fY, mD, d5, mE, be, fZ, f0, mF, mG, mH, f1, G, mI int32
	var mJ, d6, d7, f2, f3, f4, f5, a1, bf, f6, f7, x, f8, f9, ga, gb int32
	var gc, mK, mL, d8, f, gd, ge, gf, mM, d9, mN, bg, gg, gh, mO, mP int32
	var mQ, gi, E, mR, gj, mS, gk, mT, mU, af, C, mV, mW, ea, eb, gl int32
	var gm, gn, gp, a2, gq, gr, ag, mX, ah, gs, d, gt, gu, gv, gw, gx int32
	var gy, gz, gA, ec, gB, gC, gD, D, gE, cC, mY, mZ, p, gF, gG, gH int32
	var gI, t, gJ, m0, ed, m1, bh, gK, gL, m2, m3, m4, gM, u, m5, ee int32
	var m6, gN, m7, gO, gP, gQ, m8, gR, gS, m9, na, gT, nb, gU, gV, nc int32
	var nd, gW, ne, gX, gY, gZ, nf, ng, g0, g1, nh, g2, ni, g3, nj, g4 int32
	var nk, nl, nm, nn, no, np, nq, nr, ns, nt, nu, F, q, g5, g6, g7 int32
	var g8, g9, i, ef, a3, ha, hb, a4, cD, bi, hc, hd, he, nv, nw, hf int32
	var hg, cE, nx, hh, y, hi, eg, U, cF, j, n, l, r, v, k, e int32
	var s, ny, nz, hj, nA, eh, hk, ei, hl, hm, ej, ek, hn, ho, nB, nC int32
	var nD, el, hp, hq, nE, nF, V, nG, hr, nH, hs, nI, nJ, H, ht, hu int32
	var nK, nL, em, en, hv, hw, hx, hy, eo, bj, hz, hA, bk, hB, hC, hD int32
	var nM, nN, W, nO, nP, ep, eq, hE, hF, hG, hH, er, bl, hI, hJ, bm int32
	var hK, hL, hM, hN, hO, nQ, nR, bn, bo, hP, hQ, es, et, hR, hS, cG int32
	var ai, bp, cH, a5, hT, hU, nS, eu, hV, hW, hX, ev, ew, h, w, hY int32
	var hZ, h0, cI, h1, nT, nU, h2, h3, nV, ex, nW, bq, h4, h5, nX, nY int32
	var nZ, h6, I, n0, h7, n1, h8, n2, n3, J, h9, ia, ib, n4, n5, ey int32
	var ez, ic, id, ie, ig, br, a6, ih, ii, o, ij, ik, il, im, in, io int32
	var ip, iq, ir, n6, eA, n7, bs, is, it, n8, n9, oa, iu, K, ob, oc int32
	var eB, eC, iv, iw, ix, iy, iz, bt, a7, iA, bu, iB, iC, iD, iE, iF int32
	var od, oe, c, iG, iH, iI, iJ, cJ, iK, iL, iM, bv, of, iN, og, oh int32
	var eD, oi, iO, L, oj, ok, ol, om, on, cK, iP, iQ, oo, iR, op, bw int32
	var eE, iS, eF, iT, iU, iV, iW, bx, iX, iY, eG, eH, eI, oq, or, eJ int32
	var iZ, os, eK, ot, i0, N, ou, ov, ow, ox, oy, cL, i1, i2, oz, oA int32
	var oB, i3, oC, oD, i4, oE, oF, oG, oH, oI, i5, oJ, oK, oL, oM, O int32
	var oN, oO, oP, oQ, oR, cM, i6, i7, eL, eM, X, i8, oS, oT, by, i9 int32
	var ja, P, jb, oU, jc, oV, oW, oX, bz, jd, je, oY, oZ, o0, o1, jf int32
	var o2, eN, o3, bA, jg, jh, o4, o5, o6, ji, Q, o7, jj, o8, jk, o9 int32
	var pa, R, jl, jm, jn, pb, pc, eO, eP, jo, jp, jq, jr, a8, bB, js int32
	var jt, bC, ju, jv, jw, jx, jy, jz, jA, jB, pd, eQ, pe, bD, jC, jD int32
	var pf, pg, ph, jE, S, pi, pj, eR, eS, jF, jG, jH, jI, bE, a9, jJ int32
	var jK, cN, jL, jM, jN, jO, jP, jQ, jR, jS, pk, pl, bF, bG, jT, jU int32
	var eT, eU, jV, jW, cO, Y, aj, cP, T, jX, jY, jZ, j0, j1, cQ, j2 int32
	var pm, pn, j3, j4, Z, aa, ab, j5, po, j6, j7, j8, j9, ba, cR, ka int32
	var kb, kc, kd, ke, pp, pq, pr, ps, pt, kf, pu, pv, pw, px, py, kg int32
	var kh, ki, kj, bH, bI, bJ, eV, eW, eX, eY, eZ, kk, kl, km, kn, ko int32
	var kp, kq, kr, ks, kt, ku, kv, e0, e1, e2, e3, e4, e5, e6, e7, e8 int32
	var e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, kw, cS, cT, cU, kx int32
	var ky, kz, kA, kB, kC, kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN int32
	var kO, kP, kQ, ak, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6 int32
	var c7, c8, c9, da, db, dc, dd, de, al, fk, fl, kR, kS, df, dg, dh int32
	var di, dj, dk, dl, dm, ac, kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2 int32
	var k3, k4, k5, k6, k7, k8, k9, dn, do, dp, dq, dr, ds, dt, du, dv int32
	var dw, dx, dy, dz, dA, dB, dC, dD, dE, am, an, ao, ap, aq, ar, as int32
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, la, lb, bK int32
	var aG, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, aH, bX, bY int32
	var bZ, b0, lc, ld, le, lf, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca int32
	var cb, cc, cd, ce, cf, cg, ch, lg, lh, li, lj, fm, fn, fo, fp, fq int32
	var fr, fs, dF, dG, dH, dI, dJ, dK, dL, dM, lk, ft, fu, fv, fw, fx int32
	var fy, fz, fA, fB, fC, ll, lm, ln, lo, lp, lq, lr, ls, lt, lu, lv int32
	var fD, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, lw, ci, ad, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu int32
	var cv, lx, ly, lz, lA, lB, lC, lD, lE, lF, lG, lH, lI, lJ, lK, lL int32
	var lM, lN, lO, lP, lQ, lR, lS, lT, lU, lV, lW, dN, lX, lY, dO, lZ int32
	var l4, dP, l5, l6, cw, dQ, pz, pA, pB, dR, l7, l8, dS, l9, ma, dT int32
	var mb, mc, md, cx, cy int32
	var pC, pD int64
	var me, fE, pE, pF, pG, bb, bc float64
	_, _, _, _, _ = mk, ns, pt, py, pB
	fF = 0
	mf = m.G0
	b = mf - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fF
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	fG = m.G1
	pC = *(*int64)(unsafe.Add(a, uint32(fG)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = pC
	pD = *(*int64)(unsafe.Add(a, uint32(fG)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = pD
	if l3 == fF {
		goto ao
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cz < 0 {
		goto l
	}
	if cz == 0 {
		goto ao
	}
	fH = l1 + l2<<2
	switch l2 {
	case 0:
		goto bI
	case 1:
		goto ap
	case 2:
		goto aq
	case 3:
		goto bJ
	default:
	}
bK:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	cA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cA + 26195
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cA + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cA + 29282
	mi = m.G16
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	mk = m.Env.PyErr_Format(m, mj, cA+107279, b+48)
	a = m.M
m:
	dS = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if dS == 0 {
		goto w
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < l9 {
		goto w
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = ma
	if ma != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
w:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if dT == 0 {
		goto x
	}
	mb = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < mb {
		goto x
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = mc
	if mc != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
x:
	md = m.G1
	Fn1541(m, md+26173, 337, md+1088)
	a = m.M
	cx = b
	cy = 0
n:
	m.G0 = cx + 144
	return cy
l:
	dR = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if dR == 0 {
		goto m
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < l7 {
		goto m
	}
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = l8
	if l8 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
	goto m
h:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	dQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dQ + 26195
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dQ + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dQ + 29282
	pz = m.G16
	pA = *(*int32)(unsafe.Add(a, uint32(pz)))
	pB = m.Env.PyErr_Format(m, pA, dQ+107279, b+80)
	a = m.M
	goto l
bL:
	cw = aZ + 2
	goto h
bM:
	cw = aZ + 3
	goto h
bN:
	cw = l2 + d1
	goto h
o:
	ms = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[57])))
	cB = *(*int32)(unsafe.Add(a, uint32(b)+136))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	A = *(*int32)(unsafe.Add(a, uint32(b)+128))
	mt = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(mt)+72))
	if fS == 0 {
		goto bO
	}
	mu = m.T0[fS].(func(*base.Module, int32, int32) int32)(m, A, fR)
	a = m.M
	B = mu
bP:
	z = 0
	if B != 0 {
		goto bQ
	}
	li = 355
	lj = 0
bR:
	fm = 0
	fn = fm
	fo = li
	fp = lj
	fq = fm
	fr = fm
ar:
	fs = 0
	dF = fn
	dG = fo
	dH = fp
	dI = fq
	dJ = fr
	dK = fs
	dL = fs
	dM = fs
y:
	lk = 0
	ft = lk
	fu = dF
	fv = dG
	fw = dH
	fx = dI
	fy = dJ
	fz = dK
	fA = dL
	fB = lk
	fC = dM
as:
	ll = ft
	lm = fu
	ln = 0
	lo = fv
	lp = fw
	lq = fx
	lr = fy
	ls = fz
	lt = fA
	lu = fB
	lv = fC
bS:
	fD = 0
	aI = ll
	aJ = b
	aK = lm
	aL = ln
	aM = fD
	aN = z
	aO = lo
	aP = lp
	aQ = lq
	aR = lr
	aS = ls
	aT = lt
	aU = fD
	aV = fD
	aW = lu
	aX = lv
f:
	lw = m.G1
	Fn1541(m, lw+26173, aO, lw+1088)
	a = m.M
	ci = aI
	ad = aJ
	cj = aK
	ck = aL
	cl = aM
	cm = aN
	cn = aP
	co = aQ
	cp = aR
	cq = aS
	cr = aT
	cs = aU
	ct = aV
	cu = aW
	cv = aX
bT:
	if cn == 0 {
		goto z
	}
	lx = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < lx {
		goto z
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = ly
	if ly != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
z:
	if co == 0 {
		goto A
	}
	lz = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < lz {
		goto A
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = lA
	if lA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
A:
	if cj == 0 {
		goto B
	}
	lB = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < lB {
		goto B
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = lC
	if lC != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
B:
	if cp == 0 {
		goto C
	}
	lD = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < lD {
		goto C
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = lE
	if lE != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
C:
	if cq == 0 {
		goto D
	}
	lF = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < lF {
		goto D
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = lG
	if lG != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
D:
	if cr == 0 {
		goto E
	}
	lH = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < lH {
		goto E
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = lI
	if lI != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
E:
	if cv == 0 {
		goto F
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < lJ {
		goto F
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = lK
	if lK != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
F:
	if ci == 0 {
		goto G
	}
	lL = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < lL {
		goto G
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = lM
	if lM != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
G:
	if cu == 0 {
		goto H
	}
	lN = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < lN {
		goto H
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = lO
	if lO != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
H:
	if ck == 0 {
		goto I
	}
	lP = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < lP {
		goto I
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = lQ
	if lQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
I:
	if cl == 0 {
		goto J
	}
	lR = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < lR {
		goto J
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = lS
	if lS != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
J:
	if ct == 0 {
		goto K
	}
	lT = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < lT {
		goto K
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = lU
	if lU != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
K:
	if cs == 0 {
		goto L
	}
	lV = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < lV {
		goto L
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = lW
	if lW != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
L:
	dN = *(*int32)(unsafe.Add(a, uint32(ad)+128))
	if dN == 0 {
		goto M
	}
	lX = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < lX {
		goto M
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = lY
	if lY != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
M:
	dO = *(*int32)(unsafe.Add(a, uint32(ad)+132))
	if dO == 0 {
		goto N
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < lZ {
		goto N
	}
	l4 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = l4
	if l4 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
N:
	dP = *(*int32)(unsafe.Add(a, uint32(ad)+136))
	if dP == 0 {
		cx = ad
		cy = cm
		goto n
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < l5 {
		cx = ad
		cy = cm
		goto n
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = l6
	if l6 != 0 {
		cx = ad
		cy = cm
		goto n
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
	cx = ad
	cy = cm
	goto n
at:
	fO = 3
	fP = l2 & fO
	if fP == fO {
		d3 = l2
		goto bU
	}
	d0 = b + 128 + l2<<2
	d1 = 0
bV:
	mn = *(*int32)(unsafe.Add(a, uint32(d0)))
	if mn == 0 {
		goto bN
	}
	d2 = d1 + 1
	if fP^d2 != 3 {
		d0 = d0 + 4
		d1 = d2
		goto bV
	}
	d3 = l2 + d2
bU:
	if uint32(l2) < 3 {
		goto o
	}
	aY = b + 128 + d3<<2
	aZ = d3
bW:
	mo = *(*int32)(unsafe.Add(a, uint32(aY)))
	if mo == 0 {
		cw = aZ
		goto h
	}
	mp = *(*int32)(unsafe.Add(a, uint32(aY+4)))
	if mp != 0 {
		goto bX
	}
	cw = aZ + 1
	goto h
bI:
	ml = m.G1
	mm = Fn1588(m, l3, fH, b+112, b+128, l2, cz, ml+26195)
	a = m.M
	if mm < 0 {
		goto l
	}
	goto at
ao:
	if l2 != 3 {
		goto bK
	}
	dX = *(*int32)(unsafe.Add(a, uint32(l1)))
	fL = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < fL {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = fL + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < fM {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(dY))) = fM + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fN = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < fN {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = fN + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dZ
	goto o
ap:
	dW = *(*int32)(unsafe.Add(a, uint32(l1)))
	fK = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < fK {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(dW))) = fK + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dW
	mg = m.G1
	mh = Fn1588(m, l3, fH, b+112, b+128, l2, cz, mg+26195)
	a = m.M
	if mh < 0 {
		goto l
	}
	if 2 < uint32(l2) {
		goto o
	}
	goto at
aq:
	dV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < fJ {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(dV))) = fJ + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dV
	goto ap
bJ:
	dU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fI = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < fI {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = fI + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dU
	goto aq
bX:
	mq = *(*int32)(unsafe.Add(a, uint32(aY+8)))
	if mq == 0 {
		goto bL
	}
	mr = *(*int32)(unsafe.Add(a, uint32(aY+12)))
	if mr == 0 {
		goto bM
	}
	fQ = aZ + 4
	if fQ != 3 {
		aY = aY + 16
		aZ = fQ
		goto bW
	}
	goto o
bO:
	mv = m.Env.PyObject_GetAttr(m, A, fR)
	a = m.M
	B = mv
	goto bP
bQ:
	mw = m.G26
	if B == mw {
		goto au
	}
	mx = m.G14
	if B == mx {
		goto au
	}
	my = m.G5
	if B != my {
		goto b4
	}
au:
	mz = m.G26
	fV = base.B2i32(B == mz)
b5:
	ae = *(*int32)(unsafe.Add(a, uint32(B)))
	if fV != 0 {
		goto b6
	}
	if 1073741823 < ae {
		goto av
	}
	fW = ae + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fW
	if fW != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
av:
	mA = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[58])))
	fX = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < fX {
		g = d4
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(d4))) = fX + 1
	mB = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[58])))
	g = mC
aw:
	fY = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[59])))
	d5 = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[60])))
	mE = *(*int32)(unsafe.Add(a, uint32(d5)+12))
	be = m.Env.X_PyDict_GetItem_KnownHash(m, mD, d5, mE)
	a = m.M
	if be == 0 {
		goto b7
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fZ {
		G = be
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = fZ + 1
	G = be
ax:
	mI = *(*int32)(unsafe.Add(a, uint32(G)+4))
	mJ = m.G32
	if mI == mJ {
		goto b8
	}
	a1 = 0
	bf = G
	f6 = b + 116
	f7 = -2147483646
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a1
	x = Fn1568(m, bf, f6, f7)
	a = m.M
	if a1 == 0 {
		goto O
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < f8 {
		goto O
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = f9
	if f9 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
O:
	ga = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ga {
		goto ay
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gb
	if gb != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
ay:
	if x == 0 {
		goto P
	}
	gc = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gc {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = gc + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = x
	mK = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = A
	d8 = 0
	f = m.Env.PyObject_VectorcallMethod(m, mL, b+112, int32(-2147483646), d8)
	a = m.M
	gd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gd {
		goto az
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ge
	if ge != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
az:
	if f != 0 {
		goto cb
	}
	fn = 0
	fo = 357
	fp = g
	fq = x
	fr = d8
	goto ar
P:
	li = 356
	lj = g
	goto bR
aA:
	fn = f
	fo = 358
	fp = g
	fq = x
	fr = d8
	goto ar
aB:
	dF = f
	dG = 362
	dH = g
	dI = x
	dJ = d
	dK = p
	dL = cC
	dM = 0
	goto y
Q:
	lg = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < lg {
		aI = b1
		aJ = b2
		aK = b3
		aL = b4
		aM = b5
		aN = b6
		aO = b7
		aP = b8
		aQ = b9
		aR = ca
		aS = cb
		aT = cc
		aU = ce
		aV = cf
		aW = cg
		aX = ch
		goto f
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = lh
	if lh != 0 {
		aI = b1
		aJ = b2
		aK = b3
		aL = b4
		aM = b5
		aN = b6
		aO = b7
		aP = b8
		aQ = b9
		aR = ca
		aS = cb
		aT = cc
		aU = ce
		aV = cf
		aW = cg
		aX = ch
		goto f
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
	aI = b1
	aJ = b2
	aK = b3
	aL = b4
	aM = b5
	aN = b6
	aO = b7
	aP = b8
	aQ = b9
	aR = ca
	aS = cb
	aT = cc
	aU = ce
	aV = cf
	aW = cg
	aX = ch
	goto f
p:
	if aH == 0 {
		goto R
	}
	lc = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < lc {
		goto R
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ld
	if ld != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
R:
	if aG == 0 {
		goto S
	}
	le = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < le {
		goto S
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = lf
	if lf != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
S:
	if bW == 0 {
		aI = bK
		aJ = bL
		aK = bM
		aL = bN
		aM = bO
		aN = bP
		aO = bQ
		aP = bR
		aQ = bS
		aR = bT
		aS = bU
		aT = bV
		aU = bX
		aV = bY
		aW = bZ
		aX = b0
		goto f
	}
	b1 = bK
	b2 = bL
	b3 = bM
	b4 = bN
	b5 = bO
	b6 = bP
	b7 = bQ
	b8 = bR
	b9 = bS
	ca = bT
	cb = bU
	cc = bV
	cd = bW
	ce = bX
	cf = bY
	cg = bZ
	ch = b0
	goto Q
i:
	la = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < la {
		bK = am
		aG = ao
		bL = ap
		bM = aq
		bN = ar
		bO = as
		bP = at
		bQ = au
		bR = av
		bS = aw
		bT = ax
		bU = ay
		bV = az
		bW = aA
		aH = aB
		bX = aC
		bY = aD
		bZ = aE
		b0 = aF
		goto p
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = lb
	if lb != 0 {
		bK = am
		aG = ao
		bL = ap
		bM = aq
		bN = ar
		bO = as
		bP = at
		bQ = au
		bR = av
		bS = aw
		bT = ax
		bU = ay
		bV = az
		bW = aA
		aH = aB
		bX = aC
		bY = aD
		bZ = aE
		b0 = aF
		goto p
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	bK = am
	aG = ao
	bL = ap
	bM = aq
	bN = ar
	bO = as
	bP = at
	bQ = au
	bR = av
	bS = aw
	bT = ax
	bU = ay
	bV = az
	bW = aA
	aH = aB
	bX = aC
	bY = aD
	bZ = aE
	b0 = aF
	goto p
T:
	if do == 0 {
		bK = dn
		aG = dp
		bL = b
		bM = dq
		bN = dr
		bO = ds
		bP = z
		bQ = dt
		bR = du
		bS = dv
		bT = dw
		bU = dx
		bV = dy
		bW = dz
		aH = dA
		bX = dB
		bY = dC
		bZ = dD
		b0 = dE
		goto p
	}
	am = dn
	an = do
	ao = dp
	ap = b
	aq = dq
	ar = dr
	as = ds
	at = z
	au = dt
	av = du
	aw = dv
	ax = dw
	ay = dx
	az = dy
	aA = dz
	aB = dA
	aC = dB
	aD = dC
	aE = dD
	aF = dE
	goto i
aC:
	k9 = 0
	dn = kT
	do = kU
	dp = k9
	dq = kV
	dr = kW
	ds = kX
	dt = kY
	du = kZ
	dv = k0
	dw = k1
	dx = k2
	dy = k3
	dz = k9
	dA = k4
	dB = k5
	dC = k6
	dD = k7
	dE = k8
	goto T
q:
	ac = 0
	kT = ac
	kU = df
	kV = dg
	kW = ac
	kX = ac
	kY = dh
	kZ = di
	k0 = dj
	k1 = dk
	k2 = dl
	k3 = dm
	k4 = ac
	k5 = ac
	k6 = ac
	k7 = ac
	k8 = ac
	goto aC
b4:
	fT = 0
	fU = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if fT <= fU {
		fV = fU
		goto b5
	}
	bd = 0
	df = B
	dg = bd
	dh = 355
	di = fT
	dj = bd
	dk = bd
	dl = bd
	dm = bd
	goto q
b6:
	if 1073741823 < ae {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ae + 1
	if ae == 1073741823 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ae
	if ae != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
U:
	g = B
	goto aw
b7:
	f0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f0 == 0 {
		goto cc
	}
	mF = m.G20
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	mH = m.Env.PyErr_GivenExceptionMatches(m, f0, mG)
	a = m.M
	if mH == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cc:
	f1 = Fn1543(m, d5)
	a = m.M
	if f1 == 0 {
		goto P
	}
	G = f1
	goto ax
b8:
	d6 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	d7 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	f2 = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < f2 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = f2 + 1
cd:
	f3 = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < f3 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(d6))) = f3 + 1
ce:
	f4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < f4 {
		goto aD
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = f5
	if f5 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aD:
	a1 = d7
	bf = d6
	f6 = b + 112
	f7 = 3
	goto b9
cb:
	gf = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[59])))
	d9 = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[62])))
	mN = *(*int32)(unsafe.Add(a, uint32(d9)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, mM, d9, mN)
	a = m.M
	if bg == 0 {
		goto cf
	}
	gg = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gg {
		E = bg
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = gg + 1
	E = bg
aE:
	mR = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[63])))
	mS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(mS)+72))
	if gk == 0 {
		goto cg
	}
	mT = m.T0[gk].(func(*base.Module, int32, int32) int32)(m, f, gj)
	a = m.M
	af = mT
ch:
	if af != 0 {
		goto ci
	}
	C = 0
	am = C
	an = E
	ao = C
	ap = b
	aq = f
	ar = C
	as = C
	at = z
	au = 358
	av = g
	aw = x
	ax = C
	ay = C
	az = C
	aA = C
	aB = C
	aC = C
	aD = C
	aE = C
	aF = C
	goto i
cf:
	gh = m.Env.PyErr_Occurred(m)
	a = m.M
	if gh == 0 {
		goto cj
	}
	mO = m.G20
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	mQ = m.Env.PyErr_GivenExceptionMatches(m, gh, mP)
	a = m.M
	if mQ == 0 {
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cj:
	gi = Fn1543(m, d9)
	a = m.M
	if gi == 0 {
		goto aA
	}
	E = gi
	goto aE
cg:
	mU = m.Env.PyObject_GetAttr(m, f, gj)
	a = m.M
	af = mU
	goto ch
ci:
	mV = *(*int32)(unsafe.Add(a, uint32(E)+4))
	mW = m.G32
	if mV == mW {
		goto ck
	}
	a2 = E
	gq = b + 116
	gr = -2147483647
	ag = 0
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ag
	mX = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[64])))
	if ah == 0 {
		gB = a2
		gC = af
		gD = ag
		goto cm
	}
	gs = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gs {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = gs + 1
cn:
	d = m.Env.PyObject_Vectorcall(m, a2, gq, gr, ah)
	a = m.M
	if ag == 0 {
		goto V
	}
	gt = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gt {
		goto V
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gu
	if gu != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
V:
	gv = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gv {
		goto aF
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gw
	if gw != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aF:
	gx = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gx {
		goto aG
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gy
	if gy != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aG:
	gz = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gz {
		goto aH
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gA
	if gA != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aH:
	if d != 0 {
		goto co
	}
	ec = 0
	gB = ec
	gC = ec
	gD = ec
cm:
	D = 0
	dn = D
	do = gB
	dp = gC
	dq = f
	dr = D
	ds = D
	dt = 358
	du = g
	dv = x
	dw = D
	dx = D
	dy = D
	dz = D
	dA = gD
	dB = D
	dC = D
	dD = D
	dE = D
	goto T
ck:
	ea = *(*int32)(unsafe.Add(a, uint32(E)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(E)+12))
	gl = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < gl {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(eb))) = gl + 1
cp:
	gm = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < gm {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(ea))) = gm + 1
cq:
	gn = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gn {
		goto aI
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gp
	if gp != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aI:
	a2 = ea
	gq = b + 112
	gr = 2
	ag = eb
	goto cl
co:
	gE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gE {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = gE + 1
cr:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cC
	mY = m.G1
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = A
	p = m.Env.PyObject_VectorcallMethod(m, mZ, b+112, int32(-2147483647), cC)
	a = m.M
	gF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gF {
		goto aJ
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gG
	if gG != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aJ:
	if p == 0 {
		gH = 0
		dF = f
		dG = 361
		dH = g
		dI = x
		dJ = d
		dK = gH
		dL = cC
		dM = gH
		goto y
	}
	gI = m.Env.PyObject_Size(m, p)
	a = m.M
	if gI == -1 {
		goto aB
	}
	t = m.Env.PyLong_FromSsize_t(m, gI)
	a = m.M
	if t == 0 {
		goto aB
	}
	gJ = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[59])))
	ed = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[66])))
	m1 = *(*int32)(unsafe.Add(a, uint32(ed)+12))
	bh = m.Env.X_PyDict_GetItem_KnownHash(m, m0, ed, m1)
	a = m.M
	if bh == 0 {
		goto cs
	}
	gK = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gK {
		u = bh
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = gK + 1
	u = bh
aK:
	m5 = m.G5
	if t == m5 {
		goto ct
	}
	ee = *(*int32)(unsafe.Add(a, uint32(u)+4))
	m6 = m.G27
	if ee != m6 {
		goto cu
	}
	gN = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if 15 < uint32(gN) {
		goto cv
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	gO = m7 * (1 - gN&3)
	if gO != 0 {
		goto cw
	}
	gP = *(*int32)(unsafe.Add(a, uint32(u)))
	if gP < 1073741824 {
		gZ = gP
		goto aL
	}
	q = u
W:
	g5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < g5 {
		goto aM
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = g6
	if g6 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aM:
	g7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < g7 {
		goto aN
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = g8
	if g8 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aN:
	g9 = 0
	i = m.Env.PyList_New(m, g9)
	a = m.M
	if i != 0 {
		goto cx
	}
	dF = f
	dG = 374
	dH = g
	dI = x
	dJ = d
	dK = p
	dL = q
	dM = g9
	goto y
j:
	fk = 362
	fl = 0
	kR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < kR {
		df = al
		dg = f
		dh = fk
		di = g
		dj = x
		dk = d
		dl = p
		dm = fl
		goto q
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = kS
	if kS != 0 {
		df = al
		dg = f
		dh = fk
		di = g
		dj = x
		dk = d
		dl = p
		dm = fl
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	df = al
	dg = f
	dh = fk
	di = g
	dj = x
	dk = d
	dl = p
	dm = fl
	goto q
cs:
	gL = m.Env.PyErr_Occurred(m)
	a = m.M
	if gL == 0 {
		goto aO
	}
	m2 = m.G20
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	m4 = m.Env.PyErr_GivenExceptionMatches(m, gL, m3)
	a = m.M
	if m4 != 0 {
		goto cy
	}
	al = 0
	goto j
aO:
	gM = Fn1543(m, ed)
	a = m.M
	if gM != 0 {
		u = gM
		goto aK
	}
	al = 0
	goto j
cy:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aO
b:
	if F == 0 {
		al = u
		goto j
	}
	q = F
	goto W
ct:
	nt = m.G5
	nu = m.Env.PyNumber_Add(m, nt, u)
	a = m.M
	F = nu
	goto b
X:
	g0 = *(*int32)(unsafe.Add(a, uint32(ee)+48))
	if g0 == 0 {
		goto r
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	if g1 == 0 {
		goto r
	}
	nh = m.G39
	g2 = m.T0[g1].(func(*base.Module, int32, int32) int32)(m, t, u)
	a = m.M
	if nh != g2 {
		F = g2
		goto b
	}
	ni = m.G39
	g3 = *(*int32)(unsafe.Add(a, uint32(ni)))
	if 1073741823 < g3 {
		goto r
	}
	nj = m.G39
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(nj))) = g4
	if g4 != 0 {
		goto r
	}
	nk = m.G39
	m.Env.X_Py_Dealloc(m, nk)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 43
	nl = *(*int32)(unsafe.Add(a, uint32(u)+4))
	nm = *(*int32)(unsafe.Add(a, uint32(nl)+12))
	nn = *(*int32)(unsafe.Add(a, uint32(t)+4))
	no = *(*int32)(unsafe.Add(a, uint32(nn)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = no
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = nm
	np = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 112
	nq = m.G16
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	ns = m.Env.PyErr_Format(m, nr, np+107679, b+32)
	a = m.M
	al = u
	goto j
Y:
	pE = *(*float64)(unsafe.Add(a, uint32(u)+8))
	ng = m.Env.PyFloat_FromDouble(m, base.F64_add(fE, pE))
	a = m.M
	F = ng
	goto b
cz:
	fE = base.F64_convert_i32_s(gX)
	goto Y
cA:
	me = m.Env.PyLong_AsDouble(m, t)
	a = m.M
	if base.F64_ne(me, float64(-1)) != 0 {
		fE = me
		goto Y
	}
	nf = m.Env.PyErr_Occurred(m)
	a = m.M
	if nf == 0 {
		fE = float64(-1)
		goto Y
	}
	al = u
	goto j
aL:
	*(*int32)(unsafe.Add(a, uint32(u))) = gZ + 1
	q = u
	goto W
cu:
	nd = m.G25
	if ee != nd {
		goto X
	}
	gW = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if 15 < uint32(gW) {
		goto cA
	}
	ne = *(*int32)(unsafe.Add(a, uint32(t)+12))
	gX = ne * (1 - gW&3)
	if gX != 0 {
		goto cz
	}
	gY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741824 <= gY {
		q = u
		goto W
	}
	gZ = gY
	goto aL
aP:
	nb = m.G27
	gU = *(*int32)(unsafe.Add(a, uint32(nb)+48))
	if gU == 0 {
		goto X
	}
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	if gV == 0 {
		goto X
	}
	nc = m.T0[gV].(func(*base.Module, int32, int32) int32)(m, t, u)
	a = m.M
	F = nc
	goto b
cv:
	na = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if na&1 == 0 {
		goto aP
	}
	gT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gT {
		F = t
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = gT + 1
	F = t
	goto b
cw:
	gQ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 15 < uint32(gQ) {
		goto aP
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	gR = m8 * (1 - gQ&3)
	if gR != 0 {
		goto cB
	}
	gS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gS {
		F = t
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = gS + 1
	F = t
	goto b
cB:
	m9 = m.Env.PyLong_FromSsize_t(m, gR+gO)
	a = m.M
	F = m9
	goto b
cx:
	ef = 0
	a3 = m.Env.PyList_New(m, ef)
	a = m.M
	if a3 == 0 {
		ft = 0
		fu = f
		fv = 375
		fw = g
		fx = x
		fy = d
		fz = p
		fA = q
		fB = ef
		fC = i
		goto as
	}
	ha = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	hb = *(*int32)(unsafe.Add(a, uint32(ha)+112))
	if hb == 0 {
		goto cC
	}
	a4 = m.T0[hb].(func(*base.Module, int32) int32)(m, cB)
	a = m.M
	if a4 != 0 {
		goto cD
	}
	Fn1625(m)
	a = m.M
cE:
	ft = a3
	fu = f
	fv = 376
	fw = g
	fx = x
	fy = d
	fz = p
	fA = q
	fB = ef
	fC = i
	goto as
s:
	am = cV
	an = cW
	ao = cX
	ap = cY
	aq = cZ
	ar = c0
	as = c1
	at = c2
	au = c3
	av = c4
	aw = c5
	ax = c6
	ay = c7
	az = c8
	aA = c9
	aB = da
	aC = db
	aD = dc
	aE = dd
	aF = de
	goto i
cF:
	ak = 0
	cV = a3
	cW = cE
	cX = ak
	cY = b
	cZ = f
	c0 = ak
	c1 = ak
	c2 = z
	c3 = 377
	c4 = g
	c5 = x
	c6 = d
	c7 = p
	c8 = q
	c9 = ak
	da = ak
	db = ak
	dc = ak
	dd = cD
	de = i
	goto s
aQ:
	cV = kx
	cW = ky
	cX = kz
	cY = kA
	cZ = kB
	c0 = kC
	c1 = kD
	c2 = kE
	c3 = kF
	c4 = kG
	c5 = kH
	c6 = kI
	c7 = kJ
	c8 = kK
	c9 = kL
	da = kM
	db = kN
	dc = kO
	dd = kQ
	de = kP
	goto s
t:
	kx = j
	ky = y
	kz = cS
	kA = b
	kB = f
	kC = h
	kD = l
	kE = z
	kF = cT
	kG = g
	kH = r
	kI = d
	kJ = p
	kK = q
	kL = cU
	kM = 0
	kN = v
	kO = k
	kP = i
	kQ = e
	goto aQ
aR:
	kw = 0
	cS = kw
	cT = 379
	cU = kw
	goto t
Z:
	kx = e0
	ky = e1
	kz = e2
	kA = e3
	kB = e4
	kC = e5
	kD = fj
	kE = e6
	kF = e7
	kG = e8
	kH = e9
	kI = fa
	kJ = fb
	kK = fc
	kL = fd
	kM = fe
	kN = ff
	kO = fg
	kP = fh
	kQ = fi
	goto aQ
aS:
	e0 = j
	e1 = y
	e2 = ks
	e3 = b
	e4 = f
	e5 = h
	e6 = z
	e7 = kt
	e8 = g
	e9 = r
	fa = d
	fb = p
	fc = q
	fd = ku
	fe = kv
	ff = v
	fg = k
	fh = i
	fi = e
	fj = o
	goto Z
aT:
	ks = 0
	kt = kq
	ku = kr
	kv = f
	goto aS
aU:
	kq = 380
	kr = in
	goto aT
aV:
	e0 = j
	e1 = y
	e2 = kk
	e3 = b
	e4 = f
	e5 = h
	e6 = z
	e7 = kl
	e8 = g
	e9 = km
	fa = d
	fb = p
	fc = q
	fd = kn
	fe = ko
	ff = kp
	fg = c
	fh = i
	fi = e
	fj = o
	goto Z
aa:
	kk = eV
	kl = eW
	km = eX
	kn = eY
	ko = 0
	kp = eZ
	goto aV
k:
	eV = 0
	eW = bH
	eX = bI
	eY = cJ
	eZ = bJ
	goto aa
u:
	bH = 381
	bI = r
	bJ = v
	goto k
aW:
	bH = 388
	bI = r
	bJ = v
	goto k
aX:
	e0 = j
	e1 = y
	e2 = kh
	e3 = b
	e4 = f
	e5 = h
	e6 = z
	e7 = ki
	e8 = g
	e9 = r
	fa = d
	fb = p
	fc = q
	fd = kj
	fe = 0
	ff = bC
	fg = c
	fh = i
	fi = e
	fj = o
	goto Z
aY:
	kh = jy
	ki = 389
	kj = 0
	goto aX
aZ:
	am = j
	an = y
	ao = 0
	ap = b
	aq = f
	ar = h
	as = o
	at = z
	au = 390
	av = g
	aw = cN
	ax = d
	ay = p
	az = q
	aA = kg
	aB = 0
	aC = bC
	aD = c
	aE = e
	aF = i
	goto i
cC:
	pu = *(*int32)(unsafe.Add(a, uint32(ha)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = pu
	pv = m.G1
	pw = m.G16
	px = *(*int32)(unsafe.Add(a, uint32(pw)))
	py = m.Env.PyErr_Format(m, px, pv+38654, b)
	a = m.M
	goto cE
cD:
	cD = Fn1626(m, a4, q)
	a = m.M
	if cD == 0 {
		bi = 0
		b1 = a3
		b2 = b
		b3 = f
		b4 = bi
		b5 = bi
		b6 = z
		b7 = 376
		b8 = g
		b9 = x
		ca = d
		cb = p
		cc = q
		cd = a4
		ce = bi
		cf = bi
		cg = bi
		ch = i
		goto Q
	}
	hc = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < hc {
		goto a0
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = hd
	if hd != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
a0:
	he = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	nv = m.G11
	if he == nv {
		goto cG
	}
	nw = m.G13
	if he != nw {
		goto cH
	}
cG:
	hf = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < hf {
		hg = 0
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = hf + 1
	hg = 0
cI:
	y = a0
	hi = 0
	eg = hg
cJ:
	U = b + 116
	cF = 0
	j = a3
	n = cF
	l = cF
	r = x
	v = cF
	k = cF
	e = cD
	s = hi
a:
	if eg != 0 {
		goto cK
	}
	ny = *(*int32)(unsafe.Add(a, uint32(y)+4))
	nz = m.G11
	hj = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if ny != nz {
		goto cL
	}
	if hj <= s {
		goto v
	}
	nA = *(*int32)(unsafe.Add(a, uint32(y)+12))
	eh = *(*int32)(unsafe.Add(a, uint32(nA+s<<2)))
	hk = *(*int32)(unsafe.Add(a, uint32(eh)))
	if hk < 1073741824 {
		hm = hk
		ej = eh
		goto a1
	}
	ek = eh
a2:
	h = ek
	w = s + 1
cM:
	if n == 0 {
		goto ab
	}
	hY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hY {
		goto ab
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = hZ
	if hZ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ab:
	h0 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cI = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if h0 <= cI {
		goto a3
	}
	if cI <= h0>>1 {
		goto a3
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < h1 {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = h1 + 1
cN:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = cI + 1
	nT = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(nT+cI<<2))) = h
cO:
	h3 = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[59])))
	ex = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[67])))
	nW = *(*int32)(unsafe.Add(a, uint32(ex)+12))
	bq = m.Env.X_PyDict_GetItem_KnownHash(m, nV, ex, nW)
	a = m.M
	if bq == 0 {
		goto cP
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < h4 {
		I = bq
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = h4 + 1
	I = bq
a4:
	n0 = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[68])))
	n1 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	h8 = *(*int32)(unsafe.Add(a, uint32(n1)+72))
	if h8 == 0 {
		goto cQ
	}
	n2 = m.T0[h8].(func(*base.Module, int32, int32) int32)(m, I, h7)
	a = m.M
	J = n2
cR:
	h9 = 379
	if J != 0 {
		goto cS
	}
	cS = I
	cT = h9
	cU = 0
	goto t
cH:
	cE = m.Env.PyObject_GetIter(m, a0)
	a = m.M
	if cE == 0 {
		ll = a3
		lm = f
		ln = 0
		lo = 377
		lp = g
		lq = x
		lr = d
		ls = p
		lt = q
		lu = cD
		lv = i
		goto bS
	}
	nx = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(nx)+112))
	if hh == 0 {
		goto cF
	}
	y = cE
	hi = -1
	eg = hh
	goto cJ
cT:
	pp = *(*int32)(unsafe.Add(a, uint32(j8)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = pp
	pq = m.G1
	pr = m.G16
	ps = *(*int32)(unsafe.Add(a, uint32(pr)))
	pt = m.Env.PyErr_Format(m, ps, pq+38654, b+16)
	a = m.M
	kf = 0
	cV = ab
	cW = y
	cX = kf
	cY = b
	cZ = f
	c0 = h
	c1 = o
	c2 = z
	c3 = 392
	c4 = g
	c5 = Z
	c6 = d
	c7 = p
	c8 = q
	c9 = cJ
	da = kf
	db = aa
	dc = c
	dd = e
	de = i
	goto s
v:
	hp = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hp {
		goto a5
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hq
	if hq != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a5:
	nE = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[67])))
	V = Fn1536(m, nF)
	a = m.M
	if V == 0 {
		goto a6
	}
	nG = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[68])))
	nH = *(*int32)(unsafe.Add(a, uint32(V)+4))
	hs = *(*int32)(unsafe.Add(a, uint32(nH)+72))
	if hs == 0 {
		goto cU
	}
	nI = m.T0[hs].(func(*base.Module, int32, int32) int32)(m, V, hr)
	a = m.M
	H = nI
cV:
	if H != 0 {
		goto cW
	}
	b1 = j
	b2 = b
	b3 = f
	b4 = n
	b5 = l
	b6 = z
	b7 = 393
	b8 = g
	b9 = r
	ca = d
	cb = p
	cc = q
	cd = V
	ce = v
	cf = k
	cg = e
	ch = i
	goto Q
cK:
	hn = m.T0[eg].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if hn != 0 {
		h = hn
		w = s
		goto cM
	}
	ho = m.Env.PyErr_Occurred(m)
	a = m.M
	if ho == 0 {
		goto v
	}
	nB = m.G15
	nC = *(*int32)(unsafe.Add(a, uint32(nB)))
	nD = Fn1608(m, ho, nC)
	a = m.M
	if nD != 0 {
		goto cX
	}
	el = 0
	cV = j
	cW = y
	cX = el
	cY = b
	cZ = f
	c0 = n
	c1 = l
	c2 = z
	c3 = 377
	c4 = g
	c5 = r
	c6 = d
	c7 = p
	c8 = q
	c9 = el
	da = el
	db = v
	dc = k
	dd = e
	de = i
	goto s
a1:
	*(*int32)(unsafe.Add(a, uint32(ej))) = hm + 1
	ek = ej
	goto a2
cL:
	if hj <= s {
		goto v
	}
	ei = *(*int32)(unsafe.Add(a, uint32(y+16+s<<2)))
	hl = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < hl {
		ek = ei
		goto a2
	}
	hm = hl
	ej = ei
	goto a1
cX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
a6:
	aI = j
	aJ = b
	aK = f
	aL = n
	aM = l
	aN = z
	aO = 393
	aP = g
	aQ = r
	aR = d
	aS = p
	aT = q
	aU = v
	aV = k
	aW = e
	aX = i
	goto f
cU:
	nJ = m.Env.PyObject_GetAttr(m, V, hr)
	a = m.M
	H = nJ
	goto cV
cW:
	ht = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ht {
		goto a7
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hu
	if hu != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
a7:
	nK = *(*int32)(unsafe.Add(a, uint32(H)+4))
	nL = m.G32
	if nK == nL {
		goto cY
	}
	eo = 0
	bj = H
	hz = -2147483647
	hA = U
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eo
	bk = Fn1568(m, bj, hA, hz)
	a = m.M
	Fn1526(m, eo)
	a = m.M
	hB = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < hB {
		goto a8
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = hC
	if hC != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
a8:
	if bk == 0 {
		goto a6
	}
	Fn1526(m, v)
	a = m.M
	hD = 394
	nM = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[60])))
	W = Fn1536(m, nN)
	a = m.M
	if W == 0 {
		ev = hD
		ew = r
		goto a9
	}
	nO = *(*int32)(unsafe.Add(a, uint32(W)+4))
	nP = m.G32
	if nO == nP {
		goto c0
	}
	er = 0
	bl = W
	hI = -2147483646
	hJ = U
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = er
	bm = Fn1568(m, bl, hJ, hI)
	a = m.M
	Fn1526(m, er)
	a = m.M
	hK = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < hK {
		goto ba
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = hL
	if hL != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
ba:
	if bm == 0 {
		ev = hD
		ew = r
		goto a9
	}
	hM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hM {
		goto bb
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = hN
	if hN != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bb:
	hO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hO {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = hO + 1
c2:
	nQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	nR = m.G32
	if nQ == nR {
		goto c3
	}
	cG = -2147483647
	ai = d
	bp = 0
	cH = U
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bp
	a5 = Fn1568(m, ai, cH, cG)
	a = m.M
	Fn1526(m, bp)
	a = m.M
	hT = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hT {
		goto bc
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hU
	if hU != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bc:
	if a5 != 0 {
		goto c4
	}
	ev = 395
	ew = bm
a9:
	aI = j
	aJ = b
	aK = f
	aL = n
	aM = l
	aN = z
	aO = ev
	aP = g
	aQ = ew
	aR = d
	aS = p
	aT = q
	aU = bk
	aV = k
	aW = e
	aX = i
	goto f
cY:
	em = *(*int32)(unsafe.Add(a, uint32(H)+8))
	en = *(*int32)(unsafe.Add(a, uint32(H)+12))
	hv = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < hv {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(en))) = hv + 1
c5:
	hw = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < hw {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(em))) = hw + 1
c6:
	hx = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hx {
		goto bd
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hy
	if hy != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bd:
	eo = en
	bj = em
	hz = 2
	hA = b + 112
	goto cZ
c0:
	ep = *(*int32)(unsafe.Add(a, uint32(W)+8))
	eq = *(*int32)(unsafe.Add(a, uint32(W)+12))
	hE = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < hE {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(eq))) = hE + 1
c7:
	hF = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < hF {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(ep))) = hF + 1
c8:
	hG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hG {
		goto be
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hH
	if hH != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
be:
	er = eq
	bl = ep
	hI = 3
	hJ = b + 112
	goto c1
c3:
	bn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(d)+12))
	hP = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < hP {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = hP + 1
c9:
	hQ = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < hQ {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = hQ + 1
da:
	es = 2
	et = b + 112
	hR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hR {
		cG = es
		ai = bn
		bp = bo
		cH = et
		goto ac
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hS
	if hS != 0 {
		cG = es
		ai = bn
		bp = bo
		cH = et
		goto ac
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	cG = es
	ai = bn
	bp = bo
	cH = et
	goto ac
c4:
	nS = Fn1627(m, i, a5)
	a = m.M
	if nS == -1 {
		eu = 0
		am = j
		an = a5
		ao = eu
		ap = b
		aq = f
		ar = n
		as = l
		at = z
		au = 395
		av = g
		aw = bm
		ax = d
		ay = p
		az = q
		aA = eu
		aB = eu
		aC = bk
		aD = k
		aE = e
		aF = i
		goto i
	}
	hV = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < hV {
		goto bf
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = hW
	if hW != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bf:
	hX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hX {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = hX + 1
db:
	ci = j
	ad = b
	cj = f
	ck = n
	cl = l
	cm = i
	cn = g
	co = bm
	cp = d
	cq = p
	cr = q
	cs = bk
	ct = k
	cu = e
	cv = i
	goto bT
a3:
	nU = m.Env.PyList_Append(m, j, h)
	a = m.M
	if nU != -1 {
		goto cO
	}
	h2 = 0
	cS = h2
	cT = 378
	cU = h2
	goto t
cP:
	h5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h5 == 0 {
		goto dc
	}
	nX = m.G20
	nY = *(*int32)(unsafe.Add(a, uint32(nX)))
	nZ = m.Env.PyErr_GivenExceptionMatches(m, h5, nY)
	a = m.M
	if nZ == 0 {
		goto aR
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dc:
	h6 = Fn1543(m, ex)
	a = m.M
	if h6 == 0 {
		goto aR
	}
	I = h6
	goto a4
cQ:
	n3 = m.Env.PyObject_GetAttr(m, I, h7)
	a = m.M
	J = n3
	goto cR
cS:
	ia = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ia {
		goto bg
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ib
	if ib != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bg:
	n4 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	n5 = m.G32
	if n4 == n5 {
		goto dd
	}
	br = J
	a6 = 0
	ih = -2147483647
	ii = U
de:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a6
	o = Fn1568(m, br, ii, ih)
	a = m.M
	if a6 == 0 {
		goto ad
	}
	ij = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ij {
		goto ad
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = ik
	if ik != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
ad:
	il = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < il {
		goto bh
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = im
	if im != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
bh:
	in = 0
	if o != 0 {
		goto df
	}
	cS = 0
	cT = h9
	cU = in
	goto t
dd:
	ey = *(*int32)(unsafe.Add(a, uint32(J)+8))
	ez = *(*int32)(unsafe.Add(a, uint32(J)+12))
	ic = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < ic {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(ez))) = ic + 1
dg:
	id = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < id {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(ey))) = id + 1
dh:
	ie = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ie {
		goto bi
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ig
	if ig != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bi:
	br = ey
	a6 = ez
	ih = 2
	ii = b + 112
	goto de
df:
	if l == 0 {
		goto ae
	}
	io = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < io {
		goto ae
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ip
	if ip != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ae:
	iq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < iq {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = iq + 1
di:
	ir = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[59])))
	eA = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[60])))
	n7 = *(*int32)(unsafe.Add(a, uint32(eA)+12))
	bs = m.Env.X_PyDict_GetItem_KnownHash(m, n6, eA, n7)
	a = m.M
	if bs == 0 {
		goto dj
	}
	is = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < is {
		K = bs
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = is + 1
	K = bs
bj:
	ob = *(*int32)(unsafe.Add(a, uint32(K)+4))
	oc = m.G32
	if ob == oc {
		goto dk
	}
	iz = -2147483646
	bt = K
	a7 = 0
	iA = U
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a7
	bu = Fn1568(m, bt, iA, iz)
	a = m.M
	if a7 == 0 {
		goto af
	}
	iB = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < iB {
		goto af
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = iC
	if iC != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
af:
	iD = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < iD {
		goto bk
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = iE
	if iE != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
bk:
	iF = 380
	if bu != 0 {
		goto dm
	}
	kq = iF
	kr = 0
	goto aT
dj:
	it = m.Env.PyErr_Occurred(m)
	a = m.M
	if it == 0 {
		goto dn
	}
	n8 = m.G20
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	oa = m.Env.PyErr_GivenExceptionMatches(m, it, n9)
	a = m.M
	if oa == 0 {
		goto aU
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dn:
	iu = Fn1543(m, eA)
	a = m.M
	if iu == 0 {
		goto aU
	}
	K = iu
	goto bj
dk:
	eB = *(*int32)(unsafe.Add(a, uint32(K)+8))
	eC = *(*int32)(unsafe.Add(a, uint32(K)+12))
	iv = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < iv {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(eC))) = iv + 1
do:
	iw = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < iw {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(eB))) = iw + 1
dp:
	ix = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ix {
		goto bl
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = iy
	if iy != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bl:
	iz = 3
	bt = eB
	a7 = eC
	iA = b + 112
	goto dl
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bu
	od = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	c = m.Env.PyObject_VectorcallMethod(m, oe, b+112, int32(-2147483646), int32(0))
	a = m.M
	iG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < iG {
		goto bm
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = iH
	if iH != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bm:
	iI = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < iI {
		goto bn
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = iJ
	if iJ != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
bn:
	cJ = 0
	if c == 0 {
		iK = 0
		ks = iK
		kt = iF
		ku = cJ
		kv = iK
		goto aS
	}
	if k == 0 {
		goto ag
	}
	iL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < iL {
		goto ag
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = iM
	if iM != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ag:
	bv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	of = m.G25
	if bv != of {
		goto dq
	}
	iN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	og = m.G25
	if iN != og {
		goto dr
	}
	pF = *(*float64)(unsafe.Add(a, uint32(c)+8))
	pG = *(*float64)(unsafe.Add(a, uint32(e)+8))
	if base.F64_gt(pF, pG) == 0 {
		n = h
		l = o
		k = c
		s = w
		goto a
	}
c:
	jb = *(*int32)(unsafe.Add(a, uint32(j)+8))
	oU = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if jb <= oU>>1 {
		goto ds
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = jc
	oV = *(*int32)(unsafe.Add(a, uint32(j)+12))
	oW = *(*int32)(unsafe.Add(a, uint32(oV+jc<<2)))
	bz = oW
dt:
	if bz != 0 {
		goto du
	}
	bH = 383
	bI = r
	bJ = v
	goto k
d:
	if P == 0 {
		n = h
		l = o
		k = c
		s = w
		goto a
	}
	goto c
bo:
	P = base.B2i32(0 < ja)
	goto d
ah:
	if by == 0 {
		n = h
		l = o
		k = c
		s = w
		goto a
	}
	if bw&2 != 0 {
		goto dv
	}
	i9 = by
dw:
	ja = i9
	goto bo
dx:
	oS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	oT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	by = oS - oT
	goto ah
e:
	i8 = 0
	if i8 <= X {
		P = X
		goto d
	}
	eV = i8
	eW = 381
	eX = r
	eY = 0
	eZ = v
	goto aa
ai:
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
	X = eL
	goto e
g:
	O = m.Env.PyObject_RichCompare(m, c, e, int32(4))
	a = m.M
	if O == 0 {
		goto u
	}
	oN = m.G26
	if O == oN {
		goto bp
	}
	oO = m.G14
	if O == oO {
		goto bp
	}
	oP = m.G5
	if O != oP {
		goto dy
	}
bp:
	oQ = m.G26
	cM = base.B2i32(O == oQ)
dz:
	i6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < i6 {
		X = cM
		goto e
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = i7
	if i7 != 0 {
		X = cM
		goto e
	}
	eL = cM
	eM = O
	goto ai
dq:
	oo = m.G27
	if bv != oo {
		goto dA
	}
	if c == e {
		n = h
		l = o
		k = c
		s = w
		goto a
	}
	iR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	op = m.G27
	if iR != op {
		goto dB
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bw != eE {
		goto dC
	}
	bx = int32(uint32(bw) >> 3)
dD:
	if bx == 0 {
		n = h
		l = o
		k = c
		s = w
		goto a
	}
	if bx == 1 {
		goto dx
	}
	iX = bx << 2
	iY = 8
	eG = c + iX + iY
	eH = bx
	eI = e + iX + iY
dE:
	oq = *(*int32)(unsafe.Add(a, uint32(eG)))
	or = *(*int32)(unsafe.Add(a, uint32(eI)))
	eJ = oq - or
	if uint32(eH) < 2 {
		by = eJ
		goto ah
	}
	iZ = -4
	if eJ == 0 {
		eG = eG + iZ
		eH = eH + -1
		eI = eI + iZ
		goto dE
	}
	by = eJ
	goto ah
dr:
	oh = m.G27
	if iN != oh {
		goto g
	}
	bb = *(*float64)(unsafe.Add(a, uint32(c)+8))
	eD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(eD) {
		goto dF
	}
	oi = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if base.F64_gt(bb, base.F64_convert_i32_s(oi*(1-eD&3))) == 0 {
		n = h
		l = o
		k = c
		s = w
		goto a
	}
	goto c
dF:
	if uint64(base.I64_reinterpret_f64(bb)<<1) < 18437736874454810624 {
		goto dG
	}
	if base.F64_gt(bb, float64(0)) == 0 {
		n = h
		l = o
		k = c
		s = w
		goto a
	}
	goto c
dG:
	iO = eD & 3
	if base.F64_ge(bb, float64(0)) == 0 {
		goto dH
	}
	if 1 < uint32(iO) {
		goto c
	}
	if base.F64_lt(bb, float64(1.073741824e+09)) != 0 {
		n = h
		l = o
		k = c
		s = w
		goto a
	}
dI:
	L = m.Env.PyObject_RichCompare(m, c, e, int32(4))
	a = m.M
	if L == 0 {
		goto u
	}
	oj = m.G26
	if L == oj {
		goto bq
	}
	ok = m.G14
	if L == ok {
		goto bq
	}
	ol = m.G5
	if L != ol {
		goto dJ
	}
bq:
	om = m.G26
	cK = base.B2i32(L == om)
dK:
	iP = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < iP {
		X = cK
		goto e
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = iQ
	if iQ == 0 {
		eL = cK
		eM = L
		goto ai
	}
	X = cK
	goto e
dH:
	if iO == 0 {
		n = h
		l = o
		k = c
		s = w
		goto a
	}
	if base.F64_gt(bb, float64(-1.073741824e+09)) != 0 {
		goto c
	}
	goto dI
dJ:
	on = m.Env.PyObject_IsTrue(m, L)
	a = m.M
	cK = on
	goto dK
dA:
	oz = m.G33
	if bv != oz {
		goto dL
	}
	if c == e {
		n = h
		l = o
		k = c
		s = w
		goto a
	}
	oA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	oB = m.G33
	if oA != oB {
		goto g
	}
	i3 = m.Env.PyUnicode_Compare(m, c, e)
	a = m.M
	if i3 != -1 {
		goto dM
	}
	oC = m.Env.PyErr_Occurred(m)
	a = m.M
	if oC != 0 {
		goto u
	}
dM:
	P = base.B2i32(0 < i3)
	goto d
dB:
	os = m.G25
	if iR != os {
		goto g
	}
	bc = *(*float64)(unsafe.Add(a, uint32(e)+8))
	eK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(eK) {
		goto dN
	}
	ot = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_lt(bc, base.F64_convert_i32_s(ot*(1-eK&3))) == 0 {
		n = h
		l = o
		k = c
		s = w
		goto a
	}
	goto c
dC:
	iS = 3
	eF = bw & iS
	iT = eE & iS
	if !(uint32(eF) <= uint32(iT)) {
		P = 0
		goto d
	}
	if !(uint32(iT) <= uint32(eF)) {
		P = 1
		goto d
	}
	iU = 3
	iV = int32(uint32(bw) >> (uint(iU) % 32))
	iW = (iV - int32(uint32(eE)>>(uint(iU)%32))) * (1 - eF)
	if iW != 0 {
		ja = iW
		goto bo
	}
	bx = iV
	goto dD
dN:
	if uint64(base.I64_reinterpret_f64(bc)<<1) < 18437736874454810624 {
		goto dO
	}
	if base.F64_lt(bc, float64(0)) == 0 {
		n = h
		l = o
		k = c
		s = w
		goto a
	}
	goto c
dO:
	i0 = eK & 3
	if base.F64_ge(bc, float64(0)) == 0 {
		goto dP
	}
	if 1 < uint32(i0) {
		n = h
		l = o
		k = c
		s = w
		goto a
	}
	if base.F64_lt(bc, float64(1.073741824e+09)) != 0 {
		goto c
	}
dQ:
	N = m.Env.PyObject_RichCompare(m, c, e, int32(4))
	a = m.M
	if N == 0 {
		goto u
	}
	ou = m.G26
	if N == ou {
		goto br
	}
	ov = m.G14
	if N == ov {
		goto br
	}
	ow = m.G5
	if N != ow {
		goto dR
	}
br:
	ox = m.G26
	cL = base.B2i32(N == ox)
dS:
	i1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < i1 {
		X = cL
		goto e
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = i2
	if i2 == 0 {
		eL = cL
		eM = N
		goto ai
	}
	X = cL
	goto e
dP:
	if i0 == 0 {
		goto c
	}
	if base.F64_gt(bc, float64(-1.073741824e+09)) != 0 {
		n = h
		l = o
		k = c
		s = w
		goto a
	}
	goto dQ
dR:
	oy = m.Env.PyObject_IsTrue(m, N)
	a = m.M
	cL = oy
	goto dS
dL:
	oD = m.G42
	if bv != oD {
		goto dT
	}
	if c == e {
		n = h
		l = o
		k = c
		s = w
		goto a
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	oE = m.G42
	if i4 != oE {
		goto dU
	}
	oF = Fn1628(m, c, e)
	a = m.M
	P = oF
	goto d
dT:
	oI = m.G38
	if bv != oI {
		goto g
	}
	if c == e {
		n = h
		l = o
		k = c
		s = w
		goto a
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	oJ = m.G38
	if i5 != oJ {
		goto dV
	}
	oK = Fn1630(m, c, e)
	a = m.M
	P = oK
	goto d
dU:
	oG = m.G38
	if i4 != oG {
		goto g
	}
	oH = Fn1629(m, c, e)
	a = m.M
	P = oH
	goto d
dV:
	oL = m.G42
	if i5 != oL {
		goto g
	}
	oM = Fn1631(m, c, e)
	a = m.M
	P = oM
	goto d
dy:
	oR = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	cM = oR
	goto dz
dv:
	i9 = 0 - by
	goto dw
ds:
	oX = Fn1632(m, j)
	a = m.M
	bz = oX
	goto dt
du:
	jd = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < jd {
		goto bs
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = je
	if je != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
bs:
	oY = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if oY != 0 {
		goto bt
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if oZ != 0 {
		goto bt
	}
	o0 = m.G5
	o1 = m.Env.PyList_Append(m, i, o0)
	a = m.M
	if o1 != -1 {
		Z = r
		aa = v
		goto bu
	}
	bH = 386
	bI = r
	bJ = v
	goto k
bu:
	ab = m.Env.PyList_New(m, int32(1))
	a = m.M
	if ab != 0 {
		goto dW
	}
	bH = 391
	bI = Z
	bJ = aa
	goto k
bt:
	jf = m.G1
	o2 = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[59])))
	eN = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[67])))
	o3 = *(*int32)(unsafe.Add(a, uint32(eN)+12))
	bA = m.Env.X_PyDict_GetItem_KnownHash(m, o2, eN, o3)
	a = m.M
	if bA == 0 {
		goto dX
	}
	jg = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < jg {
		Q = bA
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = jg + 1
	Q = bA
bv:
	o7 = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[68])))
	o8 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	jk = *(*int32)(unsafe.Add(a, uint32(o8)+72))
	if jk == 0 {
		goto dY
	}
	o9 = m.T0[jk].(func(*base.Module, int32, int32) int32)(m, Q, jj)
	a = m.M
	R = o9
dZ:
	jl = 388
	if R != 0 {
		goto d0
	}
	kk = 0
	kl = jl
	km = r
	kn = cJ
	ko = Q
	kp = v
	goto aV
dX:
	jh = m.Env.PyErr_Occurred(m)
	a = m.M
	if jh == 0 {
		goto d1
	}
	o4 = m.G20
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	o6 = m.Env.PyErr_GivenExceptionMatches(m, jh, o5)
	a = m.M
	if o6 == 0 {
		goto aW
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d1:
	ji = Fn1543(m, eN)
	a = m.M
	if ji == 0 {
		goto aW
	}
	Q = ji
	goto bv
dY:
	pa = m.Env.PyObject_GetAttr(m, Q, jj)
	a = m.M
	R = pa
	goto dZ
d0:
	jm = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < jm {
		goto bw
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = jn
	if jn != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bw:
	pb = *(*int32)(unsafe.Add(a, uint32(R)+4))
	pc = m.G32
	if pb == pc {
		goto d2
	}
	a8 = 0
	bB = R
	js = -2147483647
	jt = U
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a8
	bC = Fn1568(m, bB, jt, js)
	a = m.M
	if a8 == 0 {
		goto aj
	}
	ju = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ju {
		goto aj
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = jv
	if jv != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
aj:
	jw = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < jw {
		goto bx
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = jx
	if jx != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
bx:
	jy = 0
	if bC != 0 {
		goto d4
	}
	eV = jy
	eW = jl
	eX = r
	eY = 0
	eZ = v
	goto aa
d2:
	eO = *(*int32)(unsafe.Add(a, uint32(R)+8))
	eP = *(*int32)(unsafe.Add(a, uint32(R)+12))
	jo = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < jo {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(eP))) = jo + 1
d5:
	jp = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < jp {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(eO))) = jp + 1
d6:
	jq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < jq {
		goto by
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = jr
	if jr != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
by:
	a8 = eP
	bB = eO
	js = 2
	jt = b + 112
	goto d3
d4:
	if v == 0 {
		goto ak
	}
	jz = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jz {
		goto ak
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = jA
	if jA != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ak:
	jB = m.G1
	pd = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[59])))
	eQ = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[60])))
	pe = *(*int32)(unsafe.Add(a, uint32(eQ)+12))
	bD = m.Env.X_PyDict_GetItem_KnownHash(m, pd, eQ, pe)
	a = m.M
	if bD == 0 {
		goto d7
	}
	jC = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < jC {
		S = bD
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = jC + 1
	S = bD
bz:
	pi = *(*int32)(unsafe.Add(a, uint32(S)+4))
	pj = m.G32
	if pi == pj {
		goto d8
	}
	bE = S
	a9 = 0
	jJ = -2147483646
	jK = U
d9:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a9
	cN = Fn1568(m, bE, jK, jJ)
	a = m.M
	if a9 == 0 {
		goto al
	}
	jL = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < jL {
		goto al
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = jM
	if jM != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
al:
	jN = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < jN {
		goto bA
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = jO
	if jO != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
bA:
	if cN != 0 {
		goto ea
	}
	jP = 0
	kh = jP
	ki = 389
	kj = jP
	goto aX
d7:
	jD = m.Env.PyErr_Occurred(m)
	a = m.M
	if jD == 0 {
		goto eb
	}
	pf = m.G20
	pg = *(*int32)(unsafe.Add(a, uint32(pf)))
	ph = m.Env.PyErr_GivenExceptionMatches(m, jD, pg)
	a = m.M
	if ph == 0 {
		goto aY
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eb:
	jE = Fn1543(m, eQ)
	a = m.M
	if jE == 0 {
		goto aY
	}
	S = jE
	goto bz
d8:
	eR = *(*int32)(unsafe.Add(a, uint32(S)+8))
	eS = *(*int32)(unsafe.Add(a, uint32(S)+12))
	jF = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < jF {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(eS))) = jF + 1
ec:
	jG = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < jG {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(eR))) = jG + 1
ed:
	jH = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < jH {
		goto bB
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = jI
	if jI != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bB:
	bE = eR
	a9 = eS
	jJ = 3
	jK = b + 112
	goto d9
ea:
	jQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < jQ {
		goto bC
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = jR
	if jR != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bC:
	jS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jS {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = jS + 1
ee:
	pk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	pl = m.G32
	if pk == pl {
		goto ef
	}
	cO = -2147483647
	Y = 0
	aj = d
	cP = U
am:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Y
	T = Fn1568(m, aj, cP, cO)
	a = m.M
	if Y == 0 {
		goto an
	}
	jX = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < jX {
		goto an
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = jY
	if jY != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
an:
	jZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < jZ {
		goto bD
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = j0
	if j0 != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bD:
	if T != 0 {
		goto eg
	}
	kg = 0
	goto aZ
ef:
	bF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	jT = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < jT {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = jT + 1
eh:
	jU = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < jU {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = jU + 1
ei:
	eT = 2
	eU = b + 112
	jV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jV {
		cO = eT
		Y = bG
		aj = bF
		cP = eU
		goto am
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jW
	if jW != 0 {
		cO = eT
		Y = bG
		aj = bF
		cP = eU
		goto am
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	cO = eT
	Y = bG
	aj = bF
	cP = eU
	goto am
eg:
	j1 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cQ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if j1 <= cQ {
		goto bE
	}
	if cQ <= j1>>1 {
		goto bE
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < j2 {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = j2 + 1
ej:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = cQ + 1
	pm = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(pm+cQ<<2))) = T
ek:
	j3 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < j3 {
		goto bF
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = j4
	if j4 != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bF:
	Z = cN
	aa = bC
	goto bu
bE:
	pn = m.Env.PyList_Append(m, i, T)
	a = m.M
	if pn != -1 {
		goto ek
	}
	kg = T
	goto aZ
dW:
	j5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < j5 {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = j5 + 1
el:
	po = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	*(*int32)(unsafe.Add(a, uint32(po))) = h
	j6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < j6 {
		goto bG
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = j7
	if j7 != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bG:
	j8 = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+112))
	if j9 == 0 {
		goto cT
	}
	ba = m.T0[j9].(func(*base.Module, int32) int32)(m, cB)
	a = m.M
	if ba == 0 {
		Fn1625(m)
		a = m.M
		kT = ab
		kU = y
		kV = f
		kW = h
		kX = o
		kY = 392
		kZ = g
		k0 = Z
		k1 = d
		k2 = p
		k3 = q
		k4 = 0
		k5 = aa
		k6 = c
		k7 = e
		k8 = i
		goto aC
	}
	cR = Fn1626(m, ba, q)
	a = m.M
	if cR == 0 {
		ka = 0
		dn = ab
		do = y
		dp = ka
		dq = f
		dr = h
		ds = o
		dt = 392
		du = g
		dv = Z
		dw = d
		dx = p
		dy = q
		dz = ba
		dA = ka
		dB = aa
		dC = c
		dD = e
		dE = i
		goto T
	}
	kb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < kb {
		goto bH
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = kc
	if kc != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bH:
	kd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < kd {
		j = ab
		n = h
		l = o
		r = Z
		v = aa
		k = c
		e = cR
		s = w
		goto a
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ke
	if ke != 0 {
		j = ab
		n = h
		l = o
		r = Z
		v = aa
		k = c
		e = cR
		s = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = ab
	n = h
	l = o
	r = Z
	v = aa
	k = c
	e = cR
	s = w
	goto a
}
func Fn4323(m *base.Module, l0 int32) int32 {
	a := m.M
	var i2, n, i3, cU, i4, i5, i6, cV, cW, bz, bX, cX, cY, cZ, c0, c1 int32
	var c2, bY, i7, i8, i9, ja, bZ, c3, b0, c4, jb, c5, b1, jc, c6, jd int32
	var c7, c8, c9, da, db, dc, dd, b2, x, aZ, de, df, b3, je, jf, aA int32
	var bA, ai, jg, jh, dg, dh, ji, di, dj, b4, a0, jj, jk, b5, bB, b6 int32
	var b7, bC, bD, b8, b9, bE, ca, jl, jm, dk, dl, bF, jn, bG, dm, dn int32
	var jo, do, dp, cb, bH, dq, jp, dr, ds, cc, cd, dt, du, dv, dw, dx int32
	var ce, dy, dz, jq, jr, js, dA, jt, dB, ju, dC, a1, dD, dE, dF, dG int32
	var jv, jw, cf, jx, jy, jz, dH, dI, dJ, dK, dL, dM, dN, jA, jB, jC int32
	var jD, jE, cg, jF, jG, jH, jI, ch, jJ, jK, dO, jL, jM, jN, dP, jO int32
	var dQ, dR, jP, jQ, jR, jS, jT, jU, ci, jV, jW, bI, jX, L, dS, dT int32
	var bJ, dU, aB, dV, jY, jZ, j0, dW, dX, aC, dY, j1, j2, j3, dZ, d0 int32
	var d1, d2, a2, j4, j5, j6, cj, j7, r, a3, d3, d4, d5, d6, N, d7 int32
	var aD, d8, j8, j9, ka, d9, ea, aE, eb, kb, kc, kd, ec, ed, aF, ee int32
	var ke, kf, kg, ef, eg, aG, eh, kh, ki, kj, ei, ej, aH, ek, kk, kl int32
	var km, el, em, en, eo, ep, kn, ck, eq, ko, aj, er, kp, es, aI, et int32
	var kq, kr, ks, eu, ev, ew, ex, ey, kt, cl, ez, ku, ak, eA, kv, eB int32
	var aJ, eC, kw, kx, ky, eD, eE, eF, eG, eH, kz, cm, eI, kA, al, eJ int32
	var kB, eK, aK, eL, kC, kD, kE, eM, eN, eO, eP, eQ, kF, cn, eR, kG int32
	var am, eS, kH, eT, aL, eU, kI, kJ, kK, eV, eW, eX, eY, eZ, kL, co int32
	var e0, kM, an, e1, kN, e2, aM, e3, kO, kP, kQ, e4, e5, e6, e7, e8 int32
	var kR, cp, e9, kS, ao, fa, kT, fb, aN, fc, kU, kV, kW, fd, fe, ff int32
	var fg, fh, kX, cq, fi, kY, ap, fj, kZ, fk, aO, fl, k0, k1, k2, fm int32
	var fn, fo, fp, fq, k3, cr, fr, k4, aq, fs, k5, ft, aP, fu, k6, k7 int32
	var k8, fv, fw, fx, fy, fz, k9, cs, ct, la, ar, fA, lb, lc, aQ, fB int32
	var fC, ld, le, lf, fD, fE, fF, fG, lg, lh, aR, cu, fH, s, fI, fJ int32
	var fK, c, cv, fL, fM, d, cw, C, cx, fN, li, lj, b, cy, fO, lk int32
	var ll, fP, fQ, cz, f, fR, t, fS, fT, lm, ln, lo, fU, fV, lp, lq int32
	var lr, fW, fX, ls, lt, lu, fY, fZ, lv, lw, lx, f0, f1, ly, lz, lA int32
	var lB, lC, lD, f2, lE, lF, f3, f4, f5, f6, G, f7, f8, f9, lG, lH int32
	var lI, cA, ga, lJ, lK, lL, a4, lM, lN, lO, lP, O, lQ, lR, a5, lS int32
	var lT, lU, gb, lV, lW, gc, gd, ge, gf, H, gg, gh, gi, lX, lY, lZ int32
	var cB, gj, l1, l2, l3, a6, l4, l5, l6, l7, I, l8, l9, ma, cC, gk int32
	var a7, mb, mc, md, gl, me, mf, gm, gn, gp, gq, J, gr, gs, gt, mg int32
	var mh, mi, cD, gu, mj, mk, ml, a8, mm, mn, mo, mp, P, mq, mr, a9 int32
	var ms, mt, mu, gv, mv, mw, gw, gx, gy, gz, W, gA, cE, gB, mx, my int32
	var mz, ba, mA, mB, mC, mD, Q, mE, mF, bb, mG, mH, mI, gC, mJ, mK int32
	var gD, gE, gF, gG, D, gH, gI, gJ, mL, mM, mN, gK, gL, mO, mP, mQ int32
	var gM, mR, mS, mT, bc, mU, mV, mW, mX, ad, mY, bd, as, gN, gO, mZ int32
	var m0, m1, gP, m2, m3, gQ, gR, gS, gT, E, gU, gV, gW, m4, m5, m6 int32
	var gX, gY, m7, m8, m9, gZ, na, nb, nc, be, nd, ne, nf, ng, ae, nh int32
	var bf, at, g0, g1, ni, nj, nk, g2, nl, nm, g3, g4, g5, g6, F, g7 int32
	var g8, g9, nn, no, np, ha, hb, nq, nr, ns, hc, nt, nu, nv, bg, nw int32
	var nx, ny, nz, af, nA, bh, au, hd, he, nB, nC, nD, hf, nE, nF, hg int32
	var hh, hi, hj, nG, nH, ag, hk, nI, hl, hm, hn, ho, nJ, nK, nL, hp int32
	var hq, hr, hs, ht, hu, hv, hw, aS, hx, bK, nM, hy, nN, nO, q, X int32
	var hz, hA, hB, nP, nQ, nR, cF, bi, nS, nT, nU, nV, Y, nW, bj, nX int32
	var nY, nZ, hC, n0, n1, hD, hE, hF, hG, cG, Z, hH, hI, n2, n3, n4 int32
	var hJ, bk, n5, n6, n7, n8, aa, n9, bl, oa, ob, oc, hK, od, oe, hL int32
	var hM, hN, hO, K, hP, cH, hQ, of, og, oh, hR, hS, oi, oj, ok, cI int32
	var bm, ol, om, on, oo, ab, op, bn, oq, or, os, hT, ot, ou, hU, hV int32
	var hW, hX, hY, ov, ow, hZ, ox, av, oy, h0, h1, oz, oA, oB, h2, h3 int32
	var h4, h5, h6, oC, oD, bo, oE, oF, aT, h7, h8, h9, ia, oG, oH, oI int32
	var ib, ic, ac, id, ie, oJ, oK, oL, ig, ih, oM, oN, oO, cJ, bp, oP int32
	var oQ, oR, oS, ah, oT, bq, ii, ij, oU, oV, oW, ik, il, im, oX, oY int32
	var br, oZ, aU, in, io, ip, iq, o0, o1, o2, ir, is, aV, it, iu, o3 int32
	var o4, o5, iv, iw, cK, ix, iy, aW, aX, aY, cL, bL, bM, bN, iz, cM int32
	var cN, cO, cP, bs, bt, y, z, A, B, iA, iB, iC, iD, iE, iF, u int32
	var v, w, bO, g, h, e, i, j, k, l, iG, iH, bP, bQ, bR, bS int32
	var bT, bU, iI, iJ, bu, bv, bw, bx, by, R, S, T, U, V, iK, iL int32
	var aw, ax, ay, az, iM, iN, iO, iP, bV, iQ, iR, iS, o6, o7, o8, cQ int32
	var cR, iT, iU, iV, iW, o, p, o9, iX, pa, pb, cS, iY, bW, pc, iZ int32
	var i0, pd, pe, pf, pg, ph, pi, i1, cT int32
	var pj int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = jb, lQ, lR, l8, l9, mq, mr, mE, mF, mY, nh, nA, nI, nW, n9, op
	_, _ = oy, oT
	i2 = m.G0
	n = i2 - 256
	m.G0 = n
	i3 = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[70])))
	if cU == 0 {
		goto aT
	}
	if cU != l0 {
		goto aU
	}
	cT = 0
B:
	m.G0 = n + 256
	return cT
aT:
	cV = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cV {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cV + 1
aV:
	cW = m.G1
	*(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[70]))) = l0
	bz = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[71]))) = bz
	bX = 0
	if bz != 0 {
		goto aW
	}
	o = bX
	p = 1
b:
	o9 = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[70])))
	if iX == 0 {
		goto aX
	}
	pa = m.G1
	pb = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[71])))
	if o^1|base.B2i32(pb == 0) != 0 {
		bW = iX
		goto aY
	}
	cS = m.G1
	Fn4343(m, cS+25673, p, cS+2051)
	a = m.M
	iY = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[70])))
	if iY == 0 {
		goto f
	}
	bW = iY
aY:
	pc = m.G1
	*(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[70]))) = 0
	iZ = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < iZ {
		goto f
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = i0
	if i0 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
f:
	ph = m.G1
	pi = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[70])))
	if pi != 0 {
		goto aZ
	}
	i1 = -1
a0:
	cT = i1
	goto B
aU:
	i4 = m.G1
	i5 = m.G6
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	m.Env.PyErr_SetString(m, i6, i4+103333)
	a = m.M
	cT = -1
	goto B
aW:
	cX = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cX {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cX + 1
a1:
	cY = m.G1
	cZ = m.Env.PyImport_AddModuleRef(m, cY+21141)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[72]))) = cZ
	if cZ == 0 {
		o = bX
		p = 1
		goto b
	}
	c0 = m.G1
	c1 = m.Env.PyImport_AddModuleRef(m, c0+69297)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[73]))) = c1
	if c1 == 0 {
		o = bX
		p = 1
		goto b
	}
	c2 = 0
	bY = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[70])))
	i8 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[72])))
	i9 = m.Env.PyObject_SetAttrString(m, i7, bY+89047, i8)
	a = m.M
	if !(c2 <= i9) {
		o = c2
		p = 1
		goto b
	}
	ja = m.G7
	bZ = *(*int32)(unsafe.Add(a, uint32(ja)))
	if bZ&-65536 == 51314688 {
		goto a2
	}
	c3 = 16
	*(*int32)(unsafe.Add(a, uint32(n+32))) = int32(uint32(bZ) >> 24)
	*(*int32)(unsafe.Add(a, uint32(n+36))) = int32(uint32(bZ)>>(uint(c3)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = 64424509443
	b0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = b0 + 25678
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = b0 + 58501
	c4 = n + 48
	jb = m.Env.PyOS_snprintf(m, c4, int32(200), b0+80033, n+c3)
	a = m.M
	c5 = 1
	b1 = 0
	jc = m.Env.PyErr_WarnEx(m, b1, c4, c5)
	a = m.M
	if jc < b1 {
		o = b1
		p = c5
		goto b
	}
a2:
	c6 = 0
	jd = m.G1
	c7 = m.Env.PyTuple_New(m, c6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[74]))) = c7
	if c7 == 0 {
		o = c6
		p = 1
		goto b
	}
	c8 = 0
	c9 = m.G1
	da = m.Env.PyBytes_FromStringAndSize(m, c9+107899, c8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[75]))) = da
	if da == 0 {
		o = c8
		p = 1
		goto b
	}
	db = 0
	dc = m.G1
	dd = m.Env.PyUnicode_FromStringAndSize(m, dc+107899, db)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[76]))) = dd
	if dd == 0 {
		o = db
		p = 1
		goto b
	}
	b2 = 0
	x = m.Env.PyBytes_FromStringAndSize(m, b2, int32(3161))
	a = m.M
	if x == b2 {
		o = b2
		p = 1
		goto b
	}
	aZ = x + 16
	de = 0
	df = de
	b3 = de
a3:
	je = m.G1
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(je+316416+b3))))
	aA = df
	bA = jf | 65280
	ai = b3 + 1
a4:
	if bA&1 == 0 {
		goto a5
	}
	jg = m.G1
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(jg+316416+ai))))
	*(*uint8)(unsafe.Add(a, uint32(aZ+aA))) = uint8(jh)
	dg = 1
	bC = aA + dg
	bD = ai + dg
a6:
	if 3161 <= uint32(bC) {
		goto a7
	}
	if bA&512 == 0 {
		df = bC
		b3 = bD
		goto a3
	}
	aA = bC
	bA = int32(uint32(bA) >> 1)
	ai = bD
	goto a4
a7:
	if bD != 2021 {
		goto a8
	}
	b8 = 0
	b9 = b8
	bE = b8
	ca = b8
a9:
	jl = m.G1
	jm = int32(*(*uint16)(unsafe.Add(a, uint32(jl+315856+bE))))
	dk = jm & 1023
	dl = 0
	bF = m.Env.PyUnicode_DecodeUTF8(m, aZ+b9, dk, dl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = bF
	if bF == dl {
		bG = bF
		goto C
	}
	if uint32(ca) < 25 {
		bG = bF
		goto C
	}
	m.Env.PyUnicode_InternInPlace(m, n+48)
	a = m.M
	jn = *(*int32)(unsafe.Add(a, uint32(n)+48))
	bG = jn
C:
	if bG != 0 {
		goto ba
	}
	dm = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dm {
		goto D
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dn
	if dn != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
D:
	o = 0
	p = 1
	goto b
a5:
	dh = ai + 2
	ji = m.G1
	di = ji + 316416 + ai
	dj = int32(*(*int8)(unsafe.Add(a, uint32(di))))
	b4 = dj & 255
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(di+1))))
	if dj <= -1 {
		goto bb
	}
	b5 = dh
	bB = a0
	b6 = b4
E:
	b7 = bB + 3
	if b7 == 0 {
		goto bc
	}
	base.MemoryCopy(m, aZ+aA, aZ+(aA-(b6+bB))+-3, b7)
bc:
	bC = b7 + aA
	bD = b5
	goto a6
bb:
	if !(base.I32_extend8_s(a0) < 0) {
		b5 = dh
		bB = a0 & 31
		b6 = a0<<2&384 + b4
		goto E
	}
	jj = m.G1
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(jj+316416+ai+2))))
	b5 = ai + 3
	bB = jk
	b6 = a0<<7&16256 + b4
	goto E
F:
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	o = iV
	p = iW
	goto b
a8:
	o6 = m.G1
	o7 = m.G6
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)))
	m.Env.PyErr_SetString(m, o8, o6+78537)
	a = m.M
	cQ = 0
	cR = 1
	iT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < iT {
		o = cQ
		p = cR
		goto b
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = iU
	if iU != 0 {
		o = cQ
		p = cR
		goto b
	}
	iV = cQ
	iW = cR
	goto F
bd:
	cb = do
	bH = -44
be:
	dq = m.G1
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(dq+316368+bH+44))))
	dr = jp & 63
	ds = m.Env.PyBytes_FromStringAndSize(m, aZ+cb, dr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dq+948516+bH+712))) = ds
	if ds != 0 {
		goto bf
	}
	cc = 0
	cd = 1
	dt = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dt {
		o = cc
		p = cd
		goto b
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = du
	if du == 0 {
		iV = cc
		iW = cd
		goto F
	}
	o = cc
	p = cd
	goto b
ba:
	jo = m.G1
	*(*int32)(unsafe.Add(a, uint32(jo+948516+bE+164))) = bG
	do = b9 + dk
	dp = ca + 1
	if dp != 126 {
		b9 = do
		bE = bE + 4
		ca = dp
		goto a9
	}
	goto bd
bg:
	dw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dw {
		goto G
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dx
	if dx != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
G:
	ce = 164
bh:
	dy = 0
	dz = 1
	jq = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(jq+948516+ce)))
	js = m.Env.PyObject_Hash(m, jr)
	a = m.M
	if js == -1 {
		o = dy
		p = dz
		goto b
	}
	dA = ce + 4
	if dA != 712 {
		ce = dA
		goto bh
	}
	jt = m.G1
	dB = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[77]))) = dB
	if dB == 0 {
		o = dy
		p = dz
		goto b
	}
	ju = m.G8
	*(*int32)(unsafe.Add(a, uint32(n))) = ju
	dC = 1
	a1 = m.Env.PyTuple_Pack(m, dC, n)
	a = m.M
	if a1 == 0 {
		goto bi
	}
	dD = m.G1
	dE = Fn4324(m, 0, dD+772192, a1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[78]))) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dF {
		cf = dE
		goto bj
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = dG
	if dG != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bk:
	jv = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[78])))
	cf = jw
bj:
	if cf != 0 {
		dH = cf
		goto H
	}
bi:
	jx = m.Env.PyErr_Occurred(m)
	a = m.M
	if jx == 0 {
		goto bl
	}
	o = 1
	p = dC
	goto b
bf:
	dv = bH + 4
	if dv != 0 {
		cb = cb + dr
		bH = dv
		goto be
	}
	goto bg
H:
	dI = m.G1
	dJ = 0
	dK = Fn4324(m, dH, dI+772280, dJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[79]))) = dK
	if dK == dJ {
		goto bm
	}
	dL = m.G1
	dM = 0
	dN = Fn4324(m, dM, dL+772300, dM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[80]))) = dN
	if dN != 0 {
		goto bn
	}
bm:
	jA = m.Env.PyErr_Occurred(m)
	a = m.M
	if jA != 0 {
		goto d
	}
bn:
	jB = m.Env.PyErr_Occurred(m)
	a = m.M
	if jB != 0 {
		goto d
	}
	jC = m.Env.PyErr_Occurred(m)
	a = m.M
	if jC != 0 {
		goto d
	}
	jD = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[81])))
	if jE == 0 {
		goto bo
	}
	cg = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[70])))
	jG = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[82])))
	jH = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[83])))
	jI = m.Env.PyObject_SetAttr(m, jF, jG, jH)
	a = m.M
	if jI < 0 {
		goto d
	}
bo:
	ch = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if ch == 0 {
		goto d
	}
	jJ = m.G1
	jK = m.Env.PyDict_GetItemString(m, ch, jJ+25678)
	a = m.M
	if jK != 0 {
		goto bp
	}
	dO = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[70])))
	jM = m.Env.PyDict_SetItemString(m, ch, dO+25678, jL)
	a = m.M
	if jM < 0 {
		goto d
	}
bp:
	jN = Fn4325(m)
	a = m.M
	if jN < 0 {
		goto d
	}
	dP = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = jO
	dQ = 1
	dR = m.Env.PyTuple_FromArray(m, n+48, dQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[84]))) = dR
	if dR != 0 {
		goto bq
	}
	o = 1
	p = dQ
	goto b
bl:
	jy = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[78])))
	dH = jz
	goto H
d:
	iS = 1
	o = iS
	p = iS
	goto b
bq:
	jP = Fn4326(m)
	a = m.M
	if jP < 0 {
		goto d
	}
	jQ = Fn4327(m)
	a = m.M
	if jQ < 0 {
		goto d
	}
	jR = Fn4328(m)
	a = m.M
	if jR < 0 {
		goto d
	}
	jS = Fn4329(m)
	a = m.M
	if jS < 0 {
		goto d
	}
	jT = Fn4330(m)
	a = m.M
	if jT < 0 {
		goto d
	}
	jU = Fn4331(m)
	a = m.M
	if jU < 0 {
		goto d
	}
	ci = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = jV
	jW = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(n)+52)) = jW
	bI = 0
	jX = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[87])))
	L = Fn4332(m, jX, n+48, 2, bI, bI)
	a = m.M
	if L == bI {
		goto d
	}
	dS = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[86])))
	bJ = 1
	dU = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[85])))
	aB = Fn4333(m, L, dU)
	a = m.M
	if aB == 0 {
		u = bJ
		v = L
		w = bI
		goto c
	}
	dV = 0
	jY = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[71])))
	j0 = m.Env.PyDict_SetItem(m, jZ, dU, aB)
	a = m.M
	if j0 < dV {
		y = aB
		z = bJ
		A = L
		B = dV
		goto e
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dW {
		goto I
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dX
	if dX != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
I:
	aC = Fn4333(m, L, dT)
	a = m.M
	if aC == 0 {
		bs = bJ
		bt = L
		goto i
	}
	dY = 0
	j1 = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[71])))
	j3 = m.Env.PyDict_SetItem(m, j2, dT, aC)
	a = m.M
	if j3 < dY {
		y = aC
		z = bJ
		A = L
		B = dY
		goto e
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dZ {
		goto J
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = d0
	if d0 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
J:
	d1 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < d1 {
		goto K
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = d2
	if d2 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
K:
	a2 = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = j4
	pj = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(n)+52)) = pj
	j5 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(n)+60)) = j5
	j6 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = j6
	cj = 0
	j7 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[92])))
	r = Fn4332(m, j7, n+48, 5, cj, cj)
	a = m.M
	if r != 0 {
		goto br
	}
	o = 1
	p = 2
	goto b
j:
	if ax == 0 {
		goto l
	}
	iM = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < iM {
		goto l
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = iN
	if iN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
l:
	if az == 0 {
		goto m
	}
	iO = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < iO {
		goto m
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = iP
	if iP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
m:
	bV = 1
	if ay == 0 {
		o = bV
		p = aw
		goto b
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < iQ {
		o = bV
		p = aw
		goto b
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = iR
	if iR != 0 {
		o = bV
		p = aw
		goto b
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	o = bV
	p = aw
	goto b
g:
	iK = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < iK {
		aw = R
		ax = S
		ay = T
		az = U
		goto j
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = iL
	if iL != 0 {
		aw = R
		ax = S
		ay = T
		az = U
		goto j
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	aw = R
	ax = S
	ay = T
	az = U
	goto j
k:
	if by == 0 {
		aw = bu
		ax = bv
		ay = bw
		az = bx
		goto j
	}
	R = bu
	S = bv
	T = bw
	U = bx
	V = by
	goto g
L:
	iI = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < iI {
		bu = bQ
		bv = bR
		bw = bS
		bx = bT
		by = bU
		goto k
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = iJ
	if iJ != 0 {
		bu = bQ
		bv = bR
		bw = bS
		bx = bT
		by = bU
		goto k
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	bu = bQ
	bv = bR
	bw = bS
	bx = bT
	by = bU
	goto k
a:
	iG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < iG {
		goto M
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = iH
	if iH != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
M:
	if g == 0 {
		bu = h
		bv = i
		bw = j
		bx = k
		by = l
		goto k
	}
	bP = g
	bQ = h
	bR = i
	bS = j
	bT = k
	bU = l
	goto L
c:
	bO = 0
	g = bO
	h = u
	e = v
	i = bO
	j = w
	k = bO
	l = bO
	goto a
N:
	iF = 0
	g = iA
	h = iB
	e = iC
	i = iF
	j = iD
	k = iE
	l = iF
	goto a
e:
	iA = y
	iB = z
	iC = A
	iD = B
	iE = 0
	goto N
i:
	u = bs
	v = bt
	w = 0
	goto c
br:
	a3 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[91])))
	d4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[90])))
	d5 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[93])))
	d6 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[89])))
	N = 2
	d7 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[88])))
	aD = Fn4333(m, r, d7)
	a = m.M
	if aD == 0 {
		u = N
		v = r
		w = cj
		goto c
	}
	d8 = 0
	j8 = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[71])))
	ka = m.Env.PyDict_SetItem(m, j9, d7, aD)
	a = m.M
	if ka < d8 {
		y = aD
		z = N
		A = r
		B = d8
		goto e
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < d9 {
		goto O
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ea
	if ea != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
O:
	aE = Fn4333(m, r, d6)
	a = m.M
	if aE == 0 {
		bs = N
		bt = r
		goto i
	}
	eb = 0
	kb = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[71])))
	kd = m.Env.PyDict_SetItem(m, kc, d6, aE)
	a = m.M
	if kd < eb {
		y = aE
		z = N
		A = r
		B = eb
		goto e
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ec {
		goto P
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ed
	if ed != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
P:
	aF = Fn4333(m, r, d5)
	a = m.M
	if aF == 0 {
		bs = N
		bt = r
		goto i
	}
	ee = 0
	ke = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[71])))
	kg = m.Env.PyDict_SetItem(m, kf, d5, aF)
	a = m.M
	if kg < ee {
		y = aF
		z = N
		A = r
		B = ee
		goto e
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ef {
		goto Q
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eg
	if eg != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
Q:
	aG = Fn4333(m, r, d4)
	a = m.M
	if aG == 0 {
		bs = N
		bt = r
		goto i
	}
	eh = 0
	kh = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[71])))
	kj = m.Env.PyDict_SetItem(m, ki, d4, aG)
	a = m.M
	if kj < eh {
		y = aG
		z = N
		A = r
		B = eh
		goto e
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ei {
		goto R
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ej
	if ej != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
R:
	aH = Fn4333(m, r, d3)
	a = m.M
	if aH == 0 {
		bs = N
		bt = r
		goto i
	}
	ek = 0
	kk = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[71])))
	km = m.Env.PyDict_SetItem(m, kl, d3, aH)
	a = m.M
	if km < ek {
		y = aH
		z = N
		A = r
		B = ek
		goto e
	}
	el = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < el {
		goto S
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = em
	if em != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
S:
	en = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < en {
		goto T
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eo
	if eo != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
T:
	ep = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = kn
	ck = 0
	eq = 1
	ko = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[95])))
	aj = Fn4332(m, ko, n+48, eq, ck, ck)
	a = m.M
	if aj == 0 {
		o = eq
		p = 10
		goto b
	}
	er = 10
	kp = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[94])))
	aI = Fn4333(m, aj, es)
	a = m.M
	if aI == 0 {
		u = er
		v = aj
		w = ck
		goto c
	}
	et = 0
	kq = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[71])))
	ks = m.Env.PyDict_SetItem(m, kr, es, aI)
	a = m.M
	if ks < et {
		y = aI
		z = er
		A = aj
		B = et
		goto e
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eu {
		goto U
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ev
	if ev != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
U:
	ew = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ew {
		goto V
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ex
	if ex != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
V:
	ey = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = kt
	cl = 0
	ez = 1
	ku = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[97])))
	ak = Fn4332(m, ku, n+48, ez, cl, cl)
	a = m.M
	if ak == 0 {
		o = ez
		p = 11
		goto b
	}
	eA = 11
	kv = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[96])))
	aJ = Fn4333(m, ak, eB)
	a = m.M
	if aJ == 0 {
		u = eA
		v = ak
		w = cl
		goto c
	}
	eC = 0
	kw = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[71])))
	ky = m.Env.PyDict_SetItem(m, kx, eB, aJ)
	a = m.M
	if ky < eC {
		y = aJ
		z = eA
		A = ak
		B = eC
		goto e
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eD {
		goto W
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eE
	if eE != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
W:
	eF = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eF {
		goto X
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eG
	if eG != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
X:
	eH = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = kz
	cm = 0
	eI = 1
	kA = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[99])))
	al = Fn4332(m, kA, n+48, eI, cm, cm)
	a = m.M
	if al == 0 {
		o = eI
		p = 12
		goto b
	}
	eJ = 12
	kB = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[98])))
	aK = Fn4333(m, al, eK)
	a = m.M
	if aK == 0 {
		u = eJ
		v = al
		w = cm
		goto c
	}
	eL = 0
	kC = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[71])))
	kE = m.Env.PyDict_SetItem(m, kD, eK, aK)
	a = m.M
	if kE < eL {
		y = aK
		z = eJ
		A = al
		B = eL
		goto e
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eM {
		goto Y
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eN
	if eN != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
Y:
	eO = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eO {
		goto Z
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eP
	if eP != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
Z:
	eQ = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = kF
	cn = 0
	eR = 1
	kG = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[99])))
	am = Fn4332(m, kG, n+48, eR, cn, cn)
	a = m.M
	if am == 0 {
		o = eR
		p = 13
		goto b
	}
	eS = 13
	kH = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[100])))
	aL = Fn4333(m, am, eT)
	a = m.M
	if aL == 0 {
		u = eS
		v = am
		w = cn
		goto c
	}
	eU = 0
	kI = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[71])))
	kK = m.Env.PyDict_SetItem(m, kJ, eT, aL)
	a = m.M
	if kK < eU {
		y = aL
		z = eS
		A = am
		B = eU
		goto e
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eV {
		goto aa
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eW
	if eW != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aa:
	eX = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eX {
		goto ab
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eY
	if eY != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ab:
	eZ = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = kL
	co = 0
	e0 = 1
	kM = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[99])))
	an = Fn4332(m, kM, n+48, e0, co, co)
	a = m.M
	if an == 0 {
		o = e0
		p = 14
		goto b
	}
	e1 = 14
	kN = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[101])))
	aM = Fn4333(m, an, e2)
	a = m.M
	if aM == 0 {
		u = e1
		v = an
		w = co
		goto c
	}
	e3 = 0
	kO = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[71])))
	kQ = m.Env.PyDict_SetItem(m, kP, e2, aM)
	a = m.M
	if kQ < e3 {
		y = aM
		z = e1
		A = an
		B = e3
		goto e
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < e4 {
		goto ac
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = e5
	if e5 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ac:
	e6 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < e6 {
		goto ad
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = e7
	if e7 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ad:
	e8 = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = kR
	cp = 0
	e9 = 1
	kS = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[99])))
	ao = Fn4332(m, kS, n+48, e9, cp, cp)
	a = m.M
	if ao == 0 {
		o = e9
		p = 15
		goto b
	}
	fa = 15
	kT = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[102])))
	aN = Fn4333(m, ao, fb)
	a = m.M
	if aN == 0 {
		u = fa
		v = ao
		w = cp
		goto c
	}
	fc = 0
	kU = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[71])))
	kW = m.Env.PyDict_SetItem(m, kV, fb, aN)
	a = m.M
	if kW < fc {
		y = aN
		z = fa
		A = ao
		B = fc
		goto e
	}
	fd = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fd {
		goto ae
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fe
	if fe != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ae:
	ff = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ff {
		goto af
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fg
	if fg != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
af:
	fh = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = kX
	cq = 0
	fi = 1
	kY = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[99])))
	ap = Fn4332(m, kY, n+48, fi, cq, cq)
	a = m.M
	if ap == 0 {
		o = fi
		p = 16
		goto b
	}
	fj = 16
	kZ = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[103])))
	aO = Fn4333(m, ap, fk)
	a = m.M
	if aO == 0 {
		u = fj
		v = ap
		w = cq
		goto c
	}
	fl = 0
	k0 = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[71])))
	k2 = m.Env.PyDict_SetItem(m, k1, fk, aO)
	a = m.M
	if k2 < fl {
		cM = aO
		cN = fj
		cO = ap
		cP = fl
		goto n
	}
	fm = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fm {
		goto ag
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fn
	if fn != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ag:
	fo = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fo {
		goto ah
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fp
	if fp != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ah:
	fq = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = k3
	cr = 0
	fr = 1
	k4 = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[99])))
	aq = Fn4332(m, k4, n+48, fr, cr, cr)
	a = m.M
	if aq != 0 {
		goto bs
	}
	o = fr
	p = 17
	goto b
n:
	iA = cM
	iB = cN
	iC = cO
	iD = 0
	iE = cP
	goto N
bs:
	fs = 17
	k5 = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[104])))
	aP = Fn4333(m, aq, ft)
	a = m.M
	if aP == 0 {
		u = fs
		v = aq
		w = cr
		goto c
	}
	fu = 0
	k6 = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[71])))
	k8 = m.Env.PyDict_SetItem(m, k7, ft, aP)
	a = m.M
	if k8 < fu {
		cM = aP
		cN = fs
		cO = aq
		cP = fu
		goto n
	}
	fv = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fv {
		goto ai
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fw
	if fw != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ai:
	fx = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fx {
		goto aj
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fy
	if fy != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aj:
	fz = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = k9
	cs = 0
	ct = 1
	la = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[99])))
	ar = Fn4332(m, la, n+48, ct, cs, cs)
	a = m.M
	if ar == 0 {
		o = ct
		p = 18
		goto b
	}
	fA = 18
	lb = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[105])))
	aQ = Fn4333(m, ar, lc)
	a = m.M
	if aQ == 0 {
		u = fA
		v = ar
		w = cs
		goto c
	}
	fB = 0
	fC = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[71])))
	le = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[106])))
	lf = m.Env.PyDict_SetItem(m, ld, le, aQ)
	a = m.M
	if lf < fB {
		cM = aQ
		cN = fA
		cO = ar
		cP = fB
		goto n
	}
	fD = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fD {
		goto ak
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fE
	if fE != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ak:
	fF = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fF {
		goto al
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fG
	if fG != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
al:
	lg = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[106])))
	aR = Fn4334(m, lh)
	a = m.M
	if aR == 0 {
		o = ct
		p = 21
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = aR
	cu = 0
	fH = 21
	s = m.Env.PyTuple_FromArray(m, n+48, int32(1))
	a = m.M
	if s == cu {
		u = fH
		v = aR
		w = cu
		goto c
	}
	fI = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fI {
		goto am
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fJ
	if fJ != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
am:
	fK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fK {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = fK + 1
bt:
	c = Fn4335(m, s)
	a = m.M
	if c == 0 {
		cv = 0
		g = s
		h = fH
		e = s
		i = cv
		j = cu
		k = cv
		l = cv
		goto a
	}
	fL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fL {
		goto an
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fM
	if fM != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
an:
	d = Fn4336(m, c)
	a = m.M
	if d == 0 {
		cw = 0
		bP = s
		bQ = 21
		bR = cw
		bS = cw
		bT = cw
		bU = c
		goto L
	}
	C = 21
	cx = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[105])))
	li = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[107])))
	lj = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[108])))
	b = Fn4337(m, d, c, fN, fN, li, lj)
	a = m.M
	if b == 0 {
		cy = 0
		g = s
		h = C
		e = d
		i = cy
		j = cy
		k = cy
		l = c
		goto a
	}
	if c == s {
		goto bu
	}
	fO = 0
	lk = m.G1
	ll = m.Env.PyDict_SetItemString(m, b, lk+89379, s)
	a = m.M
	if !(fO <= ll) {
		g = s
		h = C
		e = d
		i = b
		j = fO
		k = 0
		l = c
		goto a
	}
bu:
	fP = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fP {
		goto ao
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fQ
	if fQ != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ao:
	cz = 0
	f = m.Env.PyList_New(m, cz)
	a = m.M
	if f == 0 {
		fR = 0
		g = fR
		h = C
		e = d
		i = b
		j = cz
		k = fR
		l = c
		goto a
	}
	t = m.Env.PyDict_New(m)
	a = m.M
	if t == 0 {
		g = f
		h = C
		e = d
		i = b
		j = cz
		k = 0
		l = c
		goto a
	}
	fS = 0
	fT = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[109])))
	ln = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[110])))
	lo = m.Env.PyDict_SetItem(m, t, lm, ln)
	a = m.M
	if lo < fS {
		g = f
		h = C
		e = d
		i = b
		j = fS
		k = t
		l = c
		goto a
	}
	fU = 0
	fV = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[111])))
	lq = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[112])))
	lr = m.Env.PyDict_SetItem(m, t, lp, lq)
	a = m.M
	if lr < fU {
		g = f
		h = C
		e = d
		i = b
		j = fU
		k = t
		l = c
		goto a
	}
	fW = 0
	fX = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[113])))
	lt = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[114])))
	lu = m.Env.PyDict_SetItem(m, t, ls, lt)
	a = m.M
	if lu < fW {
		g = f
		h = C
		e = d
		i = b
		j = fW
		k = t
		l = c
		goto a
	}
	fY = 0
	fZ = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[115])))
	lw = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[116])))
	lx = m.Env.PyDict_SetItem(m, t, lv, lw)
	a = m.M
	if lx < fY {
		g = f
		h = C
		e = d
		i = b
		j = fY
		k = t
		l = c
		goto a
	}
	f0 = 0
	f1 = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[117])))
	lz = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[118])))
	lA = m.Env.PyDict_SetItem(m, t, ly, lz)
	a = m.M
	if lA < f0 {
		g = f
		h = C
		e = d
		i = b
		j = f0
		k = t
		l = c
		goto a
	}
	lB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lC = m.G9
	lD = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[119])))
	if lB != lC {
		goto bv
	}
	lE = m.Env.PyDict_SetItem(m, b, f2, t)
	a = m.M
	f3 = lE
bw:
	f4 = 0
	if f3 < f4 {
		g = f
		h = C
		e = d
		i = b
		j = f4
		k = t
		l = c
		goto a
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < f5 {
		goto ap
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = f6
	if f6 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ap:
	G = m.Env.PyDict_New(m)
	a = m.M
	if G != 0 {
		goto bx
	}
	f7 = 0
	g = f
	h = 66
	e = d
	i = b
	j = f7
	k = f7
	l = c
	goto a
bv:
	lF = m.Env.PyObject_SetItem(m, b, f2, t)
	a = m.M
	f3 = lF
	goto bw
bx:
	f8 = 0
	f9 = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[120])))
	lH = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[121])))
	lI = m.Env.PyDict_SetItem(m, G, lG, lH)
	a = m.M
	if !(f8 <= lI) {
		g = f
		h = 66
		e = d
		i = b
		j = f8
		k = G
		l = c
		goto a
	}
	cA = 0
	ga = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[122])))
	lK = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[123])))
	lL = m.Env.PyDict_SetItem(m, G, lJ, lK)
	a = m.M
	if !(cA <= lL) {
		g = f
		h = 66
		e = d
		i = b
		j = cA
		k = G
		l = c
		goto a
	}
	a4 = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[124])))
	lN = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[107])))
	lO = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[71])))
	lP = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[125])))
	O = Fn4338(m, a4+772016, 8, lM, lN, lO, lP)
	a = m.M
	if O == 0 {
		g = f
		h = 66
		e = d
		i = b
		j = cA
		k = G
		l = c
		goto a
	}
	lQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	lR = m.Env.PyList_Append(m, f, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+76)) = G
	a5 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a5 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = a5 + 1
	if a5 == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = a5
	if a5 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
o:
	lS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lT = m.G9
	lU = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[126])))
	if lS != lT {
		goto by
	}
	lV = m.Env.PyDict_SetItem(m, b, gb, O)
	a = m.M
	gc = lV
bz:
	gd = 0
	if gd <= gc {
		goto bA
	}
	g = f
	h = 66
	e = d
	i = b
	j = O
	k = gd
	l = c
	goto a
by:
	lW = m.Env.PyObject_SetItem(m, b, gb, O)
	a = m.M
	gc = lW
	goto bz
bA:
	ge = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ge {
		goto aq
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gf
	if gf != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aq:
	H = m.Env.PyDict_New(m)
	a = m.M
	if H == 0 {
		gg = 0
		g = f
		h = 86
		e = d
		i = b
		j = gg
		k = gg
		l = c
		goto a
	}
	gh = 0
	gi = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[113])))
	lY = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[127])))
	lZ = m.Env.PyDict_SetItem(m, H, lX, lY)
	a = m.M
	if !(gh <= lZ) {
		g = f
		h = 86
		e = d
		i = b
		j = H
		k = gh
		l = c
		goto a
	}
	cB = 0
	gj = m.G1
	l1 = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[122])))
	l2 = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[128])))
	l3 = m.Env.PyDict_SetItem(m, H, l1, l2)
	a = m.M
	if !(cB <= l3) {
		g = f
		h = 86
		e = d
		i = b
		j = H
		k = cB
		l = c
		goto a
	}
	a6 = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[129])))
	l5 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[107])))
	l6 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[71])))
	l7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[130])))
	I = Fn4338(m, a6+772032, 8, l4, l5, l6, l7)
	a = m.M
	if I == 0 {
		g = f
		h = 86
		e = d
		i = b
		j = H
		k = cB
		l = c
		goto a
	}
	l8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	l9 = m.Env.PyList_Append(m, f, I)
	a = m.M
	ma = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(I)+64)) = cC
	gk = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < gk {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = gk + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(I)+76)) = H
	a7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a7 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a7 + 1
	if a7 == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a7
	if a7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
p:
	mb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mc = m.G9
	md = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[131])))
	if mb != mc {
		goto bC
	}
	me = m.Env.PyDict_SetItem(m, b, gl, I)
	a = m.M
	gm = me
bD:
	gn = 0
	if gn <= gm {
		goto bE
	}
	g = f
	h = 86
	e = d
	i = b
	j = gn
	k = I
	l = c
	goto a
bC:
	mf = m.Env.PyObject_SetItem(m, b, gl, I)
	a = m.M
	gm = mf
	goto bD
bE:
	gp = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gp {
		goto ar
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gq
	if gq != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ar:
	J = m.Env.PyDict_New(m)
	a = m.M
	if J == 0 {
		gr = 0
		g = f
		h = 104
		e = d
		i = b
		j = gr
		k = gr
		l = c
		goto a
	}
	gs = 0
	gt = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[132])))
	mh = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[133])))
	mi = m.Env.PyDict_SetItem(m, J, mg, mh)
	a = m.M
	if !(gs <= mi) {
		g = f
		h = 104
		e = d
		i = b
		j = gs
		k = J
		l = c
		goto a
	}
	cD = 0
	gu = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[122])))
	mk = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[123])))
	ml = m.Env.PyDict_SetItem(m, J, mj, mk)
	a = m.M
	if !(cD <= ml) {
		g = f
		h = 104
		e = d
		i = b
		j = cD
		k = J
		l = c
		goto a
	}
	a8 = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[134])))
	mn = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[107])))
	mo = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[71])))
	mp = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[135])))
	P = Fn4338(m, a8+772048, 8, mm, mn, mo, mp)
	a = m.M
	if P == 0 {
		g = f
		h = 104
		e = d
		i = b
		j = cD
		k = J
		l = c
		goto a
	}
	mq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	mr = m.Env.PyList_Append(m, f, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+76)) = J
	a9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a9 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = a9 + 1
	if a9 == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = a9
	if a9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
q:
	ms = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mt = m.G9
	mu = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[136])))
	if ms != mt {
		goto bF
	}
	mv = m.Env.PyDict_SetItem(m, b, gv, P)
	a = m.M
	gw = mv
bG:
	gx = 0
	if gx <= gw {
		goto bH
	}
	g = f
	h = 104
	e = d
	i = b
	j = P
	k = gx
	l = c
	goto a
bF:
	mw = m.Env.PyObject_SetItem(m, b, gv, P)
	a = m.M
	gw = mw
	goto bG
bH:
	gy = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gy {
		goto as
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gz
	if gz != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
as:
	W = m.Env.PyDict_New(m)
	a = m.M
	if W == 0 {
		gA = 0
		g = f
		h = 124
		e = d
		i = b
		j = gA
		k = gA
		l = c
		goto a
	}
	cE = 0
	gB = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[122])))
	my = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[123])))
	mz = m.Env.PyDict_SetItem(m, W, mx, my)
	a = m.M
	if !(cE <= mz) {
		g = f
		h = 124
		e = d
		i = b
		j = W
		k = cE
		l = c
		goto a
	}
	ba = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[137])))
	mB = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[107])))
	mC = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[71])))
	mD = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[138])))
	Q = Fn4338(m, ba+772064, 8, mA, mB, mC, mD)
	a = m.M
	if Q == 0 {
		g = f
		h = 124
		e = d
		i = b
		j = W
		k = cE
		l = c
		goto a
	}
	mE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	mF = m.Env.PyList_Append(m, f, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+76)) = W
	bb = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bb {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bb + 1
	if bb == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bb
	if bb != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
r:
	mG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mH = m.G9
	mI = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[139])))
	if mG != mH {
		goto bI
	}
	mJ = m.Env.PyDict_SetItem(m, b, gC, Q)
	a = m.M
	gD = mJ
bJ:
	gE = 0
	if gE <= gD {
		goto bK
	}
	g = f
	h = 124
	e = d
	i = b
	j = gE
	k = Q
	l = c
	goto a
bI:
	mK = m.Env.PyObject_SetItem(m, b, gC, Q)
	a = m.M
	gD = mK
	goto bJ
bK:
	gF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gF {
		goto at
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gG
	if gG != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
at:
	D = m.Env.PyDict_New(m)
	a = m.M
	if D == 0 {
		gH = 0
		g = f
		h = 132
		e = d
		i = b
		j = gH
		k = gH
		l = c
		goto a
	}
	gI = 0
	gJ = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[140])))
	mM = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[89])))
	mN = m.Env.PyDict_SetItem(m, D, mL, mM)
	a = m.M
	if !(gI <= mN) {
		g = f
		h = 132
		e = d
		i = b
		j = gI
		k = D
		l = c
		goto a
	}
	gK = 0
	gL = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[141])))
	mP = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[89])))
	mQ = m.Env.PyDict_SetItem(m, D, mO, mP)
	a = m.M
	if !(gK <= mQ) {
		g = f
		h = 132
		e = d
		i = b
		j = gK
		k = D
		l = c
		goto a
	}
	gM = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[122])))
	mS = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[142])))
	mT = m.Env.PyDict_SetItem(m, D, mR, mS)
	a = m.M
	if mT < 0 {
		goto au
	}
	bc = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[143])))
	mV = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[107])))
	mW = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[71])))
	mX = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[144])))
	ad = Fn4338(m, bc+772080, 2, mU, mV, mW, mX)
	a = m.M
	if ad == 0 {
		goto au
	}
	mY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+76)) = D
	bd = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bd {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bd + 1
	if bd == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bd
	if bd != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
s:
	as = Fn4339(m, ad)
	a = m.M
	if as != 0 {
		goto bL
	}
	g = f
	h = 132
	e = d
	i = b
	j = ad
	k = 0
	l = c
	goto a
au:
	g = f
	h = 132
	e = d
	i = b
	j = 0
	k = D
	l = c
	goto a
bL:
	gN = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gN {
		goto av
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gO
	if gO != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
av:
	mZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m0 = m.G9
	m1 = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[145])))
	if mZ != m0 {
		goto bM
	}
	m2 = m.Env.PyDict_SetItem(m, b, gP, as)
	a = m.M
	gQ = m2
bN:
	gR = 0
	if gR <= gQ {
		goto bO
	}
	g = f
	h = 132
	e = d
	i = b
	j = gR
	k = as
	l = c
	goto a
bM:
	m3 = m.Env.PyObject_SetItem(m, b, gP, as)
	a = m.M
	gQ = m3
	goto bN
bO:
	gS = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gS {
		goto aw
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gT
	if gT != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aw:
	E = m.Env.PyDict_New(m)
	a = m.M
	if E == 0 {
		gU = 0
		g = f
		h = 138
		e = d
		i = b
		j = gU
		k = gU
		l = c
		goto a
	}
	gV = 0
	gW = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[146])))
	m5 = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[147])))
	m6 = m.Env.PyDict_SetItem(m, E, m4, m5)
	a = m.M
	if !(gV <= m6) {
		g = f
		h = 138
		e = d
		i = b
		j = gV
		k = E
		l = c
		goto a
	}
	gX = 0
	gY = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[148])))
	m8 = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[96])))
	m9 = m.Env.PyDict_SetItem(m, E, m7, m8)
	a = m.M
	if !(gX <= m9) {
		g = f
		h = 138
		e = d
		i = b
		j = gX
		k = E
		l = c
		goto a
	}
	gZ = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[122])))
	nb = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[149])))
	nc = m.Env.PyDict_SetItem(m, E, na, nb)
	a = m.M
	if nc < 0 {
		goto ax
	}
	be = m.G1
	nd = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[150])))
	ne = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[107])))
	nf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[71])))
	ng = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[151])))
	ae = Fn4338(m, be+772096, 2, nd, ne, nf, ng)
	a = m.M
	if ae == 0 {
		goto ax
	}
	nh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+76)) = E
	bf = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bf {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bf + 1
	if bf == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bf
	if bf != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
t:
	at = Fn4339(m, ae)
	a = m.M
	if at != 0 {
		goto bP
	}
	g = f
	h = 138
	e = d
	i = b
	j = ae
	k = 0
	l = c
	goto a
ax:
	g = f
	h = 138
	e = d
	i = b
	j = 0
	k = E
	l = c
	goto a
bP:
	g0 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < g0 {
		goto ay
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = g1
	if g1 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ay:
	ni = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nj = m.G9
	nk = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[152])))
	if ni != nj {
		goto bQ
	}
	nl = m.Env.PyDict_SetItem(m, b, g2, at)
	a = m.M
	g3 = nl
bR:
	g4 = 0
	if g4 <= g3 {
		goto bS
	}
	g = f
	h = 138
	e = d
	i = b
	j = g4
	k = at
	l = c
	goto a
bQ:
	nm = m.Env.PyObject_SetItem(m, b, g2, at)
	a = m.M
	g3 = nm
	goto bR
bS:
	g5 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < g5 {
		goto az
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = g6
	if g6 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
az:
	F = m.Env.PyDict_New(m)
	a = m.M
	if F == 0 {
		g7 = 0
		g = f
		h = 149
		e = d
		i = b
		j = g7
		k = g7
		l = c
		goto a
	}
	g8 = 0
	g9 = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[153])))
	no = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[154])))
	np = m.Env.PyDict_SetItem(m, F, nn, no)
	a = m.M
	if !(g8 <= np) {
		g = f
		h = 149
		e = d
		i = b
		j = g8
		k = F
		l = c
		goto a
	}
	ha = 0
	hb = m.G1
	nq = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[148])))
	nr = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[155])))
	ns = m.Env.PyDict_SetItem(m, F, nq, nr)
	a = m.M
	if !(ha <= ns) {
		g = f
		h = 149
		e = d
		i = b
		j = ha
		k = F
		l = c
		goto a
	}
	hc = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[122])))
	nu = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[147])))
	nv = m.Env.PyDict_SetItem(m, F, nt, nu)
	a = m.M
	if nv < 0 {
		goto aA
	}
	bg = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[156])))
	nx = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[107])))
	ny = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[71])))
	nz = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[157])))
	af = Fn4338(m, bg+772112, 2, nw, nx, ny, nz)
	a = m.M
	if af == 0 {
		goto aA
	}
	nA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+76)) = F
	bh = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bh {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bh + 1
	if bh == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bh
	if bh != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
u:
	au = Fn4339(m, af)
	a = m.M
	if au != 0 {
		goto bT
	}
	g = f
	h = 149
	e = d
	i = b
	j = af
	k = 0
	l = c
	goto a
aA:
	g = f
	h = 149
	e = d
	i = b
	j = 0
	k = F
	l = c
	goto a
bT:
	hd = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hd {
		goto aB
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = he
	if he != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aB:
	nB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nC = m.G9
	nD = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[158])))
	if nB != nC {
		goto bU
	}
	nE = m.Env.PyDict_SetItem(m, b, hf, au)
	a = m.M
	hg = nE
bV:
	hh = 0
	if hh <= hg {
		goto bW
	}
	g = f
	h = 149
	e = d
	i = b
	j = hh
	k = au
	l = c
	goto a
bU:
	nF = m.Env.PyObject_SetItem(m, b, hf, au)
	a = m.M
	hg = nF
	goto bV
bW:
	hi = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hi {
		goto aC
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hj
	if hj != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aC:
	nG = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[105])))
	ag = Fn4340(m, d, nH, c, b)
	a = m.M
	if ag == 0 {
		hk = 0
		g = f
		h = C
		e = d
		i = b
		j = hk
		k = hk
		l = c
		goto a
	}
	nI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	Fn4341(m, f, ag)
	a = m.M
	hl = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hl {
		goto aD
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hm
	if hm != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aD:
	hn = 0
	ho = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[71])))
	nK = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[105])))
	nL = m.Env.PyDict_SetItem(m, nJ, nK, ag)
	a = m.M
	if !(hn <= nL) {
		g = 0
		h = C
		e = d
		i = b
		j = hn
		k = ag
		l = c
		goto a
	}
	hp = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hp {
		goto aE
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hq
	if hq != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aE:
	hr = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < hr {
		goto aF
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = hs
	if hs != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
aF:
	ht = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ht {
		goto aG
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hu
	if hu != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aG:
	hv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hv {
		goto aH
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hw
	if hw != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aH:
	aS = 1
	hx = 0
	bK = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[74])))
	hy = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[159])))
	nN = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[107])))
	nO = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[160])))
	q = Fn4337(m, hx, nM, hy, hy, nN, nO)
	a = m.M
	if q == 0 {
		o = aS
		p = 158
		goto b
	}
	X = m.Env.PyDict_New(m)
	a = m.M
	if X != 0 {
		goto bX
	}
	bL = 166
	bM = hx
	bN = q
v:
	iz = 0
	R = bL
	S = iz
	T = bM
	U = iz
	V = bN
	goto g
bX:
	hz = 0
	hA = 166
	hB = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[161])))
	nQ = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[89])))
	nR = m.Env.PyDict_SetItem(m, X, nP, nQ)
	a = m.M
	if nR < hz {
		aW = hA
		aX = X
		aY = hz
		goto h
	}
	cF = 0
	bi = m.G1
	nS = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[162])))
	nT = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[107])))
	nU = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[71])))
	nV = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[163])))
	Y = Fn4338(m, bi+772128, cF, nS, nT, nU, nV)
	a = m.M
	if Y == cF {
		aW = hA
		aX = X
		aY = cF
		goto h
	}
	nW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+76)) = X
	bj = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bj {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bj + 1
	if bj == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bj
	if bj != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
w:
	nX = *(*int32)(unsafe.Add(a, uint32(q)+4))
	nY = m.G9
	nZ = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[164])))
	if nX != nY {
		goto bY
	}
	n0 = m.Env.PyDict_SetItem(m, q, hC, Y)
	a = m.M
	hD = n0
bZ:
	hE = 0
	if hE <= hD {
		goto b0
	}
	R = 166
	S = Y
	T = hE
	U = 0
	V = q
	goto g
h:
	cL = 0
	g = cL
	h = aW
	e = aX
	i = cL
	j = aY
	k = cL
	l = q
	goto a
bY:
	n1 = m.Env.PyObject_SetItem(m, q, hC, Y)
	a = m.M
	hD = n1
	goto bZ
b0:
	hF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hF {
		goto aI
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hG
	if hG != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aI:
	cG = 169
	Z = m.Env.PyDict_New(m)
	a = m.M
	if Z == 0 {
		iy = cG
		goto aJ
	}
	hH = 0
	hI = m.G1
	n2 = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[122])))
	n3 = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[165])))
	n4 = m.Env.PyDict_SetItem(m, Z, n2, n3)
	a = m.M
	if hH <= n4 {
		goto b1
	}
	R = cG
	S = Z
	T = 0
	U = hH
	V = q
	goto g
aJ:
	bL = iy
	bM = 0
	bN = q
	goto v
b1:
	hJ = 0
	bk = m.G1
	n5 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[166])))
	n6 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[107])))
	n7 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[71])))
	n8 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[167])))
	aa = Fn4338(m, bk+772144, hJ, n5, n6, n7, n8)
	a = m.M
	if aa == 0 {
		R = cG
		S = Z
		T = 0
		U = hJ
		V = q
		goto g
	}
	n9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+76)) = Z
	bl = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bl {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bl + 1
	if bl == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bl
	if bl != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
x:
	oa = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ob = m.G9
	oc = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[168])))
	if oa != ob {
		goto b2
	}
	od = m.Env.PyDict_SetItem(m, q, hK, aa)
	a = m.M
	hL = od
b3:
	hM = 0
	if hM <= hL {
		goto b4
	}
	aW = 169
	aX = aa
	aY = hM
	goto h
b2:
	oe = m.Env.PyObject_SetItem(m, q, hK, aa)
	a = m.M
	hL = oe
	goto b3
b4:
	hN = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hN {
		goto aK
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hO
	if hO != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aK:
	K = m.Env.PyDict_New(m)
	a = m.M
	if K == 0 {
		bL = 172
		bM = 0
		bN = q
		goto v
	}
	hP = 0
	cH = 172
	hQ = m.G1
	of = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[169])))
	og = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[170])))
	oh = m.Env.PyDict_SetItem(m, K, of, og)
	a = m.M
	if oh < hP {
		aW = cH
		aX = K
		aY = hP
		goto h
	}
	hR = 0
	hS = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[122])))
	oj = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[165])))
	ok = m.Env.PyDict_SetItem(m, K, oi, oj)
	a = m.M
	if ok < hR {
		aW = cH
		aX = K
		aY = hR
		goto h
	}
	cI = 0
	bm = m.G1
	ol = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[171])))
	om = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[107])))
	on = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[71])))
	oo = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[172])))
	ab = Fn4338(m, bm+772160, cI, ol, om, on, oo)
	a = m.M
	if ab == cI {
		aW = cH
		aX = K
		aY = cI
		goto h
	}
	op = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+76)) = K
	bn = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bn {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bn + 1
	if bn == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bn
	if bn != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
y:
	oq = *(*int32)(unsafe.Add(a, uint32(q)+4))
	or = m.G9
	os = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[173])))
	if oq != or {
		goto b5
	}
	ot = m.Env.PyDict_SetItem(m, q, hT, ab)
	a = m.M
	hU = ot
b6:
	hV = 0
	if hV <= hU {
		goto b7
	}
	R = 172
	S = ab
	T = hV
	U = 0
	V = q
	goto g
b5:
	ou = m.Env.PyObject_SetItem(m, q, hT, ab)
	a = m.M
	hU = ou
	goto b6
b7:
	hW = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < hW {
		goto aL
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = hX
	if hX != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aL:
	hY = m.G1
	ov = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[74])))
	ow = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[159])))
	hZ = 158
	ox = m.G8
	av = Fn4340(m, ox, ow, ov, q)
	a = m.M
	if av == 0 {
		iy = hZ
		goto aJ
	}
	oy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	h0 = 0
	h1 = m.G1
	oz = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[71])))
	oA = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[159])))
	oB = m.Env.PyDict_SetItem(m, oz, oA, av)
	a = m.M
	if !(h0 <= oB) {
		R = hZ
		S = av
		T = 0
		U = h0
		V = q
		goto g
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < h2 {
		goto aM
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = h3
	if h3 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aM:
	h4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < h4 {
		goto aN
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = h5
	if h5 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aN:
	h6 = 176
	oC = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[90])))
	bo = Fn4334(m, oD)
	a = m.M
	if bo == 0 {
		o = aS
		p = h6
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = 0
	oE = m.G1
	oF = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(n)+52)) = oF
	aT = Fn4342(m, bo, n+52, -2147483647)
	a = m.M
	h7 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < h7 {
		goto aO
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = h8
	if h8 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
aO:
	if aT == 0 {
		o = aS
		p = h6
		goto b
	}
	h9 = 0
	ia = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[71])))
	oH = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[174])))
	oI = m.Env.PyDict_SetItem(m, oG, oH, aT)
	a = m.M
	if !(h9 <= oI) {
		bL = 176
		bM = h9
		bN = aT
		goto v
	}
	ib = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ib {
		goto aP
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ic
	if ic != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aP:
	ac = m.Env.PyDict_New(m)
	a = m.M
	if ac == 0 {
		o = aS
		p = 179
		goto b
	}
	id = 0
	ie = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[161])))
	oK = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[174])))
	oL = m.Env.PyDict_SetItem(m, ac, oJ, oK)
	a = m.M
	if oL < id {
		cK = id
		goto z
	}
	ig = 0
	ih = m.G1
	oM = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[122])))
	oN = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[174])))
	oO = m.Env.PyDict_SetItem(m, ac, oM, oN)
	a = m.M
	if oO < ig {
		cK = ig
		goto z
	}
	cJ = 0
	bp = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[175])))
	oQ = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[107])))
	oR = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[71])))
	oS = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[176])))
	ah = Fn4338(m, bp+772176, cJ, oP, oQ, oR, oS)
	a = m.M
	if ah == cJ {
		cK = cJ
		goto z
	}
	oT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+76)) = ac
	bq = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bq {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bq + 1
	if bq == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bq
	if bq != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
A:
	ii = 0
	ij = m.G1
	oU = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[71])))
	oV = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[175])))
	oW = m.Env.PyDict_SetItem(m, oU, oV, ah)
	a = m.M
	if ii <= oW {
		goto b8
	}
	u = 179
	v = ah
	w = ii
	goto c
z:
	ix = 0
	R = 179
	S = ix
	T = ix
	U = cK
	V = ac
	goto g
b8:
	ik = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ik {
		goto aQ
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = il
	if il != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aQ:
	im = 191
	oX = m.G1
	oY = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[175])))
	br = Fn4334(m, oY)
	a = m.M
	if br == 0 {
		o = aS
		p = im
		goto b
	}
	oZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(n)+52)) = oZ
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = 0
	aU = Fn4342(m, br, n+52, -2147483647)
	a = m.M
	in = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < in {
		goto aR
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = io
	if io != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aR:
	if aU == 0 {
		o = aS
		p = im
		goto b
	}
	ip = 0
	iq = m.G1
	o0 = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[71])))
	o1 = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[177])))
	o2 = m.Env.PyDict_SetItem(m, o0, o1, aU)
	a = m.M
	if !(ip <= o2) {
		u = 191
		v = aU
		w = ip
		goto c
	}
	ir = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ir {
		goto aS
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = is
	if is != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aS:
	aV = m.Env.PyDict_New(m)
	a = m.M
	if aV == 0 {
		goto d
	}
	it = 0
	iu = m.G1
	o3 = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[71])))
	o4 = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[178])))
	o5 = m.Env.PyDict_SetItem(m, o3, o4, aV)
	a = m.M
	if !(it <= o5) {
		u = 1
		v = aV
		w = it
		goto c
	}
	iv = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < iv {
		goto f
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = iw
	if iw != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	goto f
aX:
	pd = m.Env.PyErr_Occurred(m)
	a = m.M
	if pd != 0 {
		goto f
	}
	pe = m.G1
	pf = m.G3
	pg = *(*int32)(unsafe.Add(a, uint32(pf)))
	m.Env.PyErr_SetString(m, pg, pe+25673)
	a = m.M
	goto f
aZ:
	i1 = 0
	goto a0
}
func Fn4466(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, bi, b, ac, w, ad, K, ae, L, af, N, ag, bj, bk, O, ah int32
	var P, ai, Q, aj, x, bl, bm, bn, bo, bp, ak, al, R, S, bq, T int32
	var U, h, i, br, bs, bt, bu, am, an, y, bv, V, bw, l, ao, ap int32
	var bx, by, bz, aq, e, ar, z, as, f, W, bA, at, bB, bC, bD, bE int32
	var bF, bG, bH, bI, bJ, bK, bL, bM, n, g, bN, bO, o, A, au, bP int32
	var bQ, p, av, aw, ax, ay, az, aA, aB, aC, bR, X, bS, q, aD, aE int32
	var bT, bU, bV, aF, aG, aH, aI, aJ, d, aK, bW, Y, bX, r, aL, aM int32
	var bY, bZ, b0, aN, j, b1, b2, Z, aa, aO, aP, aQ, aR, s, k, aS int32
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, B, C, c, a4, t int32
	var D, a5, a6, E, a7, a8, F, a9, ba, u, G, b3, b4, b5, H, bb int32
	var bc, I, bd, be, J, bf, bg, bh, v int32
	var b6, b7 int64
	_, _ = bn, b5
	ab = 0
	bi = m.G0
	b = bi - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ac = m.G1
	b6 = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b7
	if l3 == ab {
		goto o
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto c
	}
	if w == 0 {
		goto o
	}
	ad = l1 + l2<<2
	switch l2 {
	case 0:
		goto E
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 64291
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 29282
	bl = m.G16
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, x+107279, b)
	a = m.M
d:
	I = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if I == 0 {
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bd {
		goto h
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = be
	if be != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
h:
	J = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if J == 0 {
		goto i
	}
	bf = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bf {
		goto i
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bg
	if bg != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	bh = m.G1
	Fn4343(m, bh+64257, 132, bh+2051)
	a = m.M
	v = 0
e:
	m.G0 = b + 96
	return v
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if H == 0 {
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bb {
		goto d
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bc
	if bc != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 64291
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 29282
	b3 = m.G16
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, G+107279, b+32)
	a = m.M
	goto c
H:
	u = i + 2
	goto b
I:
	u = i + 3
	goto b
J:
	u = l2 + S
	goto b
f:
	an = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bv = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[71])))
	V = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[106])))
	bw = *(*int32)(unsafe.Add(a, uint32(V)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bv, V, bw)
	a = m.M
	if l == 0 {
		goto K
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ao {
		e = l
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ao + 1
	e = l
r:
	ar = m.Env.PyObject_IsInstance(m, y, e)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if ar == -1 {
		goto L
	}
	if 1073741823 < z {
		goto s
	}
	as = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	if ar != 0 {
		goto M
	}
	f = *(*int32)(unsafe.Add(a, uint32(y)+4))
	W = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bA = m.G33
	if W != bA {
		goto N
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		g = f
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = at + 1
	bB = *(*int32)(unsafe.Add(a, uint32(y)+4))
	n = bB
j:
	if n != 0 {
		g = n
		goto t
	}
	c = 135
a:
	a4 = m.G1
	Fn4343(m, a4+64257, c, a4+2051)
	a = m.M
	t = 0
O:
	D = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if D == 0 {
		goto k
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a5 {
		goto k
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a6
	if a6 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
k:
	E = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if E == 0 {
		goto l
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a7 {
		goto l
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a8
	if a8 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if F == 0 {
		v = t
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a9 {
		v = t
		goto e
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ba
	if ba != 0 {
		v = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	v = t
	goto e
u:
	ak = 3
	al = l2 & ak
	if al == ak {
		U = l2
		goto P
	}
	R = b + 80 + l2<<2
	S = 0
Q:
	bq = *(*int32)(unsafe.Add(a, uint32(R)))
	if bq == 0 {
		goto J
	}
	T = S + 1
	if al^T != 3 {
		R = R + 4
		S = T
		goto Q
	}
	U = l2 + T
P:
	if uint32(l2) < 3 {
		goto f
	}
	h = b + 80 + U<<2
	i = U
R:
	br = *(*int32)(unsafe.Add(a, uint32(h)))
	if br == 0 {
		u = i
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if bs != 0 {
		goto S
	}
	u = i + 1
	goto b
E:
	bo = m.G1
	bp = Fn4449(m, l3, ad, b+64, b+80, l2, w, bo+64291)
	a = m.M
	if bp < 0 {
		goto c
	}
	goto u
o:
	if l2 != 3 {
		goto G
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ah {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ah + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ai {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ai + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aj {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aj + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	goto f
p:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ag {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ag + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	bj = m.G1
	bk = Fn4449(m, l3, ad, b+64, b+80, l2, w, bj+64291)
	a = m.M
	if bk < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto u
q:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < af {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = af + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	goto p
F:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ae {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ae + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	goto q
S:
	bt = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if bt == 0 {
		goto H
	}
	bu = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if bu == 0 {
		goto I
	}
	am = i + 4
	if am != 3 {
		h = h + 16
		i = am
		goto R
	}
	goto f
K:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto v
	}
	bx = m.G20
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_GivenExceptionMatches(m, ap, by)
	a = m.M
	if bz != 0 {
		goto Z
	}
	c = 134
	goto a
v:
	aq = Fn4346(m, V)
	a = m.M
	if aq != 0 {
		e = aq
		goto r
	}
	c = 134
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
g:
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	c = C
	goto a
m:
	aK = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[71])))
	Y = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[105])))
	bX = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bW, Y, bX)
	a = m.M
	if r == 0 {
		goto aa
	}
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aL {
		j = r
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aL + 1
	j = r
w:
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b2 = m.G32
	if b1 == b2 {
		goto ab
	}
	s = d
	k = 0
	aS = b + 68
	aT = -2147483646
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	aU = Fn4342(m, s, aS, aT)
	a = m.M
	if k == 0 {
		goto n
	}
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aV {
		goto n
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aW
	if aW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aX {
		goto x
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aY
	if aY != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	aZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aZ {
		goto y
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a0
	if a0 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	if aU != 0 {
		t = aU
		goto O
	}
	c = 136
	goto a
ad:
	if A <= 1073741823 {
		goto ae
	}
	c = 135
	goto a
L:
	if z <= 1073741823 {
		goto af
	}
	c = 134
	goto a
M:
	aC = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[71])))
	X = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[91])))
	bS = *(*int32)(unsafe.Add(a, uint32(X)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bR, X, bS)
	a = m.M
	if q == 0 {
		goto ag
	}
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aD {
		d = q
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aD + 1
	d = q
	goto m
t:
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[181])))
	o = m.Env.PyUnicode_Concat(m, bO, g)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if o == 0 {
		goto ad
	}
	if 1073741823 < A {
		goto z
	}
	au = A + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	bP = m.G34
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	p = Fn4342(m, bQ, b+68, -2147483647)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < av {
		goto A
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	if aw != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	ax = 135
	if p == 0 {
		c = ax
		goto a
	}
	ay = 0
	Fn4375(m, p, ay, ay)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < az {
		c = ax
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aA
	aB = 135
	if aA == 0 {
		B = p
		C = aB
		goto g
	}
	c = aB
	goto a
N:
	bC = m.G27
	if W == bC {
		bD = m.G27
		bE = *(*int32)(unsafe.Add(a, uint32(bD)+44))
		bF = m.T0[bE].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		n = bF
		goto j
	}
	bG = m.G25
	if W == bG {
		bH = m.G25
		bI = *(*int32)(unsafe.Add(a, uint32(bH)+44))
		bJ = m.T0[bI].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		n = bJ
		goto j
	}
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[76])))
	bM = m.Env.PyObject_Format(m, f, bL)
	a = m.M
	n = bM
	goto j
ag:
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE == 0 {
		goto B
	}
	bT = m.G20
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_GivenExceptionMatches(m, aE, bU)
	a = m.M
	if bV != 0 {
		goto ah
	}
	c = 136
	goto a
B:
	aF = Fn4346(m, X)
	a = m.M
	if aF != 0 {
		d = aF
		goto m
	}
	c = 136
	goto a
ah:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
af:
	aG = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	aH = 134
	if aG == 0 {
		B = e
		C = aH
		goto g
	}
	c = aH
	goto a
ae:
	aI = A + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aI
	aJ = 135
	if aI != 0 {
		c = aJ
		goto a
	}
	B = g
	C = aJ
	goto g
C:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a1 <= 1073741823 {
		goto ai
	}
	c = 136
	goto a
aa:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto aj
	}
	bY = m.G20
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_GivenExceptionMatches(m, aM, bZ)
	a = m.M
	if b0 == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aj:
	aN = Fn4346(m, Y)
	a = m.M
	if aN == 0 {
		goto C
	}
	j = aN
	goto w
ab:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aO {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aO + 1
ak:
	aP = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aP {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aP + 1
al:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		goto D
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	if aR != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	s = Z
	k = aa
	aS = b + 64
	aT = 3
	goto ac
ai:
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a2
	a3 = 136
	if a2 != 0 {
		c = a3
		goto a
	}
	B = d
	C = a3
	goto g
}
func Fn9222(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var m0, b, fq, m1, dQ, dR, fr, dS, fs, dT, m2, m3, ft, m4, fu, m5 int32
	var fv, dU, m6, cM, m7, m8, m9, cN, fw, fx, cO, fy, dV, dW, fz, na int32
	var fA, nb, fB, l, fC, cP, n, fD, nc, fE, fF, bh, nd, aE, ne, fG int32
	var fH, fI, nf, ng, nh, cQ, fJ, fK, fL, fM, ni, fN, fO, fP, fQ, fR int32
	var ad, g, fS, nj, dX, fT, nk, nl, aF, nm, fU, nn, fV, no, np, aG int32
	var fW, dY, cR, nq, nr, u, fX, fY, fZ, f0, ns, nt, f1, f2, f3, cS int32
	var nu, f4, nv, cT, dZ, cU, cV, f5, q, cW, bi, cX, f, d0, ae, d1 int32
	var af, d2, nw, nx, f6, ny, d3, f7, d4, f8, d5, f9, d6, ga, gb, nz int32
	var nA, nB, gc, gd, nC, d7, ge, nD, nE, gf, gg, gh, cY, gi, gj, gk int32
	var gl, gm, gn, nF, nG, aH, d8, gp, gq, gr, nH, nI, nJ, nK, nL, nM int32
	var nN, nO, gs, gt, nP, aI, bj, X, gu, gv, ag, gw, nQ, nR, gx, gy int32
	var gz, nS, gA, nT, gB, nU, nV, ah, bk, aJ, gC, gD, gE, i, nW, d9 int32
	var nX, gF, gG, nY, gH, gI, nZ, n0, n1, gJ, n2, gK, gL, n3, n4, gM int32
	var n5, n6, n7, gN, gO, n8, gP, n9, gQ, oa, gR, ob, oc, od, oe, of int32
	var og, oh, oi, oj, ok, ol, v, gS, gT, gU, gV, aK, k, j, gW, gX int32
	var om, on, oo, op, gY, gZ, g0, g1, ea, g2, e, g3, g4, oq, g5, or int32
	var g6, os, ot, Y, aL, g7, eb, ou, g8, ec, g9, bl, ov, w, ha, hb int32
	var hc, hd, ow, ox, oy, he, hf, hg, Z, oz, ed, cZ, hh, d, ee, c int32
	var c0, oA, hi, oB, hj, oC, oD, aa, ef, hk, eg, oE, hl, eh, hm, bm int32
	var oF, x, hn, ho, hp, hq, oG, oH, oI, hr, hs, ht, aM, oJ, ei, c1 int32
	var hu, h, hv, oK, oL, hw, hx, hy, c2, oM, hz, oN, oO, oP, oQ, oR int32
	var oS, oT, oU, oV, oW, s, c3, ej, z, oX, oY, hA, oZ, ek, hB, el int32
	var hC, hD, em, en, hE, hF, o0, o1, o2, hG, hH, eo, hI, hJ, o3, hK int32
	var ep, hL, o4, eq, hM, c4, hN, hO, hP, o5, o6, o7, c5, hQ, hR, hS int32
	var hT, hU, hV, o8, o9, er, hW, hX, o, hY, hZ, es, P, h0, h1, pa int32
	var pb, ai, h2, h3, h4, h5, pc, et, pd, bn, h6, h7, pe, pf, pg, h8 int32
	var Q, ph, pi, eu, ev, h9, ia, ib, ic, aj, id, aN, ie, pj, ak, ig int32
	var al, ih, ii, ij, ik, il, im, in, io, ip, pk, ew, pl, ex, iq, ir int32
	var c6, is, it, iu, iv, iw, ix, r, iy, iz, R, iA, ey, iB, pm, pn int32
	var am, iC, iD, iE, iF, po, ez, pp, bo, iG, iH, pq, pr, ps, iI, S int32
	var pt, pu, eA, eB, iJ, iK, iL, iM, iN, iO, an, aO, pv, ao, iP, ap int32
	var iQ, iR, iS, iT, iU, iV, iW, iX, iY, pw, eC, px, eD, iZ, i0, c7 int32
	var i1, i2, i3, i4, i5, i6, t, i7, i8, i9, eE, T, ja, py, pz, aq int32
	var jb, jc, jd, je, pA, eF, pB, bp, jf, jg, pC, pD, pE, jh, U, pF int32
	var pG, eG, eH, ji, jj, jk, jl, aP, jm, jn, ar, pH, as, jo, at, jp int32
	var jq, jr, js, jt, ju, jv, jw, jx, pI, eI, pJ, eJ, jy, jz, c8, jA int32
	var jB, jC, jD, jE, jF, pK, eK, pL, bq, jG, jH, pM, pN, pO, jI, y int32
	var c9, jJ, jK, pP, au, pQ, aQ, jL, jM, aR, jN, jO, av, jP, jQ, jR int32
	var aw, jS, pR, aS, jT, jU, jV, jW, ax, jX, pS, ay, jY, jZ, j0, j1 int32
	var j2, j3, j4, az, da, db, dc, j5, pT, br, j6, j7, j8, j9, ka, kb int32
	var kc, kd, ke, kf, kg, kh, pU, pV, eL, eM, ki, kj, kk, kl, aT, km int32
	var bs, kn, ko, kp, kq, kr, ks, kt, ku, kv, kw, kx, ky, kz, eN, eO int32
	var eP, eQ, kA, kB, kC, kD, kE, kF, kG, eR, eS, eT, eU, kH, kI, kJ int32
	var kK, aU, dd, kL, kM, aA, kN, kO, kP, kQ, pW, kR, pX, kS, pY, pZ int32
	var A, eV, bt, kT, de, kU, p0, kV, kW, aV, p1, p2, kX, kY, kZ, k0 int32
	var ab, k1, k2, p3, bu, p4, p5, p6, p7, p8, V, k3, k4, k5, k6, p9 int32
	var qa, k7, qb, qc, qd, bv, df, k8, k9, la, qe, qf, lb, B, lc, ld int32
	var le, lf, qg, qh, qi, qj, lg, lh, li, lj, lk, W, eW, ll, eX, lm int32
	var dg, qk, ql, aW, aX, aY, eY, ln, lo, lp, lq, lr, ls, eZ, e0, e1 int32
	var e2, lt, lu, lv, lw, lx, ly, e3, e4, e5, e6, e7, e8, lz, lA, lB int32
	var lC, lD, lE, lF, lG, lH, lI, lJ, lK, lL, lM, lN, lO, lP, lQ, lR int32
	var lS, lT, lU, lV, lW, lX, lY, lZ, l4, e9, bw, bx, by, bz, dh, di int32
	var l5, l6, l7, l8, l9, ma, mb, mc, md, me, mf, mg, mh, mi, mj, dj int32
	var aZ, a0, a1, a2, mk, p, ac, a3, a4, a5, a6, a7, a8, a9, ba, bb int32
	var bc, bd, be, bf, bg, ml, mm, fa, fb, fc, fd, fe, ff, fg, fh, fi int32
	var fj, fk, fl, fm, fn, fo, dk, dl, dm, dn, do, dp, dq, dr, ds, dt int32
	var du, dv, dw, dx, dy, dz, dA, mn, mo, bA, bB, bC, bD, bE, bF, bG int32
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW int32
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5, mp, mq, b6, b7, b8, b9, ca int32
	var cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq int32
	var cr, cs, ct, cu, cv, cw, cx, cy, cz, mr, ms, dB, dC, dD, dE, aB int32
	var dF, dG, dH, aC, dI, dJ, dK, dL, dM, mt, mu, mv, mw, C, D, E int32
	var F, G, H, I, J, K, L, N, O, mx, cA, cB, cC, aD, cD, dN int32
	var cE, cF, cG, cH, cI, cJ, my, mz, mA, mB, mC, mD, mE, mF, mG, mH int32
	var mI, mJ, mK, mL, mM, mN, mO, mP, mQ, mR, dO, mS, mT, dP, mU, mV int32
	var cK, cL int32
	var qm, qn, qo, mW, mX, mY int64
	var qp, mZ, fp, qq float64
	_, _, _, _, _, _, _, _, _ = m9, nd, ne, nh, oj, oR, oW, p1, qf
	m0 = m.G0
	b = m0 - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	fq = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = m1
	qm = *(*int64)(unsafe.Add(a, uint32(fq)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = qm
	if l3 == 0 {
		goto ai
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dQ < 0 {
		goto p
	}
	if dQ == 0 {
		goto ai
	}
	switch l2 {
	case 0:
		goto aj
	case 1:
		goto ak
	case 2:
		goto bU
	default:
	}
bV:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aE + 47069
	ne = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto bW
	}
	fG = aE + 7868
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fG
	if l2 < 1 {
		goto bY
	}
	fH = 2
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fH
	if l2 < 1 {
		goto b0
	}
	fI = aE + 29282
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fI
	nf = m.G16
	ng = *(*int32)(unsafe.Add(a, uint32(nf)))
	nh = m.Env.PyErr_Format(m, ng, aE+107279, b)
	a = m.M
g:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cQ == 0 {
		goto q
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < fJ {
		goto q
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = fK
	if fK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
q:
	fL = m.G1
	Fn8953(m, fL+47059, 783, fL+1770)
	a = m.M
	cK = 0
	cL = b
h:
	m.G0 = cL + 128
	return cK
al:
	if cD == 0 {
		goto r
	}
	my = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < my {
		goto r
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = mz
	if mz != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
r:
	if cF == 0 {
		goto s
	}
	mA = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < mA {
		goto s
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = mB
	if mB != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
s:
	if cJ == 0 {
		goto t
	}
	mC = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < mC {
		goto t
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = mD
	if mD != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
t:
	if cI == 0 {
		goto u
	}
	mE = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < mE {
		goto u
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = mF
	if mF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
u:
	if cH == 0 {
		goto v
	}
	mG = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < mG {
		goto v
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = mH
	if mH != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
v:
	if cA == 0 {
		goto w
	}
	mI = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < mI {
		goto w
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = mJ
	if mJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
w:
	if cG == 0 {
		goto x
	}
	mK = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < mK {
		goto x
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = mL
	if mL != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
x:
	if cB == 0 {
		goto y
	}
	mM = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < mM {
		goto y
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = mN
	if mN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
y:
	if cE == 0 {
		goto z
	}
	mO = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < mO {
		goto z
	}
	mP = mO + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = mP
	if mP != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
z:
	mQ = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < mQ {
		goto am
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = mR
	if mR != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
am:
	dO = *(*int32)(unsafe.Add(a, uint32(aD)+104))
	if dO == 0 {
		goto A
	}
	mS = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < mS {
		goto A
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = mT
	if mT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
A:
	dP = *(*int32)(unsafe.Add(a, uint32(aD)+108))
	if dP == 0 {
		cK = cC
		cL = aD
		goto h
	}
	mU = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < mU {
		cK = cC
		cL = aD
		goto h
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = mV
	if mV != 0 {
		cK = cC
		cL = aD
		goto h
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
	cK = cC
	cL = aD
	goto h
a:
	mx = m.G1
	Fn8953(m, mx+47059, J, mx+1770)
	a = m.M
	cA = C
	cB = D
	cC = 0
	aD = E
	cD = F
	dN = G
	cE = H
	cF = I
	cG = K
	cH = L
	cI = N
	cJ = O
	goto al
an:
	fS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fS {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = fS + 1
b2:
	nj = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[184])))
	fT = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < fT {
		aF = dX
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = fT + 1
	nk = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[184])))
	aF = nl
b3:
	nm = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[185])))
	nn = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(nn)+72))
	if fV == 0 {
		goto b4
	}
	no = m.T0[fV].(func(*base.Module, int32, int32) int32)(m, n, fU)
	a = m.M
	aG = no
b5:
	fW = 0
	if aG != 0 {
		goto b6
	}
	dY = 0
	aZ = aF
	a0 = dY
	a1 = dY
	a2 = dY
i:
	mk = 800
	p = 0
	if aZ == p {
		fa = a0
		fb = a1
		fc = a2
		fd = l
		fe = p
		ff = mk
		fg = p
		fh = fW
		fi = p
		fj = p
		fk = p
		fl = p
		fm = p
		fn = p
		goto b7
	}
	ac = aZ
	a3 = a0
	a4 = a1
	a5 = a2
	a6 = p
	a7 = l
	a8 = p
	a9 = mk
	ba = p
	bb = p
	bc = fW
	bd = p
	be = p
	bf = p
	bg = p
c:
	ml = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ml {
		goto ao
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = mm
	if mm != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ao:
	fa = a3
	fb = a4
	fc = a5
	fd = a7
	fe = bd
	ff = a9
	fg = bg
	fh = bc
	fi = a6
	fj = be
	fk = bb
	fl = ba
	fm = a8
	fn = bf
b7:
	fo = 0
	if fb == fo {
		bA = fa
		bB = b
		bC = fc
		bD = g
		bE = fd
		bF = fe
		bG = ff
		bH = fg
		bI = fh
		bJ = fi
		bK = fj
		bL = fk
		bM = fl
		bN = fm
		bO = fo
		bP = fn
		goto B
	}
	dk = fa
	dl = fb
	dm = b
	dn = fc
	do = g
	dp = fd
	dq = fe
	dr = ff
	ds = fg
	dt = fh
	du = fi
	dv = fj
	dw = fk
	dx = fl
	dy = fm
	dz = fo
	dA = fn
b8:
	mn = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < mn {
		bA = dk
		bB = dm
		bC = dn
		bD = do
		bE = dp
		bF = dq
		bG = dr
		bH = ds
		bI = dt
		bJ = du
		bK = dv
		bL = dw
		bM = dx
		bN = dy
		bO = dz
		bP = dA
		goto B
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = mo
	if mo != 0 {
		bA = dk
		bB = dm
		bC = dn
		bD = do
		bE = dp
		bF = dq
		bG = dr
		bH = ds
		bI = dt
		bJ = du
		bK = dv
		bL = dw
		bM = dx
		bN = dy
		bO = dz
		bP = dA
		goto B
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
	bA = dk
	bB = dm
	bC = dn
	bD = do
	bE = dp
	bF = dq
	bG = dr
	bH = ds
	bI = dt
	bJ = du
	bK = dv
	bL = dw
	bM = dx
	bN = dy
	bO = dz
	bP = dA
B:
	if bJ == 0 {
		b6 = bA
		b7 = bB
		b8 = bC
		b9 = bD
		ca = bE
		cb = bF
		cc = bG
		cd = bH
		ce = bI
		cf = bK
		cg = bL
		ch = bM
		ci = bN
		cj = bO
		ck = bP
		goto C
	}
	bQ = bA
	bR = bB
	bS = bC
	bT = bD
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
ap:
	mp = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < mp {
		b6 = bQ
		b7 = bR
		b8 = bS
		b9 = bT
		ca = bU
		cb = bV
		cc = bW
		cd = bX
		ce = bY
		cf = b0
		cg = b1
		ch = b2
		ci = b3
		cj = b4
		ck = b5
		goto C
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = mq
	if mq != 0 {
		b6 = bQ
		b7 = bR
		b8 = bS
		b9 = bT
		ca = bU
		cb = bV
		cc = bW
		cd = bX
		ce = bY
		cf = b0
		cg = b1
		ch = b2
		ci = b3
		cj = b4
		ck = b5
		goto C
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
	b6 = bQ
	b7 = bR
	b8 = bS
	b9 = bT
	ca = bU
	cb = bV
	cc = bW
	cd = bX
	ce = bY
	cf = b0
	cg = b1
	ch = b2
	ci = b3
	cj = b4
	ck = b5
C:
	if b6 == 0 {
		dB = b7
		dC = b8
		dD = b9
		dE = ca
		aB = cb
		dF = cc
		dG = cd
		dH = ce
		aC = cf
		dI = cg
		dJ = ch
		dK = ci
		dL = cj
		dM = ck
		goto D
	}
	cl = b6
	cm = b7
	cn = b8
	co = b9
	cp = ca
	cq = cb
	cr = cc
	cs = cd
	ct = ce
	cu = cf
	cv = cg
	cw = ch
	cx = ci
	cy = cj
	cz = ck
aq:
	mr = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < mr {
		dB = cm
		dC = cn
		dD = co
		dE = cp
		aB = cq
		dF = cr
		dG = cs
		dH = ct
		aC = cu
		dI = cv
		dJ = cw
		dK = cx
		dL = cy
		dM = cz
		goto D
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = ms
	if ms != 0 {
		dB = cm
		dC = cn
		dD = co
		dE = cp
		aB = cq
		dF = cr
		dG = cs
		dH = ct
		aC = cu
		dI = cv
		dJ = cw
		dK = cx
		dL = cy
		dM = cz
		goto D
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
	dB = cm
	dC = cn
	dD = co
	dE = cp
	aB = cq
	dF = cr
	dG = cs
	dH = ct
	aC = cu
	dI = cv
	dJ = cw
	dK = cx
	dL = cy
	dM = cz
D:
	if aB == 0 {
		goto E
	}
	mt = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < mt {
		goto E
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = mu
	if mu != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
E:
	if aC == 0 {
		goto F
	}
	mv = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < mv {
		goto F
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = mw
	if mw != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
F:
	C = dM
	D = dL
	E = dB
	F = dC
	G = dD
	H = dE
	I = dK
	J = dF
	K = dG
	L = dJ
	N = dI
	O = dH
	goto a
ar:
	fM = 0
	ni = *(*int32)(unsafe.Add(a, uint32(cP)+152))
	fN = m.T0[ni].(func(*base.Module, int32, int32) int32)(m, cP, fM)
	a = m.M
	if fN != 0 {
		g = fN
		goto an
	}
	fO = m.G5
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < fP {
		fR = fO
		goto b9
	}
	fQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fP + 1
	fR = fQ
b9:
	ad = 0
	C = ad
	D = ad
	E = b
	F = ad
	G = fR
	H = l
	I = fM
	J = 783
	K = ad
	L = ad
	N = ad
	O = ad
	goto a
j:
	fC = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[186])))
	n = *(*int32)(unsafe.Add(a, uint32(b)+104))
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[187])))
	if fD < 1 {
		goto ar
	}
	nc = *(*int32)(unsafe.Add(a, uint32(cP)+16))
	if nc != 12 {
		goto ar
	}
	fE = m.G1
	fF = fD + -1
	*(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[187]))) = fF
	bh = *(*int32)(unsafe.Add(a, uint32(fE+991316+fF<<2)+2760))
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(bh))) = 0
	nd = m.Env.PyObject_Init(m, bh, cP)
	a = m.M
	m.Env.PyObject_GC_Track(m, bh)
	a = m.M
	g = bh
	goto an
ai:
	switch l2 + -1 {
	case 0:
		dV = 0
		goto as
	case 1:
		goto ca
	default:
		goto bV
	}
p:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cN == 0 {
		goto g
	}
	fw = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < fw {
		goto g
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = fx
	if fx != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
	goto g
aj:
	dT = 0
	m2 = m.G1
	m3 = Fn9114(m, l3, l1+l2<<2, b+112, dT, b+104, l2, dQ, m2+47069, dT)
	a = m.M
	if m3 < dT {
		goto p
	}
	ft = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ft != 0 {
		dU = ft
		goto cb
	}
	m4 = m.G5
	fu = *(*int32)(unsafe.Add(a, uint32(m4)))
	if 1073741823 < fu {
		goto cc
	}
	m5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(m5))) = fu + 1
cc:
	fv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fv
	dU = fv
cb:
	if l2 != 0 {
		l = dU
		goto j
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if m6 != 0 {
		l = dU
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	cM = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cM + 47069
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cM + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cM + 107899
	m7 = m.G16
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	m9 = m.Env.PyErr_Format(m, m8, cM+107279, b+80)
	a = m.M
	goto p
ak:
	dS = *(*int32)(unsafe.Add(a, uint32(l1)))
	fs = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < fs {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = fs + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dS
	goto aj
bU:
	dR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < fr {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = fr + 1
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dR
	goto ak
as:
	dW = *(*int32)(unsafe.Add(a, uint32(l1)))
	fz = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < fz {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(dW))) = fz + 1
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dW
	if dV != 0 {
		l = dV
		goto j
	}
	na = m.G5
	fA = *(*int32)(unsafe.Add(a, uint32(na)))
	if 1073741823 < fA {
		goto cg
	}
	nb = m.G5
	*(*int32)(unsafe.Add(a, uint32(nb))) = fA + 1
cg:
	fB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fB
	l = fB
	goto j
ca:
	cO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < fy {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = fy + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cO
	dV = cO
	goto as
bW:
	fG = aE + 8549
	goto bX
bY:
	fH = 1
	goto bZ
b0:
	fI = aE + 107899
	goto b1
b4:
	np = m.Env.PyObject_GetAttr(m, n, fU)
	a = m.M
	aG = np
	goto b5
b6:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cR
	nq = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aG
	u = Fn8941(m, nr, b+116, -2147483647)
	a = m.M
	fX = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fX {
		goto at
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fY
	if fY != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
at:
	if u == 0 {
		fZ = 0
		aZ = aF
		a0 = fZ
		a1 = fZ
		a2 = cR
		goto i
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ns = m.G11
	if f0 == ns {
		goto ci
	}
	nt = m.G13
	if f0 != nt {
		goto cj
	}
ci:
	f1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if f1 <= 1073741823 {
		goto ck
	}
	q = u
	cW = 0
	bi = 0
G:
	cX = b + 116
	d0 = aF
	d1 = 0
	d2 = cW
	f = d0
	ae = d1
	af = d2
cl:
	if bi != 0 {
		goto cm
	}
	nw = *(*int32)(unsafe.Add(a, uint32(q)+4))
	nx = m.G11
	f6 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if nw != nx {
		goto cn
	}
	if f6 <= af {
		goto k
	}
	ny = *(*int32)(unsafe.Add(a, uint32(q)+12))
	d3 = *(*int32)(unsafe.Add(a, uint32(ny+af<<2)))
	f7 = *(*int32)(unsafe.Add(a, uint32(d3)))
	if f7 < 1073741824 {
		d5 = d3
		f9 = f7
		goto au
	}
	d6 = d3
av:
	gg = d6
	gh = af + 1
co:
	cY = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = gg
	if cY == 0 {
		goto H
	}
	gi = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < gi {
		goto H
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = gj
	if gj != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
H:
	gk = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gk {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = gk + 1
cp:
	if ae == 0 {
		goto I
	}
	gl = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gl {
		goto I
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gm
	if gm != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
I:
	gn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	nF = m.G27
	nG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[189])))
	if gn != nF {
		goto cq
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if d8&1 == 0 {
		goto cr
	}
	gp = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gp {
		X = aH
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = gp + 1
	X = aH
aw:
	gu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gu {
		goto ax
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gv
	if gv != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ax:
	ag = *(*int32)(unsafe.Add(a, uint32(g)+8))
	gw = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gw {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = gw + 1
cs:
	nQ = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[190])))
	gx = m.Env.PyObject_HasAttrWithError(m, ag, nR)
	a = m.M
	if gx != -1 {
		goto ct
	}
	bx = ag
	by = 801
	bz = 0
l:
	dh = 0
	mc = X
	md = bx
	me = by
	mf = dh
	mg = dh
	mh = bz
	mi = dh
	mj = dh
cu:
	dj = 0
	ac = mc
	a3 = q
	a4 = md
	a5 = f
	a6 = dj
	a7 = l
	a8 = dj
	a9 = me
	ba = mf
	bb = mg
	bc = mh
	bd = dj
	be = dj
	bf = mi
	bg = mj
	goto c
ay:
	if 1073741823 < dZ {
		q = cT
		cW = cU
		bi = cV
		goto G
	}
	f5 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = f5
	if f5 != 0 {
		q = cT
		cW = cU
		bi = cV
		goto G
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	q = cT
	cW = cU
	bi = cV
	goto G
cj:
	cS = m.Env.PyObject_GetIter(m, u)
	a = m.M
	if cS != 0 {
		goto cv
	}
	aZ = aF
	a0 = 0
	a1 = u
	a2 = cR
	goto i
ck:
	f2 = f1 + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = f2
	f3 = 0
	cT = u
	dZ = f2
	cU = f3
	cV = f3
	goto ay
cv:
	nu = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(nu)+112))
	if f4 == 0 {
		aZ = aF
		a0 = cS
		a1 = u
		a2 = cR
		goto i
	}
	nv = *(*int32)(unsafe.Add(a, uint32(u)))
	cT = cS
	dZ = nv
	cU = -1
	cV = f4
	goto ay
az:
	mc = l5
	md = 0
	me = l6
	mf = l7
	mg = l8
	mh = l9
	mi = ma
	mj = mb
	goto cu
aA:
	di = 0
	l5 = X
	l6 = bk
	l7 = di
	l8 = di
	l9 = aJ
	ma = di
	mb = di
	goto az
m:
	gW = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gW {
		goto aB
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gX
	if gX != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aB:
	om = m.G26
	if l == om {
		goto aC
	}
	on = m.G14
	if l == on {
		goto aC
	}
	oo = m.G5
	if l != oo {
		goto cw
	}
aC:
	op = m.G26
	g0 = base.B2i32(l == op)
cx:
	if g0 == 0 {
		goto cy
	}
	g1 = m.Env.PySequence_List(m, l)
	a = m.M
	if g1 != 0 {
		e = g1
		goto aD
	}
	e9 = 0
aE:
	bw = 0
	C = bw
	D = e9
	E = b
	F = k
	G = g
	H = l
	I = j
	J = 806
	K = bw
	L = bw
	N = bw
	O = bw
	goto a
cz:
	nS = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[185])))
	nT = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gB = *(*int32)(unsafe.Add(a, uint32(nT)+72))
	if gB == 0 {
		goto cA
	}
	nU = m.T0[gB].(func(*base.Module, int32, int32) int32)(m, n, gA)
	a = m.M
	ah = nU
cB:
	bk = 802
	aJ = 0
	if ah == aJ {
		goto aA
	}
	gC = m.Env.PyObject_Size(m, ah)
	a = m.M
	if gC == -1 {
		bx = ah
		by = bk
		bz = aJ
		goto l
	}
	gD = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gD {
		goto aF
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gE
	if gE != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aF:
	i = m.Env.PyLong_FromSsize_t(m, gC)
	a = m.M
	if i == 0 {
		goto aA
	}
	nW = m.G5
	if i == nW {
		goto cC
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	nX = m.G27
	if d9 != nX {
		goto cD
	}
	gF = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if 15 < uint32(gF) {
		goto cE
	}
	gG = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(gG) {
		goto aG
	}
	nY = *(*int32)(unsafe.Add(a, uint32(f)+12))
	gH = nY * (1 - gG&3)
	if gH != 0 {
		goto cF
	}
	gI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gI {
		v = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = gI + 1
	v = i
b:
	if v == 0 {
		bx = i
		by = bk
		bz = aJ
		goto l
	}
	gS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gS {
		goto aH
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gT
	if gT != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aH:
	gU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gU {
		aK = X
		k = f
		j = v
		goto m
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gV
	if gV != 0 {
		aK = X
		k = f
		j = v
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	aK = X
	k = f
	j = v
	goto m
k:
	gc = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gc {
		goto aI
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gd
	if gd != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aI:
	nC = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[184])))
	ge = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < ge {
		gf = d7
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = ge + 1
	nD = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[184])))
	gf = nE
cG:
	aK = f
	k = ae
	j = gf
	goto m
cm:
	ga = m.T0[bi].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if ga != 0 {
		gg = ga
		gh = af
		goto co
	}
	gb = m.Env.PyErr_Occurred(m)
	a = m.M
	if gb == 0 {
		goto k
	}
	nz = m.G15
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	nB = Fn8977(m, gb, nA)
	a = m.M
	if nB != 0 {
		goto cH
	}
	aZ = f
	a0 = q
	a1 = 0
	a2 = ae
	goto i
au:
	*(*int32)(unsafe.Add(a, uint32(d5))) = f9 + 1
	d6 = d5
	goto av
cn:
	if f6 <= af {
		goto k
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(q+16+af<<2)))
	f8 = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < f8 {
		d6 = d4
		goto av
	}
	d5 = d4
	f9 = f8
	goto au
cH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
d:
	if aI != 0 {
		X = aI
		goto aw
	}
	bj = 0
	l5 = f
	l6 = 800
	l7 = bj
	l8 = bj
	l9 = bj
	ma = bj
	mb = bj
	goto az
cI:
	gs = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if gq != 0 {
		goto cJ
	}
	gt = gs
cK:
	nP = m.Env.PyLong_FromLong(m, gt+1)
	a = m.M
	aI = nP
	goto d
cq:
	nM = m.G25
	if gn != nM {
		goto cL
	}
	qp = *(*float64)(unsafe.Add(a, uint32(f)+8))
	nN = m.Env.PyFloat_FromDouble(m, base.F64_add(qp, float64(1)))
	a = m.M
	aI = nN
	goto d
cr:
	gq = d8 & 2
	gr = int32(uint32(d8) >> 3)
	if gr == 1 {
		goto cI
	}
	if gr != 2 {
		goto cM
	}
	qn = int64(*(*uint32)(unsafe.Add(a, uint32(f)+16)))
	qo = int64(*(*uint32)(unsafe.Add(a, uint32(f)+12)))
	mW = qn<<30 | qo
	if gq != 0 {
		goto cN
	}
	mX = mW
cO:
	nH = m.Env.PyLong_FromLongLong(m, mX+1)
	a = m.M
	aI = nH
	goto d
cM:
	nI = m.G27
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)+48))
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	nL = m.T0[nK].(func(*base.Module, int32, int32) int32)(m, f, aH)
	a = m.M
	aI = nL
	goto d
cN:
	mX = 0 - mW
	goto cO
cL:
	nO = m.Env.PyNumber_Add(m, f, aH)
	a = m.M
	aI = nO
	goto d
cJ:
	gt = 0 - gs
	goto cK
ct:
	gy = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gy {
		goto aJ
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gz
	if gz != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aJ:
	if gx == 0 {
		d0 = X
		d1 = f
		d2 = gh
		f = d0
		ae = d1
		af = d2
		goto cl
	}
	goto cz
cA:
	nV = m.Env.PyObject_GetAttr(m, n, gA)
	a = m.M
	ah = nV
	goto cB
cC:
	ok = m.G5
	ol = m.Env.PyNumber_Subtract(m, ok, f)
	a = m.M
	v = ol
	goto b
J:
	gN = *(*int32)(unsafe.Add(a, uint32(d9)+48))
	if gN == 0 {
		goto n
	}
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+4))
	if gO == 0 {
		goto n
	}
	n8 = m.G39
	gP = m.T0[gO].(func(*base.Module, int32, int32) int32)(m, i, f)
	a = m.M
	if n8 != gP {
		v = gP
		goto b
	}
	n9 = m.G39
	gQ = *(*int32)(unsafe.Add(a, uint32(n9)))
	if 1073741823 < gQ {
		goto n
	}
	oa = m.G39
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(oa))) = gR
	if gR != 0 {
		goto n
	}
	ob = m.G39
	m.Env.X_Py_Dealloc(m, ob)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 45
	oc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	od = *(*int32)(unsafe.Add(a, uint32(oc)+12))
	oe = *(*int32)(unsafe.Add(a, uint32(i)+4))
	of = *(*int32)(unsafe.Add(a, uint32(oe)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = of
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = od
	og = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 112
	oh = m.G16
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	oj = m.Env.PyErr_Format(m, oi, og+107679, b+64)
	a = m.M
	bx = i
	by = bk
	bz = aJ
	goto l
cD:
	n4 = m.G25
	if d9 != n4 {
		goto J
	}
	gM = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if 15 < uint32(gM) {
		goto cP
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	fp = base.F64_convert_i32_s(n5 * (1 - gM&3))
aK:
	qq = *(*float64)(unsafe.Add(a, uint32(f)+8))
	n7 = m.Env.PyFloat_FromDouble(m, base.F64_sub(fp, qq))
	a = m.M
	v = n7
	goto b
aG:
	n2 = m.G27
	gK = *(*int32)(unsafe.Add(a, uint32(n2)+48))
	if gK == 0 {
		goto J
	}
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+4))
	if gL == 0 {
		goto J
	}
	n3 = m.T0[gL].(func(*base.Module, int32, int32) int32)(m, i, f)
	a = m.M
	v = n3
	goto b
cE:
	n1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if n1&1 == 0 {
		goto aG
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gJ {
		v = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = gJ + 1
	v = i
	goto b
cF:
	nZ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	n0 = m.Env.PyLong_FromSsize_t(m, nZ*(1-gF&3)-gH)
	a = m.M
	v = n0
	goto b
cP:
	mZ = m.Env.PyLong_AsDouble(m, i)
	a = m.M
	if base.F64_ne(mZ, float64(-1)) != 0 {
		fp = mZ
		goto aK
	}
	n6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if n6 != 0 {
		bx = i
		by = bk
		bz = aJ
		goto l
	}
	fp = float64(-1)
	goto aK
cw:
	gY = 0
	gZ = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if gZ < gY {
		e9 = gY
		goto aE
	}
	g0 = gZ
	goto cx
aD:
	g3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < g3 {
		goto aL
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = g4
	if g4 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aL:
	oq = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[185])))
	or = *(*int32)(unsafe.Add(a, uint32(n)+4))
	g6 = *(*int32)(unsafe.Add(a, uint32(or)+72))
	if g6 == 0 {
		goto cQ
	}
	os = m.T0[g6].(func(*base.Module, int32, int32) int32)(m, n, g5)
	a = m.M
	Y = os
cR:
	if Y != 0 {
		goto cS
	}
	aL = 0
	C = aL
	D = aL
	E = b
	F = k
	G = g
	H = e
	I = j
	J = 807
	K = aL
	L = aL
	N = aL
	O = aL
	goto a
cy:
	ea = 0
	g2 = m.Env.PyList_New(m, ea)
	a = m.M
	if g2 == ea {
		e9 = ea
		goto aE
	}
	e = g2
	goto aD
cQ:
	ot = m.Env.PyObject_GetAttr(m, n, g5)
	a = m.M
	Y = ot
	goto cR
cS:
	g7 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(g7)+56))
	if eb == 0 {
		goto aM
	}
	ou = *(*int32)(unsafe.Add(a, uint32(eb)+4))
	if ou == 0 {
		goto aM
	}
	g8 = 807
	ec = 0
	g9 = m.G5
	bl = m.Env.PySlice_New(m, g9, j, g9)
	a = m.M
	if bl == ec {
		e1 = g8
		e2 = ec
		goto K
	}
	ov = *(*int32)(unsafe.Add(a, uint32(eb)+4))
	w = m.T0[ov].(func(*base.Module, int32, int32) int32)(m, Y, bl)
	a = m.M
	ha = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ha {
		goto aN
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = hb
	if hb != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aN:
	if w == 0 {
		e1 = g8
		e2 = ec
		goto K
	}
	hc = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hc {
		goto aO
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hd
	if hd != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aO:
	ow = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ox = m.G11
	if ow != ox {
		goto aP
	}
	oy = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, w)
	a = m.M
	if oy == 0 {
		goto aP
	}
	he = *(*int32)(unsafe.Add(a, uint32(w)))
	if he <= 1073741823 {
		goto cT
	}
	d = w
L:
	ee = 0
	c = m.Env.PyList_New(m, ee)
	a = m.M
	if c != 0 {
		goto cU
	}
	c0 = 0
	C = c0
	D = ee
	E = b
	F = k
	G = g
	H = e
	I = j
	J = 808
	K = c0
	L = c0
	N = c0
	O = d
	goto a
aQ:
	l4 = 0
	ac = lQ
	a3 = lR
	a4 = lS
	a5 = k
	a6 = lT
	a7 = e
	a8 = j
	a9 = lU
	ba = lV
	bb = lW
	bc = lX
	bd = l4
	be = l4
	bf = lY
	bg = lZ
	goto c
aR:
	lQ = lH
	lR = 0
	lS = lI
	lT = lJ
	lU = lK
	lV = lL
	lW = lM
	lX = lN
	lY = lO
	lZ = lP
	goto aQ
aS:
	lG = 0
	lH = lz
	lI = lG
	lJ = lG
	lK = lA
	lL = lB
	lM = lC
	lN = lD
	lO = lE
	lP = lF
	goto aR
M:
	lz = e3
	lA = e4
	lB = e5
	lC = e6
	lD = e7
	lE = e8
	lF = 0
	goto aS
aT:
	e3 = lu
	e4 = lv
	e5 = lw
	e6 = lx
	e7 = ly
	e8 = 0
	goto M
K:
	lt = 0
	lu = Y
	lv = e1
	lw = lt
	lx = lt
	ly = e2
	goto aT
N:
	lu = aa
	lv = eZ
	lw = e0
	lx = c
	ly = d
	goto aT
aU:
	e3 = ls
	e4 = 810
	e5 = h
	e6 = c
	e7 = d
	e8 = 0
	goto M
aV:
	lr = 0
	C = lr
	D = lp
	E = b
	F = k
	G = g
	H = e
	I = j
	J = lq
	K = lr
	L = h
	N = c
	O = d
	goto a
O:
	z = ej
e:
	if c3 != 0 {
		goto cV
	}
	oX = *(*int32)(unsafe.Add(a, uint32(s)+4))
	oY = m.G11
	hA = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if oX != oY {
		goto cW
	}
	if hA <= z {
		goto o
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ek = *(*int32)(unsafe.Add(a, uint32(oZ+z<<2)))
	hB = *(*int32)(unsafe.Add(a, uint32(ek)))
	if hB < 1073741824 {
		hD = hB
		em = ek
		goto aW
	}
	en = ek
aX:
	kK = en
	aU = z + 1
cX:
	dd = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = kK
	if dd == 0 {
		goto P
	}
	kL = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < kL {
		goto P
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = kM
	if kM != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
P:
	aA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	kN = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < kN {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = kN + 1
cY:
	kO = m.Env.PyObject_IsSubclass(m, n, aA)
	a = m.M
	if kO != -1 {
		goto cZ
	}
	aW = aA
	aX = 811
	aY = 0
f:
	eY = 0
	lQ = s
	lR = aW
	lS = eY
	lT = eY
	lU = aX
	lV = h
	lW = c
	lX = d
	lY = aY
	lZ = eY
	goto aQ
aY:
	oS = *(*int32)(unsafe.Add(a, uint32(hk)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = oS
	oT = m.G1
	oU = m.G16
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	oW = m.Env.PyErr_Format(m, oV, oT+72199, b+48)
	a = m.M
	eZ = 809
	e0 = 0
	goto N
aM:
	oN = *(*int32)(unsafe.Add(a, uint32(g7)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = oN
	oO = m.G1
	oP = m.G16
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	oR = m.Env.PyErr_Format(m, oQ, oO+72199, b+32)
	a = m.M
	e1 = 807
	e2 = 0
	goto K
aZ:
	if 1073741823 < ed {
		d = cZ
		goto L
	}
	hh = ed + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hh
	if hh != 0 {
		d = cZ
		goto L
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	d = cZ
	goto L
aP:
	hg = m.Env.PySequence_List(m, w)
	a = m.M
	if hg != 0 {
		goto c0
	}
	Z = 0
	cl = w
	cm = b
	cn = k
	co = g
	cp = e
	cq = Z
	cr = 807
	cs = Z
	ct = Z
	cu = Z
	cv = Z
	cw = Z
	cx = j
	cy = Z
	cz = Z
	goto aq
cT:
	hf = he + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = hf
	ed = hf
	cZ = w
	goto aZ
c0:
	oz = *(*int32)(unsafe.Add(a, uint32(w)))
	ed = oz
	cZ = hg
	goto aZ
cU:
	oA = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[185])))
	oB = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hj = *(*int32)(unsafe.Add(a, uint32(oB)+72))
	if hj == 0 {
		goto c1
	}
	oC = m.T0[hj].(func(*base.Module, int32, int32) int32)(m, n, hi)
	a = m.M
	aa = oC
c2:
	if aa != 0 {
		goto c3
	}
	ef = 0
	C = ef
	D = ee
	E = b
	F = k
	G = g
	H = e
	I = j
	J = 809
	K = ef
	L = ef
	N = c
	O = d
	goto a
c1:
	oD = m.Env.PyObject_GetAttr(m, n, hi)
	a = m.M
	aa = oD
	goto c2
c3:
	hk = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(hk)+56))
	if eg == 0 {
		goto aY
	}
	oE = *(*int32)(unsafe.Add(a, uint32(eg)+4))
	if oE == 0 {
		goto aY
	}
	hl = 809
	eh = 0
	hm = m.G5
	bm = m.Env.PySlice_New(m, j, hm, hm)
	a = m.M
	if bm == eh {
		eZ = hl
		e0 = eh
		goto N
	}
	oF = *(*int32)(unsafe.Add(a, uint32(eg)+4))
	x = m.T0[oF].(func(*base.Module, int32, int32) int32)(m, aa, bm)
	a = m.M
	hn = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < hn {
		goto a0
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = ho
	if ho != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
a0:
	if x == 0 {
		eZ = hl
		e0 = eh
		goto N
	}
	hp = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hp {
		goto a1
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hq
	if hq != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
a1:
	oG = *(*int32)(unsafe.Add(a, uint32(x)+4))
	oH = m.G11
	if oG != oH {
		goto a2
	}
	oI = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, x)
	a = m.M
	if oI == 0 {
		goto a2
	}
	hr = *(*int32)(unsafe.Add(a, uint32(x)))
	if hr <= 1073741823 {
		goto c4
	}
	h = x
Q:
	hv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	oK = m.G11
	if hv == oK {
		goto c5
	}
	oL = m.G13
	if hv != oL {
		goto c6
	}
c5:
	hw = 0
	hx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hx {
		s = e
		c3 = hw
		ej = hw
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = hx + 1
	hy = 0
	s = e
	c3 = hy
	ej = hy
	goto O
a3:
	if 1073741823 < ei {
		h = c1
		goto Q
	}
	hu = ei + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hu
	if hu != 0 {
		h = c1
		goto Q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	h = c1
	goto Q
a2:
	ht = m.Env.PySequence_List(m, x)
	a = m.M
	if ht != 0 {
		goto c7
	}
	aM = 0
	cl = x
	cm = b
	cn = k
	co = g
	cp = e
	cq = aM
	cr = 809
	cs = aM
	ct = d
	cu = aM
	cv = c
	cw = aM
	cx = j
	cy = aM
	cz = aM
	goto aq
c4:
	hs = hr + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = hs
	ei = hs
	c1 = x
	goto a3
c7:
	oJ = *(*int32)(unsafe.Add(a, uint32(x)))
	ei = oJ
	c1 = ht
	goto a3
c6:
	c2 = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if c2 == 0 {
		lp = 0
		lq = 810
		goto aV
	}
	oM = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	hz = *(*int32)(unsafe.Add(a, uint32(oM)+112))
	if hz != 0 {
		s = c2
		c3 = hz
		ej = -1
		goto O
	}
	ls = c2
	goto aU
o:
	hG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hG {
		goto a4
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hH
	if hH != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a4:
	eo = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eo {
		hJ = eo
		goto c8
	}
	hI = eo + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = hI
	hJ = hI
c8:
	o3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if o3 < 1 {
		er = hJ
		goto a5
	}
	hK = 0
	ep = hK
	hL = hK
c9:
	o4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eq = *(*int32)(unsafe.Add(a, uint32(o4+ep)))
	hM = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < hM {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(eq))) = hM + 1
da:
	c4 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = eq
	if c4 == 0 {
		goto R
	}
	hN = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < hN {
		goto R
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = hO
	if hO != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
R:
	hP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hP {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = hP + 1
db:
	o5 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = o5
	o6 = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	c5 = m.Env.PyObject_VectorcallMethod(m, o7, b+112, int32(-2147483646), int32(0))
	a = m.M
	hQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hQ {
		goto a6
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hR
	if hR != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a6:
	if c5 != 0 {
		goto dc
	}
	hS = 0
	lz = c
	lA = 818
	lB = h
	lC = c
	lD = d
	lE = hS
	lF = hS
	goto aS
cV:
	hE = m.T0[c3].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if hE != 0 {
		kK = hE
		aU = z
		goto cX
	}
	hF = m.Env.PyErr_Occurred(m)
	a = m.M
	if hF == 0 {
		goto o
	}
	o0 = m.G15
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	o2 = Fn8977(m, hF, o1)
	a = m.M
	if o2 == 0 {
		ls = s
		goto aU
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
aW:
	*(*int32)(unsafe.Add(a, uint32(em))) = hD + 1
	en = em
	goto aX
cW:
	if hA <= z {
		goto o
	}
	el = *(*int32)(unsafe.Add(a, uint32(s+16+z<<2)))
	hC = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < hC {
		en = el
		goto aX
	}
	hD = hC
	em = el
	goto aW
a5:
	if 1073741823 < er {
		goto a7
	}
	hW = er + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hW
	if hW != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a7:
	hX = 0
	o = m.Env.PyList_New(m, hX)
	a = m.M
	if o != 0 {
		goto dd
	}
	lp = hX
	lq = 819
	goto aV
de:
	o9 = *(*int32)(unsafe.Add(a, uint32(c)))
	er = o9
	goto a5
dc:
	hT = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < hT {
		goto a8
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = hU
	if hU != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
a8:
	hV = hL + 1
	o8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if hV < o8 {
		ep = ep + 4
		hL = hV
		goto c9
	}
	goto de
dd:
	hY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hY {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = hY + 1
df:
	hZ = 0
	es = hZ
	P = hZ
	h0 = -1
dg:
	h1 = h0 + 1
	pa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if pa <= h1 {
		goto dh
	}
	pb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(pb+es)))
	h2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < h2 {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = h2 + 1
di:
	if P == 0 {
		goto S
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < h3 {
		goto S
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = h4
	if h4 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
S:
	h5 = m.G1
	pc = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[192])))
	et = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[193])))
	pd = *(*int32)(unsafe.Add(a, uint32(et)+12))
	bn = m.Env.X_PyDict_GetItem_KnownHash(m, pc, et, pd)
	a = m.M
	if bn == 0 {
		goto dj
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < h6 {
		Q = bn
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = h6 + 1
	Q = bn
a9:
	ph = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	pi = m.G32
	if ph == pi {
		goto dk
	}
	aj = 0
	id = -2147483647
	aN = Q
	ie = cX
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aj
	pj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[194])))
	if ak == 0 {
		io = aj
		ip = aN
		goto dm
	}
	ig = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ig {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = ig + 1
dn:
	al = m.Env.PyObject_Vectorcall(m, aN, ie, id, ak)
	a = m.M
	if aj == 0 {
		goto T
	}
	ih = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ih {
		goto T
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ii
	if ii != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
T:
	ij = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ij {
		goto ba
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ik
	if ik != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ba:
	il = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < il {
		goto bb
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = im
	if im != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bb:
	if al != 0 {
		goto do
	}
	in = 0
	io = in
	ip = in
dm:
	eS = io
	eT = 0
	eU = ip
bc:
	kH = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < kH {
		goto bd
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = kI
	if kI != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bd:
	kJ = 0
	ac = o
	a3 = d
	a4 = eS
	a5 = k
	a6 = eT
	a7 = e
	a8 = j
	a9 = 819
	ba = h
	bb = c
	bc = d
	bd = eU
	be = kJ
	bf = 0
	bg = kJ
	goto c
be:
	eR = 0
	eS = eR
	eT = eR
	eU = eR
	goto bc
dh:
	it = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < it {
		goto bf
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = iu
	if iu != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bf:
	if P == 0 {
		goto U
	}
	iv = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < iv {
		goto U
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = iw
	if iw != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
U:
	ix = 0
	r = m.Env.PyList_New(m, ix)
	a = m.M
	if r != 0 {
		goto dp
	}
	C = o
	D = ix
	E = b
	F = k
	G = g
	H = e
	I = j
	J = 820
	K = 0
	L = h
	N = c
	O = d
	goto a
dq:
	is = 0
	eS = is
	eT = al
	eU = is
	goto bc
dj:
	h7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h7 == 0 {
		goto dr
	}
	pe = m.G20
	pf = *(*int32)(unsafe.Add(a, uint32(pe)))
	pg = m.Env.PyErr_GivenExceptionMatches(m, h7, pf)
	a = m.M
	if pg == 0 {
		goto be
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dr:
	h8 = Fn8951(m, et)
	a = m.M
	if h8 == 0 {
		goto be
	}
	Q = h8
	goto a9
dk:
	eu = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	ev = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	h9 = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < h9 {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(ev))) = h9 + 1
ds:
	ia = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < ia {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(eu))) = ia + 1
dt:
	ib = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ib {
		goto bg
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ic
	if ic != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bg:
	aj = ev
	id = 2
	aN = eu
	ie = b + 112
	goto dl
do:
	pk = *(*int32)(unsafe.Add(a, uint32(o)+16))
	ew = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if pk <= ew {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ew + 1
	pl = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(pl+ew<<2))) = al
	c6 = 0
V:
	if c6 == 0 {
		es = es + 4
		P = ai
		h0 = h1
		goto dg
	}
	goto dq
du:
	ex = m.Env.PyList_Append(m, o, al)
	a = m.M
	iq = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < iq {
		c6 = ex
		goto V
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ir
	if ir != 0 {
		c6 = ex
		goto V
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	c6 = ex
	goto V
dp:
	iy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iy {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iy + 1
dv:
	iz = 0
	R = iz
	iA = -1
	ey = iz
dw:
	iB = iA + 1
	pm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if pm <= iB {
		goto dx
	}
	pn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	am = *(*int32)(unsafe.Add(a, uint32(pn+ey)))
	iC = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < iC {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = iC + 1
dy:
	if R == 0 {
		goto W
	}
	iD = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < iD {
		goto W
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = iE
	if iE != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
W:
	iF = m.G1
	po = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[192])))
	ez = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[193])))
	pp = *(*int32)(unsafe.Add(a, uint32(ez)+12))
	bo = m.Env.X_PyDict_GetItem_KnownHash(m, po, ez, pp)
	a = m.M
	if bo == 0 {
		goto dz
	}
	iG = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < iG {
		S = bo
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = iG + 1
	S = bo
bh:
	pt = *(*int32)(unsafe.Add(a, uint32(S)+4))
	pu = m.G32
	if pt == pu {
		goto dA
	}
	iN = -2147483647
	iO = cX
	an = 0
	aO = S
dB:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = an
	pv = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[194])))
	if ao == 0 {
		iX = an
		iY = aO
		goto dC
	}
	iP = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < iP {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = iP + 1
dD:
	ap = m.Env.PyObject_Vectorcall(m, aO, iO, iN, ao)
	a = m.M
	if an == 0 {
		goto X
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < iQ {
		goto X
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = iR
	if iR != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
X:
	iS = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < iS {
		goto bi
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = iT
	if iT != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bi:
	iU = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < iU {
		goto bj
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = iV
	if iV != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bj:
	if ap != 0 {
		goto dE
	}
bk:
	iW = 0
	iX = iW
	iY = iW
dC:
	kC = 0
	kD = iX
	kE = iY
dF:
	kF = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < kF {
		goto bl
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = kG
	if kG != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bl:
	ac = r
	a3 = c
	a4 = 0
	a5 = k
	a6 = kC
	a7 = e
	a8 = j
	a9 = 820
	ba = h
	bb = c
	bc = d
	bd = kD
	be = kE
	bf = o
	bg = 0
	goto c
dx:
	i2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i2 {
		goto bm
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i3
	if i3 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bm:
	if R == 0 {
		goto Y
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < i4 {
		goto Y
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = i5
	if i5 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
Y:
	i6 = 0
	t = m.Env.PyList_New(m, i6)
	a = m.M
	if t != 0 {
		goto dG
	}
	C = o
	D = i6
	E = b
	F = k
	G = g
	H = e
	I = j
	J = 821
	K = r
	L = h
	N = c
	O = d
	goto a
dH:
	i1 = 0
	kC = ap
	kD = i1
	kE = i1
	goto dF
dE:
	pw = *(*int32)(unsafe.Add(a, uint32(r)+16))
	eC = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if pw <= eC {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = eC + 1
	px = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(px+eC<<2))) = ap
	c7 = 0
Z:
	if c7 == 0 {
		R = am
		iA = iB
		ey = ey + 4
		goto dw
	}
	goto dH
dz:
	iH = m.Env.PyErr_Occurred(m)
	a = m.M
	if iH == 0 {
		goto dJ
	}
	pq = m.G20
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	ps = m.Env.PyErr_GivenExceptionMatches(m, iH, pr)
	a = m.M
	if ps == 0 {
		goto bk
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dJ:
	iI = Fn8951(m, ez)
	a = m.M
	if iI == 0 {
		goto bk
	}
	S = iI
	goto bh
dA:
	eA = *(*int32)(unsafe.Add(a, uint32(S)+8))
	eB = *(*int32)(unsafe.Add(a, uint32(S)+12))
	iJ = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < iJ {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(eB))) = iJ + 1
dK:
	iK = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < iK {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(eA))) = iK + 1
dL:
	iL = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < iL {
		goto bn
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = iM
	if iM != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bn:
	iN = 2
	iO = b + 112
	an = eB
	aO = eA
	goto dB
dI:
	eD = m.Env.PyList_Append(m, r, ap)
	a = m.M
	iZ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < iZ {
		c7 = eD
		goto Z
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = i0
	if i0 != 0 {
		c7 = eD
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	c7 = eD
	goto Z
dG:
	i7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < i7 {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = i7 + 1
dM:
	i8 = 0
	i9 = -1
	eE = i8
	T = i8
dN:
	ja = i9 + 1
	py = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if py <= ja {
		goto dO
	}
	pz = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(pz+eE)))
	jb = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < jb {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = jb + 1
dP:
	if T == 0 {
		goto aa
	}
	jc = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < jc {
		goto aa
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = jd
	if jd != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aa:
	je = m.G1
	pA = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[192])))
	eF = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[193])))
	pB = *(*int32)(unsafe.Add(a, uint32(eF)+12))
	bp = m.Env.X_PyDict_GetItem_KnownHash(m, pA, eF, pB)
	a = m.M
	if bp == 0 {
		goto dQ
	}
	jf = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < jf {
		U = bp
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = jf + 1
	U = bp
bo:
	pF = *(*int32)(unsafe.Add(a, uint32(U)+4))
	pG = m.G32
	if pF == pG {
		goto dR
	}
	aP = U
	jm = -2147483647
	jn = cX
	ar = 0
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ar
	pH = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[194])))
	if as == 0 {
		jw = aP
		jx = ar
		goto dT
	}
	jo = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < jo {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = jo + 1
dU:
	at = m.Env.PyObject_Vectorcall(m, aP, jn, jm, as)
	a = m.M
	if ar == 0 {
		goto ab
	}
	jp = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < jp {
		goto ab
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = jq
	if jq != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ab:
	jr = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < jr {
		goto bp
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = js
	if js != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bp:
	jt = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < jt {
		goto bq
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ju
	if ju != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bq:
	if at != 0 {
		goto dV
	}
	jv = 0
	jw = jv
	jx = jv
dT:
	eO = jw
	eP = 0
	eQ = jx
br:
	kA = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < kA {
		goto bs
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = kB
	if kB != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bs:
	ac = t
	a3 = h
	a4 = eO
	a5 = k
	a6 = eP
	a7 = e
	a8 = j
	a9 = 821
	ba = h
	bb = c
	bc = d
	bd = 0
	be = eQ
	bf = o
	bg = r
	goto c
bt:
	eN = 0
	eO = eN
	eP = eN
	eQ = eN
	goto br
dO:
	jB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < jB {
		goto bu
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = jC
	if jC != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bu:
	if T == 0 {
		goto ac
	}
	jD = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < jD {
		goto ac
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = jE
	if jE != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ac:
	jF = m.G1
	pK = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[192])))
	eK = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[195])))
	pL = *(*int32)(unsafe.Add(a, uint32(eK)+12))
	bq = m.Env.X_PyDict_GetItem_KnownHash(m, pK, eK, pL)
	a = m.M
	if bq == 0 {
		goto dW
	}
	jG = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < jG {
		y = bq
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = jG + 1
	y = bq
bv:
	c9 = m.Env.PyList_New(m, int32(1))
	a = m.M
	if c9 != 0 {
		goto dX
	}
	jJ = 0
	kx = jJ
	ky = jJ
	kz = 823
dY:
	bQ = kx
	bR = b
	bS = k
	bT = g
	bU = e
	bV = ky
	bW = kz
	bX = r
	bY = d
	bZ = y
	b0 = 0
	b1 = c
	b2 = h
	b3 = j
	b4 = t
	b5 = o
	goto ap
dZ:
	jA = 0
	eO = jA
	eP = at
	eQ = jA
	goto br
dQ:
	jg = m.Env.PyErr_Occurred(m)
	a = m.M
	if jg == 0 {
		goto d0
	}
	pC = m.G20
	pD = *(*int32)(unsafe.Add(a, uint32(pC)))
	pE = m.Env.PyErr_GivenExceptionMatches(m, jg, pD)
	a = m.M
	if pE == 0 {
		goto bt
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d0:
	jh = Fn8951(m, eF)
	a = m.M
	if jh == 0 {
		goto bt
	}
	U = jh
	goto bo
dR:
	eG = *(*int32)(unsafe.Add(a, uint32(U)+8))
	eH = *(*int32)(unsafe.Add(a, uint32(U)+12))
	ji = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < ji {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(eH))) = ji + 1
d1:
	jj = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < jj {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(eG))) = jj + 1
d2:
	jk = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < jk {
		goto bw
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = jl
	if jl != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bw:
	aP = eG
	jm = 2
	jn = b + 112
	ar = eH
	goto dS
dV:
	pI = *(*int32)(unsafe.Add(a, uint32(t)+16))
	eI = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if pI <= eI {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = eI + 1
	pJ = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(pJ+eI<<2))) = at
	c8 = 0
ad:
	if c8 == 0 {
		i9 = ja
		eE = eE + 4
		T = aq
		goto dN
	}
	goto dZ
d3:
	eJ = m.Env.PyList_Append(m, t, at)
	a = m.M
	jy = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < jy {
		c8 = eJ
		goto ad
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = jz
	if jz != 0 {
		c8 = eJ
		goto ad
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	c8 = eJ
	goto ad
ae:
	C = o
	D = t
	E = b
	F = k
	G = g
	H = e
	I = j
	J = 822
	K = r
	L = h
	N = c
	O = d
	goto a
dW:
	jH = m.Env.PyErr_Occurred(m)
	a = m.M
	if jH == 0 {
		goto d4
	}
	pM = m.G20
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	pO = m.Env.PyErr_GivenExceptionMatches(m, jH, pN)
	a = m.M
	if pO == 0 {
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d4:
	jI = Fn8951(m, eK)
	a = m.M
	if jI == 0 {
		goto ae
	}
	y = jI
	goto bv
dX:
	jK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < jK {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = jK + 1
d5:
	pP = *(*int32)(unsafe.Add(a, uint32(c9)+12))
	*(*int32)(unsafe.Add(a, uint32(pP))) = n
	au = m.Env.PyList_New(m, int32(1))
	a = m.M
	if au != 0 {
		goto d6
	}
	da = c9
	db = 823
	dc = 0
af:
	ka = da
	kb = 0
	kc = db
	kd = dc
d7:
	dk = 0
	dl = ka
	dm = b
	dn = k
	do = g
	dp = e
	dq = kb
	dr = kc
	ds = r
	dt = d
	du = y
	dv = kd
	dw = c
	dx = h
	dy = j
	dz = t
	dA = o
	goto b8
bx:
	kx = 0
	ky = kv
	kz = kw
	goto dY
d8:
	ke = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ke {
		goto by
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = kf
	if kf != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
by:
	kg = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < kg {
		goto bz
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = kh
	if kh != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bz:
	pU = *(*int32)(unsafe.Add(a, uint32(y)+4))
	pV = m.G32
	if pU == pV {
		goto d9
	}
	aT = 0
	km = -2147483647
	bs = y
	kn = cX
ea:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aT
	ko = Fn8941(m, bs, kn, km)
	a = m.M
	if aT == 0 {
		goto ag
	}
	kp = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < kp {
		goto ag
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = kq
	if kq != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ag:
	kr = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < kr {
		goto bA
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = ks
	if ks != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
bA:
	kt = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < kt {
		goto bB
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = ku
	if ku != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
bB:
	if ko == 0 {
		goto ae
	}
	cA = o
	cB = t
	cC = ko
	aD = b
	cD = k
	dN = g
	cE = e
	cF = j
	cG = r
	cH = h
	cI = c
	cJ = d
	goto al
bC:
	ka = j6
	kb = j7
	kc = j8
	kd = j9
	goto d7
eb:
	j5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < j5 {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = j5 + 1
ec:
	pT = *(*int32)(unsafe.Add(a, uint32(az)+12))
	*(*int32)(unsafe.Add(a, uint32(pT))) = h
	br = m.Env.PyNumber_Add(m, ay, az)
	a = m.M
	if br != 0 {
		goto d8
	}
	j6 = ay
	j7 = az
	j8 = j4
	j9 = j3
	goto bC
d6:
	pQ = *(*int32)(unsafe.Add(a, uint32(au)+12))
	*(*int32)(unsafe.Add(a, uint32(pQ))) = c9
	aQ = m.Env.PyNumber_Add(m, au, o)
	a = m.M
	if aQ == 0 {
		kv = au
		kw = 823
		goto bx
	}
	jL = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < jL {
		goto bD
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = jM
	if jM != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bD:
	aR = m.Env.PyNumber_Add(m, aQ, r)
	a = m.M
	if aR == 0 {
		da = aQ
		db = 824
		dc = 0
		goto af
	}
	jN = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < jN {
		goto bE
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = jO
	if jO != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bE:
	av = m.Env.PyNumber_Add(m, aR, t)
	a = m.M
	if av == 0 {
		kv = aR
		kw = 824
		goto bx
	}
	jP = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < jP {
		goto bF
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = jQ
	if jQ != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bF:
	jR = 0
	aw = m.Env.PyList_New(m, int32(1))
	a = m.M
	if aw == 0 {
		da = av
		db = 825
		dc = jR
		goto af
	}
	jS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jS {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = jS + 1
ed:
	pR = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	*(*int32)(unsafe.Add(a, uint32(pR))) = d
	aS = m.Env.PyNumber_Add(m, av, aw)
	a = m.M
	if aS == 0 {
		j6 = av
		j7 = aw
		j8 = 824
		j9 = jR
		goto bC
	}
	jT = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < jT {
		goto bG
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = jU
	if jU != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bG:
	jV = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < jV {
		goto bH
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = jW
	if jW != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bH:
	ax = m.Env.PyList_New(m, int32(1))
	a = m.M
	if ax != 0 {
		goto ee
	}
	jY = 0
ef:
	bQ = 0
	bR = b
	bS = k
	bT = g
	bU = e
	bV = jY
	bW = 825
	bX = r
	bY = d
	bZ = y
	b0 = aS
	b1 = c
	b2 = h
	b3 = j
	b4 = t
	b5 = o
	goto ap
eg:
	jZ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < jZ {
		goto bI
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = j0
	if j0 != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bI:
	j1 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < j1 {
		goto bJ
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = j2
	if j2 != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bJ:
	j3 = 0
	j4 = 825
	az = m.Env.PyList_New(m, int32(1))
	a = m.M
	if az != 0 {
		goto eb
	}
	da = ay
	db = j4
	dc = j3
	goto af
ee:
	jX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jX {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = jX + 1
eh:
	pS = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	*(*int32)(unsafe.Add(a, uint32(pS))) = c
	ay = m.Env.PyNumber_Add(m, aS, ax)
	a = m.M
	if ay != 0 {
		goto eg
	}
	jY = ax
	goto ef
d9:
	eL = *(*int32)(unsafe.Add(a, uint32(y)+8))
	eM = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ki = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < ki {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(eM))) = ki + 1
ei:
	kj = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < kj {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(eL))) = kj + 1
ej:
	kk = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < kk {
		goto bK
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = kl
	if kl != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bK:
	aT = eM
	km = 2
	bs = eL
	kn = b + 112
	goto ea
bL:
	ln = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ln {
		z = aU
		goto e
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = lo
	if lo != 0 {
		z = aU
		goto e
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	z = aU
	goto e
cZ:
	kP = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < kP {
		goto bM
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = kQ
	if kQ != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bM:
	if kO == 0 {
		z = aU
		goto e
	}
	pW = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[185])))
	pX = *(*int32)(unsafe.Add(a, uint32(n)+4))
	kS = *(*int32)(unsafe.Add(a, uint32(pX)+72))
	if kS == 0 {
		goto ek
	}
	pY = m.T0[kS].(func(*base.Module, int32, int32) int32)(m, n, kR)
	a = m.M
	A = pY
el:
	eV = 812
	bt = 0
	if A != 0 {
		goto em
	}
	e3 = s
	e4 = eV
	e5 = h
	e6 = c
	e7 = d
	e8 = bt
	goto M
ek:
	pZ = m.Env.PyObject_GetAttr(m, n, kR)
	a = m.M
	A = pZ
	goto el
em:
	kT = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[196])))
	kU = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[197])))
	if kU < 1 {
		goto bN
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(de)+16))
	if p0 != 20 {
		goto bN
	}
	kV = m.G1
	kW = kU + -1
	*(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[197]))) = kW
	aV = *(*int32)(unsafe.Add(a, uint32(kV+991316+kW<<2)+2796))
	*(*int32)(unsafe.Add(a, uint32(aV)+16)) = 0
	mY = 0
	*(*int64)(unsafe.Add(a, uint32(aV)+8)) = mY
	*(*int64)(unsafe.Add(a, uint32(aV))) = mY
	p1 = m.Env.PyObject_Init(m, aV, de)
	a = m.M
	m.Env.PyObject_GC_Track(m, aV)
	a = m.M
	ab = aV
en:
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = g
	k1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < k1 {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = k1 + 1
eo:
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = A
	k2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < k2 {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = k2 + 1
ep:
	p3 = m.G2
	bu = m.G1
	p4 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[198])))
	p5 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[199])))
	p6 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[200])))
	p7 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[201])))
	p8 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[202])))
	V = Fn9187(m, p4, p3+5133, p5, ab, p6, p7, p8)
	a = m.M
	if V == 0 {
		bv = ab
		goto ah
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < k3 {
		goto bO
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = k4
	if k4 != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bO:
	k5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < k5 {
		goto bP
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = k6
	if k6 != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bP:
	p9 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+60)))
	qa = 1
	*(*uint8)(unsafe.Add(a, uint32(V)+60)) = uint8(qa)
	k7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = k7
	if p9 == k7 {
		goto eq
	}
	qb = m.G1
	qc = m.G34
	qd = *(*int32)(unsafe.Add(a, uint32(qc)))
	m.Env.PyErr_SetString(m, qd, qb+58699)
	a = m.M
	lc = bt
er:
	ld = 0
	lH = s
	lI = ld
	lJ = V
	lK = eV
	lL = h
	lM = c
	lN = d
	lO = lc
	lP = ld
	goto aR
es:
	le = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < le {
		goto bQ
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = lf
	if lf != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bQ:
	qg = m.G26
	if B == qg {
		goto bR
	}
	qh = m.G14
	if B == qh {
		goto bR
	}
	qi = m.G5
	if B != qi {
		goto et
	}
bR:
	qj = m.G26
	li = base.B2i32(B == qj)
eu:
	lj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < lj {
		goto bS
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = lk
	if lk != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bS:
	if li != 0 {
		z = aU
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)+8))
	eW = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eW {
		eX = eW
		goto ev
	}
	ll = eW + 1
	*(*int32)(unsafe.Add(a, uint32(W))) = ll
	eX = ll
ev:
	lm = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if lm <= dg {
		goto bT
	}
	if dg <= lm>>1 {
		goto bT
	}
	if 1073741823 < eX {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = eX + 1
ew:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dg + 1
	qk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(qk+dg<<2))) = W
	goto bL
eq:
	qe = m.G5
	qf = Fn8971(m, V, qe, b+112)
	a = m.M
	lb = 0
	*(*uint8)(unsafe.Add(a, uint32(V)+60)) = uint8(lb)
	B = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if B != 0 {
		goto es
	}
	lc = lb
	goto er
ah:
	df = 812
	k8 = m.G1
	Fn8953(m, k8+35541, df, k8+1770)
	a = m.M
	k9 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < k9 {
		aW = A
		aX = df
		aY = bt
		goto f
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = la
	if la != 0 {
		aW = A
		aX = df
		aY = bt
		goto f
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
	aW = A
	aX = df
	aY = bt
	goto f
bN:
	p2 = *(*int32)(unsafe.Add(a, uint32(de)+152))
	kX = m.T0[p2].(func(*base.Module, int32, int32) int32)(m, de, 0)
	a = m.M
	if kX != 0 {
		ab = kX
		goto en
	}
	kY = m.G5
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	if 1073741823 < kZ {
		bv = kY
		goto ah
	}
	k0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(k0))) = kZ + 1
	bv = k0
	goto ah
et:
	lg = 0
	lh = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if lh < lg {
		aW = B
		aX = eV
		aY = lg
		goto f
	}
	li = lh
	goto eu
bT:
	ql = m.Env.PyList_Append(m, c, W)
	a = m.M
	if ql != -1 {
		goto bL
	}
	aW = W
	aX = 816
	aY = 0
	goto f
}
