//go:build !arm64 && !amd64

package p38

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p37"
	"unsafe"
)

func Fn347(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G30
	d = m.G31
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn3980(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var aQ, j9, b, dC, ka, kb, aR, cm, dD, dE, dF, kc, kd, ke, kf, kg int32
	var kh, ki, kj, dG, dH, kk, aS, dI, aT, cn, kl, aU, dJ, dK, j, km int32
	var co, dL, dM, cp, aV, aW, u, cq, c, cr, d, cs, e, ct, v, cu int32
	var w, cv, bc, cw, dN, dO, r, kn, cx, aB, ko, dP, cy, dQ, cz, dR int32
	var kp, W, f, i, dS, dT, kq, kr, k, dU, dV, bE, aX, dW, ks, kt int32
	var dX, dY, cA, dZ, ku, d0, cB, d1, d2, bd, kv, kw, kx, ky, cC, d3 int32
	var d4, kz, kA, kB, bF, d5, cD, d6, be, d7, s, d8, d9, cE, kC, cF int32
	var aY, ea, eb, ec, ed, kD, ee, ef, kE, kF, kG, kH, kI, eg, eh, ei int32
	var ej, ek, el, em, en, bf, l, eo, ep, eq, at, er, es, et, kJ, eu int32
	var kK, ev, kL, kM, x, kN, kO, kP, kQ, ew, ex, ey, ez, eA, eB, eC int32
	var eD, kR, cG, kS, bg, eE, eF, kT, kU, kV, eG, X, kW, eH, kX, eI int32
	var kY, kZ, z, eJ, eK, eL, k0, k1, bG, bH, eM, eN, eO, eP, bh, aZ int32
	var eQ, eR, k2, k3, bi, eS, eT, eU, eV, cH, eW, eX, eY, k4, a0, k5 int32
	var k6, k7, eZ, bj, e0, e1, e2, e3, e4, Y, e5, k8, k9, la, e6, e7 int32
	var lb, e8, e9, lc, ld, cI, fa, fb, le, fc, lf, lg, au, fd, fe, ff int32
	var lh, av, fg, li, lj, aC, fh, fi, fj, fk, fl, fm, fn, lk, aw, fo int32
	var ll, lm, bk, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB int32
	var fC, fD, bI, bJ, bK, bL, bl, bm, A, B, C, D, bM, fE, fF, ax int32
	var E, g, h, fG, bN, fH, fI, fJ, fK, fL, bO, fM, fN, cJ, fO, ln int32
	var aD, ay, lo, fP, lp, lq, lr, ls, lt, cK, fQ, fR, cL, lu, fS, cM int32
	var fT, lv, lw, cN, fU, cO, fV, fW, cP, fX, fY, fZ, bP, f0, f1, f2 int32
	var bQ, f3, f4, f5, f6, f7, f8, f9, ga, cQ, lx, n, bn, ly, aE, lz int32
	var y, lA, lB, lC, bo, cR, cS, gb, gc, cT, cU, gd, cV, lD, cW, ge int32
	var lE, gf, cX, gg, cY, cZ, gh, gi, c0, gj, lF, t, bR, lG, lH, lI int32
	var lJ, gk, bS, aF, gl, gm, gn, lK, gp, lL, gq, gr, gs, bT, gt, gu int32
	var gv, gw, lM, gx, lN, gy, lO, lP, lQ, aG, az, lR, gz, lS, lT, lU int32
	var lV, lW, c1, gA, gB, c2, lX, gC, c3, gD, lY, lZ, c4, gE, p, gF int32
	var l9, gG, ma, gH, mb, mc, o, aA, gI, md, c5, me, bp, gJ, gK, mf int32
	var mg, mh, gL, Z, mi, gM, mj, gN, mk, ml, aH, gO, gP, c6, gQ, gR int32
	var gS, gT, mm, c7, mn, bq, gU, gV, mo, mp, mq, gW, aa, mr, gX, ms int32
	var gY, mt, mu, aI, gZ, g0, c8, g1, g2, g3, g4, g5, g6, g7, mv, c9 int32
	var mw, br, g8, g9, mx, my, mz, ha, ab, mA, hb, mB, hc, mC, mD, aJ int32
	var hd, he, hf, da, hg, hh, hi, hj, mE, db, mF, bs, hk, hl, mG, mH int32
	var mI, hm, ac, mJ, hn, mK, ho, mL, mM, aK, hp, hq, hr, hs, ht, hu int32
	var hv, hw, hx, mN, mO, mP, bU, hy, hz, hA, hB, hC, dc, q, dd, hD int32
	var hE, mQ, mR, mS, bV, mT, mU, mV, hF, hG, mW, de, mX, bt, hH, hI int32
	var mY, mZ, m0, hJ, ad, m1, hK, m2, hL, m3, m4, ae, hM, hN, m5, m6 int32
	var df, dg, hO, hP, hQ, hR, hS, bu, a1, hT, a2, hU, hV, hW, hX, hY int32
	var hZ, m7, m8, m9, h0, h1, na, nb, bW, h2, h3, h4, h5, aL, h6, h7 int32
	var h8, h9, ia, nc, nd, bv, ib, ic, id, ne, nf, bX, ie, ig, ih, ii int32
	var ij, ik, il, im, ng, dh, nh, bw, in, io, ni, nj, nk, ip, af, nl int32
	var iq, nm, ir, nn, no, aM, is, it, iu, np, iv, nq, iw, nr, ns, a3 int32
	var nt, nu, bY, ix, iy, iz, iA, iB, iC, bx, iD, iE, iF, iG, bZ, iH int32
	var iI, iJ, b0, iK, iL, iM, b1, iN, iO, iP, b2, iQ, iR, iS, iT, iU int32
	var iV, iW, iX, ag, ah, ai, aj, di, dj, dk, iY, iZ, i0, i1, i2, dl int32
	var by, dm, dn, do, b3, b4, b5, b6, F, G, aN, H, I, J, bz, b7 int32
	var i3, i4, i5, i6, i7, i8, i9, ja, jb, jc, jd, ak, dp, nv, je, jf int32
	var dq, jg, bA, jh, dr, ji, jj, bB, bC, jk, jl, jm, b8, jn, jo, jp int32
	var jq, jr, js, a4, b9, ca, nw, nx, cb, jt, ju, jv, jw, jx, jy, ds int32
	var al, am, an, ao, ap, aq, jz, cc, jA, jB, jC, jD, jE, jF, dt, du int32
	var dv, dw, dx, K, L, N, O, P, dy, cd, ce, cf, cg, ch, ci, jG int32
	var ny, nz, nA, jH, jI, jJ, jK, jL, dz, dA, dB, bD, ar, as, a5, a6 int32
	var a7, a8, a9, ba, bb, cj, jM, jN, jO, jP, ck, jQ, jR, cl, jS, jT int32
	var jU, aO, aP, Q, R, S, T, U, V, jV, jW, jX, jY, jZ, j0, j1 int32
	var j2, j3, j4, j5, j6 int32
	var nB, nC, j7, j8 int64
	var nD float64
	_, _, _, _ = ky, kB, kG, nx
	aQ = 0
	j9 = m.G0
	b = j9 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aQ
	dC = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	ka = m.G36
	kb = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[0])))
	if dC != ka {
		goto bN
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if cm&1 == 0 {
		goto bO
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dD {
		aT = aR
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = dD + 1
	aT = aR
ay:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aT
	kl = m.G53
	aU = Fn3797(m, kl, b+52, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aU
	dJ = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dJ {
		goto az
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dK
	if dK != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
az:
	if aU == 0 {
		goto aA
	}
	j = m.Env.PyObject_GetIter(m, aU)
	a = m.M
	if j == 0 {
		goto aA
	}
	km = *(*int32)(unsafe.Add(a, uint32(j)+4))
	co = *(*int32)(unsafe.Add(a, uint32(km)+112))
	if co != 0 {
		goto bP
	}
	dz = j
	dA = 177
	dB = cn
aB:
	bD = 0
	ar = b
	as = dz
	a5 = dA
	a6 = dB
	a7 = bD
	a8 = bD
	a9 = bD
	ba = bD
	bb = bD
h:
	cj = *(*int32)(unsafe.Add(a, uint32(ar)+124))
	if cj == 0 {
		goto r
	}
	jM = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < jM {
		goto r
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = jN
	if jN != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
r:
	if as == 0 {
		goto s
	}
	jO = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < jO {
		goto s
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = jP
	if jP != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
s:
	ck = *(*int32)(unsafe.Add(a, uint32(ar)+120))
	if ck == 0 {
		goto t
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < jQ {
		goto t
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = jR
	if jR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
t:
	cl = *(*int32)(unsafe.Add(a, uint32(ar)+116))
	if cl == 0 {
		goto u
	}
	jS = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < jS {
		goto u
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = jT
	if jT != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
u:
	jU = m.G1
	Fn3792(m, jU+41858, a5, jU+969)
	a = m.M
	aO = ar
	aP = 0
	Q = a6
	R = a7
	S = a8
	T = a9
	U = ba
	V = bb
e:
	if V == 0 {
		goto v
	}
	jV = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < jV {
		goto v
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = jW
	if jW != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
v:
	if U == 0 {
		goto w
	}
	jX = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < jX {
		goto w
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = jY
	if jY != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
w:
	if T == 0 {
		goto x
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < jZ {
		goto x
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = j0
	if j0 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
x:
	if S == 0 {
		goto y
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < j1 {
		goto y
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = j2
	if j2 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
y:
	if R == 0 {
		goto z
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < j3 {
		goto z
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = j4
	if j4 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
z:
	if Q == 0 {
		goto A
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < j5 {
		goto A
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = j6
	if j6 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
A:
	m.G0 = aO + 128
	return aP
i:
	if aS != 0 {
		aT = aS
		goto ay
	}
	dI = 0
	dz = dI
	dA = 177
	dB = dI
	goto aB
bQ:
	dG = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	if dE != 0 {
		goto bR
	}
	dH = dG
bS:
	kk = m.Env.PyLong_FromLong(m, dH+1)
	a = m.M
	aS = kk
	goto i
bN:
	kh = m.G35
	if dC != kh {
		goto bT
	}
	nD = *(*float64)(unsafe.Add(a, uint32(l5)+8))
	ki = m.Env.PyFloat_FromDouble(m, base.F64_add(nD, float64(1)))
	a = m.M
	aS = ki
	goto i
bO:
	dE = cm & 2
	dF = int32(uint32(cm) >> 3)
	if dF == 1 {
		goto bQ
	}
	if dF != 2 {
		goto bU
	}
	nB = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+16)))
	nC = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+12)))
	j7 = nB<<30 | nC
	if dE != 0 {
		goto bV
	}
	j8 = j7
bW:
	kc = m.Env.PyLong_FromLongLong(m, j8+1)
	a = m.M
	aS = kc
	goto i
bU:
	kd = m.G36
	ke = *(*int32)(unsafe.Add(a, uint32(kd)+48))
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	kg = m.T0[kf].(func(*base.Module, int32, int32) int32)(m, l5, aR)
	a = m.M
	aS = kg
	goto i
bV:
	j8 = 0 - j7
	goto bW
bT:
	kj = m.Env.PyNumber_Add(m, l5, aR)
	a = m.M
	aS = kj
	goto i
bR:
	dH = 0 - dG
	goto bS
aA:
	dz = 0
	dA = 177
	dB = cn
	goto aB
bP:
	dL = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dL {
		goto aC
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = dM
	if dM != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aC:
	cp = m.T0[co].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cp
	if cp != 0 {
		goto bX
	}
	aV = 0
	cd = aV
	ce = aV
	cf = aV
	cg = aV
	ch = aV
	ci = aV
bY:
	jG = m.Env.PyErr_Occurred(m)
	a = m.M
	if jG == 0 {
		goto aD
	}
	ny = m.G22
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	nA = Fn3843(m, jG, nz)
	a = m.M
	if nA != 0 {
		goto bZ
	}
	ar = b
	as = j
	a5 = 177
	a6 = cd
	a7 = ce
	a8 = cf
	a9 = cg
	ba = ch
	bb = ci
	goto h
bX:
	aW = 0
	cq = cp
	cr = aW
	cs = aW
	ct = aW
	cu = aW
	cv = aW
	cw = aW
	u = cq
	c = cr
	d = cs
	e = ct
	v = cu
	w = cv
	bc = cw
b0:
	if bc == 0 {
		goto B
	}
	dN = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < dN {
		goto B
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = dO
	if dO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
B:
	r = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	kn = *(*int32)(unsafe.Add(a, uint32(r)+92))
	cx = kn
b1:
	aB = *(*int32)(unsafe.Add(a, uint32(cx)))
	if aB == 0 {
		goto b2
	}
	ko = m.G5
	if aB != ko {
		goto b3
	}
b2:
	dP = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	if dP != 0 {
		cx = dP
		goto b1
	}
	cy = 0
	W = cy
	f = cy
	i = cy
b4:
	dS = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < dS {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = dS + 1
b5:
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dT
	kq = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
	k = m.Env.PyObject_VectorcallMethod(m, kr, b+48, int32(-2147483647), dT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = k
	dU = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < dU {
		goto aE
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = dV
	if dV != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
aE:
	bE = 0
	aX = 179
	if k == bE {
		A = bE
		B = aX
		C = v
		D = w
		goto d
	}
	dW = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ks = m.G21
	if dW == ks {
		goto b6
	}
	kt = m.G20
	if dW != kt {
		goto b7
	}
	dX = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if dX != 2 {
		bd = dX
		goto aF
	}
	dY = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(dY)))
	dZ = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < dZ {
		d0 = dY
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = dZ + 1
	ku = *(*int32)(unsafe.Add(a, uint32(k)+12))
	d0 = ku
b8:
	cB = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < d1 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = d1 + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cB
	be = cA
aG:
	d7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if d7 <= 1073741823 {
		goto ca
	}
	bf = b + 124
	l = be
k:
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(bf))) = eo
	if w == eo {
		goto C
	}
	ep = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ep {
		goto C
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eq
	if eq != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
C:
	at = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if v == 0 {
		goto D
	}
	er = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < er {
		goto D
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = es
	if es != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
D:
	et = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = et
	kJ = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[2])))
	kK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(kK)+72))
	if ev == et {
		goto cb
	}
	kL = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, l0, eu)
	a = m.M
	x = kL
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = x
	if x != 0 {
		goto cd
	}
	ax = 0
	E = 180
	g = at
	h = l
l:
	fG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fG
	bN = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bN == fG {
		goto E
	}
	fH = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < fH {
		goto E
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = fI
	if fI != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
E:
	fJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fJ
	if ax == fJ {
		goto F
	}
	fK = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fK {
		goto F
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fL
	if fL != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
F:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bO == 0 {
		goto G
	}
	fM = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < fM {
		goto G
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = fN
	if fN != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
G:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cJ
	fO = *(*int32)(unsafe.Add(a, uint32(r)+88))
	ln = m.G78
	if fO != 0 {
		goto ce
	}
	n = 0
	bn = cJ
aH:
	ly = m.G77
	aE = *(*int32)(unsafe.Add(a, uint32(ly)))
	lz = m.G76
	if n == aE {
		aF = bn
		goto H
	}
	y = *(*int32)(unsafe.Add(a, uint32(lz)))
	if n == y {
		aF = bn
		goto H
	}
	lA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	lB = *(*int32)(unsafe.Add(a, uint32(lA)+84))
	if -1 < lB {
		goto aI
	}
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if lC&64 == 0 {
		goto aI
	}
	if aE == 0 {
		goto cf
	}
	bo = 1
	if n == aE {
		t = bo
		goto a
	}
	if n == y {
		t = bo
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(n)+172))
	if cR != 0 {
		goto cg
	}
	cS = n
ch:
	if cS == 0 {
		goto ci
	}
	gb = *(*int32)(unsafe.Add(a, uint32(cS)+128))
	if gb != aE {
		cS = gb
		goto ch
	}
	t = bo
a:
	bR = t
I:
	gk = bR
	bS = bn
cj:
	if gk == 0 {
		goto ck
	}
	aF = bS
H:
	gl = 0
	*(*int32)(unsafe.Add(a, uint32(r)+88)) = gl
	if aF == gl {
		goto J
	}
	gm = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < gm {
		goto J
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = gn
	if gn != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
J:
	lK = m.G5
	gp = *(*int32)(unsafe.Add(a, uint32(lK)))
	if 1073741823 < gp {
		goto cl
	}
	lL = m.G5
	*(*int32)(unsafe.Add(a, uint32(lL))) = gp + 1
cl:
	gq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gq {
		goto aJ
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gr
	if gr != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aJ:
	gs = *(*int32)(unsafe.Add(a, uint32(r)+92))
	bT = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = W
	if bT == 0 {
		goto K
	}
	gt = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < gt {
		goto K
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = gu
	if gu != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
K:
	if f == 0 {
		goto L
	}
	gv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gv {
		goto L
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gw
	if gw != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	lM = m.G5
	if i == 0 {
		aO = b
		aP = lM
		Q = c
		R = d
		S = e
		T = g
		U = h
		V = u
		goto e
	}
	gx = *(*int32)(unsafe.Add(a, uint32(i)))
	lN = m.G5
	if 1073741823 < gx {
		aO = b
		aP = lN
		Q = c
		R = d
		S = e
		T = g
		U = h
		V = u
		goto e
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gy
	lO = m.G5
	if gy != 0 {
		aO = b
		aP = lO
		Q = c
		R = d
		S = e
		T = g
		U = h
		V = u
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	lP = m.G5
	aO = b
	aP = lP
	Q = c
	R = d
	S = e
	T = g
	U = h
	V = u
	goto e
cm:
	cd = K
	ce = L
	cf = N
	cg = O
	ch = P
	ci = u
	goto bY
b3:
	dQ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dQ {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = dQ + 1
cn:
	cz = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < dR {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = dR + 1
co:
	kp = m.Env.PyException_GetTraceback(m, aB)
	a = m.M
	W = aB
	f = cz
	i = kp
	goto b4
b:
	dy = m.T0[co].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dy
	if dy != 0 {
		cq = dy
		cr = K
		cs = L
		ct = N
		cu = O
		cv = P
		cw = u
		u = cq
		c = cr
		d = cs
		e = ct
		v = cu
		w = cv
		bc = cw
		goto b0
	}
	goto cm
M:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	K = dt
	L = du
	N = dv
	O = dw
	P = dx
	goto b
f:
	jz = *(*int32)(unsafe.Add(a, uint32(r)+92))
	cc = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = W
	if cc == 0 {
		goto N
	}
	jA = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < jA {
		goto N
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = jB
	if jB != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
N:
	if f == 0 {
		goto O
	}
	jC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < jC {
		goto O
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = jD
	if jD != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
O:
	if i == 0 {
		ar = b
		as = j
		a5 = al
		a6 = am
		a7 = an
		a8 = ao
		a9 = ap
		ba = aq
		bb = u
		goto h
	}
	jE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < jE {
		ar = b
		as = j
		a5 = al
		a6 = am
		a7 = an
		a8 = ao
		a9 = ap
		ba = aq
		bb = u
		goto h
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = jF
	if jF != 0 {
		ar = b
		as = j
		a5 = al
		a6 = am
		a7 = an
		a8 = ao
		a9 = ap
		ba = aq
		bb = u
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	ar = b
	as = j
	a5 = al
	a6 = am
	a7 = an
	a8 = ao
	a9 = ap
	ba = aq
	bb = u
	goto h
d:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bM == 0 {
		ax = A
		E = B
		g = C
		h = D
		goto l
	}
	fE = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < fE {
		ax = A
		E = B
		g = C
		h = D
		goto l
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = fF
	if fF != 0 {
		ax = A
		E = B
		g = C
		h = D
		goto l
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	ax = A
	E = B
	g = C
	h = D
	goto l
P:
	A = aY
	B = aX
	C = v
	D = w
	goto d
aK:
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
	bf = em
	l = en
	goto k
ca:
	ej = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ej
	ek = b + 124
	if ej != 0 {
		bf = ek
		l = be
		goto k
	}
	el = k
	em = ek
	en = be
	goto aK
b7:
	s = m.Env.PyObject_GetIter(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = s
	if s == 0 {
		A = bE
		B = aX
		C = v
		D = w
		goto d
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d8 {
		goto aL
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d9
	if d9 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aL:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cE
	kC = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(kC)+112))
	aY = m.T0[cF].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if aY == cE {
		eb = cE
		goto cp
	}
	ea = m.T0[cF].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ea
	if ea != 0 {
		goto cq
	}
	eb = 1
cp:
	ec = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ec {
		goto aM
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ed
	if ed != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	kD = Fn3973(m)
	a = m.M
	if kD != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eb
	ee = m.G1
	if aY != 0 {
		goto cr
	}
	ef = 24710
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ee + ef
	kE = m.G25
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	kG = m.Env.PyErr_Format(m, kF, ee+49421, b+32)
	a = m.M
	goto P
ct:
	bF = *(*int32)(unsafe.Add(a, uint32(k)+16))
	d5 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < d5 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = d5 + 1
cu:
	cD = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cD
	d6 = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < d6 {
		be = bF
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = d6 + 1
	be = bF
	goto aG
aF:
	if bd < 3 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	kv = m.G1
	kw = m.G25
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	ky = m.Env.PyErr_Format(m, kx, kv+98363, b)
	a = m.M
	A = bE
	B = aX
	C = v
	D = w
	goto d
b6:
	d2 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if d2 == 2 {
		goto ct
	}
	bd = d2
	goto aF
cv:
	cC = 0
	if bd < cC {
		A = cC
		B = aX
		C = v
		D = w
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bd
	d3 = m.G1
	if bd == 1 {
		goto cw
	}
	d4 = 24710
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d3 + d4
	kz = m.G25
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	kB = m.Env.PyErr_Format(m, kA, d3+49421, b+16)
	a = m.M
	A = cC
	B = aX
	C = v
	D = w
	goto d
cw:
	d4 = 98896
	goto cx
cq:
	kH = m.T0[cF].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	kI = Fn3972(m, kH, 2)
	a = m.M
	if kI < 0 {
		goto P
	}
	eg = *(*int32)(unsafe.Add(a, uint32(s)))
	if eg <= 1073741823 {
		goto cy
	}
	bf = b + 116
	l = aY
	goto k
cr:
	ef = 98896
	goto cs
cy:
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eh
	ei = b + 116
	if eh == 0 {
		el = s
		em = ei
		en = aY
		goto aK
	}
	bf = ei
	l = aY
	goto k
cb:
	kM = m.Env.PyObject_GetAttr(m, l0, eu)
	a = m.M
	x = kM
	goto cc
cd:
	kN = m.G31
	if x == kN {
		goto aN
	}
	kO = m.G30
	if x == kO {
		goto aN
	}
	kP = m.G5
	if x != kP {
		goto cz
	}
aN:
	kQ = m.G31
	ey = base.B2i32(x == kQ)
cA:
	ez = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ez {
		goto aO
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eA
	if eA != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aO:
	eB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eB
	if ey == eB {
		goto cB
	}
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eC
	eD = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[3])))
	cG = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[4])))
	kS = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, kR, cG, kS)
	a = m.M
	if bg == eC {
		goto cC
	}
	eE = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < eE {
		X = bg
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = eE + 1
	X = bg
aP:
	kW = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[5])))
	kX = *(*int32)(unsafe.Add(a, uint32(X)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(kX)+72))
	if eI == 0 {
		goto cD
	}
	kY = m.T0[eI].(func(*base.Module, int32, int32) int32)(m, X, eH)
	a = m.M
	z = kY
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = z
	eJ = 181
	if z == 0 {
		bl = X
		bm = eJ
		goto m
	}
	eK = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eK {
		goto aQ
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eL
	if eL != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aQ:
	k0 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	k1 = m.G43
	if k0 == k1 {
		goto cF
	}
	bh = z
	aZ = 0
	eQ = -2147483644
	eR = b + 48 | 4
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l4
	k2 = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k3
	bi = Fn3797(m, bh, eR, eQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bi
	if aZ == 0 {
		goto Q
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eS {
		goto Q
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eT
	if eT != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	eU = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < eU {
		goto aR
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = eV
	if eV != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
aR:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cH
	if bi == cH {
		bl = cH
		bm = eJ
		goto m
	}
	eW = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < eW {
		goto aS
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = eX
	if eX != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l
	eY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eY {
		a0 = l
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = eY + 1
	k4 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	a0 = k4
cH:
	k5 = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a0
	k6 = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[7])))
	eZ = 0
	bj = m.Env.PyObject_VectorcallMethod(m, k7, b+48, int32(-2147483646), eZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bj
	if a0 == eZ {
		goto R
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < e0 {
		goto R
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = e1
	if e1 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
R:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e2
	if bj != 0 {
		goto cI
	}
	bl = e2
	bm = 183
m:
	A = bl
	B = bm
	C = at
	D = l
	goto d
cz:
	ew = 0
	ex = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if ew <= ex {
		ey = ex
		goto cA
	}
	bl = ew
	bm = 180
	goto m
aT:
	bl = 0
	bm = 181
	goto m
cC:
	eF = m.Env.PyErr_Occurred(m)
	a = m.M
	if eF == 0 {
		goto cJ
	}
	kT = m.G11
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	kV = m.Env.PyErr_GivenExceptionMatches(m, eF, kU)
	a = m.M
	if kV == 0 {
		goto aT
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cJ:
	eG = Fn3813(m, cG)
	a = m.M
	if eG == 0 {
		goto aT
	}
	X = eG
	goto aP
cD:
	kZ = m.Env.PyObject_GetAttr(m, X, eH)
	a = m.M
	z = kZ
	goto cE
cF:
	bG = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(z)+8))
	eM = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < eM {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = eM + 1
cK:
	eN = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < eN {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = eN + 1
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bH
	eO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eO {
		goto aU
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eP
	if eP != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aU:
	bh = bH
	aZ = bG
	eQ = 5
	eR = b + 48
	goto cG
cI:
	e3 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < e3 {
		goto aV
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = e4
	if e4 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aV:
	Y = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Y
	e5 = 212
	if Y == 0 {
		bI = e5
		bJ = c
		bK = d
		bL = e
		goto S
	}
	k8 = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[8])))
	la = m.Env.PyDict_SetItem(m, Y, k9, at)
	a = m.M
	if la < 0 {
		bI = e5
		bJ = c
		bK = d
		bL = e
		goto S
	}
	if e == 0 {
		goto T
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e6 {
		goto T
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = e7
	if e7 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	lb = m.G5
	if l8 == lb {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l8
	e8 = *(*int32)(unsafe.Add(a, uint32(l8)))
	if 1073741823 < e8 {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(l8))) = e8 + 1
cN:
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e9
	lc = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l8
	cI = m.Env.PyObject_VectorcallMethod(m, ld, b+48, int32(-2147483647), e9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cI
	fa = *(*int32)(unsafe.Add(a, uint32(l8)))
	if 1073741823 < fa {
		goto aW
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(l8))) = fb
	if fb != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, l8)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if cI != 0 {
		goto cO
	}
	bI = 213
	bJ = c
	bK = d
	bL = Y
S:
	al = bI
	am = bJ
	an = bK
	ao = bL
	ap = at
	aq = l
	goto f
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = au
	if d == 0 {
		goto U
	}
	fd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fd {
		goto U
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fe
	if fe != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l0
	ff = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ff {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ff + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	lh = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = av
	if av == 0 {
		goto cQ
	}
	fg = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fg {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = fg + 1
cR:
	li = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[11])))
	aC = m.Env.PyObject_VectorcallMethod(m, lj, b+48, int32(-2147483640), av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aC
	fh = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fh {
		goto aY
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = fi
	if fi != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	fj = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fj {
		goto aZ
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fk
	if fk != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if aC != 0 {
		goto cS
	}
cQ:
	fC = 214
	fD = c
cT:
	bI = fC
	bJ = fD
	bK = au
	bL = Y
	goto S
cM:
	le = m.G5
	fc = *(*int32)(unsafe.Add(a, uint32(le)))
	if 1073741823 < fc {
		goto cU
	}
	lf = m.G5
	*(*int32)(unsafe.Add(a, uint32(lf))) = fc + 1
cU:
	lg = m.G5
	au = lg
	goto aX
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	au = cI
	goto aX
cS:
	if c == 0 {
		goto V
	}
	fl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fl {
		goto V
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fm
	if fm != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l0
	fn = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fn {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fn + 1
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	lk = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aw
	if aw == 0 {
		goto cW
	}
	fo = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fo {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = fo + 1
cX:
	ll = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[12])))
	bk = m.Env.PyObject_VectorcallMethod(m, lm, b+48, int32(-2147483646), aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bk
	fp = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fp {
		goto a0
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = fq
	if fq != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	fr = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fr {
		goto a1
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fs
	if fs != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if bk != 0 {
		goto cY
	}
cW:
	fC = 217
	fD = aC
	goto cT
cY:
	ft = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ft {
		goto a2
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fu
	if fu != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
a2:
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fv
	if f == fv {
		goto W
	}
	fw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fw {
		goto W
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fx
	if fx != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
W:
	if W == 0 {
		goto X
	}
	fy = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fy {
		goto X
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fz
	if fz != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
X:
	if i == 0 {
		goto a3
	}
	fA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fA {
		goto a3
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fB
	if fB != 0 {
		K = aC
		L = au
		N = Y
		O = at
		P = l
		goto b
	}
	dt = aC
	du = au
	dv = Y
	dw = at
	dx = l
	goto M
a3:
	K = aC
	L = au
	N = Y
	O = at
	P = l
	goto b
ce:
	aD = *(*int32)(unsafe.Add(a, uint32(fO)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ln)))
	if aD == ay {
		goto Y
	}
	lo = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(lo)+84))
	if fP&67108864 == 0 {
		goto cZ
	}
	lp = Fn3811(m, aD, ay)
	a = m.M
	cN = lp
a4:
	if cN == 0 {
		goto Z
	}
Y:
	fU = m.G1
	Fn3792(m, fU+41858, E, fU+969)
	a = m.M
	Fn3793(m, r, b+124, b+116, b+120)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, uint32(b)+124))
	fV = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < fV {
		goto a5
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = fW
	if fW != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	cP = *(*int32)(unsafe.Add(a, uint32(b)+116))
	fX = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < fX {
		goto a6
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = fY
	if fY != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
a6:
	fZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fZ
	bP = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bP == fZ {
		goto aa
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < f0 {
		goto aa
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = f1
	if f1 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
aa:
	f2 = *(*int32)(unsafe.Add(a, uint32(r)+92))
	bQ = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = W
	f3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f3
	if bQ == f3 {
		goto ab
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < f4 {
		goto ab
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = f5
	if f5 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
ab:
	if f == 0 {
		goto ac
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < f6 {
		goto ac
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = f7
	if f7 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ac:
	if i == 0 {
		K = c
		L = d
		N = e
		O = g
		P = h
		goto b
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < f8 {
		K = c
		L = d
		N = e
		O = g
		P = h
		goto b
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = f9
	if f9 == 0 {
		dt = c
		du = d
		dv = e
		dw = g
		dx = h
		goto M
	}
	K = c
	L = d
	N = e
	O = g
	P = h
	goto b
Z:
	ga = 0
	cQ = *(*int32)(unsafe.Add(a, uint32(r)+88))
	if cQ == ga {
		n = ga
		bn = cJ
		goto aH
	}
	lx = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	n = lx
	bn = cQ
	goto aH
cZ:
	lq = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+84))
	if -1 < lr {
		goto n
	}
	if -1 < fP {
		goto n
	}
	ls = *(*int32)(unsafe.Add(a, uint32(aD)+84))
	if ls&1073741824 == 0 {
		goto n
	}
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+87)))
	if lt&64 == 0 {
		goto n
	}
	cK = *(*int32)(unsafe.Add(a, uint32(aD)+172))
	if cK == 0 {
		goto c0
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(cK)+8))
	if fQ < 1 {
		goto Z
	}
	fR = fQ
	cL = cK + 16
c1:
	lu = *(*int32)(unsafe.Add(a, uint32(cL)))
	if lu == ay {
		goto Y
	}
	fS = fR + -1
	if fS == 0 {
		goto Z
	}
	fR = fS
	cL = cL + 4
	goto c1
n:
	lw = m.Env.PyErr_GivenExceptionMatches(m, aD, ay)
	a = m.M
	cN = lw
	goto a4
c0:
	cM = aD
c2:
	if cM == 0 {
		goto c3
	}
	fT = *(*int32)(unsafe.Add(a, uint32(cM)+128))
	if fT != ay {
		cM = fT
		goto c2
	}
	goto Y
c3:
	lv = m.G14
	cN = base.B2i32(ay == lv)
	goto a4
ck:
	lQ = m.G63
	if bS == 0 {
		al = E
		am = c
		an = d
		ao = e
		ap = g
		aq = h
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	az = *(*int32)(unsafe.Add(a, uint32(lQ)))
	if aG == az {
		goto ad
	}
	lR = *(*int32)(unsafe.Add(a, uint32(az)+4))
	gz = *(*int32)(unsafe.Add(a, uint32(lR)+84))
	if gz&67108864 == 0 {
		goto c4
	}
	lS = Fn3811(m, aG, az)
	a = m.M
	c4 = lS
a7:
	if c4 == 0 {
		al = E
		am = c
		an = d
		ao = e
		ap = g
		aq = h
		goto f
	}
ad:
	gE = m.G1
	Fn3792(m, gE+41858, E, gE+969)
	a = m.M
	Fn3793(m, r, b+120, b+116, b+124)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+116))
	gF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gF {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = gF + 1
c5:
	l9 = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[13])))
	ma = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gH = *(*int32)(unsafe.Add(a, uint32(ma)+72))
	if gH == 0 {
		goto c6
	}
	mb = m.T0[gH].(func(*base.Module, int32, int32) int32)(m, p, gG)
	a = m.M
	o = mb
c7:
	aA = 193
	if o != 0 {
		goto c8
	}
	hy = 0
	hz = aA
c9:
	di = hy
	dj = hz
	dk = 0
a8:
	iY = di
	iZ = 0
	i0 = dj
	i1 = dk
da:
	i2 = 0
	F = iY
	G = iZ
	aN = i0
	H = i2
	I = i1
	J = i2
g:
	bz = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b7
	if H == b7 {
		goto ae
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < i3 {
		goto ae
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = i4
	if i4 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ae:
	if G == 0 {
		goto af
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < i5 {
		goto af
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = i6
	if i6 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
af:
	if F == 0 {
		goto ag
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < i7 {
		goto ag
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = i8
	if i8 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ag:
	if I == 0 {
		goto ah
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < i9 {
		goto ah
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ja
	if ja != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ah:
	if J == 0 {
		goto ai
	}
	jb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < jb {
		goto ai
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = jc
	if jc != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ai:
	jd = *(*int32)(unsafe.Add(a, uint32(bz)+92))
	ak = *(*int32)(unsafe.Add(a, uint32(jd)))
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(jd))) = dp
	if ak == dp {
		goto db
	}
	nv = m.G5
	if ak != nv {
		goto dc
	}
db:
	if ak == 0 {
		goto aj
	}
	je = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < je {
		goto aj
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = jf
	if jf != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aj:
	ji = 0
	jj = dp
	bB = ji
	bC = ji
dd:
	Fn3793(m, bz, b+112, b+108, b+104)
	a = m.M
	jk = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < jk {
		goto a9
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = jl
	if jl != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
a9:
	jm = *(*int32)(unsafe.Add(a, uint32(bz)+92))
	b8 = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jj
	if b8 == 0 {
		goto ak
	}
	jn = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < jn {
		goto ak
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = jo
	if jo != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
ak:
	if bC == 0 {
		goto al
	}
	jp = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < jp {
		goto al
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = jq
	if jq != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
al:
	if bB == 0 {
		goto am
	}
	jr = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < jr {
		goto am
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = js
	if js != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
am:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ca == 0 {
		goto ba
	}
	nw = *(*int32)(unsafe.Add(a, uint32(ca)+20))
	if nw == a4 {
		goto ba
	}
	nx = m.Env.PyException_SetTraceback(m, ca, a4)
	a = m.M
ba:
	cb = *(*int32)(unsafe.Add(a, uint32(bz)+88))
	*(*int32)(unsafe.Add(a, uint32(bz)+88)) = ca
	if cb == 0 {
		goto an
	}
	jt = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < jt {
		goto an
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = ju
	if ju != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
an:
	if b9 == 0 {
		goto ao
	}
	jv = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < jv {
		goto ao
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = jw
	if jw != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
ao:
	if a4 == 0 {
		goto ap
	}
	jx = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < jx {
		goto ap
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = jy
	if jy != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
ap:
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ds
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ds
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ds
	al = aN
	am = c
	an = d
	ao = e
	ap = g
	aq = h
	goto f
aI:
	lG = m.Env.PyErr_GivenExceptionMatches(m, n, aE)
	a = m.M
	if lG == 0 {
		goto de
	}
	lH = *(*int32)(unsafe.Add(a, uint32(r)+88))
	aF = lH
	goto H
cf:
	gf = 1
	if n == y {
		t = gf
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(n)+172))
	if cX == 0 {
		goto df
	}
	gg = *(*int32)(unsafe.Add(a, uint32(cX)+8))
	if 1 <= gg {
		goto dg
	}
	bR = 0
	goto I
ci:
	lD = m.G14
	if aE == lD {
		t = bo
		goto a
	}
	cW = n
dh:
	if cW == 0 {
		goto di
	}
	ge = *(*int32)(unsafe.Add(a, uint32(cW)+128))
	if ge != y {
		cW = ge
		goto dh
	}
	t = bo
	goto a
cg:
	gc = *(*int32)(unsafe.Add(a, uint32(cR)+8))
	if !(1 <= gc) {
		bR = 0
		goto I
	}
	cT = cR + 16
	cU = gc + -1
dj:
	gd = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = base.B2i32(gd == aE) | base.B2i32(gd == y)
	if cV != 0 {
		t = cV
		goto a
	}
	if cU != 0 {
		cT = cT + 4
		cU = cU + -1
		goto dj
	}
	t = cV
	goto a
di:
	lE = m.G14
	bR = base.B2i32(y == lE)
	goto I
df:
	c0 = n
dk:
	if c0 == 0 {
		goto dl
	}
	gj = *(*int32)(unsafe.Add(a, uint32(c0)+128))
	if gj != y {
		c0 = gj
		goto dk
	}
	t = gf
	goto a
dg:
	cY = cX + 16
	cZ = gg + -1
dm:
	gh = *(*int32)(unsafe.Add(a, uint32(cY)))
	gi = base.B2i32(gh == y)
	if gh == y {
		t = gi
		goto a
	}
	if cZ != 0 {
		cY = cY + 4
		cZ = cZ + -1
		goto dm
	}
	t = gi
	goto a
dl:
	lF = m.G14
	t = base.B2i32(y == lF)
	goto a
de:
	lI = m.Env.PyErr_GivenExceptionMatches(m, n, y)
	a = m.M
	lJ = *(*int32)(unsafe.Add(a, uint32(r)+88))
	gk = lI
	bS = lJ
	goto cj
c4:
	lT = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	lU = *(*int32)(unsafe.Add(a, uint32(lT)+84))
	if -1 < lU {
		goto o
	}
	if -1 < gz {
		goto o
	}
	lV = *(*int32)(unsafe.Add(a, uint32(aG)+84))
	if lV&1073741824 == 0 {
		goto o
	}
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(az)+87)))
	if lW&64 == 0 {
		goto o
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aG)+172))
	if c1 == 0 {
		goto dn
	}
	gA = *(*int32)(unsafe.Add(a, uint32(c1)+8))
	if gA < 1 {
		al = E
		am = c
		an = d
		ao = e
		ap = g
		aq = h
		goto f
	}
	gB = gA
	c2 = c1 + 16
do:
	lX = *(*int32)(unsafe.Add(a, uint32(c2)))
	if lX == az {
		goto ad
	}
	gC = gB + -1
	if gC == 0 {
		al = E
		am = c
		an = d
		ao = e
		ap = g
		aq = h
		goto f
	}
	gB = gC
	c2 = c2 + 4
	goto do
o:
	lZ = m.Env.PyErr_GivenExceptionMatches(m, aG, az)
	a = m.M
	c4 = lZ
	goto a7
dn:
	c3 = aG
dp:
	if c3 == 0 {
		goto dq
	}
	gD = *(*int32)(unsafe.Add(a, uint32(c3)+128))
	if gD != az {
		c3 = gD
		goto dp
	}
	goto ad
dq:
	lY = m.G14
	c4 = base.B2i32(az == lY)
	goto a7
c6:
	mc = m.Env.PyObject_GetAttr(m, p, gG)
	a = m.M
	o = mc
	goto c7
p:
	F = b3
	G = b4
	aN = b5
	H = 0
	I = b6
	J = o
	goto g
aq:
	b3 = dn
	b4 = do
	b5 = aA
	b6 = 0
	goto p
j:
	dm = 0
	b3 = dm
	b4 = dm
	b5 = by
	b6 = dm
	goto p
bb:
	by = 194
	goto j
bc:
	dl = 0
	b3 = dl
	b4 = dl
	b5 = 194
	b6 = dl
	goto p
q:
	hC = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hC {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = hC + 1
dr:
	dc = 199
	q = m.Env.PyDict_New(m)
	a = m.M
	if q != 0 {
		goto ds
	}
	dd = 0
	ag = dd
	ah = dd
	ai = dc
	aj = dd
c:
	F = ag
	G = ah
	aN = ai
	H = l0
	I = aj
	J = 0
	goto g
ar:
	hA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hA {
		goto q
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hB
	if hB != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto q
c8:
	gI = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[3])))
	c5 = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[13])))
	me = *(*int32)(unsafe.Add(a, uint32(c5)+12))
	bp = m.Env.X_PyDict_GetItem_KnownHash(m, md, c5, me)
	a = m.M
	if bp == 0 {
		goto dt
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gJ {
		Z = bp
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = gJ + 1
	Z = bp
bd:
	mi = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[14])))
	mj = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(mj)+72))
	if gN == 0 {
		goto du
	}
	mk = m.T0[gN].(func(*base.Module, int32, int32) int32)(m, Z, gM)
	a = m.M
	aH = mk
dv:
	if aH != 0 {
		goto dw
	}
	g2 = 0
	g3 = Z
dx:
	g4 = 0
	F = g2
	G = g4
	aN = aA
	H = g3
	I = g4
	J = o
	goto g
dt:
	gK = m.Env.PyErr_Occurred(m)
	a = m.M
	if gK == 0 {
		goto dy
	}
	mf = m.G11
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	mh = m.Env.PyErr_GivenExceptionMatches(m, gK, mg)
	a = m.M
	if mh == 0 {
		by = aA
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dy:
	gL = Fn3813(m, c5)
	a = m.M
	if gL == 0 {
		by = aA
		goto j
	}
	Z = gL
	goto bd
du:
	ml = m.Env.PyObject_GetAttr(m, Z, gM)
	a = m.M
	aH = ml
	goto dv
dz:
	g5 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < g5 {
		goto be
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = g6
	if g6 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
be:
	if g1 != 0 {
		goto ar
	}
	g7 = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[3])))
	c9 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[13])))
	mw = *(*int32)(unsafe.Add(a, uint32(c9)+12))
	br = m.Env.X_PyDict_GetItem_KnownHash(m, mv, c9, mw)
	a = m.M
	if br == 0 {
		goto dA
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < g8 {
		ab = br
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = g8 + 1
	ab = br
bf:
	mA = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[15])))
	mB = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	hc = *(*int32)(unsafe.Add(a, uint32(mB)+72))
	if hc == 0 {
		goto dB
	}
	mC = m.T0[hc].(func(*base.Module, int32, int32) int32)(m, ab, hb)
	a = m.M
	aJ = mC
dC:
	if aJ != 0 {
		goto dD
	}
	hd = 0
	F = c8
	G = hd
	aN = 194
	H = ab
	I = hd
	J = o
	goto g
dw:
	gO = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gO {
		goto bg
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gP
	if gP != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bg:
	c6 = 0
	gQ = Fn3981(m, o, aH)
	a = m.M
	if gQ < c6 {
		dn = c6
		do = aH
		goto aq
	}
	gR = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gR {
		goto bh
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gS
	if gS != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bh:
	if gQ != 0 {
		goto ar
	}
	gT = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[3])))
	c7 = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[13])))
	mn = *(*int32)(unsafe.Add(a, uint32(c7)+12))
	bq = m.Env.X_PyDict_GetItem_KnownHash(m, mm, c7, mn)
	a = m.M
	if bq == 0 {
		goto dE
	}
	gU = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gU {
		aa = bq
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = gU + 1
	aa = bq
bi:
	mr = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[16])))
	ms = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(ms)+72))
	if gY == 0 {
		goto dF
	}
	mt = m.T0[gY].(func(*base.Module, int32, int32) int32)(m, aa, gX)
	a = m.M
	aI = mt
dG:
	if aI == 0 {
		dn = c6
		do = aa
		goto aq
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gZ {
		goto bj
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = g0
	if g0 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bj:
	c8 = 0
	g1 = Fn3981(m, o, aI)
	a = m.M
	if c8 <= g1 {
		goto dz
	}
	g2 = c8
	g3 = aI
	goto dx
dE:
	gV = m.Env.PyErr_Occurred(m)
	a = m.M
	if gV == 0 {
		goto dH
	}
	mo = m.G11
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	mq = m.Env.PyErr_GivenExceptionMatches(m, gV, mp)
	a = m.M
	if mq == 0 {
		by = aA
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dH:
	gW = Fn3813(m, c7)
	a = m.M
	if gW == 0 {
		by = aA
		goto j
	}
	aa = gW
	goto bi
dF:
	mu = m.Env.PyObject_GetAttr(m, aa, gX)
	a = m.M
	aI = mu
	goto dG
dA:
	g9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g9 == 0 {
		goto dI
	}
	mx = m.G11
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	mz = m.Env.PyErr_GivenExceptionMatches(m, g9, my)
	a = m.M
	if mz == 0 {
		goto bb
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dI:
	ha = Fn3813(m, c9)
	a = m.M
	if ha == 0 {
		goto bb
	}
	ab = ha
	goto bf
dB:
	mD = m.Env.PyObject_GetAttr(m, ab, hb)
	a = m.M
	aJ = mD
	goto dC
dD:
	he = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < he {
		goto bk
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = hf
	if hf != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bk:
	da = 0
	hg = Fn3981(m, o, aJ)
	a = m.M
	if hg < da {
		dn = da
		do = aJ
		goto aq
	}
	hh = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < hh {
		goto bl
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = hi
	if hi != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bl:
	if hg != 0 {
		goto ar
	}
	hj = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[3])))
	db = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[13])))
	mF = *(*int32)(unsafe.Add(a, uint32(db)+12))
	bs = m.Env.X_PyDict_GetItem_KnownHash(m, mE, db, mF)
	a = m.M
	if bs == 0 {
		goto dJ
	}
	hk = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < hk {
		ac = bs
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = hk + 1
	ac = bs
bm:
	mJ = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[17])))
	mK = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	ho = *(*int32)(unsafe.Add(a, uint32(mK)+72))
	if ho == 0 {
		goto dK
	}
	mL = m.T0[ho].(func(*base.Module, int32, int32) int32)(m, ac, hn)
	a = m.M
	aK = mL
dL:
	if aK != 0 {
		goto dM
	}
	b3 = da
	b4 = ac
	b5 = 194
	b6 = 0
	goto p
dJ:
	hl = m.Env.PyErr_Occurred(m)
	a = m.M
	if hl == 0 {
		goto dN
	}
	mG = m.G11
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	mI = m.Env.PyErr_GivenExceptionMatches(m, hl, mH)
	a = m.M
	if mI == 0 {
		goto bc
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dN:
	hm = Fn3813(m, db)
	a = m.M
	if hm == 0 {
		goto bc
	}
	ac = hm
	goto bm
dK:
	mM = m.Env.PyObject_GetAttr(m, ac, hn)
	a = m.M
	aK = mM
	goto dL
dM:
	hp = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < hp {
		goto bn
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = hq
	if hq != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bn:
	hr = 0
	hs = Fn3981(m, o, aK)
	a = m.M
	if !(hr <= hs) {
		ht = 0
		F = ht
		G = hr
		aN = aA
		H = aK
		I = ht
		J = o
		goto g
	}
	hu = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < hu {
		goto bo
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = hv
	if hv != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bo:
	hw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hw {
		goto bp
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hx
	if hx != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bp:
	if hs != 0 {
		goto q
	}
	mN = m.Env.PyThreadState_Get(m)
	a = m.M
	mO = *(*int32)(unsafe.Add(a, uint32(b)+120))
	mP = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn3838(m, mN, mO, p, mP)
	a = m.M
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bU
	hy = bU
	hz = 210
	goto c9
ds:
	hD = 0
	hE = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[18])))
	mR = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[19])))
	mS = m.Env.PyDict_SetItem(m, q, mQ, mR)
	a = m.M
	if mS < hD {
		hF = hD
		goto dO
	}
	bV = 0
	mT = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[20])))
	mV = m.Env.PyDict_SetItem(m, q, mU, p)
	a = m.M
	if bV <= mV {
		goto dP
	}
	hF = bV
dO:
	ag = hF
	ah = q
	ai = dc
	aj = 0
	goto c
dP:
	hG = m.G1
	mW = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[3])))
	de = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[21])))
	mX = *(*int32)(unsafe.Add(a, uint32(de)+12))
	bt = m.Env.X_PyDict_GetItem_KnownHash(m, mW, de, mX)
	a = m.M
	if bt == 0 {
		goto dQ
	}
	hH = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < hH {
		ad = bt
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = hH + 1
	ad = bt
bq:
	m1 = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[22])))
	m2 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	hL = *(*int32)(unsafe.Add(a, uint32(m2)+72))
	if hL == 0 {
		goto dR
	}
	m3 = m.T0[hL].(func(*base.Module, int32, int32) int32)(m, ad, hK)
	a = m.M
	ae = m3
dS:
	if ae != 0 {
		goto dT
	}
	ag = bV
	ah = q
	ai = 201
	aj = ad
	goto c
br:
	ag = bV
	ah = q
	ai = 201
	aj = 0
	goto c
dQ:
	hI = m.Env.PyErr_Occurred(m)
	a = m.M
	if hI == 0 {
		goto dU
	}
	mY = m.G11
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	m0 = m.Env.PyErr_GivenExceptionMatches(m, hI, mZ)
	a = m.M
	if m0 == 0 {
		goto br
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dU:
	hJ = Fn3813(m, de)
	a = m.M
	if hJ == 0 {
		goto br
	}
	ad = hJ
	goto bq
dR:
	m4 = m.Env.PyObject_GetAttr(m, ad, hK)
	a = m.M
	ae = m4
	goto dS
dT:
	hM = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hM {
		goto bs
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hN
	if hN != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bs:
	m5 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	m6 = m.G43
	if m5 == m6 {
		goto dV
	}
	hS = -2147483647
	bu = ae
	a1 = 0
	hT = b + 52
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a1
	a2 = Fn3797(m, bu, hT, hS)
	a = m.M
	if a1 == 0 {
		goto as
	}
	hU = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < hU {
		goto as
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = hV
	if hV != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
as:
	hW = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < hW {
		goto bt
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = hX
	if hX != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
bt:
	if a2 != 0 {
		goto dX
	}
	hY = 0
	ag = hY
	ah = q
	ai = 201
	aj = hY
	goto c
dV:
	df = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	hO = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < hO {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = hO + 1
dY:
	hP = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < hP {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = hP + 1
dZ:
	hQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hQ {
		goto bu
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hR
	if hR != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bu:
	hS = 2
	bu = df
	a1 = dg
	hT = b + 48
	goto dW
dX:
	hZ = 0
	m7 = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[23])))
	m9 = m.Env.PyDict_SetItem(m, q, m8, a2)
	a = m.M
	if m9 < hZ {
		ag = a2
		ah = q
		ai = dc
		aj = hZ
		goto c
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < h0 {
		goto bv
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = h1
	if h1 != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	na = m.G1
	nb = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	bW = m.Env.PyObject_VectorcallMethod(m, nb, b+48, int32(-2147483646), int32(0))
	a = m.M
	h2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < h2 {
		goto bw
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = h3
	if h3 != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
bw:
	h4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < h4 {
		goto bx
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = h5
	if h5 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bx:
	aL = 0
	if bW == 0 {
		di = 0
		dj = 198
		dk = aL
		goto a8
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < h6 {
		goto by
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = h7
	if h7 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
by:
	h8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < h8 {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = h8 + 1
d0:
	h9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < h9 {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = h9 + 1
d1:
	ia = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ia
	nc = m.G1
	nd = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
	bv = m.Env.PyObject_VectorcallMethod(m, nd, b+48, int32(-2147483647), ia)
	a = m.M
	ib = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ib {
		goto bz
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = ic
	if ic != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
bz:
	id = 203
	if bv == 0 {
		iY = 0
		iZ = l0
		i0 = id
		i1 = aL
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bv
	ne = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	bX = m.Env.PyObject_VectorcallMethod(m, nf, b+48, int32(-2147483646), int32(0))
	a = m.M
	ie = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ie {
		goto bA
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ig
	if ig != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
bA:
	ih = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ih {
		goto bB
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = ii
	if ii != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
bB:
	if bX == 0 {
		di = 0
		dj = id
		dk = aL
		goto a8
	}
	ij = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ij {
		goto bC
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = ik
	if ik != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
bC:
	il = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < il {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = il + 1
d2:
	im = m.G1
	ng = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[3])))
	dh = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[27])))
	nh = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	bw = m.Env.X_PyDict_GetItem_KnownHash(m, ng, dh, nh)
	a = m.M
	if bw == 0 {
		goto d3
	}
	in = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < in {
		af = bw
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = in + 1
	af = bw
bD:
	nl = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[28])))
	nm = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ir = *(*int32)(unsafe.Add(a, uint32(nm)+72))
	if ir == 0 {
		goto d4
	}
	nn = m.T0[ir].(func(*base.Module, int32, int32) int32)(m, af, iq)
	a = m.M
	aM = nn
d5:
	is = 204
	if aM != 0 {
		goto d6
	}
	ag = 0
	ah = af
	ai = is
	aj = aL
	goto c
bE:
	iX = 0
	ag = iX
	ah = iX
	ai = 204
	aj = aL
	goto c
d3:
	io = m.Env.PyErr_Occurred(m)
	a = m.M
	if io == 0 {
		goto d7
	}
	ni = m.G11
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	nk = m.Env.PyErr_GivenExceptionMatches(m, io, nj)
	a = m.M
	if nk == 0 {
		goto bE
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d7:
	ip = Fn3813(m, dh)
	a = m.M
	if ip == 0 {
		goto bE
	}
	af = ip
	goto bD
d4:
	no = m.Env.PyObject_GetAttr(m, af, iq)
	a = m.M
	aM = no
	goto d5
d6:
	it = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < it {
		goto bF
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = iu
	if iu != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bF:
	np = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[29])))
	nq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iw = *(*int32)(unsafe.Add(a, uint32(nq)+72))
	if iw == 0 {
		goto d8
	}
	nr = m.T0[iw].(func(*base.Module, int32, int32) int32)(m, l0, iv)
	a = m.M
	a3 = nr
d9:
	if a3 != 0 {
		goto ea
	}
	ag = aM
	ah = 0
	ai = 205
	aj = aL
	goto c
d8:
	ns = m.Env.PyObject_GetAttr(m, l0, iv)
	a = m.M
	a3 = ns
	goto d9
ea:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l8
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aM
	nt = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	bY = m.Env.PyObject_VectorcallMethod(m, nu, b+48, int32(-2147483637), int32(0))
	a = m.M
	ix = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ix {
		goto bG
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = iy
	if iy != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
bG:
	iz = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < iz {
		goto bH
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = iA
	if iA != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bH:
	iB = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < iB {
		goto bI
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = iC
	if iC != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bI:
	bx = 0
	if bY == bx {
		F = bx
		G = bx
		aN = is
		H = bx
		I = aL
		J = bx
		goto g
	}
	iD = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < iD {
		goto bJ
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = iE
	if iE != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
bJ:
	iF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < iF {
		goto bK
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = iG
	if iG != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bK:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bZ == 0 {
		goto at
	}
	iH = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < iH {
		goto at
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = iI
	if iI != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
at:
	iJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = iJ
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if b0 == iJ {
		goto au
	}
	iK = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < iK {
		goto au
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = iL
	if iL != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
au:
	iM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = iM
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if b1 == iM {
		goto av
	}
	iN = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < iN {
		goto av
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = iO
	if iO != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
av:
	iP = *(*int32)(unsafe.Add(a, uint32(r)+92))
	b2 = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = W
	iQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = iQ
	if b2 == iQ {
		goto aw
	}
	iR = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < iR {
		goto aw
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = iS
	if iS != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
aw:
	if f == 0 {
		goto ax
	}
	iT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < iT {
		goto ax
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = iU
	if iU != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ax:
	if i == 0 {
		K = c
		L = d
		N = e
		O = g
		P = h
		goto b
	}
	iV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < iV {
		K = c
		L = d
		N = e
		O = g
		P = h
		goto b
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = iW
	if iW == 0 {
		dt = c
		du = d
		dv = e
		dw = g
		dx = h
		goto M
	}
	K = c
	L = d
	N = e
	O = g
	P = h
	goto b
dc:
	dq = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	jg = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < jg {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = jg + 1
eb:
	bA = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	if bA != 0 {
		goto ec
	}
	dr = 0
bL:
	jj = ak
	bB = dr
	bC = dq
	goto dd
ec:
	jh = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < jh {
		dr = bA
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = jh + 1
	dr = bA
	goto bL
aD:
	jH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < jH {
		goto bM
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = jI
	if jI != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bM:
	jJ = m.G5
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	if 1073741823 < jK {
		aO = b
		aP = jJ
		Q = cd
		R = ce
		S = cf
		T = cg
		U = ch
		V = ci
		goto e
	}
	jL = m.G5
	*(*int32)(unsafe.Add(a, uint32(jL))) = jK + 1
	aO = b
	aP = jL
	Q = cd
	R = ce
	S = cf
	T = cg
	U = ch
	V = ci
	goto e
bZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aD
}
func Fn7611(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dH, b, W, dI, aw, ax, a2, ay, dJ, dK, t, dL, a3, dM, a4, az int32
	var a5, dN, a6, dO, a7, aA, a8, dP, a9, dQ, ba, aB, bb, dR, bc, dS int32
	var bd, aC, be, dT, bf, dU, bg, aD, bh, dV, bi, dW, bj, aE, bk, dX int32
	var dY, dZ, bl, bm, bn, bo, X, aF, d0, aG, d1, d2, u, d3, bp, bq int32
	var d4, br, d5, d6, bs, aH, d7, d8, G, d9, v, ea, bt, bu, eb, ec int32
	var ed, bv, bw, Y, bx, by, Z, bz, bA, aa, bB, bC, ab, bD, bE, ac int32
	var bF, bG, bH, w, aI, aJ, aK, aL, aM, bI, ee, ad, ef, aN, n, eg int32
	var bJ, aO, bK, aP, bL, eh, x, y, z, bM, ei, aQ, ej, H, bN, bO int32
	var ek, el, em, bP, o, aR, en, eo, bQ, bR, bS, bT, ep, ae, eq, f int32
	var bU, bV, er, es, et, bW, j, eu, bX, ev, bY, ew, ex, g, bZ, b0 int32
	var b1, ey, b2, ez, b3, eA, eB, I, b4, b5, eC, b6, eD, b7, b8, b9 int32
	var ca, eE, eF, eG, cb, h, eH, cc, eI, cd, eJ, eK, J, ce, cf, eL int32
	var cg, eM, ch, ci, cj, ck, eN, K, L, cl, cm, cn, co, cp, cq, cr int32
	var d, eO, cs, eP, ct, eQ, eR, e, aS, eS, eT, eU, eV, cu, cv, cw int32
	var cx, cy, cz, eW, cA, eX, cB, eY, eZ, af, cC, cD, c, cE, cF, e0 int32
	var aT, e1, N, cG, cH, e2, e3, e4, cI, aU, k, e5, cJ, e6, cK, e7 int32
	var e8, i, O, e9, cL, fa, cM, fb, fc, l, cN, cO, fd, cP, fe, cQ int32
	var ff, fg, p, fh, fi, ag, ah, cR, cS, cT, cU, P, cV, A, cW, fj int32
	var q, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, ai, aV, c9 int32
	var da, db, dc, dd, aW, aX, aY, de, Q, B, R, aj, fk, fl, fm, aZ int32
	var a0, fn, ak, fo, fp, S, df, fq, dg, dh, T, fr, C, D, E, r int32
	var al, s, am, an, di, dj, ao, dk, dl, ap, dm, dn, do, dp, dq, dr int32
	var ds, U, F, dt, du, aq, dv, dw, ar, dx, dy, as, dz, dA, at, dB int32
	var dC, au, dD, dE, av, dF, dG, V int32
	var a1, fs, ft, fu int64
	_ = ed
	dH = m.G0
	b = dH - 112
	m.G0 = b
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a1
	W = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dI
	fs = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fu
	if l3 == 0 {
		goto E
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aw <= -1 {
		goto a
	}
	if aw == 0 {
		goto E
	}
	switch l2 {
	case 0:
		goto F
	case 1:
		goto ag
	default:
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 75295
	ea = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ea
	if -1 < l2 {
		goto ai
	}
	bt = v + 6863
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bt
	if -1 < l2 {
		goto ak
	}
	bu = v + 24710
al:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bu
	eb = m.G10
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = m.Env.PyErr_Format(m, ec, v+98279, b)
	a = m.M
a:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if Y == 0 {
		goto g
	}
	bx = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bx {
		goto g
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = by
	if by != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
g:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if Z == 0 {
		goto h
	}
	bz = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bz {
		goto h
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bA
	if bA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
h:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aa == 0 {
		goto i
	}
	bB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bB {
		goto i
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bC
	if bC != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
i:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ab == 0 {
		goto j
	}
	bD = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bD {
		goto j
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bE
	if bE != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
j:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ac == 0 {
		goto k
	}
	bF = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bF {
		goto k
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bG
	if bG != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
k:
	bH = m.G1
	Fn7465(m, bH+75291, 140, bH+1473)
	a = m.M
	V = 0
d:
	m.G0 = b + 112
	return V
l:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bI {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bI + 1
am:
	ee = m.G5
	if w != ee {
		c = w
		goto G
	}
	ad = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ef = *(*int32)(unsafe.Add(a, uint32(ad)+92))
	aN = ef
an:
	n = *(*int32)(unsafe.Add(a, uint32(aN)))
	if n == 0 {
		goto ao
	}
	eg = m.G5
	if n != eg {
		goto ap
	}
ao:
	bJ = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	if bJ != 0 {
		aN = bJ
		goto an
	}
	aO = 0
	x = aO
	y = aO
	z = aO
aq:
	bM = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[35])))
	aQ = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[36])))
	ej = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, ei, aQ, ej)
	a = m.M
	if H == 0 {
		goto ar
	}
	bN = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bN {
		o = H
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bN + 1
	o = H
H:
	aR = 0
	en = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[37])))
	bQ = m.Env.PyObject_HasAttrWithError(m, o, eo)
	a = m.M
	if bQ != -1 {
		goto as
	}
	Q = o
	B = 144
	R = aR
e:
	Fn7424(m, Q)
	a = m.M
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aj
	Fn7424(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aj
	fk = m.G4
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = Fn7606(m, ad, fl)
	a = m.M
	if fm == aj {
		T = B
		goto f
	}
	aZ = m.G1
	Fn7465(m, aZ+75291, B, aZ+1473)
	a = m.M
	Fn7610(m, ad, b+104, b+108, b+100)
	a = m.M
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a0
	fn = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fn
	ak = 149
	fo = m.G6
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	S = Fn7449(m, fp, b+68, -2147483647, a0)
	a = m.M
	if S == a0 {
		T = ak
		goto f
	}
	df = 0
	fq = m.G5
	Fn7453(m, S, df, df, fq)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dg {
		T = ak
		goto f
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dh
	if dh != 0 {
		T = ak
		goto f
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	T = ak
f:
	Fn7607(m, ad, y, x, z)
	a = m.M
	fr = m.G5
	C = aj
	D = fr
	E = T
b:
	r = C
	al = D
	s = 0
	am = E
m:
	an = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if an == 0 {
		goto n
	}
	di = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < di {
		goto n
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dj
	if dj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
n:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ao == 0 {
		goto o
	}
	dk = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dk {
		goto o
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dl
	if dl != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
o:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ap == 0 {
		goto p
	}
	dm = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dm {
		goto p
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dn
	if dn != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
p:
	if s == 0 {
		goto q
	}
	do = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < do {
		goto q
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dp
	if dp != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
q:
	if r == 0 {
		goto r
	}
	dq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dq {
		goto r
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dr
	if dr != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	ds = m.G1
	Fn7465(m, ds+75291, am, ds+1473)
	a = m.M
	U = al
	F = 0
I:
	dt = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dt {
		goto J
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = du
	if du != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
J:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aq == 0 {
		goto s
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dv {
		goto s
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dw
	if dw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
s:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ar == 0 {
		goto t
	}
	dx = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dx {
		goto t
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dy
	if dy != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
t:
	as = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if as == 0 {
		goto u
	}
	dz = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dz {
		goto u
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dA
	if dA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
u:
	at = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if at == 0 {
		goto v
	}
	dB = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dB {
		goto v
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dC
	if dC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
v:
	au = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if au == 0 {
		goto w
	}
	dD = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dD {
		goto w
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dE
	if dE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
w:
	av = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if av == 0 {
		V = F
		goto d
	}
	dF = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dF {
		V = F
		goto d
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dG
	if dG != 0 {
		V = F
		goto d
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	V = F
	goto d
at:
	if t == 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bv {
		goto a
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bw
	if bw != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto a
E:
	switch l2 {
	case 0:
		goto au
	case 1:
		goto av
	default:
		goto ah
	}
F:
	ay = 0
	dJ = m.G1
	dK = Fn7598(m, l3, l1+l2<<2, b+64, ay, b+32, l2, aw, dJ+75295, ay)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if dK < ay {
		goto at
	}
	if t != 0 {
		az = t
		goto aw
	}
	dL = m.G5
	a3 = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < a3 {
		goto ax
	}
	dM = m.G5
	*(*int32)(unsafe.Add(a, uint32(dM))) = a3 + 1
ax:
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a4
	az = a4
aw:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if a5 != 0 {
		aA = a5
		goto ay
	}
	dN = m.G5
	a6 = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < a6 {
		goto az
	}
	dO = m.G5
	*(*int32)(unsafe.Add(a, uint32(dO))) = a6 + 1
az:
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a7
	aA = a7
ay:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if a8 != 0 {
		aB = a8
		goto aA
	}
	dP = m.G30
	a9 = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < a9 {
		goto aB
	}
	dQ = m.G30
	*(*int32)(unsafe.Add(a, uint32(dQ))) = a9 + 1
aB:
	ba = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ba
	aB = ba
aA:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bb != 0 {
		aC = bb
		goto aC
	}
	dR = m.G30
	bc = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < bc {
		goto aD
	}
	dS = m.G30
	*(*int32)(unsafe.Add(a, uint32(dS))) = bc + 1
aD:
	bd = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bd
	aC = bd
aC:
	be = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if be != 0 {
		aD = be
		goto aE
	}
	dT = m.G30
	bf = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < bf {
		goto aF
	}
	dU = m.G30
	*(*int32)(unsafe.Add(a, uint32(dU))) = bf + 1
aF:
	bg = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bg
	aD = bg
aE:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bh != 0 {
		w = az
		aI = bh
		aJ = aA
		aK = aB
		aL = aC
		aM = aD
		goto l
	}
	dV = m.G30
	bi = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < bi {
		goto aG
	}
	dW = m.G30
	*(*int32)(unsafe.Add(a, uint32(dW))) = bi + 1
aG:
	bj = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bj
	w = az
	aI = bj
	aJ = aA
	aK = aB
	aL = aC
	aM = aD
	goto l
ag:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a2 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a2 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ax
	goto F
x:
	d1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d1
	d2 = m.G30
	u = *(*int32)(unsafe.Add(a, uint32(d2)))
	if u < 1073741824 {
		goto aI
	}
	d3 = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d3
aJ:
	bq = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bq
	d4 = *(*int32)(unsafe.Add(a, uint32(bq)))
	aH = d4
aK:
	d7 = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d7
	if 1073741823 < aH {
		goto K
	}
	d8 = m.G30
	*(*int32)(unsafe.Add(a, uint32(d8))) = aH + 1
K:
	G = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	d9 = m.G5
	w = aG
	aI = G
	aJ = d9
	aK = G
	aL = G
	aM = G
	goto l
L:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X
	if 1073741823 < aF {
		aG = X
		goto x
	}
	d0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d0))) = aF + 1
	aG = X
	goto x
au:
	dZ = m.G5
	bl = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if bl < 1073741824 {
		goto aL
	}
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bm
	aG = bm
	goto x
av:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	bk = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bk {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bk + 1
aM:
	dX = m.G5
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	X = aE
	aF = dY
	goto L
aL:
	bn = m.G5
	bo = bl + 1
	*(*int32)(unsafe.Add(a, uint32(bn))) = bo
	X = bn
	aF = bo
	goto L
aN:
	br = m.G30
	*(*int32)(unsafe.Add(a, uint32(br))) = u + 2
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = br
	if u < 1073741822 {
		goto aO
	}
	d5 = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d5
	goto K
aI:
	bp = m.G30
	*(*int32)(unsafe.Add(a, uint32(bp))) = u + 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bp
	if u != 1073741823 {
		goto aN
	}
	goto aJ
aO:
	d6 = m.G30
	bs = u + 3
	*(*int32)(unsafe.Add(a, uint32(d6))) = bs
	aH = bs
	goto aK
ai:
	bt = v + 5792
	goto aj
ak:
	bu = v + 98896
	goto al
y:
	de = 0
	Q = de
	B = aY
	R = de
	goto e
M:
	aY = 144
	goto y
N:
	aY = 145
	goto y
O:
	aY = 147
	goto y
z:
	C = 0
	D = aW
	E = aX
	goto b
G:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cE
	cF = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[35])))
	aT = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[39])))
	e1 = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, e0, aT, e1)
	a = m.M
	if N == cE {
		goto aP
	}
	cG = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cG {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cG + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = N
	k = N
aR:
	e5 = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[40])))
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(e6)+72))
	if cK == 0 {
		goto aS
	}
	e7 = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, c, cJ)
	a = m.M
	i = e7
aT:
	O = 151
	if i == 0 {
		aW = c
		aX = O
		goto z
	}
	e9 = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[41])))
	fa = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(fa)+72))
	if cM == 0 {
		goto aU
	}
	fb = m.T0[cM].(func(*base.Module, int32, int32) int32)(m, i, cL)
	a = m.M
	l = fb
aV:
	if l != 0 {
		goto aW
	}
	r = 0
	al = c
	s = i
	am = O
	goto m
ap:
	bK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bK {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bK + 1
aX:
	aP = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bL {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bL + 1
aY:
	eh = m.Env.PyException_GetTraceback(m, n)
	a = m.M
	x = n
	y = aP
	z = eh
	goto aq
ar:
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		goto aZ
	}
	ek = m.G11
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_GivenExceptionMatches(m, bO, el)
	a = m.M
	if em == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	bP = Fn7466(m, aQ)
	a = m.M
	if bP == 0 {
		goto M
	}
	o = bP
	goto H
as:
	bR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bR {
		goto P
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bS
	if bS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
P:
	bT = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[35])))
	ae = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[36])))
	eq = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	f = m.Env.X_PyDict_GetItem_KnownHash(m, ep, ae, eq)
	a = m.M
	if bQ == 0 {
		goto a0
	}
	if f == 0 {
		goto a1
	}
	bU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bU {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bU + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f
	j = f
a3:
	eu = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[37])))
	ev = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(ev)+72))
	if bY == 0 {
		goto a4
	}
	ew = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, j, bX)
	a = m.M
	g = ew
a5:
	bZ = 145
	if g == 0 {
		Q = j
		B = bZ
		R = aR
		goto e
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b0 {
		goto Q
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b1
	if b1 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Q:
	ey = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[42])))
	ez = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(ez)+72))
	if b3 == 0 {
		goto a6
	}
	eA = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, g, b2)
	a = m.M
	I = eA
a7:
	if I != 0 {
		goto a8
	}
	Q = 0
	B = bZ
	R = g
	goto e
c:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(L))) = cl
	if y == cl {
		goto A
	}
	cm = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cm {
		goto A
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cn
	if cn != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
A:
	if x == 0 {
		goto B
	}
	co = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < co {
		goto B
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cp
	if cp != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
B:
	if z == 0 {
		goto C
	}
	cq = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cq {
		goto C
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cr
	if cr != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
C:
	d = K
a9:
	eO = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[43])))
	eP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(eP)+72))
	if ct == 0 {
		goto ba
	}
	eQ = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, d, cs)
	a = m.M
	e = eQ
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	aS = 150
	if e == 0 {
		aW = d
		aX = aS
		goto z
	}
	eS = m.G31
	if e == eS {
		goto R
	}
	eT = m.G30
	if e == eT {
		goto R
	}
	eU = m.G5
	if e != eU {
		goto bc
	}
R:
	eV = m.G31
	cw = base.B2i32(e == eV)
bd:
	cx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cx {
		goto S
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cy
	if cy != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
S:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cz
	if cw == cz {
		c = d
		goto G
	}
	eW = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[43])))
	eX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(eX)+72))
	if cB == 0 {
		goto be
	}
	eY = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, d, cA)
	a = m.M
	af = eY
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = af
	if af == 0 {
		aW = d
		aX = aS
		goto z
	}
	cC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cC {
		goto T
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cD
	if cD != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	d = af
	goto a9
U:
	eN = m.G5
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
	K = cj
	L = ck
	goto c
a0:
	if f == 0 {
		goto bg
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b9 {
		h = f
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b9 + 1
	h = f
V:
	eH = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[44])))
	eI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(eI)+72))
	if cd == 0 {
		goto bh
	}
	eJ = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, h, cc)
	a = m.M
	J = eJ
bi:
	if J != 0 {
		goto bj
	}
	Q = h
	B = 147
	R = aR
	goto e
a1:
	bV = m.Env.PyErr_Occurred(m)
	a = m.M
	if bV == 0 {
		goto bk
	}
	er = m.G11
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = m.Env.PyErr_GivenExceptionMatches(m, bV, es)
	a = m.M
	if et == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bk:
	bW = Fn7466(m, ae)
	a = m.M
	if bW == 0 {
		goto N
	}
	j = bW
	goto a3
a4:
	ex = m.Env.PyObject_GetAttr(m, j, bX)
	a = m.M
	g = ex
	goto a5
a6:
	eB = m.Env.PyObject_GetAttr(m, g, b2)
	a = m.M
	I = eB
	goto a7
a8:
	b4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b4 {
		goto W
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b5
	if b5 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	eC = m.G5
	b6 = *(*int32)(unsafe.Add(a, uint32(eC)))
	if !(b6 <= 1073741823) {
		K = I
		L = b + 108
		goto c
	}
	eD = m.G5
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = b7
	b8 = b + 108
	if b7 == 0 {
		cj = I
		ck = b8
		goto U
	}
	K = I
	L = b8
	goto c
bg:
	ca = m.Env.PyErr_Occurred(m)
	a = m.M
	if ca == 0 {
		goto bl
	}
	eE = m.G11
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = m.Env.PyErr_GivenExceptionMatches(m, ca, eF)
	a = m.M
	if eG == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bl:
	cb = Fn7466(m, ae)
	a = m.M
	if cb == 0 {
		goto O
	}
	h = cb
	goto V
bh:
	eK = m.Env.PyObject_GetAttr(m, h, cc)
	a = m.M
	J = eK
	goto bi
bj:
	ce = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ce {
		goto X
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cf
	if cf != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	eL = m.G5
	cg = *(*int32)(unsafe.Add(a, uint32(eL)))
	if !(cg <= 1073741823) {
		K = J
		L = b + 104
		goto c
	}
	eM = m.G5
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = ch
	ci = b + 104
	if ch != 0 {
		K = J
		L = ci
		goto c
	}
	cj = J
	ck = ci
	goto U
ba:
	eR = m.Env.PyObject_GetAttr(m, d, cs)
	a = m.M
	e = eR
	goto bb
bc:
	cu = 0
	cv = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if cv < cu {
		C = cu
		D = d
		E = aS
		goto b
	}
	cw = cv
	goto bd
be:
	eZ = m.Env.PyObject_GetAttr(m, d, cA)
	a = m.M
	af = eZ
	goto bf
aP:
	cH = m.Env.PyErr_Occurred(m)
	a = m.M
	if cH == 0 {
		goto Y
	}
	e2 = m.G11
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = m.Env.PyErr_GivenExceptionMatches(m, cH, e3)
	a = m.M
	if e4 != 0 {
		goto bm
	}
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cI
	C = cI
	D = c
	E = 151
	goto b
Y:
	aU = Fn7466(m, aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aU
	if aU != 0 {
		k = aU
		goto aR
	}
	C = 0
	D = c
	E = 151
	goto b
bm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Y
aS:
	e8 = m.Env.PyObject_GetAttr(m, c, cJ)
	a = m.M
	i = e8
	goto aT
aU:
	fc = m.Env.PyObject_GetAttr(m, i, cL)
	a = m.M
	l = fc
	goto aV
aW:
	cN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cN {
		goto Z
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cO
	if cO != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Z:
	fd = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[45])))
	fe = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(fe)+72))
	if cQ == 0 {
		goto bn
	}
	ff = m.T0[cQ].(func(*base.Module, int32, int32) int32)(m, c, cP)
	a = m.M
	p = ff
bo:
	if p == 0 {
		C = l
		D = c
		E = O
		goto b
	}
	fh = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fi = m.G43
	if fh == fi {
		goto bp
	}
	P = k
	cV = -2147483646
	A = 0
	cW = b + 64 | 4
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	fj = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[46])))
	if q == 0 {
		r = l
		al = c
		s = p
		am = O
		goto m
	}
	cX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cX {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = cX + 1
br:
	cY = m.Env.PyObject_Vectorcall(m, P, cW, cV, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cY
	if A == 0 {
		goto D
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cZ {
		goto D
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = c0
	if c0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	c1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c1 {
		goto aa
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c2
	if c2 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aa:
	c3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c3 {
		goto ab
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c4
	if c4 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ab:
	c5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c5 {
		goto ac
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c6
	if c6 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ac:
	c7 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < c7 {
		goto ad
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = c8
	if c8 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ad:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ai
	if cY == ai {
		r = ai
		al = c
		s = ai
		am = O
		goto m
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c9 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < c9 {
		goto ae
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = da
	if da != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	db = m.G5
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < dc {
		U = c
		F = db
		goto I
	}
	dd = m.G5
	*(*int32)(unsafe.Add(a, uint32(dd))) = dc + 1
	U = c
	F = dd
	goto I
bn:
	fg = m.Env.PyObject_GetAttr(m, c, cP)
	a = m.M
	p = fg
	goto bo
bp:
	ag = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cR {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cR + 1
bs:
	cS = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cS {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cS + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ah
	cT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cT {
		goto af
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cU
	if cU != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
af:
	P = ah
	cV = 3
	A = ag
	cW = b + 64
	goto bq
}
func Fn7713(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var kT, c, b, kU, kV, eA, kW, kX, kY, eB, kZ, cJ, k0, a5, eC, eD int32
	var k1, k2, k3, eE, eF, eG, k4, N, eH, k5, k6, eI, k7, k8, k9, cK int32
	var cL, eJ, eK, la, eL, cM, lb, eM, lc, ld, cN, le, eN, cO, lf, eO int32
	var lg, lh, cP, i, eP, li, cQ, lj, a6, eQ, eR, lk, ll, lm, eS, K int32
	var ln, eT, cR, lo, eU, lp, lq, aK, eV, lr, ls, cS, cT, eW, eX, eY int32
	var eZ, e0, a7, aL, e1, e2, z, e3, e4, e5, e6, e7, e8, e9, lt, lu int32
	var fa, fb, fc, fd, fe, bV, lv, ff, lw, cU, bW, bX, bY, fg, j, bZ int32
	var a8, O, lx, ly, fh, lz, cV, fi, cW, fj, fk, cX, cY, fl, fm, lA int32
	var lB, lC, fn, fo, lD, cZ, fp, lE, lF, lG, a9, c0, fq, fr, h, b0 int32
	var fs, lH, lI, ft, fu, b1, fv, lJ, c1, b2, fw, lK, c2, b3, fx, lL int32
	var fy, c3, fz, fA, ba, lM, lN, lO, lP, c4, fB, fC, fD, lQ, lR, lS int32
	var b4, fE, b5, fF, b6, fG, c5, fH, fI, fJ, fK, c6, fL, bb, bc, bd int32
	var be, fM, fN, s, fO, fP, lT, lU, bf, aa, c7, lV, fQ, ab, lW, aM int32
	var lX, bg, lY, lZ, fR, fS, fT, fU, fV, fW, fX, bh, bi, bj, bk, b7 int32
	var fY, fZ, c8, f0, f1, b8, f2, f3, b9, f4, f5, f6, l3, c9, l4, bl int32
	var f7, f8, l5, l6, l7, f9, d, g, bm, l8, ga, l9, ma, da, gb, mb int32
	var db, gc, dc, P, mc, md, me, mf, mg, ca, gd, ge, mh, gf, mi, cb int32
	var dd, gg, gh, gi, gj, gk, bn, gl, gm, de, df, dg, mj, mk, gn, gp int32
	var ml, dh, gq, mm, di, gr, dj, Q, mn, mo, mp, mq, mr, cc, gs, gt int32
	var ms, mt, mu, mv, mw, gu, mx, dk, dl, my, mz, mA, gv, mB, mC, dm int32
	var dn, mD, mE, gw, mF, mG, mH, gx, mI, do, cd, mJ, gy, mK, gz, mL int32
	var mM, mN, dp, ce, mO, gA, mP, gB, mQ, mR, R, mS, mT, mU, mV, mW int32
	var cf, gC, gD, dq, dr, U, gE, mX, mY, e, gF, gG, S, ds, gH, mZ int32
	var gI, dt, gJ, m0, gK, m1, du, m2, m3, gL, gM, k, dv, dw, gN, f int32
	var ac, m4, m5, l, gO, gP, m6, m7, gQ, gR, cg, gS, m8, gT, dx, gU int32
	var gV, bo, m9, na, nb, nc, dy, gW, gX, gY, nd, ne, nf, ch, gZ, dz int32
	var g0, dA, g1, g2, bp, bq, g3, g4, A, g5, g6, ng, dB, ad, br, g7 int32
	var nh, ni, g8, g9, ha, hb, hc, bs, bt, ci, hd, he, cj, hf, hg, hh int32
	var ck, hi, hj, hk, nj, nk, aN, dC, hl, hm, hn, nl, nm, nn, no, np int32
	var nq, nr, ns, ho, hp, hq, hr, hs, ht, hu, hv, hw, nt, aO, B, hx int32
	var hy, dD, hz, nu, nv, hA, bu, nw, ae, nx, L, hB, ny, nz, nA, bv int32
	var dE, hC, dF, hD, hE, hF, hG, bw, hH, hI, dG, dH, dI, nB, nC, dJ int32
	var hJ, nD, nE, dK, hK, nF, nG, bx, hL, cl, hM, nH, E, hN, nI, nJ int32
	var hO, dL, nK, hP, hQ, nL, nM, nN, nO, nP, nQ, nR, nS, hR, hS, nT int32
	var x, hT, cm, hU, hV, hW, hX, nU, nV, nW, nX, cn, hY, hZ, co, h0 int32
	var h1, V, h2, nY, nZ, h3, dM, n0, h4, h5, n1, n2, n3, n4, n5, n6 int32
	var n7, n8, h6, h7, n9, y, h8, dN, cp, h9, ia, ib, ic, oa, ob, oc int32
	var od, cq, id, ie, cr, ig, ih, dO, oe, af, ii, ij, of, dP, og, by int32
	var ik, il, oh, oi, oj, im, ag, in, io, ip, iq, ir, dQ, aP, ok, W int32
	var is, ol, dR, om, bz, it, iu, on, oo, op, iv, ah, iw, ix, iy, iz int32
	var iA, cs, oq, ai, iB, iC, or, dS, os, bA, iD, iE, ot, ou, ov, iF int32
	var aj, iG, iH, iI, iJ, iK, dT, aQ, ow, X, iL, ox, dU, oy, bB, iM int32
	var iN, oz, oA, oB, iO, ak, iP, iQ, iR, iS, iT, dV, oC, al, iU, iV int32
	var oD, dW, oE, bC, iW, iX, oF, oG, oH, iY, am, iZ, i0, i1, i2, i3 int32
	var i4, oI, dX, oJ, bD, i5, i6, oK, oL, oM, i7, F, dY, dZ, oN, aR int32
	var i8, i9, oO, bE, oP, oQ, bF, bG, ja, jb, d0, d1, jc, jd, an, Y int32
	var ct, cu, oR, je, jf, jg, jh, ji, jj, jk, jl, jm, jn, d2, cv, jo int32
	var jp, jq, oS, d3, oT, bH, jr, js, oU, oV, oW, jt, G, d4, d5, oX int32
	var aS, ju, oY, bI, oZ, o0, bJ, bK, jv, jw, d6, d7, jx, jy, Z, ao int32
	var cw, cx, o1, jz, jA, jB, jC, jD, jE, jF, jG, jH, jI, bL, cy, jJ int32
	var jK, H, o2, o3, o4, jL, d8, jM, jN, jO, o5, o6, o7, o8, o9, jP int32
	var d9, pa, pb, bM, jQ, T, cz, jR, jS, jT, jU, pc, pd, pe, pf, bN int32
	var jV, jW, jX, bO, ea, jY, pg, jZ, eb, j0, ph, j1, cA, j2, j3, j4 int32
	var j5, ec, ed, ee, ef, eg, j6, j7, j8, eh, ei, ej, j9, ka, cB, cC int32
	var cD, cE, kb, t, u, v, w, ek, el, em, en, eo, kc, kd, ke, pi int32
	var kf, kg, pj, pk, pl, ep, cF, cG, bP, bQ, kh, ki, kj, eq, pm, pn int32
	var po, pp, pq, er, o, n, p, q, r, kk, kl, es, et, eu, ev, km int32
	var kn, ko, kp, kq, kr, ks, ap, aq, ar, as, at, au, av, aw, ax, ay int32
	var az, kt, ku, kv, bR, kw, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, kx, ky, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, kz, kA int32
	var kB, kC, kD, kE, kF, kG, kH, kI, kJ, kK, C, I, D, J, ew, pr int32
	var kL, bS, cH, cI, ex, ey int32
	var ps, pt, bT, bU, pu, pv, pw float64
	var px, py, kM, kN, pz, pA, kO, kP, pB, pC, kQ, kR, pD, pE, kS, ez int64
	_, _, _, _, _, _ = lP, lS, nc, nf, pl, pq
	kT = m.G0
	c = kT - 112
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	kU = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch kU {
	case 0:
		goto bE
	case 1:
		goto bF
	default:
		ex = c
		ey = 0
	}
ah:
	m.G0 = ex + 112
	return ey
l:
	*(*int32)(unsafe.Add(a, uint32(bS)+56)) = -1
	Fn7482(m, bS)
	a = m.M
	ex = cH
	ey = cI
	goto ah
e:
	ew = 0
	pr = *(*int32)(unsafe.Add(a, uint32(I)+88))
	if pr == ew {
		bS = C
		cH = D
		cI = ew
		goto l
	}
	kL = m.G1
	Fn7662(m)
	a = m.M
	Fn7465(m, kL+16663, J, kL+1473)
	a = m.M
	bS = C
	cH = D
	cI = ew
	goto l
m:
	if aJ == 0 {
		goto x
	}
	kz = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < kz {
		goto x
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = kA
	if kA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
x:
	if aF == 0 {
		goto y
	}
	kB = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < kB {
		goto y
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = kC
	if kC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
y:
	if aH == 0 {
		goto z
	}
	kD = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < kD {
		goto z
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = kE
	if kE != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
z:
	if aC == 0 {
		goto A
	}
	kF = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < kF {
		goto A
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = kG
	if kG != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
A:
	if aI == 0 {
		goto B
	}
	kH = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < kH {
		goto B
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = kI
	if kI != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
B:
	if aG == 0 {
		C = aA
		I = aB
		D = aD
		J = aE
		goto e
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < kJ {
		C = aA
		I = aB
		D = aD
		J = aE
		goto e
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = kK
	if kK != 0 {
		C = aA
		I = aB
		D = aD
		J = aE
		goto e
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	C = aA
	I = aB
	D = aD
	J = aE
	goto e
n:
	kx = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < kx {
		aA = aU
		aB = aV
		aC = aW
		aD = aX
		aE = aY
		aF = aZ
		aG = a1
		aH = a2
		aI = a3
		aJ = a4
		goto m
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = ky
	if ky != 0 {
		aA = aU
		aB = aV
		aC = aW
		aD = aX
		aE = aY
		aF = aZ
		aG = a1
		aH = a2
		aI = a3
		aJ = a4
		goto m
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	aA = aU
	aB = aV
	aC = aW
	aD = aX
	aE = aY
	aF = aZ
	aG = a1
	aH = a2
	aI = a3
	aJ = a4
	goto m
ai:
	aT = 0
	aU = l0
	aV = l1
	aW = aT
	aX = c
	aY = kw
	aZ = aT
	a0 = i
	a1 = aT
	a2 = aT
	a3 = aT
	a4 = aT
	goto n
aj:
	kw = 1018
	goto ai
ak:
	bR = 0
	aU = l0
	aV = l1
	aW = bR
	aX = c
	aY = kt
	aZ = ku
	a0 = kv
	a1 = bR
	a2 = bR
	a3 = bR
	a4 = bR
	goto n
g:
	if av == 0 {
		aA = ap
		aB = aq
		aC = ar
		aD = as
		aE = at
		aF = au
		aG = aw
		aH = ax
		aI = ay
		aJ = az
		goto m
	}
	aU = ap
	aV = aq
	aW = ar
	aX = as
	aY = at
	aZ = au
	a0 = av
	a1 = aw
	a2 = ax
	a3 = ay
	a4 = az
	goto n
al:
	ks = 0
	ap = l0
	aq = l1
	ar = km
	as = c
	at = kn
	au = ko
	av = kp
	aw = ks
	ax = kq
	ay = ks
	az = kr
	goto g
C:
	ev = 0
	km = ev
	kn = es
	ko = et
	kp = eu
	kq = ev
	kr = ev
	goto al
am:
	es = 1018
	et = j
	eu = i
	goto C
c:
	kk = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < kk {
		goto an
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = kl
	if kl != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
an:
	km = o
	kn = p
	ko = q
	kp = r
	kq = 0
	kr = 0
	goto al
D:
	o = 0
	n = er
	p = 1018
	q = j
	r = i
	goto c
o:
	kh = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < kh {
		goto ao
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ki
	if ki != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ao:
	kj = 1018
	eq = 0
	pm = Fn7469(m)
	a = m.M
	if pm == eq {
		goto bG
	}
	ap = l0
	aq = l1
	ar = bQ
	as = c
	at = kj
	au = j
	av = i
	aw = 0
	ax = aa
	ay = eq
	az = bP
	goto g
ap:
	es = 1019
	et = j
	eu = i
	goto C
E:
	o = 0
	n = d
	p = 1019
	q = j
	r = i
	goto c
F:
	gN = c + 96 | 4
	f = dv
	ac = dw
p:
	m4 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if m4 <= ac {
		goto bH
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	l = *(*int32)(unsafe.Add(a, uint32(m5+ac<<2)))
	gO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gO {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = gO + 1
bI:
	gP = *(*int32)(unsafe.Add(a, uint32(l)+4))
	m6 = m.G21
	if gP == m6 {
		goto bJ
	}
	m7 = m.G20
	if gP != m7 {
		goto bK
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if gQ != 2 {
		bo = gQ
		goto aq
	}
	gR = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(gR)))
	gS = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < gS {
		gT = gR
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = gS + 1
	m8 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	gT = m8
bL:
	dx = *(*int32)(unsafe.Add(a, uint32(gT)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(dx)))
	if gU <= 1073741823 {
		dA = dx
		g1 = gU
		g2 = cg
		goto ar
	}
	bp = dx
	bq = cg
as:
	g3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < g3 {
		bs = bp
		bt = bq
		goto q
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = g4
	if g4 == 0 {
		ha = bp
		hb = l
		hc = bq
		goto at
	}
	bs = bp
	bt = bq
q:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bt
	if ci == 0 {
		goto G
	}
	hd = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < hd {
		goto G
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = he
	if he != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
G:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bs
	if cj == 0 {
		goto H
	}
	hf = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < hf {
		goto H
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = hg
	if hg != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
H:
	hh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hh {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = hh + 1
bM:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	if ck == 0 {
		goto I
	}
	hi = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < hi {
		goto I
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = hj
	if hj != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
I:
	hk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	nj = m.G36
	nk = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[47])))
	if hk != nj {
		goto bN
	}
	dC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dC&1 == 0 {
		goto bO
	}
	hl = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < hl {
		B = aN
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = hl + 1
	B = aN
au:
	hx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hx {
		goto av
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hy
	if hy != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
av:
	dD = 0
	hz = 1021
	nu = *(*int32)(unsafe.Add(a, uint32(b)+56))
	nv = *(*int32)(unsafe.Add(a, uint32(b)+8))
	hA = Fn7627(m, nu, nv)
	a = m.M
	if hA < dD {
		cD = hz
		cE = dD
		goto r
	}
	bu = ac + 1
	if hA == 0 {
		f = B
		ac = bu
		goto p
	}
	nw = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[48])))
	nx = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ae == nx {
		goto aw
	}
	if L == ae {
		E = L
		goto J
	}
	hB = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ny = m.G35
	if hB != ny {
		goto bP
	}
	nz = Fn7704(m, L, ae)
	a = m.M
	dK = nz
bQ:
	hK = 0
	if dK < hK {
		ef = hz
		eg = hK
		goto K
	}
	hM = dK
bR:
	if hM == 0 {
		f = B
		ac = bu
		goto p
	}
	nH = *(*int32)(unsafe.Add(a, uint32(b)+36))
	E = nH
J:
	hN = *(*int32)(unsafe.Add(a, uint32(E)+4))
	nI = m.G36
	nJ = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[47])))
	if hN != nI {
		goto bS
	}
	dL = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if dL&1 == 0 {
		goto bT
	}
	nK = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	x = nK
i:
	if x != 0 {
		goto bU
	}
	hT = 0
	t = hT
	u = 1022
	v = dD
	w = hT
d:
	ek = t
	el = u
	em = v
	en = 0
	eo = w
ax:
	aU = l0
	aV = l1
	aW = ek
	aX = c
	aY = el
	aZ = k
	a0 = B
	a1 = 0
	a2 = em
	a3 = en
	a4 = eo
	goto n
L:
	eH = *(*int32)(unsafe.Add(a, uint32(N)+4))
	k5 = m.G9
	k6 = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[49])))
	if eH == k5 {
		goto bV
	}
	k7 = m.G28
	if eH != k7 {
		goto bW
	}
bV:
	k8 = Fn7448(m, N, eI)
	a = m.M
	cK = k8
bX:
	if cK != 0 {
		goto bY
	}
	cL = 0
	o = cL
	n = N
	p = 1014
	q = cL
	r = cL
	goto c
bF:
	eF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	eG = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = 0
	if l2 == 0 {
		goto bZ
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	k = eF
	dv = eG
	dw = k4
	goto F
bE:
	kV = m.G5
	if l2 == kV {
		goto b0
	}
	eA = 1007
	if l2 == 0 {
		C = l0
		I = l1
		D = c
		J = eA
		goto e
	}
	kW = m.G1
	kX = m.G10
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	m.Env.PyErr_SetString(m, kY, kW+30419)
	a = m.M
	C = l0
	I = l1
	D = c
	J = eA
	goto e
b0:
	eB = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[35])))
	cJ = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[50])))
	k0 = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	a5 = m.Env.X_PyDict_GetItem_KnownHash(m, kZ, cJ, k0)
	a = m.M
	if a5 == 0 {
		goto b1
	}
	eC = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eC {
		N = a5
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = eC + 1
	N = a5
	goto L
b1:
	eD = m.Env.PyErr_Occurred(m)
	a = m.M
	if eD == 0 {
		goto ay
	}
	k1 = m.G11
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	k3 = m.Env.PyErr_GivenExceptionMatches(m, eD, k2)
	a = m.M
	if k3 != 0 {
		goto b2
	}
	C = l0
	I = l1
	D = c
	J = 1014
	goto e
ay:
	eE = Fn7466(m, cJ)
	a = m.M
	if eE != 0 {
		N = eE
		goto L
	}
	C = l0
	I = l1
	D = c
	J = 1014
	goto e
b2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
bZ:
	es = 1031
	et = eF
	eu = eG
	goto C
bW:
	k9 = m.Env.PyObject_GetItem(m, N, eI)
	a = m.M
	cK = k9
	goto bX
bY:
	eJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eJ {
		goto az
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eK
	if eK != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cK
	la = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[51])))
	cM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	lb = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(lb)+72))
	if eM == 0 {
		goto b3
	}
	lc = m.T0[eM].(func(*base.Module, int32, int32) int32)(m, cM, eL)
	a = m.M
	cN = lc
b4:
	if cN != 0 {
		goto b5
	}
	C = l0
	I = l1
	D = c
	J = 1016
	goto e
b3:
	ld = m.Env.PyObject_GetAttr(m, cM, eL)
	a = m.M
	cN = ld
	goto b4
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cN
	le = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[52])))
	cO = *(*int32)(unsafe.Add(a, uint32(b)+20))
	lf = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(lf)+72))
	if eO == 0 {
		goto b6
	}
	lg = m.T0[eO].(func(*base.Module, int32, int32) int32)(m, cO, eN)
	a = m.M
	cP = lg
b7:
	if cP != 0 {
		goto b8
	}
	C = l0
	I = l1
	D = c
	J = 1017
	goto e
b6:
	lh = m.Env.PyObject_GetAttr(m, cO, eN)
	a = m.M
	cP = lh
	goto b7
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cP
	i = m.Env.PyList_New(m, int32(0))
	a = m.M
	if i == 0 {
		C = l0
		I = l1
		D = c
		J = 1018
		goto e
	}
	eP = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[35])))
	cQ = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[53])))
	lj = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, li, cQ, lj)
	a = m.M
	if a6 == 0 {
		goto b9
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eQ {
		K = a6
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = eQ + 1
	K = a6
aA:
	ln = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[54])))
	cR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	lo = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(lo)+72))
	if eU == 0 {
		goto ca
	}
	lp = m.T0[eU].(func(*base.Module, int32, int32) int32)(m, cR, eT)
	a = m.M
	aK = lp
cb:
	eV = 1018
	if aK == 0 {
		kt = eV
		ku = K
		kv = i
		goto ak
	}
	lr = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ls = m.G43
	if lr == ls {
		goto cc
	}
	e0 = c + 100
	a7 = K
	aL = 0
	e1 = -2147483647
cd:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = aK
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = aL
	e2 = 0
	z = Fn7449(m, a7, e0, e1, e2)
	a = m.M
	if aL == e2 {
		goto M
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < e3 {
		goto M
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = e4
	if e4 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
M:
	e5 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < e5 {
		goto aB
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = e6
	if e6 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aB:
	e7 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < e7 {
		goto aC
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = e8
	if e8 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aC:
	if z == 0 {
		kw = eV
		goto ai
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	lt = m.G20
	if e9 == lt {
		goto ce
	}
	lu = m.G21
	if e9 != lu {
		goto cf
	}
ce:
	fa = *(*int32)(unsafe.Add(a, uint32(z)))
	if fa <= 1073741823 {
		goto cg
	}
	j = z
	bZ = 0
	a8 = 0
N:
	O = bZ
O:
	if a8 != 0 {
		goto ch
	}
	lx = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ly = m.G20
	fh = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if lx != ly {
		goto ci
	}
	if fh <= O {
		goto s
	}
	lz = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(lz+O<<2)))
	fi = *(*int32)(unsafe.Add(a, uint32(cV)))
	if fi < 1073741824 {
		fk = fi
		cX = cV
		goto aD
	}
	cY = cV
aE:
	h = cY
	b0 = O + 1
cj:
	fs = *(*int32)(unsafe.Add(a, uint32(h)+4))
	lH = m.G21
	if fs == lH {
		goto ck
	}
	lI = m.G20
	if fs != lI {
		goto cl
	}
	ft = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ft != 4 {
		ba = ft
		goto aF
	}
	fu = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(fu)))
	fv = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < fv {
		c1 = fu
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = fv + 1
	lJ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c1 = lJ
cm:
	b2 = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < fw {
		c2 = c1
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = fw + 1
	lK = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c2 = lK
cn:
	b3 = *(*int32)(unsafe.Add(a, uint32(c2)+8))
	fx = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < fx {
		fy = c2
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = fx + 1
	lL = *(*int32)(unsafe.Add(a, uint32(h)+12))
	fy = lL
co:
	c3 = *(*int32)(unsafe.Add(a, uint32(fy)+12))
	fz = *(*int32)(unsafe.Add(a, uint32(c3)))
	if fz <= 1073741823 {
		fI = b3
		fJ = fz
		fK = b1
		c6 = c3
		fL = b2
		goto aG
	}
	bb = b3
	bc = b1
	bd = c3
	be = b2
aH:
	fM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fM {
		bh = bb
		bi = bc
		bj = bd
		bk = be
		goto t
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fN
	if fN == 0 {
		fT = bb
		fU = h
		fV = bc
		fW = bd
		fX = be
		goto aI
	}
	bh = bb
	bi = bc
	bj = bd
	bk = be
t:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bi
	if b7 == 0 {
		goto P
	}
	fY = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < fY {
		goto P
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = fZ
	if fZ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
P:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bk
	f0 = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < f0 {
		goto aJ
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = f1
	if f1 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
aJ:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bh
	if b8 == 0 {
		goto Q
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < f2 {
		goto Q
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = f3
	if f3 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
Q:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bj
	if b9 == 0 {
		goto R
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < f4 {
		goto R
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = f5
	if f5 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
R:
	f6 = m.G1
	l3 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[35])))
	c9 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[55])))
	l4 = *(*int32)(unsafe.Add(a, uint32(c9)+12))
	bl = m.Env.X_PyDict_GetItem_KnownHash(m, l3, c9, l4)
	a = m.M
	if bl == 0 {
		goto cp
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < f7 {
		d = bl
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = f7 + 1
	d = bl
aK:
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	l8 = m.G35
	if bm != l8 {
		goto cq
	}
	ga = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l9 = m.G35
	if ga != l9 {
		goto cr
	}
	ps = *(*float64)(unsafe.Add(a, uint32(g)+8))
	pt = *(*float64)(unsafe.Add(a, uint32(d)+8))
	if base.F64_eq(ps, pt) != 0 {
		goto b
	}
	e = 1
a:
	gF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gF {
		goto aL
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gG
	if gG != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aL:
	if e == 0 {
		O = b0
		goto O
	}
	S = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if S == 0 {
		goto am
	}
	ds = *(*int32)(unsafe.Add(a, uint32(b)+52))
	gH = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < gH {
		gI = ds
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = gH + 1
	mZ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	gI = mZ
cs:
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = gI
	dt = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gJ = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < gJ {
		gK = dt
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = gJ + 1
	m0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gK = m0
ct:
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = gK
	m1 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	du = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if m1 <= du {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = du + 1
	m2 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(m2+du<<2))) = S
	O = b0
	goto O
b9:
	eR = m.Env.PyErr_Occurred(m)
	a = m.M
	if eR == 0 {
		goto cv
	}
	lk = m.G11
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	lm = m.Env.PyErr_GivenExceptionMatches(m, eR, ll)
	a = m.M
	if lm == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cv:
	eS = Fn7466(m, cQ)
	a = m.M
	if eS == 0 {
		goto aj
	}
	K = eS
	goto aA
ca:
	lq = m.Env.PyObject_GetAttr(m, cR, eT)
	a = m.M
	aK = lq
	goto cb
cc:
	cS = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(K)+12))
	eW = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < eW {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = eW + 1
cw:
	eX = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < eX {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = eX + 1
cx:
	eY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eY {
		goto aM
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eZ
	if eZ != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aM:
	e0 = c + 96
	a7 = cS
	aL = cT
	e1 = 2
	goto cd
aN:
	if 1073741823 < cU {
		j = bW
		bZ = bX
		a8 = bY
		goto N
	}
	fg = cU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fg
	if fg != 0 {
		j = bW
		bZ = bX
		a8 = bY
		goto N
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	j = bW
	bZ = bX
	a8 = bY
	goto N
cf:
	fd = 1018
	fe = 0
	bV = m.Env.PyObject_GetIter(m, z)
	a = m.M
	if bV != 0 {
		goto cy
	}
	o = fe
	n = z
	p = fd
	q = 0
	r = i
	goto c
cg:
	fb = fa + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = fb
	fc = 0
	cU = fb
	bW = z
	bX = fc
	bY = fc
	goto aN
cy:
	lv = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(lv)+112))
	if ff == 0 {
		o = fe
		n = z
		p = fd
		q = bV
		r = i
		goto c
	}
	lw = *(*int32)(unsafe.Add(a, uint32(z)))
	cU = lw
	bW = bV
	bX = -1
	bY = ff
	goto aN
s:
	fn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fn {
		goto aO
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fo
	if fo != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	lD = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[56])))
	fp = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if fp <= 1073741823 {
		goto cz
	}
	a9 = i
	c0 = cZ
cA:
	fq = 0
	fr = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fr {
		k = a9
		dv = c0
		dw = fq
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = fr + 1
	k = a9
	dv = c0
	dw = fq
	goto F
ch:
	fl = m.T0[a8].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if fl != 0 {
		h = fl
		b0 = O
		goto cj
	}
	fm = m.Env.PyErr_Occurred(m)
	a = m.M
	if fm == 0 {
		goto s
	}
	lA = m.G22
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	lC = Fn7464(m, fm, lB)
	a = m.M
	if lC == 0 {
		goto am
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
aD:
	*(*int32)(unsafe.Add(a, uint32(cX))) = fk + 1
	cY = cX
	goto aE
ci:
	if fh <= O {
		goto s
	}
	cW = *(*int32)(unsafe.Add(a, uint32(j+16+O<<2)))
	fj = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < fj {
		cY = cW
		goto aE
	}
	fk = fj
	cX = cW
	goto aD
cz:
	*(*int32)(unsafe.Add(a, uint32(cZ))) = fp + 1
	lE = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[56])))
	lG = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a9 = lG
	c0 = lF
	goto cA
aI:
	m.Env.X_Py_Dealloc(m, fU)
	a = m.M
	bh = fT
	bi = fV
	bj = fW
	bk = fX
	goto t
cl:
	s = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if s == 0 {
		er = h
		goto D
	}
	fO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fO {
		goto aP
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fP
	if fP != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aP:
	lT = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(lU)+112))
	aa = m.T0[bf].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if aa != 0 {
		goto cB
	}
	c7 = 0
	cF = lT + 24710
	cG = c7
	bP = c7
	bQ = c7
	goto o
aG:
	*(*int32)(unsafe.Add(a, uint32(c6))) = fJ + 1
	bb = fI
	bc = fK
	bd = c6
	be = fL
	goto aH
cC:
	b4 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	fE = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < fE {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = fE + 1
cD:
	b5 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	fF = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < fF {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = fF + 1
cE:
	b6 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	fG = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < fG {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = fG + 1
cF:
	c5 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	fH = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741824 <= fH {
		bb = b6
		bc = b4
		bd = c5
		be = b5
		goto aH
	}
	fI = b6
	fJ = fH
	fK = b4
	c6 = c5
	fL = b5
	goto aG
aF:
	if ba < 5 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 4
	lM = m.G1
	lN = m.G25
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	lP = m.Env.PyErr_Format(m, lO, lM+98363, c)
	a = m.M
	er = h
	goto D
ck:
	fA = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if fA == 4 {
		goto cC
	}
	ba = fA
	goto aF
cG:
	c4 = 0
	fB = 1018
	if ba < c4 {
		o = c4
		n = h
		p = fB
		q = j
		r = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ba
	fC = m.G1
	if ba == 1 {
		goto cH
	}
	fD = 24710
cI:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fC + fD
	lQ = m.G25
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	lS = m.Env.PyErr_Format(m, lR, fC+49421, c+16)
	a = m.M
	o = c4
	n = h
	p = fB
	q = j
	r = i
	goto c
cH:
	fD = 98896
	goto cI
cB:
	lV = m.G1
	fQ = 0
	ab = m.T0[bf].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if ab == 0 {
		cF = lV + 98896
		cG = 1
		bP = 0
		bQ = fQ
		goto o
	}
	lW = m.G1
	aM = m.T0[bf].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if aM == 0 {
		cF = lW + 24710
		cG = 2
		bP = ab
		bQ = fQ
		goto o
	}
	lX = m.G1
	bg = m.T0[bf].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if bg == 0 {
		cF = lX + 24710
		cG = 3
		bP = ab
		bQ = aM
		goto o
	}
	lY = m.T0[bf].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	lZ = Fn7596(m, lY, 4)
	a = m.M
	if !(0 <= lZ) {
		ap = l0
		aq = l1
		ar = aM
		as = c
		at = 1018
		au = j
		av = i
		aw = s
		ax = aa
		ay = bg
		az = ab
		goto g
	}
	fR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fR {
		bh = aM
		bi = aa
		bj = bg
		bk = ab
		goto t
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fS
	if fS != 0 {
		bh = aM
		bi = aa
		bj = bg
		bk = ab
		goto t
	}
	fT = aM
	fU = s
	fV = aa
	fW = bg
	fX = ab
	goto aI
cp:
	f8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f8 == 0 {
		goto cJ
	}
	l5 = m.G11
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	l7 = m.Env.PyErr_GivenExceptionMatches(m, f8, l6)
	a = m.M
	if l7 == 0 {
		goto ap
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cJ:
	f9 = Fn7466(m, c9)
	a = m.M
	if f9 == 0 {
		goto ap
	}
	d = f9
	goto aK
cK:
	mX = *(*int32)(unsafe.Add(a, uint32(g)+12))
	mY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = base.B2i32(mX-mY != 0)
	goto a
f:
	gE = 0
	if gE <= U {
		e = U
		goto a
	}
	o = gE
	n = d
	p = 1019
	q = j
	r = i
	goto c
S:
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
	U = dr
	goto f
h:
	R = m.Env.PyObject_RichCompare(m, g, d, int32(3))
	a = m.M
	if R == 0 {
		goto E
	}
	mS = m.G31
	if R == mS {
		goto aQ
	}
	mT = m.G30
	if R == mT {
		goto aQ
	}
	mU = m.G5
	if R != mU {
		goto cL
	}
aQ:
	mV = m.G31
	cf = base.B2i32(R == mV)
cM:
	gC = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gC {
		U = cf
		goto f
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gD
	if gD != 0 {
		U = cf
		goto f
	}
	dq = R
	dr = cf
	goto S
b:
	e = 0
	goto a
cq:
	mh = m.G36
	if bm != mh {
		goto cN
	}
	if g == d {
		goto b
	}
	gf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mi = m.G36
	if gf != mi {
		goto cO
	}
	cb = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cb != dd {
		goto cP
	}
	bn = int32(uint32(cb) >> 3)
cQ:
	if bn != 0 {
		goto cR
	}
	e = 0
	goto a
cr:
	ma = m.G36
	if ga != ma {
		goto h
	}
	bT = *(*float64)(unsafe.Add(a, uint32(g)+8))
	da = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(da) {
		goto cS
	}
	gb = 1
	mb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_ne(bT, base.F64_convert_i32_s(mb*(gb-da&3))) != 0 {
		e = gb
		goto a
	}
	goto b
cS:
	db = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(bT)<<1) {
		e = db
		goto a
	}
	gc = da & 3
	if base.F64_ge(bT, float64(0)) == 0 {
		goto cT
	}
	dc = 1
	if uint32(dc) < uint32(gc) {
		e = dc
		goto a
	}
	if base.F64_lt(bT, float64(1.073741824e+09)) != 0 {
		e = dc
		goto a
	}
cU:
	P = m.Env.PyObject_RichCompare(m, g, d, int32(3))
	a = m.M
	if P == 0 {
		goto E
	}
	mc = m.G31
	if P == mc {
		goto aR
	}
	md = m.G30
	if P == md {
		goto aR
	}
	me = m.G5
	if P != me {
		goto cV
	}
aR:
	mf = m.G31
	ca = base.B2i32(P == mf)
cW:
	gd = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gd {
		U = ca
		goto f
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ge
	if ge == 0 {
		dq = P
		dr = ca
		goto S
	}
	U = ca
	goto f
cT:
	if gc == 0 {
		e = db
		goto a
	}
	if base.F64_gt(bT, float64(-1.073741824e+09)) != 0 {
		e = db
		goto a
	}
	goto cU
cV:
	mg = m.Env.PyObject_IsTrue(m, P)
	a = m.M
	ca = mg
	goto cW
cN:
	ms = m.G17
	if bm != ms {
		goto cX
	}
	if g == d {
		goto b
	}
	mt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mu = m.G17
	if mt != mu {
		goto h
	}
	mv = m.Env.PyUnicode_Equal(m, g, d)
	a = m.M
	e = base.B2i32(mv == 0)
	goto a
cO:
	ml = m.G35
	if gf != ml {
		goto h
	}
	bU = *(*float64)(unsafe.Add(a, uint32(d)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 15 < uint32(dh) {
		goto cY
	}
	gq = 1
	mm = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if base.F64_ne(bU, base.F64_convert_i32_s(mm*(gq-dh&3))) != 0 {
		e = gq
		goto a
	}
	goto b
cP:
	gg = 3
	gh = cb & gg
	if gh != dd&gg {
		e = 1
		goto a
	}
	gi = 1
	gj = 3
	gk = int32(uint32(cb) >> (uint(gj) % 32))
	if base.B2i32(gk-int32(uint32(dd)>>(uint(gj)%32)) != 0)&base.B2i32(gh != gi) != 0 {
		e = gi
		goto a
	}
	bn = gk
	goto cQ
cR:
	if bn == 1 {
		goto cK
	}
	gl = bn << 2
	gm = 8
	de = g + gl + gm
	df = d + gl + gm
	dg = bn
cZ:
	mj = *(*int32)(unsafe.Add(a, uint32(de)))
	mk = *(*int32)(unsafe.Add(a, uint32(df)))
	gn = mj - mk
	if uint32(dg) < 2 {
		goto c0
	}
	gp = -4
	if gn == 0 {
		de = de + gp
		df = df + gp
		dg = dg + -1
		goto cZ
	}
c0:
	e = base.B2i32(gn != 0)
	goto a
cY:
	di = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(bU)<<1) {
		e = di
		goto a
	}
	gr = dh & 3
	if base.F64_ge(bU, float64(0)) == 0 {
		goto c1
	}
	dj = 1
	if uint32(dj) < uint32(gr) {
		e = dj
		goto a
	}
	if base.F64_lt(bU, float64(1.073741824e+09)) != 0 {
		e = dj
		goto a
	}
c2:
	Q = m.Env.PyObject_RichCompare(m, g, d, int32(3))
	a = m.M
	if Q == 0 {
		goto E
	}
	mn = m.G31
	if Q == mn {
		goto aS
	}
	mo = m.G30
	if Q == mo {
		goto aS
	}
	mp = m.G5
	if Q != mp {
		goto c3
	}
aS:
	mq = m.G31
	cc = base.B2i32(Q == mq)
c4:
	gs = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gs {
		U = cc
		goto f
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gt
	if gt == 0 {
		dq = Q
		dr = cc
		goto S
	}
	U = cc
	goto f
c1:
	if gr == 0 {
		e = di
		goto a
	}
	if base.F64_gt(bU, float64(-1.073741824e+09)) != 0 {
		e = di
		goto a
	}
	goto c2
c3:
	mr = m.Env.PyObject_IsTrue(m, Q)
	a = m.M
	cc = mr
	goto c4
cX:
	mw = m.G37
	if bm != mw {
		goto c5
	}
	if g == d {
		goto b
	}
	gu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mx = m.G37
	if gu != mx {
		goto c6
	}
	dk = 1
	dl = *(*int32)(unsafe.Add(a, uint32(g)+8))
	my = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dl != my {
		e = dk
		goto a
	}
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if mz != mA {
		e = dk
		goto a
	}
	if dl == 1 {
		goto b
	}
	gv = 16
	mB = m.Env.Memcmp(m, g+gv, d+gv, dl)
	a = m.M
	if mB != 0 {
		e = dk
		goto a
	}
	goto b
c5:
	mH = m.G38
	if bm != mH {
		goto h
	}
	if g == d {
		goto b
	}
	gx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mI = m.G38
	if gx != mI {
		goto c7
	}
	do = 1
	cd = *(*int32)(unsafe.Add(a, uint32(g)+8))
	mJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cd != mJ {
		e = do
		goto a
	}
	if cd == 0 {
		goto b
	}
	gy = *(*int32)(unsafe.Add(a, uint32(g)+20))
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(gy))))
	gz = *(*int32)(unsafe.Add(a, uint32(d)+20))
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(gz))))
	if mK != mL {
		e = do
		goto a
	}
	if cd == 1 {
		goto b
	}
	mM = m.Env.Memcmp(m, gy, gz, cd)
	a = m.M
	if mM == 0 {
		goto b
	}
	e = do
	goto a
c6:
	mC = m.G38
	if gu != mC {
		goto h
	}
	dm = 1
	dn = *(*int32)(unsafe.Add(a, uint32(g)+8))
	mD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dn != mD {
		e = dm
		goto a
	}
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	gw = *(*int32)(unsafe.Add(a, uint32(d)+20))
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(gw))))
	if mE != mF {
		e = dm
		goto a
	}
	if dn == 1 {
		goto b
	}
	mG = m.Env.Memcmp(m, g+16, gw, dn)
	a = m.M
	if mG != 0 {
		e = dm
		goto a
	}
	goto b
c7:
	mN = m.G37
	if gx != mN {
		goto h
	}
	dp = 1
	ce = *(*int32)(unsafe.Add(a, uint32(g)+8))
	mO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ce != mO {
		e = dp
		goto a
	}
	if ce == 0 {
		goto b
	}
	gA = *(*int32)(unsafe.Add(a, uint32(g)+20))
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(gA))))
	gB = d + 16
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(gB))))
	if mP != mQ {
		e = dp
		goto a
	}
	if ce == 1 {
		goto b
	}
	mR = m.Env.Memcmp(m, gA, gB, ce)
	a = m.M
	if mR != 0 {
		e = dp
		goto a
	}
	goto b
cL:
	mW = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	cf = mW
	goto cM
cu:
	m3 = m.Env.PyList_Append(m, i, S)
	a = m.M
	gL = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gL {
		goto aT
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gM
	if gM != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aT:
	if m3 == 0 {
		O = b0
		goto O
	}
	er = S
	goto D
aU:
	kd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < kd {
		goto aV
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ke
	if ke != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aV:
	pi = Fn7469(m)
	a = m.M
	if pi != 0 {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = kc
	kf = m.G1
	if ad != 0 {
		goto c9
	}
	kg = 24710
da:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = kf + kg
	pj = m.G25
	pk = *(*int32)(unsafe.Add(a, uint32(pj)))
	pl = m.Env.PyErr_Format(m, pk, kf+49421, c+80)
	a = m.M
c8:
	ep = 0
	ap = l0
	aq = l1
	ar = ep
	as = c
	at = 1020
	au = k
	av = f
	aw = ep
	ax = 0
	ay = ad
	az = ep
	goto g
r:
	kb = 0
	t = kb
	u = cD
	v = cE
	w = kb
	goto d
u:
	o = 0
	n = cB
	p = cC
	q = k
	r = B
	goto c
aW:
	cB = af
	cC = 1024
	goto u
aX:
	o = j9
	n = ka
	p = 1024
	q = k
	r = B
	goto c
T:
	t = eh
	u = ei
	v = ej
	w = 0
	goto d
aY:
	cB = ai
	cC = 1025
	goto u
aZ:
	o = j7
	n = j8
	p = 1025
	q = k
	r = B
	goto c
K:
	j6 = 0
	t = j6
	u = ef
	v = j6
	w = eg
	goto d
U:
	t = ec
	u = ed
	v = 0
	w = ee
	goto d
a0:
	cB = al
	cC = 1026
	goto u
db:
	i4 = m.G1
	oI = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[35])))
	dX = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[57])))
	oJ = *(*int32)(unsafe.Add(a, uint32(dX)+12))
	bD = m.Env.X_PyDict_GetItem_KnownHash(m, oI, dX, oJ)
	a = m.M
	if bD == 0 {
		goto dc
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < i5 {
		F = bD
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = i5 + 1
	F = bD
a1:
	dY = 1027
	dZ = 0
	oN = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aR = Fn7621(m, oN, dZ, dZ)
	a = m.M
	if aR != 0 {
		goto dd
	}
	i8 = 0
	ek = i8
	el = dY
	em = dZ
	en = F
	eo = i8
	goto ax
j:
	if aO != 0 {
		B = aO
		goto au
	}
	kt = 1020
	ku = k
	kv = f
	goto ak
de:
	hv = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if hm != 0 {
		goto df
	}
	hw = hv
dg:
	nt = m.Env.PyLong_FromLong(m, hw+1)
	a = m.M
	aO = nt
	goto j
bH:
	ho = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ho {
		goto a2
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hp
	if hp != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a2:
	hq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hq {
		goto a3
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hr
	if hr != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a3:
	hs = m.G5
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	if 1073741823 < ht {
		bS = l0
		cH = c
		cI = hs
		goto l
	}
	hu = m.G5
	*(*int32)(unsafe.Add(a, uint32(hu))) = ht + 1
	bS = l0
	cH = c
	cI = hu
	goto l
at:
	m.Env.X_Py_Dealloc(m, hb)
	a = m.M
	bs = ha
	bt = hc
	goto q
dh:
	g5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < g5 {
		goto a4
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = g6
	if g6 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
a4:
	ng = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(ng)+112))
	ad = m.T0[dB].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if ad != 0 {
		goto di
	}
	kc = 0
	goto aU
a5:
	o = 0
	n = l
	p = 1020
	q = k
	r = f
	goto c
bK:
	A = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if A != 0 {
		goto dh
	}
	goto a5
ar:
	*(*int32)(unsafe.Add(a, uint32(dA))) = g1 + 1
	bp = dA
	bq = g2
	goto as
dj:
	ch = *(*int32)(unsafe.Add(a, uint32(l)+16))
	gZ = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < gZ {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = gZ + 1
dk:
	dz = *(*int32)(unsafe.Add(a, uint32(l)+20))
	g0 = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741824 <= g0 {
		bp = dz
		bq = ch
		goto as
	}
	dA = dz
	g1 = g0
	g2 = ch
	goto ar
aq:
	if bo < 3 {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 2
	m9 = m.G1
	na = m.G25
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	nc = m.Env.PyErr_Format(m, nb, m9+98363, c+48)
	a = m.M
	goto a5
bJ:
	gV = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if gV == 2 {
		goto dj
	}
	bo = gV
	goto aq
dl:
	dy = 0
	gW = 1020
	if bo < dy {
		o = dy
		n = l
		p = gW
		q = k
		r = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bo
	gX = m.G1
	if bo == 1 {
		goto dm
	}
	gY = 24710
dn:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = gX + gY
	nd = m.G25
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	nf = m.Env.PyErr_Format(m, ne, gX+49421, c+64)
	a = m.M
	o = dy
	n = l
	p = gW
	q = k
	r = f
	goto c
dm:
	gY = 98896
	goto dn
di:
	br = m.T0[dB].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if br == 0 {
		kc = 1
		goto aU
	}
	g7 = 0
	nh = m.T0[dB].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	ni = Fn7596(m, nh, 2)
	a = m.M
	if !(g7 <= ni) {
		ap = l0
		aq = l1
		ar = br
		as = c
		at = 1020
		au = k
		av = f
		aw = 0
		ax = g7
		ay = ad
		az = A
		goto g
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < g8 {
		bs = br
		bt = ad
		goto q
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = g9
	if g9 != 0 {
		bs = br
		bt = ad
		goto q
	}
	ha = br
	hb = A
	hc = ad
	goto at
bN:
	nq = m.G35
	if hk != nq {
		goto do
	}
	pu = *(*float64)(unsafe.Add(a, uint32(f)+8))
	nr = m.Env.PyFloat_FromDouble(m, base.F64_add(pu, float64(1)))
	a = m.M
	aO = nr
	goto j
bO:
	hm = dC & 2
	hn = int32(uint32(dC) >> 3)
	if hn == 1 {
		goto de
	}
	if hn != 2 {
		goto dp
	}
	px = int64(*(*uint32)(unsafe.Add(a, uint32(f)+16)))
	py = int64(*(*uint32)(unsafe.Add(a, uint32(f)+12)))
	kM = px<<30 | py
	if hm != 0 {
		goto dq
	}
	kN = kM
dr:
	nl = m.Env.PyLong_FromLongLong(m, kN+1)
	a = m.M
	aO = nl
	goto j
dp:
	nm = m.G36
	nn = *(*int32)(unsafe.Add(a, uint32(nm)+48))
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	np = m.T0[no].(func(*base.Module, int32, int32) int32)(m, f, aN)
	a = m.M
	aO = np
	goto j
dq:
	kN = 0 - kM
	goto dr
do:
	ns = m.Env.PyNumber_Add(m, f, aN)
	a = m.M
	aO = ns
	goto j
df:
	hw = 0 - hv
	goto dg
v:
	hM = int32(uint32(cl^-1) >> 31)
	goto bR
V:
	if bx == 0 {
		E = L
		goto J
	}
	if bv&2 != 0 {
		goto ds
	}
	hL = bx
dt:
	cl = hL
	goto v
du:
	nF = *(*int32)(unsafe.Add(a, uint32(L)+12))
	nG = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	bx = nF - nG
	goto V
aw:
	nD = m.Env.PyObject_RichCompare(m, L, ae, int32(5))
	a = m.M
	nE = Fn7472(m, nD)
	a = m.M
	dK = nE
	goto bQ
bP:
	nA = m.G36
	if hB != nA {
		goto aw
	}
	bv = *(*int32)(unsafe.Add(a, uint32(L)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if bv != dE {
		goto dv
	}
	bw = int32(uint32(bv) >> 3)
dw:
	if bw == 0 {
		E = L
		goto J
	}
	if bw == 1 {
		goto du
	}
	hH = bw << 2
	hI = 8
	dG = L + hH + hI
	dH = bw
	dI = ae + hH + hI
dx:
	nB = *(*int32)(unsafe.Add(a, uint32(dG)))
	nC = *(*int32)(unsafe.Add(a, uint32(dI)))
	dJ = nB - nC
	if uint32(dH) < 2 {
		bx = dJ
		goto V
	}
	hJ = -4
	if dJ == 0 {
		dG = dG + hJ
		dH = dH + -1
		dI = dI + hJ
		goto dx
	}
	bx = dJ
	goto V
dv:
	hC = 3
	dF = bv & hC
	hD = dE & hC
	if !(uint32(dF) <= uint32(hD)) {
		cl = -1
		goto v
	}
	if !(uint32(hD) <= uint32(dF)) {
		cl = 1
		goto v
	}
	hE = 3
	hF = int32(uint32(bv) >> (uint(hE) % 32))
	hG = (hF - int32(uint32(dE)>>(uint(hE)%32))) * (1 - dF)
	if hG != 0 {
		cl = hG
		goto v
	}
	bw = hF
	goto dw
ds:
	hL = 0 - bx
	goto dt
dy:
	hR = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if hP != 0 {
		goto dz
	}
	hS = hR
dA:
	nT = m.Env.PyLong_FromLong(m, hS+-1)
	a = m.M
	x = nT
	goto i
bS:
	nQ = m.G35
	if hN != nQ {
		goto dB
	}
	pv = *(*float64)(unsafe.Add(a, uint32(E)+8))
	nR = m.Env.PyFloat_FromDouble(m, base.F64_add(pv, float64(-1)))
	a = m.M
	x = nR
	goto i
bT:
	hP = dL & 2
	hQ = int32(uint32(dL) >> 3)
	if hQ == 1 {
		goto dy
	}
	if hQ != 2 {
		goto dC
	}
	pz = int64(*(*uint32)(unsafe.Add(a, uint32(E)+16)))
	pA = int64(*(*uint32)(unsafe.Add(a, uint32(E)+12)))
	kO = pz<<30 | pA
	if hP != 0 {
		goto dD
	}
	kP = kO
dE:
	nL = m.Env.PyLong_FromLongLong(m, kP+-1)
	a = m.M
	x = nL
	goto i
dC:
	nM = m.G36
	nN = *(*int32)(unsafe.Add(a, uint32(nM)+48))
	nO = *(*int32)(unsafe.Add(a, uint32(nN)+4))
	nP = m.T0[nO].(func(*base.Module, int32, int32) int32)(m, E, hO)
	a = m.M
	x = nP
	goto i
dD:
	kP = 0 - kO
	goto dE
dB:
	nS = m.Env.PyNumber_Subtract(m, E, hO)
	a = m.M
	x = nS
	goto i
dz:
	hS = 0 - hR
	goto dA
bU:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+64))
	hU = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+52))
	hW = *(*int32)(unsafe.Add(a, uint32(hU)+56))
	if hW == 0 {
		goto a6
	}
	hX = *(*int32)(unsafe.Add(a, uint32(hW)+4))
	if hX == 0 {
		goto a6
	}
	nU = m.T0[hX].(func(*base.Module, int32, int32) int32)(m, cm, x)
	a = m.M
	cn = nU
a7:
	if cn != 0 {
		goto dF
	}
	cB = x
	cC = 1022
	goto u
a6:
	if hV == 0 {
		goto dG
	}
	nV = *(*int32)(unsafe.Add(a, uint32(hV)+12))
	if nV != 0 {
		nW = Fn7617(m, cm, x)
		a = m.M
		cn = nW
		goto a7
	}
dG:
	nX = Fn7618(m, cm, x)
	a = m.M
	cn = nX
	goto a7
dF:
	hY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hY {
		goto a8
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hZ
	if hZ != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
a8:
	co = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cn
	if co == 0 {
		goto W
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < h0 {
		goto W
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = h1
	if h1 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
W:
	V = *(*int32)(unsafe.Add(a, uint32(b)+36))
	h2 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	nY = m.G36
	nZ = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[48])))
	if h2 != nY {
		goto dH
	}
	dM = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if dM&1 == 0 {
		goto dI
	}
	n0 = m.Env.PyLong_FromLong(m, int32(-2))
	a = m.M
	y = n0
k:
	h8 = 1023
	dN = 0
	if y == dN {
		cD = h8
		cE = dN
		goto r
	}
	cp = *(*int32)(unsafe.Add(a, uint32(b)+64))
	h9 = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+52))
	ib = *(*int32)(unsafe.Add(a, uint32(h9)+56))
	if ib == 0 {
		goto a9
	}
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+4))
	if ic == 0 {
		goto a9
	}
	oa = m.T0[ic].(func(*base.Module, int32, int32) int32)(m, cp, y)
	a = m.M
	cq = oa
ba:
	if cq == 0 {
		eh = y
		ei = h8
		ej = dN
		goto T
	}
	id = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < id {
		goto bb
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ie
	if ie != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bb:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cq
	if cr == 0 {
		goto X
	}
	ig = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < ig {
		goto X
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = ih
	if ih != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
X:
	dO = 0
	oe = *(*int32)(unsafe.Add(a, uint32(b)+28))
	af = Fn7621(m, oe, dO, dO)
	a = m.M
	if af != 0 {
		goto dJ
	}
	ii = 0
	t = ii
	u = 1024
	v = dO
	w = ii
	goto d
dK:
	h6 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if h4 != 0 {
		goto dL
	}
	h7 = h6
dM:
	n9 = m.Env.PyLong_FromLong(m, h7+-2)
	a = m.M
	y = n9
	goto k
dH:
	n6 = m.G35
	if h2 != n6 {
		goto dN
	}
	pw = *(*float64)(unsafe.Add(a, uint32(V)+8))
	n7 = m.Env.PyFloat_FromDouble(m, base.F64_add(pw, float64(-2)))
	a = m.M
	y = n7
	goto k
dI:
	h4 = dM & 2
	h5 = int32(uint32(dM) >> 3)
	if h5 == 1 {
		goto dK
	}
	if h5 != 2 {
		goto dO
	}
	pB = int64(*(*uint32)(unsafe.Add(a, uint32(V)+16)))
	pC = int64(*(*uint32)(unsafe.Add(a, uint32(V)+12)))
	kQ = pB<<30 | pC
	if h4 != 0 {
		goto dP
	}
	kR = kQ
dQ:
	n1 = m.Env.PyLong_FromLongLong(m, kR+-2)
	a = m.M
	y = n1
	goto k
dO:
	n2 = m.G36
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)+48))
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)+4))
	n5 = m.T0[n4].(func(*base.Module, int32, int32) int32)(m, V, h3)
	a = m.M
	y = n5
	goto k
dP:
	kR = 0 - kQ
	goto dQ
dN:
	n8 = m.Env.PyNumber_Subtract(m, V, h3)
	a = m.M
	y = n8
	goto k
dL:
	h7 = 0 - h6
	goto dM
a9:
	if ia == 0 {
		goto dR
	}
	ob = *(*int32)(unsafe.Add(a, uint32(ia)+12))
	if ob != 0 {
		oc = Fn7617(m, cp, y)
		a = m.M
		cq = oc
		goto ba
	}
dR:
	od = Fn7618(m, cp, y)
	a = m.M
	cq = od
	goto ba
dJ:
	ij = m.G1
	of = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[35])))
	dP = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[58])))
	og = *(*int32)(unsafe.Add(a, uint32(dP)+12))
	by = m.Env.X_PyDict_GetItem_KnownHash(m, of, dP, og)
	a = m.M
	if by == 0 {
		goto dS
	}
	ik = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ik {
		ag = by
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = ik + 1
	ag = by
bc:
	in = m.Env.PySequence_Contains(m, ag, af)
	a = m.M
	if in < 0 {
		j9 = ag
		ka = af
		goto aX
	}
	io = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < io {
		goto bd
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ip
	if ip != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bd:
	iq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < iq {
		goto be
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ir
	if ir != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
be:
	if in == 1 {
		goto dT
	}
	dQ = 1024
	aP = 0
	ok = *(*int32)(unsafe.Add(a, uint32(b)+28))
	W = Fn7621(m, ok, aP, aP)
	a = m.M
	if W == aP {
		cD = dQ
		cE = aP
		goto r
	}
	is = m.G1
	ol = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[35])))
	dR = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[59])))
	om = *(*int32)(unsafe.Add(a, uint32(dR)+12))
	bz = m.Env.X_PyDict_GetItem_KnownHash(m, ol, dR, om)
	a = m.M
	if bz == 0 {
		goto dU
	}
	it = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < it {
		ah = bz
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = it + 1
	ah = bz
bf:
	iw = Fn7627(m, W, ah)
	a = m.M
	if iw < 0 {
		j9 = W
		ka = ah
		goto aX
	}
	ix = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ix {
		goto bg
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = iy
	if iy != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bg:
	iz = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < iz {
		goto bh
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = iA
	if iA != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bh:
	if iw == 0 {
		f = B
		ac = bu
		goto p
	}
dT:
	cs = 0
	oq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ai = Fn7621(m, oq, cs, cs)
	a = m.M
	if ai != 0 {
		goto dV
	}
	iB = 0
	t = iB
	u = 1025
	v = cs
	w = iB
	goto d
dS:
	il = m.Env.PyErr_Occurred(m)
	a = m.M
	if il == 0 {
		goto dW
	}
	oh = m.G11
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	oj = m.Env.PyErr_GivenExceptionMatches(m, il, oi)
	a = m.M
	if oj == 0 {
		goto aW
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dW:
	im = Fn7466(m, dP)
	a = m.M
	if im == 0 {
		goto aW
	}
	ag = im
	goto bc
dU:
	iu = m.Env.PyErr_Occurred(m)
	a = m.M
	if iu == 0 {
		goto dX
	}
	on = m.G11
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	op = m.Env.PyErr_GivenExceptionMatches(m, iu, oo)
	a = m.M
	if op == 0 {
		eh = W
		ei = dQ
		ej = aP
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dX:
	iv = Fn7466(m, dR)
	a = m.M
	if iv == 0 {
		eh = W
		ei = dQ
		ej = aP
		goto T
	}
	ah = iv
	goto bf
dV:
	iC = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[35])))
	dS = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[58])))
	os = *(*int32)(unsafe.Add(a, uint32(dS)+12))
	bA = m.Env.X_PyDict_GetItem_KnownHash(m, or, dS, os)
	a = m.M
	if bA == 0 {
		goto dY
	}
	iD = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < iD {
		aj = bA
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = iD + 1
	aj = bA
bi:
	iG = m.Env.PySequence_Contains(m, aj, ai)
	a = m.M
	if iG < 0 {
		j7 = aj
		j8 = ai
		goto aZ
	}
	iH = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < iH {
		goto bj
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = iI
	if iI != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bj:
	iJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < iJ {
		goto bk
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = iK
	if iK != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bk:
	if iG == 1 {
		goto Y
	}
	dT = 1025
	aQ = 0
	ow = *(*int32)(unsafe.Add(a, uint32(b)+44))
	X = Fn7621(m, ow, aQ, aQ)
	a = m.M
	if X == aQ {
		ef = dT
		eg = aQ
		goto K
	}
	iL = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[35])))
	dU = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[60])))
	oy = *(*int32)(unsafe.Add(a, uint32(dU)+12))
	bB = m.Env.X_PyDict_GetItem_KnownHash(m, ox, dU, oy)
	a = m.M
	if bB == 0 {
		goto dZ
	}
	iM = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < iM {
		ak = bB
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = iM + 1
	ak = bB
bl:
	iP = Fn7627(m, X, ak)
	a = m.M
	if iP < 0 {
		j7 = X
		j8 = ak
		goto aZ
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < iQ {
		goto bm
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = iR
	if iR != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bm:
	iS = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < iS {
		goto bn
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = iT
	if iT != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bn:
	if iP != 0 {
		goto Y
	}
	dV = 0
	oC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	al = Fn7621(m, oC, dV, dV)
	a = m.M
	if al != 0 {
		goto d0
	}
	iU = 0
	t = iU
	u = 1026
	v = iU
	w = dV
	goto d
dY:
	iE = m.Env.PyErr_Occurred(m)
	a = m.M
	if iE == 0 {
		goto d1
	}
	ot = m.G11
	ou = *(*int32)(unsafe.Add(a, uint32(ot)))
	ov = m.Env.PyErr_GivenExceptionMatches(m, iE, ou)
	a = m.M
	if ov == 0 {
		goto aY
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d1:
	iF = Fn7466(m, dS)
	a = m.M
	if iF == 0 {
		goto aY
	}
	aj = iF
	goto bi
Y:
	goto db
dZ:
	iN = m.Env.PyErr_Occurred(m)
	a = m.M
	if iN == 0 {
		goto d2
	}
	oz = m.G11
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	oB = m.Env.PyErr_GivenExceptionMatches(m, iN, oA)
	a = m.M
	if oB == 0 {
		ec = X
		ed = dT
		ee = aQ
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d2:
	iO = Fn7466(m, dU)
	a = m.M
	if iO == 0 {
		ec = X
		ed = dT
		ee = aQ
		goto U
	}
	ak = iO
	goto bl
d0:
	iV = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[35])))
	dW = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[59])))
	oE = *(*int32)(unsafe.Add(a, uint32(dW)+12))
	bC = m.Env.X_PyDict_GetItem_KnownHash(m, oD, dW, oE)
	a = m.M
	if bC == 0 {
		goto d3
	}
	iW = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < iW {
		am = bC
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = iW + 1
	am = bC
bo:
	iZ = Fn7627(m, al, am)
	a = m.M
	if 0 <= iZ {
		goto d4
	}
	o = am
	n = al
	p = 1026
	q = k
	r = B
	goto c
d3:
	iX = m.Env.PyErr_Occurred(m)
	a = m.M
	if iX == 0 {
		goto d5
	}
	oF = m.G11
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	oH = m.Env.PyErr_GivenExceptionMatches(m, iX, oG)
	a = m.M
	if oH == 0 {
		goto a0
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d5:
	iY = Fn7466(m, dW)
	a = m.M
	if iY == 0 {
		goto a0
	}
	am = iY
	goto bo
d4:
	i0 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < i0 {
		goto bp
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = i1
	if i1 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bp:
	i2 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < i2 {
		goto bq
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = i3
	if i3 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bq:
	if iZ == 0 {
		f = B
		ac = bu
		goto p
	}
	goto Y
br:
	j5 = 0
	t = j5
	u = 1027
	v = cs
	w = j5
	goto d
dc:
	i6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i6 == 0 {
		goto d6
	}
	oK = m.G11
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	oM = m.Env.PyErr_GivenExceptionMatches(m, i6, oL)
	a = m.M
	if oM == 0 {
		goto br
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d6:
	i7 = Fn7466(m, dX)
	a = m.M
	if i7 == 0 {
		goto br
	}
	F = i7
	goto a1
dd:
	i9 = 0
	oO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bE = Fn7621(m, oO, 1, i9)
	a = m.M
	if bE == 0 {
		ek = 0
		el = dY
		em = i9
		en = F
		eo = aR
		goto ax
	}
	oP = *(*int32)(unsafe.Add(a, uint32(F)+4))
	oQ = m.G43
	if oP == oQ {
		goto d7
	}
	an = F
	Y = 0
	ct = -2147483645
	cu = gN
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = bE
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = aR
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = Y
	oR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = oR
	je = 0
	jf = Fn7449(m, an, cu, ct, je)
	a = m.M
	if Y == je {
		goto aa
	}
	jg = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < jg {
		goto aa
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = jh
	if jh != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aa:
	ji = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ji {
		goto bs
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = jj
	if jj != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bs:
	jk = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < jk {
		goto bt
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = jl
	if jl != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
bt:
	jm = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < jm {
		goto bu
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = jn
	if jn != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bu:
	d2 = 0
	if jf == d2 {
		cD = dY
		cE = d2
		goto r
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jf
	if cv == 0 {
		goto ab
	}
	jo = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < jo {
		goto ab
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = jp
	if jp != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
ab:
	jq = m.G1
	oS = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[35])))
	d3 = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[57])))
	oT = *(*int32)(unsafe.Add(a, uint32(d3)+12))
	bH = m.Env.X_PyDict_GetItem_KnownHash(m, oS, d3, oT)
	a = m.M
	if bH == 0 {
		goto d8
	}
	jr = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < jr {
		G = bH
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = jr + 1
	G = bH
bv:
	d4 = 1028
	d5 = 0
	oX = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aS = Fn7621(m, oX, d5, d5)
	a = m.M
	if aS != 0 {
		goto d9
	}
	t = 0
	u = d4
	v = G
	w = d5
	goto d
d7:
	bF = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ja = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < ja {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = ja + 1
ea:
	jb = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < jb {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = jb + 1
eb:
	d0 = 4
	d1 = c + 96
	jc = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < jc {
		an = bF
		Y = bG
		ct = d0
		cu = d1
		goto Z
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = jd
	if jd != 0 {
		an = bF
		Y = bG
		ct = d0
		cu = d1
		goto Z
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	an = bF
	Y = bG
	ct = d0
	cu = d1
	goto Z
bw:
	j4 = 0
	t = j4
	u = 1028
	v = d2
	w = j4
	goto d
d8:
	js = m.Env.PyErr_Occurred(m)
	a = m.M
	if js == 0 {
		goto ec
	}
	oU = m.G11
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	oW = m.Env.PyErr_GivenExceptionMatches(m, js, oV)
	a = m.M
	if oW == 0 {
		goto bw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ec:
	jt = Fn7466(m, d3)
	a = m.M
	if jt == 0 {
		goto bw
	}
	G = jt
	goto bv
d9:
	ju = 0
	oY = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bI = Fn7621(m, oY, 1, ju)
	a = m.M
	if bI == 0 {
		t = ju
		u = d4
		v = G
		w = aS
		goto d
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	o0 = m.G43
	if oZ == o0 {
		goto ed
	}
	Z = 0
	ao = G
	cw = -2147483645
	cx = gN
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = bI
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = aS
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = Z
	o1 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = o1
	jz = 0
	jA = Fn7449(m, ao, cx, cw, jz)
	a = m.M
	if Z == jz {
		goto ad
	}
	jB = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < jB {
		goto ad
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = jC
	if jC != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ad:
	jD = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < jD {
		goto bx
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = jE
	if jE != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bx:
	jF = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < jF {
		goto by
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = jG
	if jG != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
by:
	jH = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < jH {
		goto bz
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = jI
	if jI != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bz:
	bL = 0
	if jA == bL {
		ef = d4
		eg = bL
		goto K
	}
	cy = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jA
	if cy == 0 {
		goto ae
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < jJ {
		goto ae
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = jK
	if jK != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
ae:
	H = *(*int32)(unsafe.Add(a, uint32(b)+60))
	o2 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	o3 = m.G36
	o4 = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[48])))
	if o2 != o3 {
		goto af
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if d8&1 == 0 {
		goto ee
	}
	jM = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < jM {
		T = H
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = jM + 1
	T = H
bA:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+48))
	jR = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	jS = *(*int32)(unsafe.Add(a, uint32(jR)+52))
	jT = *(*int32)(unsafe.Add(a, uint32(jR)+56))
	if jT == 0 {
		goto bB
	}
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+4))
	if jU == 0 {
		goto bB
	}
	pc = m.T0[jU].(func(*base.Module, int32, int32) int32)(m, cz, T)
	a = m.M
	bN = pc
bC:
	jV = 1031
	if bN == 0 {
		ec = T
		ed = jV
		ee = bL
		goto U
	}
	jW = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < jW {
		goto bD
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = jX
	if jX != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bD:
	bO = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if bO != 0 {
		goto ef
	}
	t = 0
	u = jV
	v = bN
	w = bL
	goto d
ed:
	bJ = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(G)+12))
	jv = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < jv {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = jv + 1
eg:
	jw = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < jw {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = jw + 1
eh:
	d6 = 4
	d7 = c + 96
	jx = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < jx {
		Z = bK
		ao = bJ
		cw = d6
		cx = d7
		goto ac
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = jy
	if jy != 0 {
		Z = bK
		ao = bJ
		cw = d6
		cx = d7
		goto ac
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	Z = bK
	ao = bJ
	cw = d6
	cx = d7
	goto ac
w:
	if bM != 0 {
		T = bM
		goto bA
	}
	jQ = 0
	t = jQ
	u = 1031
	v = jQ
	w = bL
	goto d
ei:
	pb = m.Env.PyLong_FromLong(m, int32(uint32(d9)>>2))
	a = m.M
	bM = pb
	goto w
af:
	pa = m.Env.PyNumber_Rshift(m, H, jL)
	a = m.M
	bM = pa
	goto w
ee:
	jN = d8 & 2
	jO = int32(uint32(d8) >> 3)
	if jO == 1 {
		goto ej
	}
	if jO != 2 {
		goto ek
	}
	pD = int64(*(*uint32)(unsafe.Add(a, uint32(H)+16)))
	pE = int64(*(*uint32)(unsafe.Add(a, uint32(H)+12)))
	kS = pD<<30 | pE
	if jN != 0 {
		goto el
	}
	ez = kS
em:
	if ez < 0 {
		goto af
	}
	o5 = m.Env.PyLong_FromLongLong(m, int64(uint64(ez)>>2))
	a = m.M
	bM = o5
	goto w
ej:
	jP = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if jN != 0 {
		goto en
	}
	d9 = jP
eo:
	if 0 <= d9 {
		goto ei
	}
	goto af
ek:
	o6 = m.G36
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)+48))
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)+48))
	o9 = m.T0[o8].(func(*base.Module, int32, int32) int32)(m, H, jL)
	a = m.M
	bM = o9
	goto w
el:
	ez = 0 - kS
	goto em
en:
	d9 = 0 - jP
	goto eo
bB:
	if jS == 0 {
		goto ep
	}
	pd = *(*int32)(unsafe.Add(a, uint32(jS)+12))
	if pd != 0 {
		pe = Fn7617(m, cz, T)
		a = m.M
		bN = pe
		goto bC
	}
ep:
	pf = Fn7618(m, cz, T)
	a = m.M
	bN = pf
	goto bC
ef:
	*(*int32)(unsafe.Add(a, uint32(bO)+16)) = bN
	ea = *(*int32)(unsafe.Add(a, uint32(b)+40))
	jY = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < jY {
		jZ = ea
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(ea))) = jY + 1
	pg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	jZ = pg
eq:
	*(*int32)(unsafe.Add(a, uint32(bO)+20)) = jZ
	eb = *(*int32)(unsafe.Add(a, uint32(b)+32))
	j0 = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < j0 {
		j1 = eb
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(eb))) = j0 + 1
	ph = *(*int32)(unsafe.Add(a, uint32(b)+32))
	j1 = ph
er:
	*(*int32)(unsafe.Add(a, uint32(bO)+24)) = j1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bu
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cA == 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j2 = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < j2 {
		goto ag
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = j3
	if j3 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	ex = c
	ey = bO
	goto ah
c9:
	kg = 98896
	goto da
bG:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cG
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cF
	pn = m.G1
	po = m.G25
	pp = *(*int32)(unsafe.Add(a, uint32(po)))
	pq = m.Env.PyErr_Format(m, pp, pn+49421, c+32)
	a = m.M
	ap = l0
	aq = l1
	ar = bQ
	as = c
	at = kj
	au = j
	av = i
	aw = 0
	ax = aa
	ay = eq
	az = bP
	goto g
}
func Fn8339(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var di, iR, b, cs, bA, dj, ct, dk, cu, dl, cv, dm, cw, dn, cx, iS int32
	var iT, cy, iU, iV, iW, iX, bB, iY, iZ, i0, cz, i1, i2, do, dp, dq int32
	var cA, cB, i3, dr, ds, cC, az, aA, i4, i5, i6, i7, dt, du, bC, dv int32
	var i8, i9, ja, jb, jc, jd, dw, h, je, cD, aR, jf, Y, dx, jg, cE int32
	var dy, aB, aC, ah, d, f, e, dz, dA, dB, jh, c, aS, dC, dD, ji int32
	var jj, dE, cF, jk, aT, g, dF, dG, aU, jl, cG, ai, jm, dH, cH, dI int32
	var cI, dJ, jn, aj, r, E, dK, jo, jp, aD, dL, dM, bD, jq, bE, dN int32
	var dO, dP, dQ, dR, dS, dT, dU, dV, R, jr, dW, js, dX, ak, ad, jt int32
	var dY, ju, jv, jw, jx, jy, cJ, jz, dZ, cK, d0, jA, d1, cL, d2, jB int32
	var jC, cM, d3, d4, jD, d5, jE, jF, K, jG, d6, bF, d7, jH, d8, d9 int32
	var aV, jI, jJ, ea, eb, ec, ed, al, ee, jK, aW, jL, jM, jN, jO, jP int32
	var S, ef, eg, eh, ei, jQ, jR, ej, ek, jS, jT, aX, bG, el, em, en int32
	var eo, jU, jV, jW, jX, ep, jY, eq, T, er, es, jZ, j0, j1, j2, j3 int32
	var et, eu, ev, ew, ex, j4, ey, j5, ez, j6, j7, L, j8, am, eA, j9 int32
	var ka, kb, kc, kd, eB, eC, bH, eD, eE, eF, bI, eG, eH, eI, bJ, eJ int32
	var eK, eL, bK, eM, eN, eO, eP, eQ, eR, eS, ke, eT, eU, aE, kf, aF int32
	var kg, kh, eV, eW, eX, aG, ki, aH, kj, eY, eZ, N, kk, e0, e1, e2 int32
	var e3, e4, e5, aI, kl, cN, aJ, km, e6, e7, cO, kn, ko, e8, e9, fa int32
	var kp, fb, kq, fc, kr, ks, O, kt, fd, ku, kv, kw, kx, ky, fe, ff int32
	var fg, fh, fi, fj, kz, cP, fk, aK, kA, kB, cQ, fl, fm, fn, fo, fp int32
	var fq, kC, cR, kD, aY, fr, fs, kE, kF, kG, ft, kH, cS, kI, ae, kJ int32
	var kK, bL, bM, fu, fv, fw, fx, aZ, aL, fy, fz, s, fA, fB, fC, fD int32
	var cT, kL, fE, fF, kM, kN, kO, kP, kQ, fG, fH, fI, fJ, fK, kR, kS int32
	var U, fL, fM, fN, kT, fO, kU, kV, kW, kX, kY, fP, fQ, fR, fS, fT int32
	var i, fU, bN, kZ, k0, V, k1, k2, k3, fV, bO, fW, k4, k5, fX, k6 int32
	var fY, k7, fZ, bP, f0, f1, f2, f3, f4, an, k8, f5, f6, f7, a0, k9 int32
	var bQ, f8, f9, ga, gb, gc, la, cU, lb, a1, gd, ge, lc, ld, le, gf int32
	var lf, cV, lg, af, lh, li, bR, bS, gg, gh, gi, gj, a2, aM, gk, gl int32
	var j, gm, gn, gp, gq, cW, lj, gr, gs, lk, ll, lm, ln, lo, gt, gu int32
	var gv, gw, gx, lp, lq, W, gy, gz, bT, lr, gA, ls, lt, lu, lv, lw int32
	var gB, gC, gD, gE, gF, gG, X, lx, cX, ly, lz, gH, bU, gI, lA, lB int32
	var gJ, lC, gK, lD, gL, bV, gM, gN, gO, gP, gQ, aN, lE, cY, aO, lF int32
	var gR, gS, cZ, lG, lH, gT, gU, gV, a3, a4, a5, a6, a7, P, t, F int32
	var G, lI, c0, c1, c2, c3, c4, gW, gX, gY, bW, bX, bY, a8, a9, ba int32
	var bb, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, c5, c6, c7, ha int32
	var hb, hc, hd, he, hf, hg, hh, hi, aP, u, v, w, x, bZ, b0, b1 int32
	var b2, b3, c8, hj, hk, hl, lJ, lK, lL, lM, b4, lN, aQ, hm, lO, ag int32
	var lP, hn, lQ, ho, lR, lS, y, lT, hp, hq, hr, lU, hs, lV, ht, lW int32
	var lX, q, lY, hu, c9, lZ, hv, hw, l4, l5, l6, l7, l8, l9, ma, mb int32
	var mc, md, me, b5, mf, mg, da, b6, hx, Q, db, mh, hy, mi, mj, mk int32
	var ml, mm, mn, mo, mp, mq, mr, ms, b7, mt, Z, b8, mu, mv, mw, hz int32
	var mx, my, hA, hB, hC, hD, hE, bc, hF, hG, hH, hI, mz, mA, dc, dd int32
	var hJ, hK, hL, hM, hN, de, bd, hO, be, hP, hQ, hR, hS, mB, bf, mC int32
	var hT, hU, mD, mE, b9, ca, cb, cc, hV, bg, bh, bi, bj, df, aa, ab int32
	var ac, dg, ao, ap, aq, ar, as, at, bk, bl, bm, bn, bo, bp, bq, hW int32
	var cd, hX, hY, hZ, h0, h1, h2, z, A, k, l, B, n, H, I, o int32
	var p, C, D, ce, h3, h4, cf, h5, h6, cg, h7, h8, h9, ia, ib, ic int32
	var id, ie, ig, ih, ii, ij, mF, dh, br, bs, bt, bu, bv, bw, ik, il int32
	var au, av, aw, J, ax, ay, im, in, io, ip, iq, ir, is, it, ch, iu int32
	var iv, ci, iw, ix, cj, iy, iz, ck, iA, iB, cl, iC, iD, bx, cm, mG int32
	var mH, mI, cn, iE, iF, co, iG, iH, cp, iI, iJ, cq, iK, iL, cr, iM int32
	var iN, iO, by, bz int32
	var iP, mJ, mK, mL, iQ int64
	_, _, _, _, _, _ = iX, i0, jc, jI, jX, mI
	di = 0
	iR = m.G0
	b = iR - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = di
	iP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = iP
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = iP
	cs = m.G1
	mJ = *(*int64)(unsafe.Add(a, uint32(cs)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(cs)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(cs)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = mL
	if l3 == di {
		goto al
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bA < 0 {
		goto f
	}
	if bA == 0 {
		goto al
	}
	dj = l1 + l2<<2
	switch l2 {
	case 0:
		goto bm
	case 1:
		goto am
	case 2:
		goto an
	case 3:
		goto ao
	case 4:
		goto bn
	default:
	}
bo:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	bB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bB + 3865
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bB + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bB + 24710
	iY = m.G10
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	i0 = m.Env.PyErr_Format(m, iZ, bB+98279, b+16)
	a = m.M
m:
	co = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if co == 0 {
		goto u
	}
	iG = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < iG {
		goto u
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = iH
	if iH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
u:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cp == 0 {
		goto v
	}
	iI = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < iI {
		goto v
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = iJ
	if iJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
v:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if cq == 0 {
		goto w
	}
	iK = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < iK {
		goto w
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = iL
	if iL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
w:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if cr == 0 {
		goto x
	}
	iM = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < iM {
		goto x
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = iN
	if iN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
x:
	iO = m.G1
	Fn7966(m, iO+3838, 2858, iO+1698)
	a = m.M
	by = 0
	bz = b
n:
	m.G0 = bz + 176
	return by
f:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if cn == 0 {
		goto m
	}
	iE = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < iE {
		goto m
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = iF
	if iF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
	goto m
i:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 4
	cm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cm + 3865
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cm + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cm + 24710
	mG = m.G10
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	mI = m.Env.PyErr_Format(m, mH, cm+98279, b+64)
	a = m.M
	goto f
bp:
	bx = aA + 2
	goto i
bq:
	bx = aA + 3
	goto i
y:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bC != 0 {
		goto br
	}
	dv = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dv + 3865
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i9
	ja = m.G10
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	jc = m.Env.PyErr_Format(m, jb, dv+90986, b+48)
	a = m.M
	goto f
ap:
	do = 0
	dp = (do - l2) & 3
	if dp == do {
		cC = l2
		goto bs
	}
	dq = dp
	cA = b + 128 + l2<<2
	cB = l2
bt:
	i3 = *(*int32)(unsafe.Add(a, uint32(cA)))
	if i3 == 0 {
		bx = cB
		goto i
	}
	dr = cB + 1
	ds = dq + -1
	if ds != 0 {
		dq = ds
		cA = cA + 4
		cB = dr
		goto bt
	}
	cC = dr
bs:
	if uint32(l2+-1) < 3 {
		goto y
	}
	az = b + 128 + cC<<2
	aA = cC
bu:
	i4 = *(*int32)(unsafe.Add(a, uint32(az)))
	if i4 == 0 {
		bx = aA
		goto i
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(az+4)))
	if i5 != 0 {
		goto bv
	}
	bx = aA + 1
	goto i
bm:
	cz = 0
	i1 = m.G1
	i2 = Fn8112(m, l3, dj, b+96, cz, b+128, l2, bA, i1+3865, cz)
	a = m.M
	if i2 < cz {
		goto f
	}
	goto ap
al:
	if l2 != 4 {
		goto bo
	}
	cy = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cy + 3865
	iU = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iU
	iV = m.G10
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	iX = m.Env.PyErr_Format(m, iW, cy+90986, b)
	a = m.M
	goto f
am:
	cw = *(*int32)(unsafe.Add(a, uint32(l1)))
	dn = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < dn {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = dn + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cw
	cx = 0
	iS = m.G1
	iT = Fn8112(m, l3, dj, b+96, cx, b+128, l2, bA, iS+3865, cx)
	a = m.M
	if iT < cx {
		goto f
	}
	if 3 < uint32(l2) {
		goto y
	}
	goto ap
an:
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < dm {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = dm + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cv
	goto am
ao:
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < dl {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = dl + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cu
	goto an
bn:
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < dk {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = dk + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ct
	goto ao
bv:
	i6 = *(*int32)(unsafe.Add(a, uint32(az+8)))
	if i6 == 0 {
		goto bp
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(az+12)))
	if i7 == 0 {
		goto bq
	}
	dt = 4
	du = aA + dt
	if du != dt {
		az = az + 16
		aA = du
		goto bu
	}
	goto y
br:
	jd = *(*int32)(unsafe.Add(a, uint32(b)+140))
	dw = *(*int32)(unsafe.Add(a, uint32(b)+136))
	h = *(*int32)(unsafe.Add(a, uint32(b)+132))
	je = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cD
	aR = m.Env.PySequence_List(m, je)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aR
	jf = m.G1
	if aR != 0 {
		goto bA
	}
	Y = 0
	z = Y
	A = Y
	k = Y
	l = Y
	B = Y
	n = cD
	H = jf + 1698
	I = 2859
	o = Y
	p = Y
	C = Y
	D = Y
b:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if ce == 0 {
		goto z
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < h3 {
		goto z
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = h4
	if h4 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
z:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cf == 0 {
		goto A
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < h5 {
		goto A
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = h6
	if h6 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
A:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if cg == 0 {
		goto B
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < h7 {
		goto B
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = h8
	if h8 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
B:
	if k == 0 {
		goto C
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < h9 {
		goto C
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ia
	if ia != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	if l == 0 {
		goto D
	}
	ib = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ib {
		goto D
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ic
	if ic != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	if p == 0 {
		goto E
	}
	id = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < id {
		goto E
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ie
	if ie != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
E:
	if o == 0 {
		goto F
	}
	ig = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ig {
		goto F
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ih
	if ih != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
F:
	if n == 0 {
		goto G
	}
	ii = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ii {
		goto G
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ij
	if ij != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	mF = m.G1
	Fn7966(m, mF+3838, I, H)
	a = m.M
	dh = 0
	if B == dh {
		au = z
		av = A
		aw = dh
		J = b
		ax = C
		ay = D
		goto H
	}
	br = z
	bs = A
	bt = dh
	bu = B
	bv = C
	bw = D
aq:
	ik = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ik {
		au = br
		av = bs
		aw = bt
		J = b
		ax = bv
		ay = bw
		goto H
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = il
	if il != 0 {
		au = br
		av = bs
		aw = bt
		J = b
		ax = bv
		ay = bw
		goto H
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	au = br
	av = bs
	aw = bt
	J = b
	ax = bv
	ay = bw
H:
	if au == 0 {
		goto I
	}
	im = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < im {
		goto I
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = in
	if in != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
I:
	if av == 0 {
		goto J
	}
	io = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < io {
		goto J
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ip
	if ip != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
J:
	if ay == 0 {
		goto K
	}
	iq = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < iq {
		goto K
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ir
	if ir != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
K:
	if ax == 0 {
		goto L
	}
	is = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < is {
		goto L
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = it
	if it != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
L:
	ch = *(*int32)(unsafe.Add(a, uint32(J)+128))
	if ch == 0 {
		goto M
	}
	iu = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < iu {
		goto M
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = iv
	if iv != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
M:
	ci = *(*int32)(unsafe.Add(a, uint32(J)+132))
	if ci == 0 {
		goto N
	}
	iw = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < iw {
		goto N
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = ix
	if ix != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
N:
	cj = *(*int32)(unsafe.Add(a, uint32(J)+136))
	if cj == 0 {
		goto O
	}
	iy = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < iy {
		goto O
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = iz
	if iz != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
O:
	ck = *(*int32)(unsafe.Add(a, uint32(J)+140))
	if ck == 0 {
		goto P
	}
	iA = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < iA {
		goto P
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = iB
	if iB != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
P:
	cl = *(*int32)(unsafe.Add(a, uint32(J)+144))
	if cl == 0 {
		by = aw
		bz = J
		goto n
	}
	iC = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < iC {
		by = aw
		bz = J
		goto n
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = iD
	if iD != 0 {
		by = aw
		bz = J
		goto n
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
	by = aw
	bz = J
	goto n
bA:
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dx
	jg = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	if jg != 0 {
		goto bB
	}
	cE = 0
	c0 = cE
	c1 = cE
	c2 = aR
	c3 = dx
	c4 = cE
bC:
	gW = m.G5
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < gX {
		br = c0
		bs = c1
		bt = gW
		bu = c2
		bv = c3
		bw = c4
		goto aq
	}
	gY = m.G5
	*(*int32)(unsafe.Add(a, uint32(gY))) = gX + 1
	br = c0
	bs = c1
	bt = gY
	bu = c2
	bv = c3
	bw = c4
	goto aq
ar:
	hW = *(*int32)(unsafe.Add(a, uint32(aU)+92))
	cd = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = aj
	if cd == 0 {
		goto Q
	}
	hX = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < hX {
		goto Q
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = hY
	if hY != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
Q:
	if r == 0 {
		goto R
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hZ {
		goto R
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = h0
	if h0 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
R:
	if E == 0 {
		z = c
		A = g
		k = bk
		l = bl
		B = d
		n = bm
		H = bn
		I = bo
		o = bp
		p = bq
		C = f
		D = e
		goto b
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < h1 {
		z = c
		A = g
		k = bk
		l = bl
		B = d
		n = bm
		H = bn
		I = bo
		o = bp
		p = bq
		C = f
		D = e
		goto b
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = h2
	if h2 != 0 {
		z = c
		A = g
		k = bk
		l = bl
		B = d
		n = bm
		H = bn
		I = bo
		o = bp
		p = bq
		C = f
		D = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	z = c
	A = g
	k = bk
	l = bl
	B = d
	n = bm
	H = bn
	I = bo
	o = bp
	p = bq
	C = f
	D = e
	goto b
e:
	bk = 0
	bl = ao
	bm = ap
	bn = aq
	bo = ar
	bp = as
	bq = at
	goto ar
d:
	dg = 0
	ao = dg
	ap = aa
	aq = ab
	ar = ac
	as = dg
	at = dg
	goto e
as:
	aa = R
	ab = bE
	ac = bD
	goto d
j:
	df = 0
	bk = bg
	bl = df
	bm = bh
	bn = bi
	bo = bj
	bp = df
	bq = df
	goto ar
o:
	hV = 0
	ao = b9
	ap = ca
	aq = cb
	ar = cc
	as = hV
	at = hV
	goto e
at:
	hk = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hk {
		goto au
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hl
	if hl != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
au:
	if hj == 0 {
		goto bD
	}
	lJ = m.Env.PyThreadState_Get(m)
	a = m.M
	lK = *(*int32)(unsafe.Add(a, uint32(b)+172))
	lL = *(*int32)(unsafe.Add(a, uint32(b)+168))
	lM = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn7991(m, lJ, lK, lL, lM)
	a = m.M
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b4
	lN = m.G1
	aa = b4
	ab = lN + 1698
	ac = 2873
	goto d
p:
	c8 = 0
	z = c
	A = g
	k = c8
	l = c8
	B = d
	n = bZ
	H = b0
	I = b1
	o = b2
	p = c8
	C = f
	D = b3
	goto b
a:
	bZ = u
	b0 = v
	b1 = w
	b2 = 0
	b3 = x
	goto p
g:
	u = 0
	v = aP
	w = eT
	x = e
	goto a
av:
	bZ = 0
	b0 = hh
	b1 = 2887
	b2 = hi
	b3 = e
	goto p
aw:
	hg = 0
	z = c
	A = g
	k = hg
	l = hg
	B = d
	n = hb
	H = hc
	I = hd
	o = he
	p = hf
	C = f
	D = s
	goto b
S:
	ha = 0
	hb = ha
	hc = c5
	hd = c6
	he = ha
	hf = c7
	goto aw
ax:
	hb = g7
	hc = g8
	hd = 2889
	he = g9
	hf = 0
	goto aw
ay:
	g7 = g5
	g8 = g6
	g9 = 0
	goto ax
az:
	g4 = 0
	z = c
	A = g
	k = g4
	l = g4
	B = d
	n = gZ
	H = g0
	I = g1
	o = g2
	p = g3
	C = f
	D = j
	goto b
k:
	gZ = a8
	g0 = a9
	g1 = ba
	g2 = bb
	g3 = 0
	goto az
q:
	a8 = 0
	a9 = bW
	ba = bX
	bb = bY
	goto k
bB:
	dy = b + 100
	aB = 0
	aC = aB
	ah = aB
	d = aR
	f = aB
	e = aB
	dz = aB
	dA = aB
bE:
	dB = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[65])))
	c = Fn8199(m, d, jh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c
	if c != 0 {
		goto bF
	}
	aS = 0
	z = aC
	A = ah
	k = aS
	l = aS
	B = d
	n = aS
	H = dB + 1698
	I = 2861
	o = aS
	p = aS
	C = f
	D = e
	goto b
bG:
	c0 = c
	c1 = g
	c2 = t
	c3 = F
	c4 = G
	goto bC
bF:
	if aC == 0 {
		goto T
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dC {
		goto T
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dD
	if dD != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
T:
	ji = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jj = m.G17
	if ji != jj {
		goto bH
	}
	dE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dE {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dE + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c
	g = c
bJ:
	if ah == 0 {
		goto U
	}
	dF = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dF {
		goto U
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dG
	if dG != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	aU = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jl = *(*int32)(unsafe.Add(a, uint32(aU)+92))
	cG = jl
bK:
	ai = *(*int32)(unsafe.Add(a, uint32(cG)))
	if ai == 0 {
		goto bL
	}
	jm = m.G5
	if ai != jm {
		goto bM
	}
bL:
	dH = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	if dH != 0 {
		cG = dH
		goto bK
	}
	cH = 0
	aj = cH
	r = cH
	E = cH
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = g
	dK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dK {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dK + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = jd
	jo = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
	aD = m.Env.PyObject_VectorcallMethod(m, jp, b+96, int32(-2147483646), int32(0))
	a = m.M
	dL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dL {
		goto aA
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dM
	if dM != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	if aD != 0 {
		goto bP
	}
	bD = 2864
bQ:
	jq = m.G1
	if aD != 0 {
		goto bR
	}
	bE = jq + 1698
bS:
	if aD == 0 {
		goto bT
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dN {
		goto aB
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dO
	if dO != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aB:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dP
	if r == dP {
		goto V
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dQ {
		goto V
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dR
	if dR != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
V:
	if aj == 0 {
		goto W
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dS {
		goto W
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dT
	if dT != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
W:
	if E == 0 {
		goto h
	}
	dU = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dU {
		goto h
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dV
	if dV == 0 {
		goto aC
	}
h:
	ke = m.G1
	eT = 2879
	eU = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if eU != -1 {
		goto bU
	}
	aP = ke + 1698
	goto g
bH:
	cF = m.Env.PyObject_Str(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cF
	jk = m.G1
	if cF != 0 {
		g = cF
		goto bJ
	}
	aT = 0
	z = c
	A = ah
	k = aT
	l = aT
	B = d
	n = aT
	H = jk + 1698
	I = 2862
	o = aT
	p = aT
	C = f
	D = e
	goto b
bM:
	dI = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dI {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = dI + 1
bV:
	cI = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < dJ {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = dJ + 1
bW:
	jn = m.Env.PyException_GetTraceback(m, ai)
	a = m.M
	aj = ai
	r = cI
	E = jn
	goto bN
bP:
	bD = dA
	goto bQ
bR:
	bE = dz
	goto bS
aC:
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto h
bT:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = R
	jr = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(aU)+88))
	js = m.G85
	dX = 2864
	if dW == 0 {
		aa = R
		ab = jr + 1698
		ac = dX
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(dW)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(js)))
	if ak == ad {
		goto X
	}
	jt = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(jt)+84))
	if dY&67108864 == 0 {
		goto bX
	}
	ju = Fn8226(m, ak, ad)
	a = m.M
	cM = ju
aD:
	if cM == 0 {
		goto as
	}
X:
	d3 = m.G1
	Fn7966(m, d3+3838, bD, bE)
	a = m.M
	Fn8126(m, aU, b+172, b+168, b+164)
	a = m.M
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[67])))
	jD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(jD)+72))
	if d5 == 0 {
		goto bY
	}
	jE = m.T0[d5].(func(*base.Module, int32, int32) int32)(m, c, d4)
	a = m.M
	K = jE
bZ:
	jG = m.G1
	if K != 0 {
		goto b0
	}
	aa = R
	ab = jG + 1698
	ac = 2867
	goto d
bX:
	jv = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	jw = *(*int32)(unsafe.Add(a, uint32(jv)+84))
	if -1 < jw {
		goto r
	}
	if -1 < dY {
		goto r
	}
	jx = *(*int32)(unsafe.Add(a, uint32(ak)+84))
	if jx&1073741824 == 0 {
		goto r
	}
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+87)))
	if jy&64 == 0 {
		goto r
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ak)+172))
	if cJ == 0 {
		goto b1
	}
	jz = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(cJ)+8))
	if 1 <= dZ {
		goto b2
	}
	aa = R
	ab = jz + 1698
	ac = dX
	goto d
r:
	jC = m.Env.PyErr_GivenExceptionMatches(m, ak, ad)
	a = m.M
	cM = jC
	goto aD
b1:
	cL = ak
b3:
	if cL == 0 {
		goto b4
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(cL)+128))
	if d2 != ad {
		cL = d2
		goto b3
	}
	goto X
b2:
	cK = cJ + 16
	d0 = dZ
b5:
	jA = *(*int32)(unsafe.Add(a, uint32(cK)))
	if jA == ad {
		goto X
	}
	d1 = d0 + -1
	if d1 != 0 {
		cK = cK + 4
		d0 = d1
		goto b5
	}
	goto as
b4:
	jB = m.G14
	cM = base.B2i32(ad == jB)
	goto aD
bY:
	jF = m.Env.PyObject_GetAttr(m, c, d4)
	a = m.M
	K = jF
	goto bZ
b0:
	d6 = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[68])))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[69])))
	if d7 < 1 {
		goto aE
	}
	jH = *(*int32)(unsafe.Add(a, uint32(bF)+16))
	if jH != 16 {
		goto aE
	}
	d8 = m.G1
	d9 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[69]))) = d9
	aV = *(*int32)(unsafe.Add(a, uint32(d8+835812+d9<<2)+uint32(_consts[70])))
	iQ = 0
	*(*int64)(unsafe.Add(a, uint32(aV)+8)) = iQ
	*(*int64)(unsafe.Add(a, uint32(aV))) = iQ
	jI = m.Env.PyObject_Init(m, aV, bF)
	a = m.M
	m.Env.PyObject_GC_Track(m, aV)
	a = m.M
	al = aV
b6:
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = K
	ee = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ee {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ee + 1
b7:
	jK = m.G2
	aW = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[71])))
	jM = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[72])))
	jN = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[73])))
	jO = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[74])))
	jP = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[75])))
	S = Fn8124(m, jL, jK+4553, jM, al, jN, jO, jP)
	a = m.M
	if S == 0 {
		aX = al
		goto Y
	}
	ef = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ef {
		goto aF
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eg
	if eg != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aF:
	eh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eh {
		goto aG
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ei
	if ei != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aG:
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(S)+60)))
	jR = 1
	*(*uint8)(unsafe.Add(a, uint32(S)+60)) = uint8(jR)
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ej
	if jQ != ej {
		ek = m.G1
		jS = m.G25
		jT = *(*int32)(unsafe.Add(a, uint32(jS)))
		m.Env.PyErr_SetString(m, jT, ek+51657)
		a = m.M
		b9 = S
		ca = R
		cb = ek + 1698
		cc = 2866
		goto o
	}
	jW = m.G5
	jX = Fn7982(m, S, jW, b+96)
	a = m.M
	ep = 0
	*(*uint8)(unsafe.Add(a, uint32(S)+60)) = uint8(ep)
	jY = m.G1
	eq = 2866
	T = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if T != 0 {
		goto b8
	}
	b9 = S
	ca = ep
	cb = jY + 1698
	cc = eq
	goto o
Y:
	bG = 2866
	el = m.G1
	em = el + 1698
	Fn7966(m, el+27371, bG, em)
	a = m.M
	en = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < en {
		bg = K
		bh = R
		bi = em
		bj = bG
		goto j
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eo
	jU = m.G1
	if eo == 0 {
		goto b9
	}
	bg = K
	bh = R
	bi = jU + 1698
	bj = bG
	goto j
aE:
	jJ = *(*int32)(unsafe.Add(a, uint32(bF)+152))
	ea = m.T0[jJ].(func(*base.Module, int32, int32) int32)(m, bF, 0)
	a = m.M
	if ea != 0 {
		al = ea
		goto b6
	}
	eb = m.G5
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < ec {
		aX = eb
		goto Y
	}
	ed = m.G5
	*(*int32)(unsafe.Add(a, uint32(ed))) = ec + 1
	aX = ed
	goto Y
b9:
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	jV = m.G1
	bg = K
	bh = R
	bi = jV + 1698
	bj = bG
	goto j
b8:
	er = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < er {
		goto aH
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = es
	if es != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aH:
	jZ = m.G31
	if T == jZ {
		goto aI
	}
	j0 = m.G30
	if T == j0 {
		goto aI
	}
	j1 = m.G5
	if T != j1 {
		goto ca
	}
aI:
	j2 = m.G31
	ev = base.B2i32(T == j2)
cb:
	ew = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ew {
		goto aJ
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ex
	if ex != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aJ:
	if ev != 0 {
		goto cc
	}
	j4 = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[76])))
	j5 = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(j5)+72))
	if ez == 0 {
		goto cd
	}
	j6 = m.T0[ez].(func(*base.Module, int32, int32) int32)(m, bC, ey)
	a = m.M
	L = j6
ce:
	j8 = m.G1
	am = 0
	eA = 2871
	if L != 0 {
		goto cf
	}
	b9 = am
	ca = 0
	cb = j8 + 1698
	cc = eA
	goto o
ca:
	j3 = m.G1
	et = 0
	eu = m.Env.PyObject_IsTrue(m, T)
	a = m.M
	if et <= eu {
		ev = eu
		goto cb
	}
	bg = T
	bh = et
	bi = j3 + 1698
	bj = eq
	goto j
cc:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bH == 0 {
		goto Z
	}
	eD = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < eD {
		goto Z
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = eE
	if eE != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
Z:
	eF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eF
	bI = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bI == eF {
		goto aa
	}
	eG = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < eG {
		goto aa
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = eH
	if eH != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
aa:
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eI
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bJ == eI {
		goto ab
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < eJ {
		goto ab
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = eK
	if eK != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
ab:
	eL = *(*int32)(unsafe.Add(a, uint32(aU)+92))
	bK = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = aj
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eM
	if bK == eM {
		goto ac
	}
	eN = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < eN {
		goto ac
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = eO
	if eO != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
ac:
	if r == 0 {
		goto ad
	}
	eP = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eP {
		goto ad
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eQ
	if eQ != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ad:
	if E == 0 {
		goto h
	}
	eR = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eR {
		goto h
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eS
	if eS != 0 {
		goto h
	}
	goto aC
cd:
	j7 = m.Env.PyObject_GetAttr(m, bC, ey)
	a = m.M
	L = j7
	goto ce
cf:
	j9 = m.G31
	if L == j9 {
		goto aK
	}
	ka = m.G30
	if L == ka {
		goto aK
	}
	kb = m.G5
	if L != kb {
		goto cg
	}
aK:
	kc = m.G31
	hj = base.B2i32(L == kc)
	goto at
cg:
	kd = m.G1
	eB = 0
	eC = m.Env.PyObject_IsTrue(m, L)
	a = m.M
	if eB <= eC {
		hj = eC
		goto at
	}
	bg = L
	bh = eB
	bi = kd + 1698
	bj = eA
	goto j
bU:
	aE = m.Env.PyLong_FromSsize_t(m, eU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aE
	kf = m.G1
	if aE == 0 {
		aP = kf + 1698
		goto g
	}
	aF = Fn8133(m, h, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aF
	kg = m.G1
	if aF == 0 {
		aP = kg + 1698
		goto g
	}
	kh = m.G1
	eV = m.Env.PyObject_Size(m, aF)
	a = m.M
	if eV == -1 {
		aP = kh + 1698
		goto g
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eW {
		goto aL
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eX
	if eX != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aL:
	aG = m.Env.PyLong_FromSsize_t(m, eV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aG
	ki = m.G1
	if aG == 0 {
		aP = ki + 1698
		goto g
	}
	aH = Fn8341(m, dw, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aH
	kj = m.G1
	if aH == 0 {
		aP = kj + 1698
		goto g
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eY {
		goto aM
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eZ
	if eZ != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aM:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = N
	kk = m.G1
	e0 = Fn8342(m, aE, aH)
	a = m.M
	if !(N <= e0) {
		u = N
		v = kk + 1698
		w = eT
		x = e
		goto a
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < e1 {
		goto aN
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = e2
	if e2 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	e3 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < e3 {
		goto aO
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = e4
	if e4 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aO:
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e5
	if e0 == e5 {
		goto ch
	}
	aI = Fn8133(m, h, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aI
	kl = m.G1
	cN = 2880
	if aI != 0 {
		goto ci
	}
	u = N
	v = kl + 1698
	w = cN
	x = e
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	lI = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if lI != 0 {
		aC = c
		ah = g
		d = t
		f = F
		e = G
		dz = bE
		dA = bD
		goto bE
	}
	goto bG
l:
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	P = a4
	t = a5
	F = a6
	G = a7
	goto c
ch:
	kp = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[77])))
	kq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(kq)+72))
	if fc == 0 {
		goto cj
	}
	kr = m.T0[fc].(func(*base.Module, int32, int32) int32)(m, c, fb)
	a = m.M
	O = kr
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = O
	kt = m.G1
	fd = 2885
	if O != 0 {
		goto cl
	}
	u = N
	v = kt + 1698
	w = fd
	x = e
	goto a
ci:
	aJ = m.Env.PyNumber_InPlaceAdd(m, aI, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aJ
	km = m.G1
	if aJ == 0 {
		u = N
		v = km + 1698
		w = cN
		x = e
		goto a
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < e6 {
		goto aP
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = e7
	if e7 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aP:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cO
	kn = Fn8201(m, h, -1, aJ, 1)
	a = m.M
	ko = m.G1
	if !(cO <= kn) {
		u = cO
		v = ko + 1698
		w = cN
		x = e
		goto a
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if !(e8 <= 1073741823) {
		P = b + 164
		t = d
		F = f
		G = e
		goto c
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = e9
	fa = b + 164
	if e9 == 0 {
		a3 = aJ
		a4 = fa
		a5 = d
		a6 = f
		a7 = e
		goto l
	}
	P = fa
	t = d
	F = f
	G = e
	goto c
cj:
	ks = m.Env.PyObject_GetAttr(m, c, fb)
	a = m.M
	O = ks
	goto ck
cl:
	ku = m.G31
	if O == ku {
		goto aQ
	}
	kv = m.G30
	if O == kv {
		goto aQ
	}
	kw = m.G5
	if O != kw {
		goto cm
	}
aQ:
	kx = m.G31
	fg = base.B2i32(O == kx)
cn:
	fh = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fh {
		goto aR
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fi
	if fi != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aR:
	fj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fj
	if fg == fj {
		i = e
		goto ae
	}
	kz = m.G1
	cP = 2886
	fk = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fk != -1 {
		goto co
	}
	u = N
	v = kz + 1698
	w = cP
	x = e
	goto a
cm:
	ky = m.G1
	fe = 0
	ff = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	if fe <= ff {
		fg = ff
		goto cn
	}
	bZ = 0
	b0 = ky + 1698
	b1 = fd
	b2 = fe
	b3 = e
	goto p
cp:
	gb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gb
	gc = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[78])))
	cU = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[79])))
	lb = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	a1 = m.Env.X_PyDict_GetItem_KnownHash(m, la, cU, lb)
	a = m.M
	if a1 == gb {
		goto cq
	}
	gd = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gd {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = gd + 1
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a1
	af = a1
cs:
	lh = *(*int32)(unsafe.Add(a, uint32(af)+4))
	li = m.G43
	if lh == li {
		goto ct
	}
	a2 = af
	aM = 0
	gk = -2147483647
	gl = dy
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aM
	j = Fn7958(m, a2, gl, gk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = j
	if aM == 0 {
		goto af
	}
	gm = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gm {
		goto af
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gn
	if gn != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	gp = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gp {
		goto aS
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gq
	if gq != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aS:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cW
	lj = m.G1
	if j != 0 {
		goto cv
	}
	u = cW
	v = lj + 1698
	w = 2897
	x = i
	goto a
cw:
	an = m.Env.PySequence_List(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = an
	k8 = m.G1
	if an != 0 {
		goto cx
	}
	u = N
	v = k8 + 1698
	w = 2893
	x = i
	goto a
aT:
	V = m.Env.PyNumber_Add(m, s, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = V
	k1 = m.G1
	if V != 0 {
		goto cy
	}
	g7 = 0
	g8 = k1 + 1698
	g9 = cT
	goto ax
ae:
	fU = m.G1
	bN = 0
	kZ = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[66])))
	k0 = m.Env.PyObject_HasAttrWithError(m, c, kZ)
	a = m.M
	switch k0 + 1 {
	case 0:
		z = c
		A = g
		k = bN
		l = bN
		B = d
		n = N
		H = fU + 1698
		I = 2891
		o = bN
		p = bN
		C = f
		D = i
		goto b
	case 1:
		goto cw
	default:
		goto cp
	}
co:
	aK = m.Env.PyLong_FromSsize_t(m, fk+1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aK
	kA = m.G1
	if aK == 0 {
		u = N
		v = kA + 1698
		w = cP
		x = e
		goto a
	}
	kB = m.G1
	cQ = 0
	fl = Fn8342(m, aK, dw)
	a = m.M
	if !(cQ <= fl) {
		bZ = 0
		b0 = kB + 1698
		b1 = cP
		b2 = cQ
		b3 = e
		goto p
	}
	fm = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fm {
		goto aU
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fn
	if fn != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aU:
	fo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fo
	if fl == fo {
		i = e
		goto ae
	}
	fp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fp
	fq = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[78])))
	cR = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[79])))
	kD = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, kC, cR, kD)
	a = m.M
	if aY == fp {
		goto cz
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fr {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = fr + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aY
	ae = aY
cB:
	kJ = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	kK = m.G43
	if kJ == kK {
		goto cC
	}
	aZ = ae
	aL = 0
	fy = -2147483647
	fz = dy
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aL
	s = Fn7958(m, aZ, fz, fy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = s
	if aL == 0 {
		goto ag
	}
	fA = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fA {
		goto ag
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fB
	if fB != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	fC = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fC {
		goto aV
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fD
	if fD != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aV:
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cT
	kL = m.G1
	if s != 0 {
		goto cE
	}
	hh = kL + 1698
	hi = cT
	goto av
cz:
	fs = m.Env.PyErr_Occurred(m)
	a = m.M
	if fs == 0 {
		goto aW
	}
	kE = m.G11
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	kG = m.Env.PyErr_GivenExceptionMatches(m, fs, kF)
	a = m.M
	if kG != 0 {
		goto cF
	}
	ft = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ft
	kH = m.G1
	u = ft
	v = kH + 1698
	w = 2887
	x = e
	goto a
aW:
	cS = Fn7969(m, cR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cS
	kI = m.G1
	if cS != 0 {
		ae = cS
		goto cB
	}
	hh = kI + 1698
	hi = cQ
	goto av
cF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aW
cC:
	bL = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	fu = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < fu {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = fu + 1
cG:
	fv = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < fv {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = fv + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bM
	fw = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fw {
		goto aX
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fx
	if fx != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aX:
	aZ = bM
	aL = bL
	fy = 2
	fz = b + 96
	goto cD
cE:
	if e == 0 {
		goto ah
	}
	fE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fE {
		goto ah
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fF
	if fF != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	kM = m.G31
	if s == kM {
		goto aY
	}
	kN = m.G30
	if s == kN {
		goto aY
	}
	kO = m.G5
	if s != kO {
		goto cI
	}
aY:
	kP = m.G31
	fI = base.B2i32(s == kP)
cJ:
	if fI != 0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c
	fJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fJ {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fJ + 1
cK:
	fK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fK
	kR = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	U = m.Env.PyObject_VectorcallMethod(m, kS, b+96, int32(-2147483647), fK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = U
	fL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fL {
		goto aZ
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fM
	if fM != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aZ:
	fN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fN
	kT = m.G1
	fO = 2888
	if U != 0 {
		goto cL
	}
	c5 = kT + 1698
	c6 = fO
	c7 = fN
	goto S
cI:
	kQ = m.G1
	fG = 0
	fH = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if fG <= fH {
		fI = fH
		goto cJ
	}
	c5 = kQ + 1698
	c6 = 2888
	c7 = fG
	goto S
cL:
	kU = m.G31
	if U == kU {
		goto a0
	}
	kV = m.G30
	if U == kV {
		goto a0
	}
	kW = m.G5
	if U != kW {
		goto cM
	}
a0:
	kX = m.G31
	fR = base.B2i32(U == kX)
cN:
	fS = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fS {
		goto a1
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fT
	if fT != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	if fR != 0 {
		goto aT
	}
	i = s
	goto ae
cM:
	kY = m.G1
	fP = 0
	fQ = m.Env.PyObject_IsTrue(m, U)
	a = m.M
	if fP <= fQ {
		fR = fQ
		goto cN
	}
	c5 = kY + 1698
	c6 = fO
	c7 = fP
	goto S
cy:
	k2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	k3 = m.G20
	if k2 != k3 {
		goto cO
	}
	fV = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if fV <= bO {
		goto a2
	}
	if bO <= fV>>1 {
		goto a2
	}
	fW = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fW {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = fW + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bO + 1
	k4 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(k4+bO<<2))) = V
s:
	f2 = *(*int32)(unsafe.Add(a, uint32(V)))
	if f2 <= 1073741823 {
		goto cQ
	}
	P = b + 164
	t = d
	F = f
	G = s
	goto c
cO:
	fY = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = h
	fZ = 0
	bP = m.Env.PyObject_VectorcallMethod(m, k7, b+96, int32(-2147483646), fZ)
	a = m.M
	if bP != 0 {
		goto cR
	}
	g5 = fZ
	g6 = fY + 1698
	goto ay
a2:
	k5 = m.G1
	fX = 0
	k6 = m.Env.PyList_Append(m, h, V)
	a = m.M
	if fX <= k6 {
		goto s
	}
	g5 = fX
	g6 = k5 + 1698
	goto ay
cR:
	f0 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < f0 {
		goto s
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = f1
	if f1 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	goto s
cQ:
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = f3
	f4 = b + 164
	if f3 == 0 {
		a3 = V
		a4 = f4
		a5 = d
		a6 = f
		a7 = s
		goto l
	}
	P = f4
	t = d
	F = f
	G = s
	goto c
cx:
	if f == 0 {
		goto ai
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < f5 {
		goto ai
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = f6
	if f6 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ai:
	f7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f7
	a0 = m.Env.PyNumber_Add(m, an, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a0
	k9 = m.G1
	if a0 == 0 {
		bQ = 0
		z = c
		A = g
		k = bQ
		l = bQ
		B = d
		n = f7
		H = k9 + 1698
		I = 2894
		o = bQ
		p = bQ
		C = an
		D = i
		goto b
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(f8 <= 1073741823) {
		P = b + 164
		t = a0
		F = an
		G = i
		goto c
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = f9
	ga = b + 164
	if f9 == 0 {
		a3 = d
		a4 = ga
		a5 = a0
		a6 = an
		a7 = i
		goto l
	}
	P = ga
	t = a0
	F = an
	G = i
	goto c
cq:
	ge = m.Env.PyErr_Occurred(m)
	a = m.M
	if ge == 0 {
		goto a3
	}
	lc = m.G11
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	le = m.Env.PyErr_GivenExceptionMatches(m, ge, ld)
	a = m.M
	if le != 0 {
		goto cS
	}
	gf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gf
	lf = m.G1
	u = gf
	v = lf + 1698
	w = 2897
	x = i
	goto a
a3:
	cV = Fn7969(m, cU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cV
	lg = m.G1
	if cV != 0 {
		af = cV
		goto cs
	}
	u = N
	v = lg + 1698
	w = 2897
	x = i
	goto a
cS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a3
ct:
	bR = *(*int32)(unsafe.Add(a, uint32(af)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(af)+8))
	gg = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < gg {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = gg + 1
cT:
	gh = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < gh {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = gh + 1
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bS
	gi = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gi {
		goto a4
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gj
	if gj != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
a4:
	a2 = bS
	aM = bR
	gk = 2
	gl = b + 96
	goto cu
cv:
	if i == 0 {
		goto aj
	}
	gr = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gr {
		goto aj
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gs
	if gs != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	lk = m.G31
	if j == lk {
		goto a5
	}
	ll = m.G30
	if j == ll {
		goto a5
	}
	lm = m.G5
	if j != lm {
		goto cV
	}
a5:
	ln = m.G31
	gv = base.B2i32(j == ln)
cW:
	if gv != 0 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c
	gw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gw {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gw + 1
cX:
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gx
	lp = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	W = m.Env.PyObject_VectorcallMethod(m, lq, b+96, int32(-2147483647), gx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = W
	gy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gy {
		goto a7
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gz
	if gz != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a7:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bT
	lr = m.G1
	gA = 2898
	if W != 0 {
		goto cY
	}
	bW = lr + 1698
	bX = gA
	bY = bT
	goto q
cV:
	lo = m.G1
	gt = 0
	gu = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if gt <= gu {
		gv = gu
		goto cW
	}
	bW = lo + 1698
	bX = 2898
	bY = gt
	goto q
cZ:
	aN = Fn8133(m, h, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aN
	lE = m.G1
	cY = 2902
	if aN != 0 {
		goto c0
	}
	bW = lE + 1698
	bX = cY
	bY = bT
	goto q
a6:
	X = m.Env.PyNumber_Add(m, j, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = X
	lx = m.G1
	cX = 2899
	if X != 0 {
		goto c1
	}
	a8 = cW
	a9 = lx + 1698
	ba = cX
	bb = 0
	goto k
cY:
	ls = m.G31
	if W == ls {
		goto a8
	}
	lt = m.G30
	if W == lt {
		goto a8
	}
	lu = m.G5
	if W != lu {
		goto c2
	}
a8:
	lv = m.G31
	gE = base.B2i32(W == lv)
c3:
	gF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gF {
		goto a9
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gG
	if gG != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
a9:
	if gE == 0 {
		goto cZ
	}
	goto a6
c2:
	lw = m.G1
	gB = 0
	gC = m.Env.PyObject_IsTrue(m, W)
	a = m.M
	if gB <= gC {
		gE = gC
		goto c3
	}
	gD = 0
	gZ = gD
	g0 = lw + 1698
	g1 = gA
	g2 = gD
	g3 = gB
	goto az
c1:
	ly = *(*int32)(unsafe.Add(a, uint32(h)+4))
	lz = m.G20
	if ly != lz {
		goto c4
	}
	gH = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if gH <= bU {
		goto ba
	}
	if bU <= gH>>1 {
		goto ba
	}
	gI = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gI {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = gI + 1
c5:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bU + 1
	lA = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(lA+bU<<2))) = X
t:
	gO = *(*int32)(unsafe.Add(a, uint32(X)))
	if gO <= 1073741823 {
		goto c6
	}
	P = b + 164
	t = d
	F = f
	G = j
	goto c
c4:
	gK = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = h
	gL = 0
	bV = m.Env.PyObject_VectorcallMethod(m, lD, b+96, int32(-2147483646), gL)
	a = m.M
	if bV != 0 {
		goto c7
	}
	a8 = gL
	a9 = gK + 1698
	ba = cX
	bb = 0
	goto k
ba:
	lB = m.G1
	gJ = 0
	lC = m.Env.PyList_Append(m, h, X)
	a = m.M
	if gJ <= lC {
		goto t
	}
	a8 = gJ
	a9 = lB + 1698
	ba = cX
	bb = 0
	goto k
c7:
	gM = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < gM {
		goto t
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = gN
	if gN != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	goto t
c6:
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gP
	gQ = b + 164
	if gP == 0 {
		a3 = X
		a4 = gQ
		a5 = d
		a6 = f
		a7 = j
		goto l
	}
	P = gQ
	t = d
	F = f
	G = j
	goto c
c0:
	aO = m.Env.PyNumber_InPlaceAdd(m, aN, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aO
	lF = m.G1
	if aO == 0 {
		bW = lF + 1698
		bX = cY
		bY = bT
		goto q
	}
	gR = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gR {
		goto bb
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gS
	if gS != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bb:
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cZ
	lG = Fn8201(m, h, -1, aO, 1)
	a = m.M
	lH = m.G1
	if !(cZ <= lG) {
		a8 = cZ
		a9 = lH + 1698
		ba = cY
		bb = 0
		goto k
	}
	gT = *(*int32)(unsafe.Add(a, uint32(aO)))
	if !(gT <= 1073741823) {
		P = b + 172
		t = d
		F = f
		G = j
		goto c
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gU
	gV = b + 172
	if gU != 0 {
		P = gV
		t = d
		F = f
		G = j
		goto c
	}
	a3 = aO
	a4 = gV
	a5 = d
	a6 = f
	a7 = j
	goto l
bD:
	aQ = 2875
	hm = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[82])))
	ag = Fn7955(m, lO)
	a = m.M
	if ag == 0 {
		b9 = am
		ca = 0
		cb = hm + 1698
		cc = aQ
		goto o
	}
	lP = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[83])))
	lQ = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	ho = *(*int32)(unsafe.Add(a, uint32(lQ)+72))
	if ho == 0 {
		goto c8
	}
	lR = m.T0[ho].(func(*base.Module, int32, int32) int32)(m, ag, hn)
	a = m.M
	y = lR
c9:
	lT = m.G1
	if y != 0 {
		goto da
	}
	hp = 0
	ao = am
	ap = hp
	aq = lT + 1698
	ar = aQ
	as = hp
	at = ag
	goto e
c8:
	lS = m.Env.PyObject_GetAttr(m, ag, hn)
	a = m.M
	y = lS
	goto c9
da:
	hq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hq {
		goto bc
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hr
	if hr != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bc:
	lU = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[84])))
	lV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ht = *(*int32)(unsafe.Add(a, uint32(lV)+72))
	if ht == 0 {
		goto db
	}
	lW = m.T0[ht].(func(*base.Module, int32, int32) int32)(m, c, hs)
	a = m.M
	q = lW
dc:
	lY = m.G1
	if q != 0 {
		goto dd
	}
	hu = 0
	ao = am
	ap = hu
	aq = lY + 1698
	ar = 2876
	as = y
	at = hu
	goto e
db:
	lX = m.Env.PyObject_GetAttr(m, c, hs)
	a = m.M
	q = lX
	goto dc
dd:
	c9 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	lZ = m.G17
	if c9 != lZ {
		goto de
	}
	hv = *(*int32)(unsafe.Add(a, uint32(q)))
	if hv <= 1073741823 {
		goto df
	}
	Q = q
ak:
	db = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mh = m.G17
	if db != mh {
		goto dg
	}
	hy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hy {
		Z = c
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hy + 1
	Z = c
bd:
	b8 = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = mu
	mv = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = mv
	mw = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = mw
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	hz = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Z
	mx = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	my = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	hA = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	hB = 25
	hC = 31
	hD = 2
	hE = 7
	bc = Fn8120(m, b+96, 5, mx+my+66, hA<<(uint(hB)%32)>>(uint(hC)%32)+int32(uint32(hA)>>(uint(hD)%32))&hE|(hz<<(uint(hB)%32)>>(uint(hC)%32)+int32(uint32(hz)>>(uint(hD)%32))&hE))
	a = m.M
	if bc != 0 {
		goto dh
	}
	ao = am
	ap = Q
	aq = b8 + 1698
	ar = 2876
	as = y
	at = Z
	goto e
be:
	if 1073741823 < da {
		Q = b6
		goto ak
	}
	hx = da + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hx
	if hx != 0 {
		Q = b6
		goto ak
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	Q = b6
	goto ak
de:
	l4 = m.G36
	if c9 != l4 {
		goto di
	}
	l5 = m.G36
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)+44))
	l7 = m.T0[l6].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	b5 = l7
bf:
	mf = m.G1
	if b5 != 0 {
		goto dj
	}
	ao = am
	ap = 0
	aq = mf + 1698
	ar = 2876
	as = y
	at = q
	goto e
df:
	hw = hv + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = hw
	da = hw
	b6 = q
	goto be
di:
	l8 = m.G35
	if c9 == l8 {
		l9 = m.G35
		ma = *(*int32)(unsafe.Add(a, uint32(l9)+44))
		mb = m.T0[ma].(func(*base.Module, int32) int32)(m, q)
		a = m.M
		b5 = mb
		goto bf
	}
	mc = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[88])))
	me = m.Env.PyObject_Format(m, q, md)
	a = m.M
	b5 = me
	goto bf
dj:
	mg = *(*int32)(unsafe.Add(a, uint32(q)))
	da = mg
	b6 = b5
	goto be
dg:
	mi = m.G36
	if db != mi {
		goto dk
	}
	mj = m.G36
	mk = *(*int32)(unsafe.Add(a, uint32(mj)+44))
	ml = m.T0[mk].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b7 = ml
bg:
	mt = m.G1
	if b7 != 0 {
		Z = b7
		goto bd
	}
	ao = am
	ap = Q
	aq = mt + 1698
	ar = 2876
	as = y
	at = 0
	goto e
dk:
	mm = m.G35
	if db == mm {
		mn = m.G35
		mo = *(*int32)(unsafe.Add(a, uint32(mn)+44))
		mp = m.T0[mo].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		b7 = mp
		goto bg
	}
	mq = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[88])))
	ms = m.Env.PyObject_Format(m, c, mr)
	a = m.M
	b7 = ms
	goto bg
dh:
	hF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hF {
		goto bh
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = hG
	if hG != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bh:
	hH = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hH {
		goto bi
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hI
	if hI != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bi:
	mz = *(*int32)(unsafe.Add(a, uint32(y)+4))
	mA = m.G43
	if mz == mA {
		goto dl
	}
	hN = -2147483647
	de = 0
	bd = y
	hO = b + 160
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = de
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bc
	be = Fn7958(m, bd, hO, hN)
	a = m.M
	Fn7932(m, de)
	a = m.M
	hP = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < hP {
		goto bj
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = hQ
	if hQ != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bj:
	hR = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < hR {
		goto bk
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = hS
	if hS != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bk:
	mB = m.G1
	if be != 0 {
		goto dn
	}
	aa = 0
	ab = mB + 1698
	ac = aQ
	goto d
dl:
	dc = *(*int32)(unsafe.Add(a, uint32(y)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(y)+12))
	hJ = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < hJ {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = hJ + 1
do:
	hK = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < hK {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = hK + 1
dp:
	hL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hL {
		goto bl
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hM
	if hM != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bl:
	hN = 2
	de = dd
	bd = dc
	hO = b + 156
	goto dm
dn:
	bf = 0
	Fn8001(m, be, bf, bf)
	a = m.M
	mC = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(be)))
	if !(hT <= 1073741823) {
		aa = bf
		ab = mC + 1698
		ac = aQ
		goto d
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = hU
	mD = m.G1
	if hU != 0 {
		aa = bf
		ab = mD + 1698
		ac = aQ
		goto d
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	mE = m.G1
	aa = bf
	ab = mE + 1698
	ac = aQ
	goto d
}
func Fn8786(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k3, b, eq, k4, er, c7, c8, es, c9, et, k5, k6, eu, b8, ev, da int32
	var k7, b9, k8, k9, la, ca, ew, ex, cb, ey, db, dc, ez, cc, eA, i int32
	var d, eB, aj, ak, lb, dd, al, lc, eC, de, aG, ld, eD, eE, eF, le int32
	var lf, lg, cd, eG, eH, eI, eJ, df, eK, lh, aH, J, K, li, lj, eL int32
	var eM, lk, ll, ce, eN, eO, eP, eQ, eR, lm, eS, ln, lo, dg, lp, lq int32
	var eT, lr, eU, ls, lt, lu, lv, a7, eV, eW, eX, eY, u, eZ, e0, e1 int32
	var e2, e3, e4, e5, cf, lw, lx, j, e6, e7, e8, e9, fa, ly, dh, lz int32
	var a8, fb, fc, lA, lB, lC, fd, am, fe, ff, fg, fh, fi, lD, di, lE int32
	var a9, fj, fk, lF, lG, lH, fl, G, fm, fn, fo, fp, lI, lJ, lK, lL int32
	var aI, fq, fr, fs, ft, dj, an, lM, dk, ao, lN, fu, dl, fv, dm, fw int32
	var lO, ap, v, w, fx, lP, dn, lQ, ba, fy, fz, lR, lS, lT, fA, H int32
	var lU, fB, lV, fC, lW, lX, L, cg, fD, lY, lZ, do, dp, fE, fF, fG int32
	var fH, bb, fI, aJ, fJ, N, fK, fL, fM, fN, l4, fO, l5, fP, l6, l7 int32
	var I, ch, fQ, fR, l8, dq, l9, bc, fS, fT, ma, mb, mc, fU, O, md int32
	var fV, me, fW, mf, mg, P, fX, fY, fZ, mh, mi, dr, ds, f0, f1, f2 int32
	var f3, f4, aK, bd, f5, be, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf int32
	var gg, gh, gi, gj, gk, bf, mj, ci, cj, aq, X, mk, gl, ml, mm, mn int32
	var mo, mp, dt, gm, du, gn, mq, gp, dv, gq, mr, ms, dw, gr, mt, ck int32
	var gs, cl, gt, gu, gv, cm, gw, gx, gy, gz, gA, gB, gC, gD, dx, dy int32
	var dz, c, e, mu, gE, mv, gF, mw, mx, gG, dA, gH, my, dB, mz, bg int32
	var gI, gJ, mA, mB, mC, gK, Q, mD, gL, mE, gM, mF, mG, x, gN, gO int32
	var gP, mH, gQ, mI, gR, mJ, mK, R, gS, mL, dC, mM, bh, gT, gU, mN int32
	var mO, mP, gV, bi, gW, mQ, dD, mR, bj, gX, gY, mS, mT, mU, gZ, cn int32
	var Y, mV, g0, mW, mX, mY, mZ, dE, dF, g1, g2, g3, g4, bk, g5, aL int32
	var g6, k, g7, g8, g9, ha, hb, hc, hd, he, hf, m0, m1, hg, hh, co int32
	var hi, m2, dG, cp, hj, m3, hk, dH, hl, hm, bl, m4, m5, m6, m7, dI int32
	var hn, ho, hp, m8, m9, na, cq, hq, cr, hr, dJ, hs, dK, ht, hu, hv int32
	var bm, bn, bo, hw, hx, y, hy, hz, nb, nc, cs, aM, hA, nd, aN, ne int32
	var bp, hB, nf, ng, hC, hD, hE, hF, hG, hH, hI, t, f, g, nh, ni int32
	var nj, nk, hJ, hK, nl, hL, nm, hM, nn, no, bq, hN, hO, h, np, hP int32
	var nq, hQ, nr, ns, hR, nt, hS, nu, hT, nv, nw, hU, nx, ny, Z, nz int32
	var hV, nA, hW, nB, nC, S, hX, hY, nD, nE, dL, dM, hZ, h0, h1, h2 int32
	var dN, br, h3, h4, ar, h5, h6, nF, h7, nG, h8, nH, nI, h9, ia, ib int32
	var nJ, nK, aa, nL, ic, nM, id, nN, nO, B, ie, ig, nP, ih, nQ, ii int32
	var nR, nS, as, nT, ij, nU, ik, nV, nW, aO, dO, nX, nY, dP, dQ, il int32
	var im, in, io, ip, bs, iq, dR, at, ir, is, it, iu, iv, iw, nZ, ix int32
	var n0, iy, n1, n2, iz, iA, iB, n3, n4, ab, n5, iC, n6, iD, n7, n8 int32
	var C, dS, iE, iF, n9, iG, oa, iH, ob, oc, au, od, iI, oe, iJ, of int32
	var og, aP, iK, oh, oi, dT, dU, iL, iM, iN, iO, bt, iP, dV, iQ, av int32
	var iR, iS, iT, iU, iV, iW, oj, iX, ok, iY, ol, om, iZ, i0, i1, i2 int32
	var i3, i4, i5, i6, ct, dW, dX, dY, i7, i8, on, oo, op, oq, or, cu int32
	var dZ, d0, i9, aQ, aR, aS, aT, aU, ja, jb, jc, jd, je, jf, jg, jh int32
	var ji, jj, jk, jl, jm, jn, jo, jp, jq, d1, jr, aV, aW, aX, js, cv int32
	var jt, ju, jv, jw, jx, jy, jz, bu, jA, jB, jC, jD, jE, jF, aY, cw int32
	var cx, cy, d2, d3, d4, d5, d6, jG, d7, jH, os, jI, aw, ac, ot, jJ int32
	var ou, ov, ow, ox, oy, d8, jK, jL, d9, oz, jM, ea, jN, oA, oB, eb int32
	var jO, z, jP, jQ, oC, jR, A, jS, D, jT, jU, jV, jW, bv, jX, jY int32
	var jZ, j0, E, T, F, j1, j2, j3, oD, ec, oE, bw, j4, j5, oF, oG int32
	var oH, j6, U, oI, j7, oJ, j8, oK, oL, V, bx, j9, ka, oM, oN, ed int32
	var ee, kb, kc, kd, ke, by, kf, kg, aZ, bz, kh, ki, kj, kk, bA, kl int32
	var km, ef, ad, ae, af, ag, ah, kn, cz, ko, kp, kq, kr, ks, kt, W int32
	var cA, cB, cC, cD, cE, cF, cG, a0, cH, cI, ku, kv, eg, eh, ei, ej int32
	var ek, el, em, en, eo, ep, bB, cJ, a1, cK, cL, cM, cN, cO, cP, cQ int32
	var cR, cS, cT, kw, kx, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, ky, kz, bN, bO, bP int32
	var bQ, bR, bS, ax, bT, bU, bV, kA, kB, bW, bX, bY, bZ, b0, b1, b2 int32
	var b3, b4, kC, kD, ay, az, aA, aB, aC, aD, aE, aF, kE, kF, kG, kH int32
	var kI, kJ, kK, kL, kM, kN, l, n, o, p, q, r, s, kO, b5, a2 int32
	var a3, ai, a4, a5, a6, kP, kQ, kR, kS, kT, kU, kV, kW, kX, kY, c5 int32
	var kZ, k0, c6, k1, k2, b6, b7 int32
	var oO int64
	_, _, _, _, _, _ = la, ld, lg, m7, na, or
	k3 = m.G0
	b = k3 - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	eq = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = k4
	oO = *(*int64)(unsafe.Add(a, uint32(eq)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = oO
	er = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto ab
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if c7 < 0 {
		goto p
	}
	if c7 == 0 {
		goto ab
	}
	switch l2 {
	case 0:
		goto ac
	case 1:
		goto ad
	case 2:
		goto bv
	default:
	}
bw:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aG + 81865
	ld = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto bx
	}
	eD = aG + 5792
by:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eD
	if l2 < 1 {
		goto bz
	}
	eE = 2
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eE
	if l2 < 1 {
		goto bB
	}
	eF = aG + 24710
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eF
	le = m.G10
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	lg = m.Env.PyErr_Format(m, lf, aG+98279, b)
	a = m.M
h:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cd == 0 {
		goto q
	}
	eG = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < eG {
		goto q
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = eH
	if eH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
q:
	eI = m.G1
	Fn8725(m, eI+79247, 239, eI+801)
	a = m.M
	b6 = 0
	b7 = b
i:
	m.G0 = b7 + 128
	return b6
ae:
	li = *(*int32)(unsafe.Add(a, uint32(i)+4))
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(li)+87)))
	if lj&16 == 0 {
		goto bD
	}
	eL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eL {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = eL + 1
bE:
	eM = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = lk
	ll = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i
	ce = m.Env.PyObject_VectorcallMethod(m, ll, b+112, int32(-2147483646), int32(0))
	a = m.M
	eN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eN {
		goto af
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eO
	if eO != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
af:
	if ce != 0 {
		goto bF
	}
	d7 = 246
bG:
	jH = *(*int32)(unsafe.Add(a, uint32(ak)+88))
	os = m.G89
	jI = 0
	if jH == jI {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(jH)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(os)))
	if aw == ac {
		goto r
	}
	ot = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	jJ = *(*int32)(unsafe.Add(a, uint32(ot)+84))
	if jJ&67108864 == 0 {
		goto bH
	}
	ou = Fn8789(m, aw, ac)
	a = m.M
	eb = ou
ag:
	if eb == 0 {
		goto j
	}
r:
	jO = m.G1
	Fn8725(m, jO+79247, d7, jO+801)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(ak)+88))
	jP = 0
	*(*int32)(unsafe.Add(a, uint32(ak)+88)) = jP
	if z != 0 {
		goto bI
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(ak)+92))
	oC = *(*int32)(unsafe.Add(a, uint32(jQ)))
	jR = 0
	*(*int32)(unsafe.Add(a, uint32(jQ))) = jR
	E = jR
	T = oC
	F = jP
f:
	if T == 0 {
		goto s
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < j1 {
		goto s
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = j2
	if j2 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
s:
	j3 = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[93])))
	ec = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[94])))
	oE = *(*int32)(unsafe.Add(a, uint32(ec)+12))
	bw = m.Env.X_PyDict_GetItem_KnownHash(m, oD, ec, oE)
	a = m.M
	if bw == 0 {
		goto bJ
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < j4 {
		U = bw
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = j4 + 1
	U = bw
ah:
	oI = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[95])))
	oJ = *(*int32)(unsafe.Add(a, uint32(U)+4))
	j8 = *(*int32)(unsafe.Add(a, uint32(oJ)+72))
	if j8 == 0 {
		goto bK
	}
	oK = m.T0[j8].(func(*base.Module, int32, int32) int32)(m, U, j7)
	a = m.M
	V = oK
bL:
	bx = 250
	if V == 0 {
		ad = z
		ae = E
		af = F
		ag = U
		ah = bx
		goto d
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < j9 {
		goto ai
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ka
	if ka != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ai:
	oM = *(*int32)(unsafe.Add(a, uint32(V)+4))
	oN = m.G43
	if oM == oN {
		goto bM
	}
	by = V
	kf = -2147483647
	kg = aj
	aZ = 0
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aZ
	bz = Fn8752(m, by, kg, kf)
	a = m.M
	if aZ == 0 {
		goto t
	}
	kh = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < kh {
		goto t
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ki
	if ki != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
t:
	kj = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < kj {
		goto aj
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = kk
	if kk != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
aj:
	bA = 0
	if bz == bA {
		ad = z
		ae = E
		af = F
		ag = bA
		ah = bx
		goto d
	}
	Fn8774(m, bz)
	a = m.M
	kl = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < kl {
		ad = z
		ae = E
		af = F
		ag = bA
		ah = bx
		goto d
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = km
	if km != 0 {
		ad = z
		ae = E
		af = F
		ag = bA
		ah = bx
		goto d
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	ad = z
	ae = E
	af = F
	ag = bA
	ah = bx
d:
	kn = *(*int32)(unsafe.Add(a, uint32(ak)+92))
	cz = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(kn))) = aH
	if cz == 0 {
		goto u
	}
	ko = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < ko {
		goto u
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = kp
	if kp != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
u:
	if J == 0 {
		goto v
	}
	kq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < kq {
		goto v
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = kr
	if kr != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
v:
	if K == 0 {
		goto w
	}
	ks = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ks {
		goto w
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = kt
	if kt != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
w:
	W = 0
	if af == W {
		eg = i
		eh = ad
		ei = ae
		ej = W
		ek = b
		el = W
		em = W
		en = ag
		eo = W
		ep = ah
		goto bO
	}
	cA = i
	cB = ad
	cC = ae
	cD = W
	cE = W
	cF = W
	cG = W
	a0 = af
	cH = ag
	cI = ah
x:
	ku = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ku {
		goto ak
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = kv
	if kv != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
ak:
	eg = cA
	eh = cB
	ei = cC
	ej = cE
	ek = b
	el = cD
	em = cG
	en = cH
	eo = cF
	ep = cI
bO:
	bB = 0
	if eh == bB {
		bC = eg
		bD = ei
		bE = ej
		bF = ek
		bG = el
		bH = bB
		bI = em
		bJ = bB
		bK = en
		bL = eo
		bM = ep
		goto y
	}
	cJ = eg
	a1 = eh
	cK = ei
	cL = ej
	cM = ek
	cN = el
	cO = bB
	cP = em
	cQ = bB
	cR = en
	cS = eo
	cT = ep
z:
	kw = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < kw {
		goto al
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = kx
	if kx != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
al:
	bC = cJ
	bD = cK
	bE = cL
	bF = cM
	bG = cN
	bH = cO
	bI = cP
	bJ = cQ
	bK = cR
	bL = cS
	bM = cT
y:
	if bD == 0 {
		bN = bC
		bO = bE
		bP = bF
		bQ = bG
		bR = bH
		bS = bI
		ax = bJ
		bT = bK
		bU = bL
		bV = bM
		goto A
	}
	cU = bC
	cV = bD
	cW = bE
	cX = bF
	cY = bG
	cZ = bH
	c0 = bI
	c1 = bJ
	c2 = bK
	c3 = bL
	c4 = bM
bP:
	ky = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < ky {
		bN = cU
		bO = cW
		bP = cX
		bQ = cY
		bR = cZ
		bS = c0
		ax = c1
		bT = c2
		bU = c3
		bV = c4
		goto A
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = kz
	if kz != 0 {
		bN = cU
		bO = cW
		bP = cX
		bQ = cY
		bR = cZ
		bS = c0
		ax = c1
		bT = c2
		bU = c3
		bV = c4
		goto A
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
	bN = cU
	bO = cW
	bP = cX
	bQ = cY
	bR = cZ
	bS = c0
	ax = c1
	bT = c2
	bU = c3
	bV = c4
A:
	if ax == 0 {
		goto B
	}
	kA = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < kA {
		goto B
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = kB
	if kB != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
B:
	if bT == 0 {
		ay = bN
		az = bO
		aA = bP
		aB = bQ
		aC = bR
		aD = bS
		aE = bU
		aF = bV
		goto C
	}
	bW = bN
	bX = bO
	bY = bP
	bZ = bQ
	b0 = bR
	b1 = bS
	b2 = bT
	b3 = bU
	b4 = bV
am:
	kC = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < kC {
		ay = bW
		az = bX
		aA = bY
		aB = bZ
		aC = b0
		aD = b1
		aE = b3
		aF = b4
		goto C
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = kD
	if kD != 0 {
		ay = bW
		az = bX
		aA = bY
		aB = bZ
		aC = b0
		aD = b1
		aE = b3
		aF = b4
		goto C
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	ay = bW
	az = bX
	aA = bY
	aB = bZ
	aC = b0
	aD = b1
	aE = b3
	aF = b4
C:
	if aC == 0 {
		l = ay
		n = az
		o = aA
		p = aB
		q = aD
		r = aE
		s = aF
		goto a
	}
	kE = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < kE {
		l = ay
		n = az
		o = aA
		p = aB
		q = aD
		r = aE
		s = aF
		goto a
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = kF
	if kF != 0 {
		l = ay
		n = az
		o = aA
		p = aB
		q = aD
		r = aE
		s = aF
		goto a
	}
	kG = ay
	kH = az
	kI = aA
	kJ = aB
	kK = aC
	kL = aD
	kM = aE
	kN = aF
bQ:
	m.Env.X_Py_Dealloc(m, kK)
	a = m.M
	l = kG
	n = kH
	o = kI
	p = kJ
	q = kL
	r = kM
	s = kN
a:
	kO = m.G1
	Fn8725(m, kO+79247, s, kO+801)
	a = m.M
	b5 = l
	a2 = 0
	a3 = n
	ai = o
	a4 = p
	a5 = q
	a6 = r
an:
	if a4 == 0 {
		goto D
	}
	kP = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < kP {
		goto D
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = kQ
	if kQ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
D:
	if a3 == 0 {
		goto E
	}
	kR = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < kR {
		goto E
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = kS
	if kS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
E:
	if a6 == 0 {
		goto F
	}
	kT = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < kT {
		goto F
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = kU
	if kU != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
F:
	if a5 == 0 {
		goto G
	}
	kV = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < kV {
		goto G
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = kW
	if kW != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
G:
	kX = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < kX {
		goto ao
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = kY
	if kY != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
ao:
	c5 = *(*int32)(unsafe.Add(a, uint32(ai)+104))
	if c5 == 0 {
		goto H
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < kZ {
		goto H
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = k0
	if k0 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
H:
	c6 = *(*int32)(unsafe.Add(a, uint32(ai)+108))
	if c6 == 0 {
		b6 = a2
		b7 = ai
		goto i
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < k1 {
		b6 = a2
		b7 = ai
		goto i
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = k2
	if k2 != 0 {
		b6 = a2
		b7 = ai
		goto i
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
	b6 = a2
	b7 = ai
	goto i
bR:
	eJ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eJ {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = eJ + 1
bS:
	df = *(*int32)(unsafe.Add(a, uint32(al)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < eK {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = eK + 1
bT:
	lh = m.Env.PyException_GetTraceback(m, al)
	a = m.M
	aH = al
	J = df
	K = lh
	goto ae
k:
	d = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eB {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = eB + 1
bU:
	aj = b + 116
	ak = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	lb = *(*int32)(unsafe.Add(a, uint32(ak)+92))
	dd = lb
bV:
	al = *(*int32)(unsafe.Add(a, uint32(dd)))
	if al == 0 {
		goto bW
	}
	lc = m.G5
	if al != lc {
		goto bR
	}
bW:
	eC = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	if eC != 0 {
		dd = eC
		goto bV
	}
	de = 0
	aH = de
	J = de
	K = de
	goto ae
ab:
	switch l2 + -1 {
	case 0:
		db = 0
		goto ap
	case 1:
		goto bX
	default:
		goto bw
	}
p:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ca == 0 {
		goto h
	}
	ew = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < ew {
		goto h
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = ex
	if ex != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
	goto h
ac:
	k5 = m.G1
	k6 = Fn8772(m, l3, l1+l2<<2, b+112, b+104, l2, c7, k5+81865)
	a = m.M
	if k6 < 0 {
		goto p
	}
	eu = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if eu != 0 {
		da = eu
		goto bY
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(er)+8))
	ev = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < ev {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = ev + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b8
	da = b8
bY:
	if l2 != 0 {
		i = da
		goto k
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if k7 != 0 {
		i = da
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	b9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b9 + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b9 + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b9 + 98896
	k8 = m.G10
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	la = m.Env.PyErr_Format(m, k9, b9+98279, b+80)
	a = m.M
	goto p
ad:
	c9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	et = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < et {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = et + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c9
	goto ac
bv:
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	es = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < es {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = es + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c8
	goto ad
ap:
	dc = *(*int32)(unsafe.Add(a, uint32(l1)))
	ez = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < ez {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = ez + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dc
	if db != 0 {
		i = db
		goto k
	}
	cc = *(*int32)(unsafe.Add(a, uint32(er)+8))
	eA = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < eA {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = eA + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cc
	i = cc
	goto k
bX:
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < ey {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = ey + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cb
	db = cb
	goto ap
bx:
	eD = aG + 6863
	goto by
bz:
	eE = 1
	goto bA
bB:
	eF = aG + 98896
	goto bC
g:
	if J == 0 {
		goto I
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eZ {
		goto I
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e0
	if e0 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
I:
	if aH == 0 {
		goto J
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < e1 {
		goto J
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = e2
	if e2 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
J:
	if K == 0 {
		goto K
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < e3 {
		goto K
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = e4
	if e4 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
K:
	e5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < e5 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = e5 + 1
b5:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cf
	lw = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	j = m.Env.PyObject_VectorcallMethod(m, lx, b+112, int32(-2147483647), cf)
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < e6 {
		goto aq
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = e7
	if e7 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aq:
	if j != 0 {
		goto b6
	}
	cw = u
	cx = cf
	cy = 251
L:
	d2 = cw
	d3 = 0
	d4 = b
	d5 = cx
	d6 = cy
ar:
	jG = 0
	l = d2
	n = d3
	o = d4
	p = d5
	q = jG
	r = jG
	s = d6
	goto a
as:
	m.Env.X_Py_Dealloc(m, eY)
	a = m.M
	u = eX
	goto g
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	eR = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = lm
	eS = b + 116
	ln = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[97])))
	lo = m.G17
	dg = *(*int32)(unsafe.Add(a, uint32(lo)+4))
	if ln != dg {
		goto b7
	}
	eT = 24
b8:
	lr = m.G17
	eU = *(*int32)(unsafe.Add(a, uint32(lr+eT)))
	if eU == 0 {
		goto at
	}
	ls = m.G17
	lt = m.T0[eU].(func(*base.Module, int32, int32, int32, int32) int32)(m, ls, eS, -2147483646, 0)
	a = m.M
	a7 = lt
b9:
	if a7 != 0 {
		goto ca
	}
	d7 = 248
	goto bG
bF:
	eP = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < eP {
		u = i
		goto g
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = eQ
	if eQ == 0 {
		eX = i
		eY = ce
		goto as
	}
	u = i
	goto g
at:
	lu = m.G17
	lv = m.Env.PyObject_VectorcallDict(m, lu, eS, int32(-2147483646), int32(0))
	a = m.M
	a7 = lv
	goto b9
b7:
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(dg)+85)))
	if lp&8 == 0 {
		goto at
	}
	lq = *(*int32)(unsafe.Add(a, uint32(dg)+28))
	eT = lq
	goto b8
ca:
	eV = *(*int32)(unsafe.Add(a, uint32(i)))
	if !(eV <= 1073741823) {
		u = a7
		goto g
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eW
	if eW != 0 {
		u = a7
		goto g
	}
	eX = a7
	eY = i
	goto as
b6:
	e8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < e8 {
		goto au
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = e9
	if e9 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
au:
	fa = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[93])))
	dh = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[98])))
	lz = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	a8 = m.Env.X_PyDict_GetItem_KnownHash(m, ly, dh, lz)
	a = m.M
	if a8 == 0 {
		goto cb
	}
	fb = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fb {
		am = a8
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = fb + 1
	am = a8
av:
	fe = 0
	ff = m.Env.PySequence_Contains(m, am, j)
	a = m.M
	if fe <= ff {
		goto cc
	}
	jA = am
	jB = 255
cd:
	jC = j
	jD = jA
	jE = fe
	jF = jB
ce:
	aY = 0
	cU = jC
	cV = jD
	cW = aY
	cX = b
	cY = jE
	cZ = aY
	c0 = aY
	c1 = aY
	c2 = aY
	c3 = aY
	c4 = jF
	goto bP
aw:
	cw = j
	cx = cf
	cy = 255
	goto L
cb:
	fc = m.Env.PyErr_Occurred(m)
	a = m.M
	if fc == 0 {
		goto cf
	}
	lA = m.G11
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	lC = m.Env.PyErr_GivenExceptionMatches(m, fc, lB)
	a = m.M
	if lC == 0 {
		goto aw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cf:
	fd = Fn8727(m, dh)
	a = m.M
	if fd == 0 {
		goto aw
	}
	am = fd
	goto av
cc:
	fg = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fg {
		goto ax
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fh
	if fh != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ax:
	if ff != 1 {
		goto cg
	}
	fi = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[93])))
	di = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[98])))
	lE = *(*int32)(unsafe.Add(a, uint32(di)+12))
	a9 = m.Env.X_PyDict_GetItem_KnownHash(m, lD, di, lE)
	a = m.M
	if a9 == 0 {
		goto ch
	}
	fj = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fj {
		G = a9
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = fj + 1
	G = a9
ay:
	fm = *(*int32)(unsafe.Add(a, uint32(G)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+52))
	fo = *(*int32)(unsafe.Add(a, uint32(fm)+56))
	if fo == 0 {
		goto az
	}
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+4))
	if fp == 0 {
		goto az
	}
	lI = m.T0[fp].(func(*base.Module, int32, int32) int32)(m, G, j)
	a = m.M
	aI = lI
aA:
	if aI != 0 {
		goto ci
	}
	jA = G
	jB = 256
	goto cd
aB:
	cw = j
	cx = 0
	cy = 256
	goto L
e:
	js = *(*int32)(unsafe.Add(a, uint32(an)+92))
	cv = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(js))) = ap
	if cv == 0 {
		goto M
	}
	jt = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < jt {
		goto M
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = ju
	if ju != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
M:
	if w == 0 {
		goto N
	}
	jv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < jv {
		goto N
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = jw
	if jw != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
N:
	jx = 0
	if v == jx {
		goto O
	}
	jy = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jy {
		goto O
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = jz
	if jz != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
O:
	bu = 0
	bC = j
	bD = aV
	bE = bu
	bF = b
	bG = aW
	bH = jx
	bI = bu
	bJ = bu
	bK = bu
	bL = bu
	bM = aX
	goto y
aC:
	aV = 0
	aW = I
	aX = jr
	goto e
aD:
	jr = 263
	goto aC
b:
	mu = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[99])))
	mv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gF = *(*int32)(unsafe.Add(a, uint32(mv)+76))
	if gF == 0 {
		goto cj
	}
	mw = m.T0[gF].(func(*base.Module, int32, int32, int32) int32)(m, d, gE, c)
	a = m.M
	gG = mw
ck:
	dA = 0
	if dA <= gG {
		goto cl
	}
	d2 = c
	d3 = dA
	d4 = b
	d5 = e
	d6 = 264
	goto ar
P:
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
	c = dx
	e = dy
	goto b
cg:
	an = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	lM = *(*int32)(unsafe.Add(a, uint32(an)+92))
	dk = lM
cm:
	ao = *(*int32)(unsafe.Add(a, uint32(dk)))
	if ao == 0 {
		goto cn
	}
	lN = m.G5
	if ao != lN {
		goto co
	}
cn:
	fu = *(*int32)(unsafe.Add(a, uint32(dk)+4))
	if fu != 0 {
		dk = fu
		goto cm
	}
	dl = 0
	ap = dl
	v = dl
	w = dl
cp:
	fx = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[93])))
	dn = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[100])))
	lQ = *(*int32)(unsafe.Add(a, uint32(dn)+12))
	ba = m.Env.X_PyDict_GetItem_KnownHash(m, lP, dn, lQ)
	a = m.M
	if ba == 0 {
		goto cq
	}
	fy = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fy {
		H = ba
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = fy + 1
	H = ba
aE:
	lU = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[101])))
	lV = *(*int32)(unsafe.Add(a, uint32(H)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(lV)+72))
	if fC == 0 {
		goto cr
	}
	lW = m.T0[fC].(func(*base.Module, int32, int32) int32)(m, H, fB)
	a = m.M
	L = lW
cs:
	cg = *(*int32)(unsafe.Add(a, uint32(H)))
	if L == 0 {
		goto ct
	}
	if 1073741823 < cg {
		goto aF
	}
	fD = cg + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fD
	if fD != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aF:
	lY = *(*int32)(unsafe.Add(a, uint32(L)+4))
	lZ = m.G43
	if lY == lZ {
		goto cu
	}
	bb = L
	fI = -2147483647
	aJ = 0
	fJ = aj
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aJ
	N = Fn8752(m, bb, fJ, fI)
	a = m.M
	if aJ == 0 {
		goto Q
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fK {
		goto Q
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fL
	if fL != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
Q:
	fM = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fM {
		goto aG
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fN
	if fN != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aG:
	if N == 0 {
		goto c
	}
	l4 = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[102])))
	l5 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(l5)+72))
	if fP == 0 {
		goto cw
	}
	l6 = m.T0[fP].(func(*base.Module, int32, int32) int32)(m, N, fO)
	a = m.M
	I = l6
cx:
	ch = *(*int32)(unsafe.Add(a, uint32(N)))
	if I == 0 {
		goto cy
	}
	if 1073741823 < ch {
		goto aH
	}
	fQ = ch + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fQ
	if fQ != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aH:
	fR = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[93])))
	dq = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[98])))
	l9 = *(*int32)(unsafe.Add(a, uint32(dq)+12))
	bc = m.Env.X_PyDict_GetItem_KnownHash(m, l8, dq, l9)
	a = m.M
	if bc == 0 {
		goto cz
	}
	fS = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fS {
		O = bc
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = fS + 1
	O = bc
aI:
	md = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[103])))
	me = *(*int32)(unsafe.Add(a, uint32(O)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(me)+72))
	if fW == 0 {
		goto cA
	}
	mf = m.T0[fW].(func(*base.Module, int32, int32) int32)(m, O, fV)
	a = m.M
	P = mf
cB:
	fX = 263
	if P == 0 {
		aV = O
		aW = I
		aX = fX
		goto e
	}
	fY = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fY {
		goto aJ
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fZ
	if fZ != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aJ:
	mh = *(*int32)(unsafe.Add(a, uint32(P)+4))
	mi = m.G43
	if mh == mi {
		goto cC
	}
	f4 = -2147483646
	aK = 0
	bd = P
	f5 = aj
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aK
	be = Fn8752(m, bd, f5, f4)
	a = m.M
	if aK == 0 {
		goto R
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < f6 {
		goto R
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = f7
	if f7 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
R:
	f8 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < f8 {
		goto aK
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = f9
	if f9 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aK:
	if be == 0 {
		jr = fX
		goto aC
	}
	ga = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ga {
		goto aL
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gb
	if gb != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aL:
	if w == 0 {
		goto S
	}
	gc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gc {
		goto S
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gd
	if gd != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
S:
	if ap == 0 {
		goto T
	}
	ge = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ge {
		goto T
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gf
	if gf != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
T:
	if v == 0 {
		c = be
		e = I
		goto b
	}
	gg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gg {
		c = be
		e = I
		goto b
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gh
	if gh == 0 {
		dx = be
		dy = I
		dz = v
		goto P
	}
	c = be
	e = I
	goto b
ch:
	fk = m.Env.PyErr_Occurred(m)
	a = m.M
	if fk == 0 {
		goto cE
	}
	lF = m.G11
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	lH = m.Env.PyErr_GivenExceptionMatches(m, fk, lG)
	a = m.M
	if lH == 0 {
		goto aB
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cE:
	fl = Fn8727(m, di)
	a = m.M
	if fl == 0 {
		goto aB
	}
	G = fl
	goto ay
az:
	if fn == 0 {
		goto cF
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(fn)+12))
	if lJ != 0 {
		lK = Fn8787(m, G, j)
		a = m.M
		aI = lK
		goto aA
	}
cF:
	lL = Fn8788(m, G, j)
	a = m.M
	aI = lL
	goto aA
ci:
	fq = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fq {
		goto aM
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fr
	if fr != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aM:
	fs = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fs {
		c = aI
		e = 0
		goto b
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ft
	dj = 0
	if ft == dj {
		dx = aI
		dy = dj
		dz = j
		goto P
	}
	c = aI
	e = dj
	goto b
co:
	fv = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fv {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = fv + 1
cG:
	dm = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < fw {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = fw + 1
cH:
	lO = m.Env.PyException_GetTraceback(m, ao)
	a = m.M
	ap = ao
	v = lO
	w = dm
	goto cp
c:
	bf = *(*int32)(unsafe.Add(a, uint32(an)+88))
	mj = m.G48
	ci = 259
	cj = 0
	if bf != 0 {
		goto cI
	}
	aV = cj
	aW = 0
	aX = ci
	goto e
cq:
	fz = m.Env.PyErr_Occurred(m)
	a = m.M
	if fz == 0 {
		goto cJ
	}
	lR = m.G11
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	lT = m.Env.PyErr_GivenExceptionMatches(m, fz, lS)
	a = m.M
	if lT == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cJ:
	fA = Fn8727(m, dn)
	a = m.M
	if fA == 0 {
		goto c
	}
	H = fA
	goto aE
cr:
	lX = m.Env.PyObject_GetAttr(m, H, fB)
	a = m.M
	L = lX
	goto cs
aN:
	m.Env.X_Py_Dealloc(m, gk)
	a = m.M
	goto c
cy:
	if 1073741823 < ch {
		goto c
	}
	gj = ch + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gj
	if gj != 0 {
		goto c
	}
	gk = N
	goto aN
ct:
	if 1073741823 < cg {
		goto c
	}
	gi = cg + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gi
	if gi == 0 {
		gk = H
		goto aN
	}
	goto c
cu:
	do = *(*int32)(unsafe.Add(a, uint32(L)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(L)+12))
	fE = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < fE {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = fE + 1
cK:
	fF = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < fF {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = fF + 1
cL:
	fG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fG {
		goto aO
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fH
	if fH != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aO:
	bb = do
	fI = 2
	aJ = dp
	fJ = b + 112
	goto cv
cw:
	l7 = m.Env.PyObject_GetAttr(m, N, fO)
	a = m.M
	I = l7
	goto cx
cz:
	fT = m.Env.PyErr_Occurred(m)
	a = m.M
	if fT == 0 {
		goto cM
	}
	ma = m.G11
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	mc = m.Env.PyErr_GivenExceptionMatches(m, fT, mb)
	a = m.M
	if mc == 0 {
		goto aD
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cM:
	fU = Fn8727(m, dq)
	a = m.M
	if fU == 0 {
		goto aD
	}
	O = fU
	goto aI
cA:
	mg = m.Env.PyObject_GetAttr(m, O, fV)
	a = m.M
	P = mg
	goto cB
cC:
	dr = *(*int32)(unsafe.Add(a, uint32(P)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(P)+12))
	f0 = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < f0 {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = f0 + 1
cN:
	f1 = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < f1 {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = f1 + 1
cO:
	f2 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < f2 {
		goto aP
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = f3
	if f3 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aP:
	f4 = 3
	aK = ds
	bd = dr
	f5 = b + 112
	goto cD
cI:
	aq = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	X = *(*int32)(unsafe.Add(a, uint32(mj)))
	if aq != X {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(an)+88)) = 0
	cl = bf
cQ:
	gt = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < gt {
		goto U
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = gu
	if gu != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
U:
	gv = *(*int32)(unsafe.Add(a, uint32(an)+92))
	cm = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = ap
	if cm == 0 {
		goto V
	}
	gw = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < gw {
		goto V
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = gx
	if gx != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
V:
	if w == 0 {
		goto W
	}
	gy = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gy {
		goto W
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gz
	if gz != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
W:
	gA = 0
	if v != 0 {
		goto cR
	}
	c = j
	e = gA
	goto b
cP:
	mk = *(*int32)(unsafe.Add(a, uint32(X)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(mk)+84))
	if gl&67108864 == 0 {
		goto cS
	}
	ml = Fn8789(m, aq, X)
	a = m.M
	dw = ml
aQ:
	gr = 0
	if dw == gr {
		aV = cj
		aW = gr
		aX = ci
		goto e
	}
	mt = *(*int32)(unsafe.Add(a, uint32(an)+88))
	ck = mt
aR:
	gs = 0
	*(*int32)(unsafe.Add(a, uint32(an)+88)) = gs
	if ck == gs {
		goto U
	}
	cl = ck
	goto cQ
cS:
	mm = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	mn = *(*int32)(unsafe.Add(a, uint32(mm)+84))
	if -1 < mn {
		goto l
	}
	if -1 < gl {
		goto l
	}
	mo = *(*int32)(unsafe.Add(a, uint32(aq)+84))
	if mo&1073741824 == 0 {
		goto l
	}
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(X)+87)))
	if mp&64 == 0 {
		goto l
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aq)+172))
	if dt == 0 {
		goto cT
	}
	gm = *(*int32)(unsafe.Add(a, uint32(dt)+8))
	if 1 <= gm {
		goto cU
	}
	aV = cj
	aW = 0
	aX = ci
	goto e
l:
	ms = m.Env.PyErr_GivenExceptionMatches(m, aq, X)
	a = m.M
	dw = ms
	goto aQ
cT:
	dv = aq
cV:
	if dv == 0 {
		goto cW
	}
	gq = *(*int32)(unsafe.Add(a, uint32(dv)+128))
	if gq != X {
		dv = gq
		goto cV
	}
	ck = bf
	goto aR
cU:
	du = dt + 16
	gn = gm
cX:
	mq = *(*int32)(unsafe.Add(a, uint32(du)))
	if mq == X {
		ck = bf
		goto aR
	}
	gp = gn + -1
	if gp != 0 {
		du = du + 4
		gn = gp
		goto cX
	}
	aV = cj
	aW = 0
	aX = ci
	goto e
cW:
	mr = m.G14
	dw = base.B2i32(X == mr)
	goto aQ
cR:
	gB = *(*int32)(unsafe.Add(a, uint32(v)))
	if !(gB <= 1073741823) {
		c = j
		e = gA
		goto b
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gC
	gD = 0
	if gC != 0 {
		c = j
		e = gD
		goto b
	}
	dx = j
	dy = gD
	dz = v
	goto P
cj:
	mx = m.Env.PyObject_SetAttr(m, d, gE, c)
	a = m.M
	gG = mx
	goto ck
cl:
	gH = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[93])))
	dB = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[104])))
	mz = *(*int32)(unsafe.Add(a, uint32(dB)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, my, dB, mz)
	a = m.M
	if bg == 0 {
		goto cY
	}
	gI = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gI {
		Q = bg
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = gI + 1
	Q = bg
aS:
	mD = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[103])))
	mE = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	gM = *(*int32)(unsafe.Add(a, uint32(mE)+72))
	if gM == 0 {
		goto cZ
	}
	mF = m.T0[gM].(func(*base.Module, int32, int32) int32)(m, Q, gL)
	a = m.M
	x = mF
c0:
	if x != 0 {
		goto c1
	}
	gN = 0
	jc = Q
	jd = gN
	je = gN
	jf = 268
c2:
	jg = jc
	jh = jd
	ji = je
	jj = 0
	jk = jf
c3:
	jl = jg
	jm = jh
	jn = ji
	jo = 0
	jp = jj
	jq = jk
c4:
	d1 = 0
	cJ = c
	a1 = jl
	cK = jm
	cL = d1
	cM = b
	cN = e
	cO = jn
	cP = d1
	cQ = jo
	cR = jp
	cS = d1
	cT = jq
	goto z
aT:
	d2 = c
	d3 = dA
	d4 = b
	d5 = e
	d6 = 268
	goto ar
cY:
	gJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if gJ == 0 {
		goto c5
	}
	mA = m.G11
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	mC = m.Env.PyErr_GivenExceptionMatches(m, gJ, mB)
	a = m.M
	if mC == 0 {
		goto aT
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c5:
	gK = Fn8727(m, dB)
	a = m.M
	if gK == 0 {
		goto aT
	}
	Q = gK
	goto aS
cZ:
	mG = m.Env.PyObject_GetAttr(m, Q, gL)
	a = m.M
	x = mG
	goto c0
c1:
	gO = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gO {
		goto aU
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gP
	if gP != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aU:
	mH = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[99])))
	mI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(mI)+72))
	if gR == 0 {
		goto c6
	}
	mJ = m.T0[gR].(func(*base.Module, int32, int32) int32)(m, d, gQ)
	a = m.M
	R = mJ
c7:
	if R != 0 {
		goto c8
	}
	jC = c
	jD = x
	jE = e
	jF = 268
	goto ce
c6:
	mK = m.Env.PyObject_GetAttr(m, d, gQ)
	a = m.M
	R = mK
	goto c7
c8:
	gS = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[93])))
	dC = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[105])))
	mM = *(*int32)(unsafe.Add(a, uint32(dC)+12))
	bh = m.Env.X_PyDict_GetItem_KnownHash(m, mL, dC, mM)
	a = m.M
	if bh == 0 {
		goto c9
	}
	gT = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gT {
		bi = bh
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = gT + 1
	bi = bh
aV:
	gW = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[93])))
	dD = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[106])))
	mR = *(*int32)(unsafe.Add(a, uint32(dD)+12))
	bj = m.Env.X_PyDict_GetItem_KnownHash(m, mQ, dD, mR)
	a = m.M
	if bj == 0 {
		goto da
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gX {
		cn = bj
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = gX + 1
	cn = bj
aW:
	Y = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if Y != 0 {
		goto db
	}
	jl = R
	jm = x
	jn = bi
	jo = cn
	jp = 0
	jq = 269
	goto c4
aX:
	jc = R
	jd = x
	je = 0
	jf = 269
	goto c2
c9:
	gU = m.Env.PyErr_Occurred(m)
	a = m.M
	if gU == 0 {
		goto dc
	}
	mN = m.G11
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	mP = m.Env.PyErr_GivenExceptionMatches(m, gU, mO)
	a = m.M
	if mP == 0 {
		goto aX
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dc:
	gV = Fn8727(m, dC)
	a = m.M
	if gV == 0 {
		goto aX
	}
	bi = gV
	goto aV
aY:
	jg = R
	jh = x
	ji = bi
	jj = 0
	jk = 269
	goto c3
da:
	gY = m.Env.PyErr_Occurred(m)
	a = m.M
	if gY == 0 {
		goto dd
	}
	mS = m.G11
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	mU = m.Env.PyErr_GivenExceptionMatches(m, gY, mT)
	a = m.M
	if mU == 0 {
		goto aY
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dd:
	gZ = Fn8727(m, dD)
	a = m.M
	if gZ == 0 {
		goto aY
	}
	cn = gZ
	goto aW
db:
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = cn
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = bi
	mV = m.G5
	g0 = *(*int32)(unsafe.Add(a, uint32(mV)))
	if 1073741823 < g0 {
		goto de
	}
	mW = m.G5
	*(*int32)(unsafe.Add(a, uint32(mW))) = g0 + 1
de:
	mX = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y)+24)) = mX
	mY = *(*int32)(unsafe.Add(a, uint32(x)+4))
	mZ = m.G43
	if mY == mZ {
		goto df
	}
	bk = x
	g5 = -2147483646
	aL = 0
	g6 = aj
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aL
	k = Fn8752(m, bk, g6, g5)
	a = m.M
	if aL == 0 {
		goto X
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < g7 {
		goto X
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = g8
	if g8 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
X:
	g9 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < g9 {
		goto aZ
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ha
	if ha != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aZ:
	hb = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hb {
		goto a0
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hc
	if hc != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
a0:
	hd = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < hd {
		goto a1
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = he
	if he != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
a1:
	if k != 0 {
		goto dh
	}
	cw = c
	cx = e
	cy = 268
	goto L
df:
	dE = *(*int32)(unsafe.Add(a, uint32(x)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(x)+12))
	g1 = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < g1 {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = g1 + 1
di:
	g2 = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < g2 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(dE))) = g2 + 1
dj:
	g3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < g3 {
		goto a2
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = g4
	if g4 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
a2:
	bk = dE
	g5 = 3
	aL = dF
	g6 = b + 112
	goto dg
dh:
	hf = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m0 = m.G21
	if hf == m0 {
		goto dk
	}
	m1 = m.G20
	if hf != m1 {
		goto dl
	}
	hg = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if hg != 3 {
		bl = hg
		goto a3
	}
	hh = *(*int32)(unsafe.Add(a, uint32(k)+12))
	co = *(*int32)(unsafe.Add(a, uint32(hh)))
	hi = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < hi {
		dG = hh
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = hi + 1
	m2 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dG = m2
dm:
	cp = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	hj = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < hj {
		hk = dG
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = hj + 1
	m3 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	hk = m3
dn:
	dH = *(*int32)(unsafe.Add(a, uint32(hk)+8))
	hl = *(*int32)(unsafe.Add(a, uint32(dH)))
	if hl <= 1073741823 {
		dK = dH
		ht = hl
		hu = co
		hv = cp
		goto a4
	}
	bm = dH
	bn = co
	bo = cp
a5:
	hw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hw {
		t = bm
		f = bn
		g = bo
		goto m
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hx
	if hx == 0 {
		hF = bm
		hG = bn
		hH = k
		hI = bo
		goto a6
	}
	t = bm
	f = bn
	g = bo
m:
	nh = m.G31
	if t == nh {
		goto a7
	}
	ni = m.G30
	if t == ni {
		goto a7
	}
	nj = m.G5
	if t != nj {
		goto do
	}
a7:
	nk = m.G31
	hK = base.B2i32(t == nk)
dp:
	if hK == 0 {
		goto dq
	}
	h = t
Y:
	np = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[107])))
	nq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(nq)+76))
	if hQ == 0 {
		goto dr
	}
	nr = m.T0[hQ].(func(*base.Module, int32, int32, int32) int32)(m, d, hP, f)
	a = m.M
	hR = nr
ds:
	if 0 <= hR {
		goto dt
	}
	l = c
	n = f
	o = b
	p = e
	q = h
	r = g
	s = 273
	goto a
n:
	ja = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ja {
		l = c
		n = aQ
		o = b
		p = e
		q = aS
		r = aT
		s = aU
		goto a
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = jb
	if jb != 0 {
		l = c
		n = aQ
		o = b
		p = e
		q = aS
		r = aT
		s = aU
		goto a
	}
	kG = c
	kH = aQ
	kI = b
	kJ = e
	kK = aR
	kL = aS
	kM = aT
	kN = aU
	goto bQ
Z:
	i9 = 0
	aQ = i9
	aR = k
	aS = dZ
	aT = i9
	aU = d0
	goto n
aa:
	i7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < i7 {
		goto a8
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = i8
	if i8 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a8:
	on = Fn8791(m)
	a = m.M
	if on != 0 {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dX
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dW
	oo = m.G1
	op = m.G25
	oq = *(*int32)(unsafe.Add(a, uint32(op)))
	or = m.Env.PyErr_Format(m, oq, oo+49421, b+64)
	a = m.M
du:
	cu = 0
	bC = c
	bD = aM
	bE = cu
	bF = b
	bG = e
	bH = 0
	bI = cu
	bJ = cu
	bK = dY
	bL = cu
	bM = 268
	goto y
a6:
	m.Env.X_Py_Dealloc(m, hH)
	a = m.M
	t = hF
	f = hG
	g = hI
	goto m
dv:
	hy = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hy {
		goto a9
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hz
	if hz != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a9:
	nb = m.G1
	nc = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(nc)+112))
	aM = m.T0[cs].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if aM != 0 {
		goto dw
	}
	hA = 0
	dW = nb + 24710
	dX = hA
	dY = hA
	goto aa
ba:
	dZ = 0
	d0 = 268
	goto Z
dl:
	y = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if y != 0 {
		goto dv
	}
	goto ba
a4:
	*(*int32)(unsafe.Add(a, uint32(dK))) = ht + 1
	bm = dK
	bn = hu
	bo = hv
	goto a5
dx:
	cq = *(*int32)(unsafe.Add(a, uint32(k)+16))
	hq = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < hq {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = hq + 1
dy:
	cr = *(*int32)(unsafe.Add(a, uint32(k)+20))
	hr = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < hr {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = hr + 1
dz:
	dJ = *(*int32)(unsafe.Add(a, uint32(k)+24))
	hs = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741824 <= hs {
		bm = dJ
		bn = cq
		bo = cr
		goto a5
	}
	dK = dJ
	ht = hs
	hu = cq
	hv = cr
	goto a4
a3:
	if bl < 4 {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 3
	m4 = m.G1
	m5 = m.G25
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	m7 = m.Env.PyErr_Format(m, m6, m4+98363, b+32)
	a = m.M
	goto ba
dk:
	hm = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if hm == 3 {
		goto dx
	}
	bl = hm
	goto a3
dA:
	dI = 0
	hn = 268
	if bl < dI {
		dZ = dI
		d0 = hn
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bl
	ho = m.G1
	if bl == 1 {
		goto dB
	}
	hp = 24710
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ho + hp
	m8 = m.G25
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	na = m.Env.PyErr_Format(m, m9, ho+49421, b+48)
	a = m.M
	dZ = dI
	d0 = hn
	goto Z
dB:
	hp = 98896
	goto dC
dw:
	nd = m.G1
	aN = m.T0[cs].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if aN == 0 {
		dW = nd + 98896
		dX = 1
		dY = 0
		goto aa
	}
	ne = m.G1
	bp = m.T0[cs].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if bp == 0 {
		dW = ne + 24710
		dX = 2
		dY = aN
		goto aa
	}
	hB = 0
	nf = m.T0[cs].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	ng = Fn8790(m, nf)
	a = m.M
	if !(hB <= ng) {
		hC = 0
		cA = c
		cB = bp
		cC = aM
		cD = e
		cE = hB
		cF = hC
		cG = hC
		a0 = y
		cH = aN
		cI = 268
		goto x
	}
	hD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hD {
		t = bp
		f = aM
		g = aN
		goto m
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hE
	if hE != 0 {
		t = bp
		f = aM
		g = aN
		goto m
	}
	hF = bp
	hG = aM
	hH = y
	hI = aN
	goto a6
do:
	hJ = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if 0 <= hJ {
		hK = hJ
		goto dp
	}
	l = c
	n = f
	o = b
	p = e
	q = t
	r = g
	s = 270
	goto a
dq:
	nl = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[99])))
	nm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hM = *(*int32)(unsafe.Add(a, uint32(nm)+72))
	if hM == 0 {
		goto dD
	}
	nn = m.T0[hM].(func(*base.Module, int32, int32) int32)(m, d, hL)
	a = m.M
	bq = nn
dE:
	if bq != 0 {
		goto dF
	}
	l = c
	n = f
	o = b
	p = e
	q = t
	r = g
	s = 271
	goto a
dD:
	no = m.Env.PyObject_GetAttr(m, d, hL)
	a = m.M
	bq = no
	goto dE
dF:
	hN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hN {
		h = bq
		goto Y
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hO
	if hO != 0 {
		h = bq
		goto Y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	h = bq
	goto Y
dr:
	ns = m.Env.PyObject_SetAttr(m, d, hP, f)
	a = m.M
	hR = ns
	goto ds
dt:
	nt = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[108])))
	nu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hT = *(*int32)(unsafe.Add(a, uint32(nu)+76))
	if hT == 0 {
		goto dG
	}
	nv = m.T0[hT].(func(*base.Module, int32, int32, int32) int32)(m, d, hS, g)
	a = m.M
	hU = nv
dH:
	if 0 <= hU {
		goto dI
	}
	l = c
	n = f
	o = b
	p = e
	q = h
	r = g
	s = 274
	goto a
dG:
	nw = m.Env.PyObject_SetAttr(m, d, hS, g)
	a = m.M
	hU = nw
	goto dH
dI:
	nx = m.G1
	ny = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[98])))
	Z = Fn8720(m, ny)
	a = m.M
	if Z == 0 {
		l = c
		n = f
		o = b
		p = e
		q = h
		r = g
		s = 275
		goto a
	}
	nz = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[103])))
	nA = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	hW = *(*int32)(unsafe.Add(a, uint32(nA)+72))
	if hW == 0 {
		goto dJ
	}
	nB = m.T0[hW].(func(*base.Module, int32, int32) int32)(m, Z, hV)
	a = m.M
	S = nB
dK:
	if S != 0 {
		goto dL
	}
	bW = c
	bX = f
	bY = b
	bZ = e
	b0 = 0
	b1 = h
	b2 = Z
	b3 = g
	b4 = 275
	goto am
dJ:
	nC = m.Env.PyObject_GetAttr(m, Z, hV)
	a = m.M
	S = nC
	goto dK
dL:
	hX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hX {
		goto bb
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hY
	if hY != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bb:
	nD = *(*int32)(unsafe.Add(a, uint32(S)+4))
	nE = m.G43
	if nD == nE {
		goto dM
	}
	dN = 0
	br = S
	h3 = -2147483646
	h4 = aj
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dN
	ar = Fn8752(m, br, h4, h3)
	a = m.M
	Fn8710(m, dN)
	a = m.M
	h5 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < h5 {
		goto bc
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = h6
	if h6 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
bc:
	if ar != 0 {
		goto dO
	}
	l = c
	n = f
	o = b
	p = e
	q = h
	r = g
	s = 275
	goto a
dM:
	dL = *(*int32)(unsafe.Add(a, uint32(S)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(S)+12))
	hZ = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < hZ {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = hZ + 1
dP:
	h0 = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < h0 {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(dL))) = h0 + 1
dQ:
	h1 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < h1 {
		goto bd
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = h2
	if h2 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bd:
	dN = dM
	br = dL
	h3 = 3
	h4 = b + 112
	goto dN
dO:
	nF = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[109])))
	nG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h8 = *(*int32)(unsafe.Add(a, uint32(nG)+76))
	if h8 == 0 {
		goto dR
	}
	nH = m.T0[h8].(func(*base.Module, int32, int32, int32) int32)(m, d, h7, ar)
	a = m.M
	h9 = nH
dS:
	if 0 <= h9 {
		goto dT
	}
	aQ = f
	aR = ar
	aS = h
	aT = g
	aU = 275
	goto n
dR:
	nI = m.Env.PyObject_SetAttr(m, d, h7, ar)
	a = m.M
	h9 = nI
	goto dS
dT:
	ia = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ia {
		goto be
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ib
	if ib != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
be:
	nJ = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[110])))
	aa = Fn8720(m, nK)
	a = m.M
	if aa == 0 {
		l = c
		n = f
		o = b
		p = e
		q = h
		r = g
		s = 278
		goto a
	}
	nL = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[103])))
	nM = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	id = *(*int32)(unsafe.Add(a, uint32(nM)+72))
	if id == 0 {
		goto dU
	}
	nN = m.T0[id].(func(*base.Module, int32, int32) int32)(m, aa, ic)
	a = m.M
	B = nN
dV:
	if B != 0 {
		goto dW
	}
	i5 = aa
	i6 = 278
dX:
	ct = 0
	cJ = c
	a1 = i5
	cK = ct
	cL = f
	cM = b
	cN = e
	cO = ct
	cP = h
	cQ = ct
	cR = ct
	cS = g
	cT = i6
	goto z
dU:
	nO = m.Env.PyObject_GetAttr(m, aa, ic)
	a = m.M
	B = nO
	goto dV
dW:
	ie = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ie {
		goto bf
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ig
	if ig != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bf:
	nP = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[99])))
	nQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ii = *(*int32)(unsafe.Add(a, uint32(nQ)+72))
	if ii == 0 {
		goto dY
	}
	nR = m.T0[ii].(func(*base.Module, int32, int32) int32)(m, d, ih)
	a = m.M
	as = nR
dZ:
	if as != 0 {
		goto d0
	}
	bW = c
	bX = f
	bY = b
	bZ = e
	b0 = 0
	b1 = h
	b2 = B
	b3 = g
	b4 = 278
	goto am
dY:
	nS = m.Env.PyObject_GetAttr(m, d, ih)
	a = m.M
	as = nS
	goto dZ
d0:
	nT = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[99])))
	nU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ik = *(*int32)(unsafe.Add(a, uint32(nU)+72))
	if ik == 0 {
		goto d1
	}
	nV = m.T0[ik].(func(*base.Module, int32, int32) int32)(m, d, ij)
	a = m.M
	aO = nV
d2:
	if aO != 0 {
		goto d3
	}
	dO = 0
	cJ = c
	a1 = as
	cK = dO
	cL = f
	cM = b
	cN = e
	cO = dO
	cP = h
	cQ = dO
	cR = B
	cS = g
	cT = 279
	goto z
d1:
	nW = m.Env.PyObject_GetAttr(m, d, ij)
	a = m.M
	aO = nW
	goto d2
d3:
	nX = *(*int32)(unsafe.Add(a, uint32(B)+4))
	nY = m.G43
	if nX == nY {
		goto d4
	}
	ip = -2147483646
	bs = B
	iq = aj
	dR = 0
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dR
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = as
	at = Fn8752(m, bs, iq, ip)
	a = m.M
	Fn8710(m, dR)
	a = m.M
	ir = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ir {
		goto bg
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = is
	if is != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bg:
	it = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < it {
		goto bh
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = iu
	if iu != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bh:
	iv = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < iv {
		goto bi
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = iw
	if iw != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
bi:
	if at != 0 {
		goto d6
	}
	l = c
	n = f
	o = b
	p = e
	q = h
	r = g
	s = 278
	goto a
d4:
	dP = *(*int32)(unsafe.Add(a, uint32(B)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(B)+12))
	il = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < il {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = il + 1
d7:
	im = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < im {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(dP))) = im + 1
d8:
	in = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < in {
		goto bj
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = io
	if io != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bj:
	ip = 3
	bs = dP
	iq = b + 112
	dR = dQ
	goto d5
d6:
	nZ = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[111])))
	n0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iy = *(*int32)(unsafe.Add(a, uint32(n0)+76))
	if iy == 0 {
		goto d9
	}
	n1 = m.T0[iy].(func(*base.Module, int32, int32, int32) int32)(m, d, ix, at)
	a = m.M
	iz = n1
ea:
	if 0 <= iz {
		goto eb
	}
	aQ = f
	aR = at
	aS = h
	aT = g
	aU = 278
	goto n
d9:
	n2 = m.Env.PyObject_SetAttr(m, d, ix, at)
	a = m.M
	iz = n2
	goto ea
eb:
	iA = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < iA {
		goto bk
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = iB
	if iB != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bk:
	n3 = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[110])))
	ab = Fn8720(m, n4)
	a = m.M
	if ab == 0 {
		l = c
		n = f
		o = b
		p = e
		q = h
		r = g
		s = 280
		goto a
	}
	n5 = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[103])))
	n6 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	iD = *(*int32)(unsafe.Add(a, uint32(n6)+72))
	if iD == 0 {
		goto ec
	}
	n7 = m.T0[iD].(func(*base.Module, int32, int32) int32)(m, ab, iC)
	a = m.M
	C = n7
ed:
	if C != 0 {
		goto ee
	}
	dS = 0
	cA = c
	cB = dS
	cC = dS
	cD = e
	cE = f
	cF = g
	cG = h
	a0 = ab
	cH = dS
	cI = 280
	goto x
ec:
	n8 = m.Env.PyObject_GetAttr(m, ab, iC)
	a = m.M
	C = n8
	goto ed
ee:
	iE = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < iE {
		goto bl
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = iF
	if iF != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bl:
	n9 = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[109])))
	oa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iH = *(*int32)(unsafe.Add(a, uint32(oa)+72))
	if iH == 0 {
		goto ef
	}
	ob = m.T0[iH].(func(*base.Module, int32, int32) int32)(m, d, iG)
	a = m.M
	au = ob
eg:
	if au != 0 {
		goto eh
	}
	i5 = C
	i6 = 280
	goto dX
ef:
	oc = m.Env.PyObject_GetAttr(m, d, iG)
	a = m.M
	au = oc
	goto eg
eh:
	od = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[109])))
	oe = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iJ = *(*int32)(unsafe.Add(a, uint32(oe)+72))
	if iJ == 0 {
		goto ei
	}
	of = m.T0[iJ].(func(*base.Module, int32, int32) int32)(m, d, iI)
	a = m.M
	aP = of
ej:
	if aP != 0 {
		goto ek
	}
	iK = 0
	cA = c
	cB = C
	cC = iK
	cD = e
	cE = f
	cF = g
	cG = h
	a0 = au
	cH = iK
	cI = 281
	goto x
ei:
	og = m.Env.PyObject_GetAttr(m, d, iI)
	a = m.M
	aP = og
	goto ej
ek:
	oh = *(*int32)(unsafe.Add(a, uint32(C)+4))
	oi = m.G43
	if oh == oi {
		goto el
	}
	bt = C
	iP = -2147483646
	dV = 0
	iQ = aj
em:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dV
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = au
	av = Fn8752(m, bt, iQ, iP)
	a = m.M
	Fn8710(m, dV)
	a = m.M
	iR = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < iR {
		goto bm
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = iS
	if iS != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bm:
	iT = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < iT {
		goto bn
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = iU
	if iU != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bn:
	iV = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < iV {
		goto bo
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = iW
	if iW != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
bo:
	if av != 0 {
		goto en
	}
	l = c
	n = f
	o = b
	p = e
	q = h
	r = g
	s = 280
	goto a
el:
	dT = *(*int32)(unsafe.Add(a, uint32(C)+8))
	dU = *(*int32)(unsafe.Add(a, uint32(C)+12))
	iL = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < iL {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = iL + 1
eo:
	iM = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < iM {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(dT))) = iM + 1
ep:
	iN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < iN {
		goto bp
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = iO
	if iO != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bp:
	bt = dT
	iP = 3
	dV = dU
	iQ = b + 112
	goto em
en:
	oj = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[112])))
	ok = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iY = *(*int32)(unsafe.Add(a, uint32(ok)+76))
	if iY == 0 {
		goto eq
	}
	ol = m.T0[iY].(func(*base.Module, int32, int32, int32) int32)(m, d, iX, av)
	a = m.M
	iZ = ol
er:
	if 0 <= iZ {
		goto es
	}
	aQ = f
	aR = av
	aS = h
	aT = g
	aU = 280
	goto n
eq:
	om = m.Env.PyObject_SetAttr(m, d, iX, av)
	a = m.M
	iZ = om
	goto er
es:
	i0 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < i0 {
		goto bq
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = i1
	if i1 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bq:
	i2 = m.G5
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	if 1073741823 < i3 {
		b5 = c
		a2 = i2
		a3 = f
		ai = b
		a4 = e
		a5 = h
		a6 = g
		goto an
	}
	i4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(i4))) = i3 + 1
	b5 = c
	a2 = i4
	a3 = f
	ai = b
	a4 = e
	a5 = h
	a6 = g
	goto an
j:
	ef = 0
	ad = ef
	ae = ef
	af = jI
	ag = ef
	ah = d7
	goto d
bH:
	ov = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ow = *(*int32)(unsafe.Add(a, uint32(ov)+84))
	if -1 < ow {
		goto o
	}
	if -1 < jJ {
		goto o
	}
	ox = *(*int32)(unsafe.Add(a, uint32(aw)+84))
	if ox&1073741824 == 0 {
		goto o
	}
	oy = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+87)))
	if oy&64 == 0 {
		goto o
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aw)+172))
	if d8 == 0 {
		goto et
	}
	jK = *(*int32)(unsafe.Add(a, uint32(d8)+8))
	if jK < 1 {
		goto j
	}
	jL = jK
	d9 = d8 + 16
eu:
	oz = *(*int32)(unsafe.Add(a, uint32(d9)))
	if oz == ac {
		goto r
	}
	jM = jL + -1
	if jM == 0 {
		goto j
	}
	jL = jM
	d9 = d9 + 4
	goto eu
o:
	oB = m.Env.PyErr_GivenExceptionMatches(m, aw, ac)
	a = m.M
	eb = oB
	goto ag
et:
	ea = aw
ev:
	if ea == 0 {
		goto ew
	}
	jN = *(*int32)(unsafe.Add(a, uint32(ea)+128))
	if jN != ac {
		ea = jN
		goto ev
	}
	goto r
ew:
	oA = m.G14
	eb = base.B2i32(ac == oA)
	goto ag
bI:
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	jS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jS {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = jS + 1
ex:
	D = m.Env.PyException_GetTraceback(m, z)
	a = m.M
	if D == 0 {
		goto br
	}
	jT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < jT {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = jT + 1
br:
	jU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jU {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = jU + 1
ey:
	jV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < jV {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = jV + 1
ez:
	jW = *(*int32)(unsafe.Add(a, uint32(ak)+92))
	bv = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = z
	jX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jX {
		goto bs
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = jY
	if jY != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	if D == 0 {
		E = 0
		T = bv
		F = A
		goto f
	}
eA:
	jZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < jZ {
		E = D
		T = bv
		F = A
		goto f
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = j0
	if j0 != 0 {
		E = D
		T = bv
		F = A
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	E = D
	T = bv
	F = A
	goto f
bs:
	if D != 0 {
		goto eA
	}
	E = 0
	T = bv
	F = A
	goto f
bt:
	ad = z
	ae = E
	af = F
	ag = 0
	ah = 250
	goto d
bJ:
	j5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j5 == 0 {
		goto eB
	}
	oF = m.G11
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	oH = m.Env.PyErr_GivenExceptionMatches(m, j5, oG)
	a = m.M
	if oH == 0 {
		goto bt
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eB:
	j6 = Fn8727(m, ec)
	a = m.M
	if j6 == 0 {
		goto bt
	}
	U = j6
	goto ah
bK:
	oL = m.Env.PyObject_GetAttr(m, U, j7)
	a = m.M
	V = oL
	goto bL
bM:
	ed = *(*int32)(unsafe.Add(a, uint32(V)+8))
	ee = *(*int32)(unsafe.Add(a, uint32(V)+12))
	kb = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < kb {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(ee))) = kb + 1
eC:
	kc = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < kc {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(ed))) = kc + 1
eD:
	kd = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < kd {
		goto bu
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ke
	if ke != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bu:
	by = ed
	kf = 2
	kg = b + 112
	aZ = ee
	goto bN
}
func Fn9906(m *base.Module, l0 int32) int32 {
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
	Fn9771(m, kj+4253, d4, kj+2156)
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
	kJ = m.G20
	if eg == kJ {
		goto bW
	}
	kK = m.G21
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
	kN = m.G20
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
	kW = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = kW
	kX = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[114])))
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
	kY = m.G31
	if N == kY {
		goto aQ
	}
	kZ = m.G30
	if N == kZ {
		goto aQ
	}
	k0 = m.G5
	if N != k0 {
		goto b2
	}
aQ:
	k1 = m.G31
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
	k2 = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k2
	k3 = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[115])))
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
	k4 = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k4
	k5 = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[117])))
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
	k6 = m.G21
	if e0 == k6 {
		goto b7
	}
	k7 = m.G20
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
	lq = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = lq
	af = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[119])))
	if af == fz {
		goto cg
	}
	fB = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fB {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = fB + 1
ch:
	lr = m.G36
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
	ls = m.G20
	if fR == ls {
		goto ci
	}
	lt = m.G21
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
	lG = m.G20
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
	lL = m.G31
	if c == lL {
		goto a4
	}
	lM = m.G30
	if c == lM {
		goto a4
	}
	lN = m.G5
	if c != lN {
		goto cn
	}
a4:
	lO = m.G31
	gI = base.B2i32(c == lO)
co:
	if gI != 0 {
		goto cp
	}
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bc
	lP = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = lQ
	lR = m.G25
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	aN = Fn9763(m, lS, b+72, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aN
	Fn9747(m, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bc
	gJ = 127
	if aN == bc {
		b3 = gJ
		b4 = bc
		goto W
	}
	dj = 0
	Fn9806(m, aN, dj, dj)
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
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[121])))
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
	nY = Fn9908(m)
	a = m.M
	if nY != 0 {
		Q = jX
		R = S
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d2
	nZ = m.G1
	n0 = m.G25
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	n2 = m.Env.PyErr_Format(m, n1, nZ+49421, b+48)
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
	kT = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = kT
	kU = m.G25
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	a6 = Fn9763(m, kV, b+72, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bM
	if a6 == bM {
		bN = bM
		goto aa
	}
	a7 = 0
	Fn9806(m, a6, a7, a7)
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
	kP = m.G22
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	kR = Fn9795(m, es, kQ)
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
	d2 = li + 24710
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
	lb = m.G25
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	ld = m.Env.PyErr_Format(m, lc, la+98363, b+16)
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
	e9 = 24710
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e8 + e9
	le = m.G25
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	lg = m.Env.PyErr_Format(m, lf, e8+49421, b+32)
	a = m.M
	Q = cX
	R = S
	goto a
cD:
	e9 = 98896
	goto cE
cy:
	fi = m.T0[bQ].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fi
	lj = m.G1
	if fi == 0 {
		d1 = 1
		d2 = lj + 98896
		goto X
	}
	fj = m.T0[bQ].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fj
	lk = m.G1
	if fj == 0 {
		d1 = 2
		d2 = lk + 24710
		goto X
	}
	fk = 0
	ll = m.T0[bQ].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	lm = Fn9907(m, ll, 3)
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
	lu = m.G25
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
	lw = Fn9883(m, ag, Y)
	a = m.M
	c9 = lw
bc:
	if c9 == 0 {
		goto s
	}
ac:
	f5 = m.G1
	Fn9771(m, f5+4253, 118, f5+2156)
	a = m.M
	Fn9884(m, aM, b+92, b+88, b+80)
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
	lC = m.G14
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
	hM = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[123])))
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
	mv = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[124])))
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
	lI = m.G22
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	lK = Fn9795(m, gB, lJ)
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
	me = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[125])))
	dt = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[126])))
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
	g4 = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[127])))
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
	mo = m.G43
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
	aQ = Fn9763(m, al, b6, b5)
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
	lT = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = lT
	lU = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[129])))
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
	ah = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[130])))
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
	l6 = m.G31
	if V == l6 {
		goto bx
	}
	l7 = m.G30
	if V == l7 {
		goto bx
	}
	l8 = m.G5
	if V != l8 {
		goto c9
	}
bx:
	l9 = m.G31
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
	lY = m.G35
	if dm == lY {
		goto av
	}
	lZ = m.G36
	if dm != lZ {
		goto db
	}
	if w != ah {
		goto av
	}
	ai = 1
	goto b
db:
	l1 = m.G37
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
	mp = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[125])))
	dy = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[126])))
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
	mg = m.G11
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	mi = m.Env.PyErr_GivenExceptionMatches(m, g3, mh)
	a = m.M
	if mi == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
di:
	du = Fn9774(m, dt)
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
	mr = m.G11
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
	dz = Fn9774(m, dy)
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
	mF = m.G14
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
	mL = m.G14
	if aU == mL {
		bg = cc
		goto m
	}
	goto l
cS:
	ic = m.G1
	Fn9771(m, ic+4253, 131, ic+2156)
	a = m.M
	Fn9884(m, aa, b+88, b+84, b+80)
	a = m.M
	bh = 0
	cg = 134
	y = Fn9887(m, c, bh, bh)
	a = m.M
	if y == bh {
		goto aA
	}
	id = *(*int32)(unsafe.Add(a, uint32(y)+4))
	mP = m.G36
	mQ = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[131])))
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
	mX = m.G35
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
	mT = m.G36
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
	m2 = m.G36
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
	m8 = m.G36
	m9 = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[132])))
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
	ni = m.G36
	nj = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[133])))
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
	nu = m.G36
	nv = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[134])))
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
	nD = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[125])))
	dS = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[126])))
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
	iZ = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[127])))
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
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[135])))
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
	ne = m.G36
	nf = *(*int32)(unsafe.Add(a, uint32(ne)+48))
	ng = *(*int32)(unsafe.Add(a, uint32(nf)+8))
	nh = m.T0[ng].(func(*base.Module, int32, int32) int32)(m, p, iu)
	a = m.M
	bi = nh
	goto v
dM:
	nb = m.G35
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
	np = m.G35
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
	nl = m.G36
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
	nx = m.G36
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
	nF = m.G11
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	nH = m.Env.PyErr_GivenExceptionMatches(m, iX, nG)
	a = m.M
	if nH == 0 {
		goto bK
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ei:
	iY = Fn9774(m, dS)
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
	nP = m.G43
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
	nQ = Fn9763(m, bn, jc, jb)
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
	nT = m.G10
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	nV = m.Env.PyErr_Format(m, nU, nS+67404, b)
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
